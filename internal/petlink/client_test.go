package petlink

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

// This synthetic vector matches the isolated SQL fixture at Dec 25 10:00 UTC+8.
const fakeID = "7b8e7c57a90579f4ba817314da7caebc3146d7d4e3b6463f430d2a2f9326ce9a"

var fakeKey = "1798164600." + strings.Repeat("b", 64)

func TestBrowserContract(t *testing.T) {
	now := time.Unix(1798164000, 0)
	req := New(now)
	if !keyFormat.MatchString(req.Key) || req.Until.Sub(now) != 10*time.Minute || New(now).Key == req.Key {
		t.Fatal("new device request")
	}
	req.Key = fakeKey
	u, err := url.Parse(req.URL())
	if err != nil || u.Scheme != "https" || u.Host != "econmind.group" || u.Path != "/em-pet/connect/" || u.RawQuery != "" || strings.Contains(req.URL(), req.Key) ||
		u.Fragment != "connect="+fakeID+".1798164600" || Label(fakeKey) != "7B8E 7C57" {
		t.Fatal("unexpected browser contract")
	}
}

type transport func(*http.Request) (*http.Response, error)

func (fn transport) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }
func reply(body string) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
}

type vault struct {
	values map[string]string
	locked bool
}

func (v *vault) Get(id string) (string, error) {
	if v.locked {
		return "", ErrVault
	}
	return v.values[id], nil
}
func (v *vault) Put(id, key string) error {
	if v.locked {
		return ErrVault
	}
	v.values[id] = key
	return nil
}
func (v *vault) Remove(id string) error {
	if v.locked {
		return ErrVault
	}
	delete(v.values, id)
	return nil
}

func fixture(t *testing.T, status *string, drops *int) Service {
	t.Helper()
	return Service{Vault: &vault{values: map[string]string{}}, API: Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.Method == "GET" && r.URL.String() == Home+"/em-pet.json" {
			return reply(`{"url":"https://fixture.supabase.co/","key":"sb_publishable_fixture"}`)
		}
		if r.Method != "POST" || r.URL.Host != "fixture.supabase.co" || r.URL.Scheme != "https" || r.Header.Get("Authorization") != "" || r.Header.Get("apikey") != "sb_publishable_fixture" || r.Header.Get("Cache-Control") != "no-store" || r.URL.RawQuery != "" {
			t.Errorf("unexpected request")
			return nil, unavailable
		}
		var data map[string]string
		if json.NewDecoder(r.Body).Decode(&data) != nil || len(data) != 1 || data["p_device_key"] != fakeKey {
			t.Error("expected only device key")
		}
		r.Body.Close()
		switch r.URL.Path {
		case "/rest/v1/rpc/unlink_em_pet":
			*drops++
			return reply("true")
		case "/rest/v1/rpc/sync_em_pet":
			if *status == "offline" {
				return nil, errors.New("offline")
			}
			return reply(*status)
		default:
			t.Error("unexpected method")
			return nil, unavailable
		}
	})}}
}

func TestLoginSyncAndOffline(t *testing.T) {
	pending := `{"status":"pending"}`
	n := 0
	s := fixture(t, &pending, &n)
	ctx := context.Background()
	v := s.Vault.(*vault)
	e := s.Check(ctx, fakeID, fakeKey, true)
	if e.Err != nil || e.Result.Status != "pending" || len(v.values) != 0 {
		t.Fatal("stored pending approval")
	}
	pending = `{"status":"connected","charms":["globe-2026"]}`
	e = <-s.Poll(ctx, fakeID, fakeKey, true)
	if e.Err != nil || e.Result.Status != "connected" || v.values[fakeID] != fakeKey || !slices.Equal(e.Result.Charms, []string{Globe}) {
		t.Fatal("pairing receipt")
	}
	pending = "offline"
	e = s.Check(ctx, fakeID, "", false)
	if e.Err == nil || v.values[fakeID] != fakeKey {
		t.Fatal("lost offline link")
	}
	pending = `{"status":"disconnected"}`
	e = s.Check(ctx, fakeID, "", false)
	if e.Err != nil || e.Result.Status != "disconnected" || len(v.values) != 0 || n != 0 {
		t.Fatal("revoked link retained")
	}
}

