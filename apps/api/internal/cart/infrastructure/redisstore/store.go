// Package redisstore persists each owner's revisioned cart in one Redis record.
package redisstore

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"time"

	cart "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/cart/application"
	"github.com/redis/go-redis/v9"
)

const cartTTL = 24 * time.Hour
const maxAttempts = 6

type Store struct{ client *redis.Client }

var _ cart.Store = (*Store)(nil)

func New(client *redis.Client) *Store { return &Store{client: client} }
func key(owner string) string         { return "storefront:cart:" + owner }

func decode(raw string, err error) (cart.State, error) {
	state := cart.State{Items: map[string]int{}}
	if errors.Is(err, redis.Nil) {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	if err = json.Unmarshal([]byte(raw), &state); err != nil {
		return cart.State{}, err
	}
	if state.Items == nil {
		state.Items = map[string]int{}
	}
	return state, nil
}
func (s *Store) Get(ctx context.Context, owner string) (cart.State, error) {
	return decode(s.client.Get(ctx, key(owner)).Result())
}

// mutate serializes writes and revision checks against the same watched record.
// A no-op does not refresh TTL, allocate a revision, or persist anything.
func (s *Store) mutate(ctx context.Context, owner string, change func(*cart.State) (bool, error)) (cart.State, error) {
	var result cart.State
	for range maxAttempts {
		err := s.client.Watch(ctx, func(tx *redis.Tx) error {
			state, err := decode(tx.Get(ctx, key(owner)).Result())
			if err != nil {
				return err
			}
			changed, err := change(&state)
			if err != nil {
				return err
			}
			if !changed {
				result = state
				return nil
			}
			state.Revision = rand.Text()
			raw, err := json.Marshal(state)
			if err != nil {
				return err
			}
			_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error { pipe.Set(ctx, key(owner), raw, cartTTL); return nil })
			if err == nil {
				result = state
			}
			return err
		}, key(owner))
		if errors.Is(err, redis.TxFailedErr) {
			continue
		}
		return result, err
	}
	return cart.State{}, cart.ErrConflict
}
func (s *Store) Set(ctx context.Context, owner, sku string, qty int) (cart.State, error) {
	if qty < 0 || qty > cart.MaxQuantity {
		return cart.State{}, cart.ErrLimit
	}
	return s.mutate(ctx, owner, func(state *cart.State) (bool, error) {
		old := state.Items[sku]
		if qty == old {
			return false, nil
		}
		if qty > 0 && old == 0 && len(state.Items) >= cart.MaxItems {
			return false, cart.ErrLimit
		}
		if qty == 0 {
			delete(state.Items, sku)
		} else {
			state.Items[sku] = qty
		}
		return true, nil
	})
}

// Merge atomically ensures every SKU in items is present in the cart with at
// least the requested quantity, without disturbing unrelated items or lowering
// higher existing quantities.
func (s *Store) Merge(ctx context.Context, owner string, items map[string]int) (cart.State, error) {
	if len(items) == 0 || len(items) > cart.MaxItems {
		return cart.State{}, cart.ErrLimit
	}
	for sku, qty := range items {
		if sku == "" || qty < 1 || qty > cart.MaxQuantity {
			return cart.State{}, cart.ErrLimit
		}
	}
	return s.mutate(ctx, owner, func(state *cart.State) (bool, error) {
		added := 0
		for sku := range items {
			if state.Items[sku] == 0 {
				added++
			}
		}
		if len(state.Items)+added > cart.MaxItems {
			return false, cart.ErrLimit
		}
		changed := false
		for sku, qty := range items {
			if state.Items[sku] < qty {
				state.Items[sku] = qty
				changed = true
			}
		}
		return changed, nil
	})
}

// Clear atomically removes only the revision used by checkout. A mismatched
// revision is never cleared, even when another shopper write races with EXEC.
func (s *Store) Clear(ctx context.Context, owner, revision string) error {
	for range maxAttempts {
		err := s.client.Watch(ctx, func(tx *redis.Tx) error {
			state, err := decode(tx.Get(ctx, key(owner)).Result())
			if err != nil {
				return err
			}
			if state.Revision != revision {
				return cart.ErrConflict
			}
			if state.Revision == "" {
				return nil
			}
			_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error { pipe.Del(ctx, key(owner)); return nil })
			return err
		}, key(owner))
		if errors.Is(err, redis.TxFailedErr) {
			continue
		}
		return err
	}
	return cart.ErrConflict
}
