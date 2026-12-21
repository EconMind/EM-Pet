package main

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/EconMind/EM-Pet/internal/petlink"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/zalando/go-keyring"
)

const keychainService = "group.econmind.pet"

type nativeVault struct{}

func (nativeVault) Get(id string) (string, error) { return keyring.Get(keychainService, id) }
func (nativeVault) Put(id, key string) error      { return keyring.Set(keychainService, id, key) }
func (nativeVault) Remove(id string) error        { return keyring.Delete(keychainService, id) }

var links = petlink.Service{Vault: nativeVault{}}

// Only the game loop mutates account or collection. Background work returns
// through a per-attempt channel so cancellation cannot replace a newer login.
type accountState struct {
	welcome, confirm bool
	request          petlink.Request
	key, message     string
	next             time.Time
	poll             <-chan petlink.Event
	stop             context.CancelFunc
	signedOut        <-chan bool
}

func (p *pet) endPoll() {
	a := &p.account
	if a.stop != nil {
		a.stop()
	}
	a.poll = nil
	a.stop = nil
}

func (p *pet) cancelLogin() {
	a := &p.account
	if a.request.Key != "" {
		if a.poll == nil {
			go links.Forget(petlink.Digest(a.request.Key), a.request.Key)
		}
		p.endPoll()
		a.request = petlink.Request{}
		a.message = ""
	}
	a.confirm = false
}

func (p *pet) linkBrowser() {
	a := &p.account
	if p.LinkID != "" || a.signedOut != nil {
		return
	}
	if a.request.Key == "" {
		a.request = petlink.New(time.Now())
		a.next = time.Now().Add(2 * time.Second)
		a.message = ""
	}
	go openWebsite(a.request.URL())
}

func (p *pet) applyLink(event petlink.Event, first bool) bool {
	c := p.collection
	c.Synced, c.Selected = petlink.Merge(c.Owned, c.Synced, c.Selected, event.Result, first)
	c.LinkID = event.ID
	if event.Result.Status == "disconnected" {
		c.LinkID = ""
	}
	c.SyncPaused = false
	previous := p.Selected
	if c.LinkID == p.LinkID && slices.Equal(c.Synced, p.Synced) && c.Selected == previous && !p.SyncPaused {
		return true
	}
	if !p.save(c) {
		return false
	}
	if previous != p.Selected && p.song != nil {
		p.song.Pause()
		p.paused = false
	}
	return true
}

func (p *pet) signOut() {
	a := &p.account
	id, key := p.LinkID, a.key
	if id == "" {
		return
	}
	p.endPoll()
	a.confirm = false
	if !p.applyLink(petlink.Event{Result: petlink.Result{Status: "disconnected"}}, false) {
		a.message = "Could not save. Try again."
		return
	}
	a.key = ""
	a.message = "Signing out…"
	done := make(chan bool, 1)
	a.signedOut = done
	go func() { done <- links.Forget(id, key) }()
}

func (p *pet) linkResult(event petlink.Event, first bool, now time.Time) {
	a := &p.account
	p.endPoll()
	a.next = now.Add(2 * time.Minute)
	if event.Err != nil {
		if event.Err == petlink.ErrVault {
			a.request = petlink.Request{}
			a.message = "Unlock credential storage and retry."
			a.next = now.Add(15 * time.Minute)
		} else if first {
			a.message = "Offline. Reconnecting…"
			a.next = now.Add(7 * time.Second)
		} else {
			a.message = "Offline. Your saved charms still work."
		}
		return
	}
	if event.Result.Status == "pending" {
		a.next = now.Add(3 * time.Second)
		a.message = ""
		return
	}
	a.request = petlink.Request{}
	if !p.applyLink(event, first) {
		if first {
			go links.Forget(event.ID, event.Key)
		}
		a.message = "Could not save. Try again."
		return
	}
	if event.Result.Status == "disconnected" {
		a.confirm = false
		a.key = ""
		a.message = "Link ended. Sign in again."
		return
	}
	a.key = event.Key
	a.message = "Your collection is up to date."
	if len(p.Synced) == 0 {
		a.message = "No synced charms yet. See My medal wall."
	}
	if first && p.mode == "account" && len(p.Synced) > 0 {
		p.change("")
		p.feedback("Synced")
	}
}