func TestSignOutAndLockedVault(t *testing.T) {
	response := `{"status":"connected","charms":[]}`
	n := 0
	s := fixture(t, &response, &n)
	v := s.Vault.(*vault)
	v.locked = true
	if e := s.Check(context.Background(), fakeID, fakeKey, true); e.Err != ErrVault || n != 1 || len(v.values) != 0 {
		t.Fatal("failed store must not leave a grant active")
	}
	v.locked = false
	e := s.Check(context.Background(), fakeID, fakeKey, true)
	if e.Err != nil || len(e.Result.Charms) != 0 {
		t.Fatal("empty collection")
	}
	if !s.Forget(fakeID, "") || n != 2 || len(v.values) != 0 {
		t.Fatal("sign out")
	}
	if e = s.Check(context.Background(), fakeID, "", false); e.Err != ErrVault {
		t.Fatal("missing vault should require consent")
	}
}
func TestNonAuthoritativeResultsKeepCollection(t *testing.T) {
	for _, raw := range []string{"offline", "{}", `{"status":"connected"}`, `{"status":"connected","charms":null}`, `{"status":"unknown"}`, strings.Repeat(" ", 4100) + "{}"} {
		n := 0
		s := fixture(t, &raw, &n)
		e := s.Check(context.Background(), fakeID, fakeKey, false)
		if e.Err == nil {
			t.Fatal("unexpected success")
		}
		items, selection := Merge(nil, []string{Globe}, Globe, e.Result, false)
		if len(items) != 1 || selection != Globe {
			t.Fatal("lost offline collection")
		}
	}
}

func TestInvalidEndpointsCarryNoData(t *testing.T) {
	for _, host := range []string{"http://api.supabase.co", "https://invalid.example", "https://api.supabase.co/path", "https://api.supabase.co:80", "https://api.econmind.group/?a=1", "https://api.supabase.co.invalid"} {
		c := Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
			if r.Method != "GET" || r.Body != nil {
				t.Fatal("unexpected body")
			}
			return reply(`{"url":"` + host + `","key":"sb_publishable_test"}`)
		})}
		if _, e := c.Sync(context.Background(), fakeKey); e == nil {
			t.Fatal("unexpected endpoint")
		}
	}
}

func TestSelectionSurvivesSwitchAndRevocation(t *testing.T) {
	connected := Result{Status: "connected", Charms: []string{Globe, Globe, "future"}}
	synced, sel := Merge(nil, nil, Crest, connected, true)
	if sel != Globe || !slices.Equal(synced, []string{Globe}) {
		t.Fatal("new arrival")
	}
	if !slices.Equal(Items([]string{Globe}, synced), []string{Crest, Globe}) {
		t.Fatal("duplicate")
	}
	if _, selected := Merge(nil, synced, Crest, connected, false); selected != Crest {
		t.Fatal("changed explicit selection")
	}
	if list, selected := Merge(nil, synced, Globe, Result{Status: "disconnected"}, false); len(list) != 0 || selected != Crest {
		t.Fatal("synced item still selected")
	}
	if list, selected := Merge([]string{Globe}, synced, Globe, Result{Status: "disconnected"}, false); len(list) != 0 || selected != Globe {
		t.Fatal("lost manual redemption")
	}
	if list, selected := Merge(nil, synced, Globe, Result{Status: "connected", Charms: []string{}}, false); len(list) != 0 || selected != Crest {
		t.Fatal("empty account")
	}
}

func TestNoRedirectsOrInvalidKeys(t *testing.T) {
	requests := 0
	c := Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		requests++
		if r.Method == "GET" {
			return reply(`{"url":"https://fixture.supabase.co","key":"sb_publishable_fixture"}`)
		}
		if r.URL.Host != "fixture.supabase.co" {
			t.Fatal("unexpected redirect")
		}
		return &http.Response{StatusCode: 307, Header: http.Header{"Location": {"https://invalid.example/"}}, Body: io.NopCloser(strings.NewReader(""))}, nil
	})}
	if _, e := c.Sync(context.Background(), "not-a-device-key"); e == nil || requests != 0 {
		t.Fatal("invalid device key should be ignored")
	}
	if _, e := c.Sync(context.Background(), fakeKey); e == nil || requests != 2 {
		t.Fatal("expected a direct response")
	}
}

func TestCancelDuringFirstApproval(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{})
	removed := make(chan struct{})
	s := Service{Vault: &vault{values: map[string]string{}}, API: Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.Method == "GET" {
			return reply(`{"url":"https://fixture.supabase.co","key":"sb_publishable_fixture"}`)
		}
		if strings.HasSuffix(r.URL.Path, "/sync_em_pet") {
			close(started)
			<-r.Context().Done()
			return nil, r.Context().Err()
		}
		close(removed)
		return reply("true")
	})}}
	_ = s.Poll(ctx, fakeID, fakeKey, true)
	select {
	case <-started:
		cancel()
	case <-time.After(3 * time.Second):
		t.Fatal("poll did not start")
	}
	select {
	case <-removed:
	case <-time.After(3 * time.Second):
		t.Fatal("interrupted pairing was not cleaned up")
	}
	if len(s.Vault.(*vault).values) > 0 {
		t.Fatal("pending approval saved")
	}
}
