package petlink

import (
	"context"
	"errors"
	"time"
)

// Vault is backed by the OS credential store. The collection file carries
// only a one-way lookup ID and supported, previously synced charm names.
type Vault interface {
	Get(id string) (string, error)
	Put(id, key string) error
	Remove(id string) error
}
type Service struct {
	API   Client
	Vault Vault
}

var ErrVault = errors.New("unlock your system credential store")
var ErrCanceled = errors.New("connection canceled")

type Event struct {
	Result Result
	ID     string
	Key    string
	Err    error
}

// Check runs off the UI thread. A transient error must never delete an
// offline collection. Only a confirmed disconnect invalidates it.
func (s Service) Check(ctx context.Context, id, key string, first bool) Event {
	var err error
	if key == "" && !first {
		key, err = s.Vault.Get(id)
	}
	if err != nil || !keyFormat.MatchString(key) || Digest(key) != id {
		return Event{ID: id, Err: ErrVault}
	}
	result, err := s.API.Sync(ctx, key)
	if err != nil {
		return Event{ID: id, Key: key, Err: err}
	}
	if ctx.Err() != nil {
		return Event{ID: id, Err: ErrCanceled}
	}
	if first && result.Status == "connected" {
		if s.Vault.Put(id, key) != nil {
			s.Forget(id, key)
			return Event{ID: id, Err: ErrVault}
		}
	}
	if !first && result.Status == "disconnected" {
		_ = s.Vault.Remove(id)
	}
	return Event{ID: id, Key: key, Result: result}
}

// Clear the OS record even when offline. The user can always revoke a
// remaining server grant in their medal wall. Keep all manual redemptions.
func (s Service) Forget(id, key string) bool {
	if key == "" {
		key, _ = s.Vault.Get(id)
	}
	removed := s.Vault.Remove(id) == nil
	if !keyFormat.MatchString(key) || Digest(key) != id {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	return s.API.Disconnect(ctx, key) == nil && removed
}

// Poll returns an unbuffered, cancellable result, never a stale event from
// an older account. Clean up an interrupted first approval on the worker.
func (s Service) Poll(ctx context.Context, id, key string, first bool) <-chan Event {
	out := make(chan Event)
	go func() {
		event := s.Check(ctx, id, key, first)
		select {
		case out <- event:
		case <-ctx.Done():
			if first && event.Err != ErrVault {
				s.Forget(id, key)
			}
		}
	}()
	return out
}