func (p *pet) accountTick() {
	a := &p.account
	if a.welcome {
		a.welcome = false
		p.change("account")
	}
	select {
	case ok := <-a.signedOut:
		a.signedOut = nil
		a.message = "Signed out on this computer."
		if !ok {
			a.message = "Check linked devices on your medal wall."
		}
	default:
	}
	first := a.request.Key != ""
	now := time.Now()
	if first && !now.Before(a.request.Until) {
		p.cancelLogin()
		a.message = "Link expired. Sign in to try again."
		return
	}
	if a.poll != nil {
		select {
		case event := <-a.poll:
			p.linkResult(event, first, now)
		default:
		}
		return
	}
	if now.Before(a.next) || (!first && (p.LinkID == "" || p.SyncPaused)) {
		return
	}
	id, key := p.LinkID, a.key
	if first {
		key = a.request.Key
		id = petlink.Digest(key)
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.stop = cancel
	a.poll = links.Poll(ctx, id, key, first)
}

func (p *pet) accountInput(x, y int, left bool) {
	a := &p.account
	if left && !a.confirm && p.LinkID != "" && y >= 95 && y < 122 {
		if x >= 16 && x < 168 {
			go openWebsite(home + "/profile/#medals")
			return
		}
		if x >= 176 && x < 328 && !p.SyncPaused {
			c := p.collection
			c.SyncPaused = true
			if p.save(c) {
				p.endPoll()
				a.message = "Offline. Your saved charms still work."
				p.change("")
				p.feedback("Offline")
			}
			return
		}
	}
	button := -1
	if left {
		button = actionAt(x, y, 156)
	} else if just(ebiten.KeyEnter) && !a.confirm {
		button = 0
	}
	if button < 0 {
		return
	}
	switch {
	case a.confirm:
		switch button {
		case 0:
			p.signOut()
		case 1:
			a.confirm = false
		case 2:
			p.cancelLogin()
			p.change("")
		}
	case a.request.Key != "":
		if button == 0 {
			p.linkBrowser()
			return
		}
		p.cancelLogin()
		if button == 2 && p.save(p.collection) {
			p.change("")
		}
	case p.LinkID != "":
		switch button {
		case 0:
			if p.SyncPaused {
				c := p.collection
				c.SyncPaused = false
				if !p.save(c) {
					return
				}
			}
			a.message = "Checking your medal wall…"
			a.next = time.Time{}
		case 1:
			a.confirm = true
		case 2:
			p.change("")
		}
	default:
		switch button {
		case 0:
			p.linkBrowser()
		case 1:
			p.change("redeem")
		case 2:
			if !p.save(p.collection) {
				return
			}
			p.change("")
			p.feedback("Offline")
		}
	}
}

func (p *pet) drawAccount(c ui, x, y int) {
	a := &p.account
	title := "Your EconMind charms"
	headline := "Sign in with your browser"
	body := "Bring your medal wall to your desktop."
	hint := "Or keep using your saved charms offline."
	names := [3]string{"Sign in", "Redeem", "Offline"}
	highlight := 0
	switch {
	case a.confirm:
		title = "Sign out here?"
		headline = "Remove the synced collection"
		body = "Your medal wall stays as it is."
		hint = "Redeemed charms stay on this device."
		names = [3]string{"Sign out", "Cancel", "Done"}
		highlight = 1
	case a.request.Key != "":
		title = "Match in your browser"
		headline = petlink.Label(a.request.Key)
		left := max(0, int(time.Until(a.request.Until).Seconds()))
		body = fmt.Sprintf("Confirm on econmind.group in %d:%02d", left/60, left%60)
		hint = "Approve only if both labels match."
		names = [3]string{"Open again", "Cancel", "Offline"}
	case p.LinkID != "":
		title = "EconMind connected"
		headline = "Your synced collection"
		if a.key != "" {
			headline = "Desktop " + petlink.Label(a.key)
		}
		hint = "Your charms are available offline."
		names = [3]string{"Sync now", "Sign out", "Done"}
		if p.SyncPaused {
			title = "Offline mode"
			names[0] = "Reconnect"
		}
	}
	if !a.confirm && a.message != "" {
		hint = a.message
	}
	if p.notice != "" {
		hint = p.notice
	}
	c.image(p.badge, 34, 32, 31)
	c.label(title, 172, 37, cream)
	c.box(16, 55, 312, 37, 10, panel)
	c.label(headline, 172, 79, accent)
	if !a.confirm && p.LinkID != "" {
		c.box(16, 95, 152, 27, 8, panel)
		c.label("My medal wall", 92, 113, cream)
		c.box(176, 95, 152, 27, 8, panel)
		if p.SyncPaused {
			c.label("Sync paused", 252, 113, muted)
		} else {
			c.label("Use offline", 252, 113, cream)
		}
	} else {
		c.label(body, 172, 112, cream)
	}
	c.label(hint, 172, 136, muted)
	c.row(x, y, 156, highlight, names)
}
