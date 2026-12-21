// Package redisstore persists each owner's revisioned cart in one Redis record.
package redisstore

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"

	cart "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/cart/application"
	cartdomain "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/cart/domain"
)

const (
	cartTTL     = 24 * time.Hour
	maxAttempts = 6
)

type redisRecord struct {
	Revision string         `json:"revision"`
	Items    map[string]int `json:"items"`
}

type Store struct{ client *redis.Client }

var _ cart.Store = (*Store)(nil)

func New(client *redis.Client) *Store { return &Store{client: client} }
func key(owner string) string         { return "storefront:cart:" + owner }

func decode(raw string, err error) (cartdomain.Basket, error) {
	if errors.Is(err, redis.Nil) {
		return cartdomain.NewBasket("", nil), nil
	}
	if err != nil {
		return cartdomain.Basket{}, err
	}
	var rec redisRecord
	if err = json.Unmarshal([]byte(raw), &rec); err != nil {
		return cartdomain.Basket{}, err
	}
	return cartdomain.NewBasket(rec.Revision, rec.Items), nil
}

func toState(b cartdomain.Basket) cart.State {
	return cart.State{
		Revision: b.Revision,
		Items:    b.Items,
	}
}

func (s *Store) Get(ctx context.Context, owner string) (cart.State, error) {
	b, err := decode(s.client.Get(ctx, key(owner)).Result())
	if err != nil {
		return cart.State{}, err
	}
	return toState(b), nil
}

// mutate serializes writes and revision checks against the same watched record.
// A no-op does not refresh TTL, allocate a revision, or persist anything.
func (s *Store) mutate(ctx context.Context, owner string, change func(*cartdomain.Basket) (bool, error)) (cart.State, error) {
	var result cartdomain.Basket
	for range maxAttempts {
		err := s.client.Watch(ctx, func(tx *redis.Tx) error {
			basket, err := decode(tx.Get(ctx, key(owner)).Result())
			if err != nil {
				return err
			}
			changed, err := change(&basket)
			if err != nil {
				return err
			}
			if !changed {
				result = basket
				return nil
			}
			basket.Revision = rand.Text()
			raw, err := json.Marshal(redisRecord{
				Revision: basket.Revision,
				Items:    basket.Items,
			})
			if err != nil {
				return err
			}
			_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
				pipe.Set(ctx, key(owner), raw, cartTTL)
				return nil
			})
			if err == nil {
				result = basket
			}
			return err
		}, key(owner))
		if errors.Is(err, redis.TxFailedErr) {
			continue
		}
		if err != nil {
			return cart.State{}, err
		}
		return toState(result), nil
	}
	return cart.State{}, cartdomain.ErrConflict
}

func (s *Store) Set(ctx context.Context, owner, sku string, qty int) (cart.State, error) {
	if sku == "" || qty < 0 || qty > cartdomain.MaxQuantity {
		return cart.State{}, cartdomain.ErrLimit
	}
	return s.mutate(ctx, owner, func(basket *cartdomain.Basket) (bool, error) {
		return basket.Set(sku, qty)
	})
}

// Merge atomically ensures every SKU in items is present in the cart with at
// least the requested quantity, without disturbing unrelated items or lowering
// higher existing quantities.
func (s *Store) Merge(ctx context.Context, owner string, items map[string]int) (cart.State, error) {
	if len(items) == 0 || len(items) > cartdomain.MaxItems {
		return cart.State{}, cartdomain.ErrLimit
	}
	for sku, qty := range items {
		if sku == "" || qty < 1 || qty > cartdomain.MaxQuantity {
			return cart.State{}, cartdomain.ErrLimit
		}
	}
	return s.mutate(ctx, owner, func(basket *cartdomain.Basket) (bool, error) {
		return basket.Merge(items)
	})
}

// Clear atomically removes only the revision used by checkout. A mismatched
// revision is never cleared, even when another shopper write races with EXEC.
func (s *Store) Clear(ctx context.Context, owner, revision string) error {
	for range maxAttempts {
		err := s.client.Watch(ctx, func(tx *redis.Tx) error {
			basket, err := decode(tx.Get(ctx, key(owner)).Result())
			if err != nil {
				return err
			}
			if basket.Revision != revision {
				return cartdomain.ErrConflict
			}
			if basket.Revision == "" {
				return nil
			}
			_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
				pipe.Del(ctx, key(owner))
				return nil
			})
			return err
		}, key(owner))
		if errors.Is(err, redis.TxFailedErr) {
			continue
		}
		return err
	}
	return cartdomain.ErrConflict
}
