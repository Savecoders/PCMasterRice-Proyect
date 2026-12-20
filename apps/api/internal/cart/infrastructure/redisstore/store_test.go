package redisstore_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"reflect"
	"testing"
	"time"

	cart "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/cart/application"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/cart/infrastructure/redisstore"
	"github.com/redis/go-redis/v9"
)

// recordHook exercises the public store without a service or additional dependencies.
// Real Redis WATCH/EXEC concurrency is verified by the parent's service probes.
type recordHook struct {
	records   map[string]string
	writes    int
	ttl       time.Duration
	conflicts int
}

func (h *recordHook) DialHook(next redis.DialHook) redis.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		return nil, errors.New("unexpected network access")
	}
}
func (h *recordHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		switch cmd.Name() {
		case "watch", "unwatch":
			cmd.(*redis.StatusCmd).SetVal("OK")
			return nil
		case "get":
			value, ok := h.records[fmt.Sprint(cmd.Args()[1])]
			if !ok {
				cmd.SetErr(redis.Nil)
				return redis.Nil
			}
			cmd.(*redis.StringCmd).SetVal(value)
			return nil
		default:
			return fmt.Errorf("unexpected command: %s", cmd.Name())
		}
	}
}
func (h *recordHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		if h.conflicts > 0 {
			h.conflicts--
			return redis.TxFailedErr
		}
		for _, cmd := range cmds {
			switch cmd.Name() {
			case "multi", "exec":
			case "set":
				raw, ok := cmd.Args()[2].([]byte)
				if !ok {
					return fmt.Errorf("unexpected SET value type: %T", cmd.Args()[2])
				}
				h.records[fmt.Sprint(cmd.Args()[1])] = string(raw)
				h.writes++
				seconds, ok := cmd.Args()[4].(int64)
				if !ok {
					return fmt.Errorf("unexpected SET ttl type: %T", cmd.Args()[4])
				}
				h.ttl = time.Duration(seconds * int64(time.Second))
			case "del":
				delete(h.records, fmt.Sprint(cmd.Args()[1]))
				h.writes++
			default:
				return fmt.Errorf("unexpected pipeline command: %s", cmd.Name())
			}
		}
		return nil
	}
}
func fixture(t *testing.T) (*redisstore.Store, *recordHook) {
	t.Helper()
	h := &recordHook{records: map[string]string{}}
	client := redis.NewClient(&redis.Options{Addr: "unused", MaxRetries: -1})
	client.AddHook(h)
	t.Cleanup(func() { _ = client.Close() })
	return redisstore.New(client), h
}
func TestRevisionAndCompareClear(t *testing.T) {
	ctx := context.Background()
	s, h := fixture(t)
	fresh, err := s.Get(ctx, "alice")
	if err != nil || fresh.Revision != "" || len(fresh.Items) != 0 || fresh.Items == nil {
		t.Fatalf("fresh: %+v %v", fresh, err)
	}
	first, err := s.Set(ctx, "alice", "SKU", 1)
	if err != nil || first.Revision == "" || first.Items["SKU"] != 1 || h.ttl != 24*time.Hour {
		t.Fatalf("set: %+v %v TTL %v", first, err, h.ttl)
	}
	writes := h.writes
	same, err := s.Set(ctx, "alice", "SKU", 1)
	if err != nil || !reflect.DeepEqual(same, first) || h.writes != writes {
		t.Fatalf("no-op: %+v %v", same, err)
	}
	changed, err := s.Set(ctx, "alice", "SKU", 10)
	if err != nil || changed.Revision == first.Revision {
		t.Fatalf("changed: %+v %v", changed, err)
	}
	if err := s.Clear(ctx, "alice", first.Revision); !errors.Is(err, cart.ErrConflict) {
		t.Fatalf("stale clear: %v", err)
	}
	got, err := s.Get(ctx, "alice")
	if err != nil || !reflect.DeepEqual(got, changed) {
		t.Fatalf("stale clear mutated: %+v %v", got, err)
	}
	other, err := s.Get(ctx, "bob")
	if err != nil || len(other.Items) != 0 {
		t.Fatalf("owner isolation: %+v %v", other, err)
	}
	if err := s.Clear(ctx, "alice", changed.Revision); err != nil {
		t.Fatal(err)
	}
	got, err = s.Get(ctx, "alice")
	if err != nil || got.Revision != "" || len(got.Items) != 0 {
		t.Fatalf("clear: %+v %v", got, err)
	}
}
func TestBoundsRemovalAndRetries(t *testing.T) {
	ctx := context.Background()
	s, h := fixture(t)
	for i := range cart.MaxItems {
		if _, err := s.Set(ctx, "a", fmt.Sprint(i), 1); err != nil {
			t.Fatal(err)
		}
	}
	before, _ := s.Get(ctx, "a")
	writes := h.writes
	for _, tc := range []struct {
		sku string
		qty int
	}{{"extra", 1}, {"0", -1}, {"0", 11}} {
		if _, err := s.Set(ctx, "a", tc.sku, tc.qty); !errors.Is(err, cart.ErrLimit) {
			t.Fatalf("bounds: %v", err)
		}
	}
	after, _ := s.Get(ctx, "a")
	if !reflect.DeepEqual(before, after) || h.writes != writes {
		t.Fatal("rejection mutated cart")
	}
	removed, err := s.Set(ctx, "a", "0", 0)
	if err != nil || len(removed.Items) != 23 || removed.Revision == before.Revision {
		t.Fatalf("remove: %+v %v", removed, err)
	}
	writes = h.writes
	same, err := s.Set(ctx, "a", "missing", 0)
	if err != nil || !reflect.DeepEqual(same, removed) || h.writes != writes {
		t.Fatal("absent removal mutated")
	}
	h.conflicts = 2
	if _, err := s.Set(ctx, "a", "0", 1); err != nil {
		t.Fatalf("retry: %v", err)
	}
	before, _ = s.Get(ctx, "a")
	writes = h.writes
	h.conflicts = 100
	if _, err := s.Set(ctx, "a", "0", 2); !errors.Is(err, cart.ErrConflict) {
		t.Fatalf("bounded retries: %v", err)
	}
	after, _ = s.Get(ctx, "a")
	if !reflect.DeepEqual(before, after) || h.writes != writes || h.conflicts != 94 {
		t.Fatal("retry exhaustion changed cart or retry bound")
	}
}

func TestMergeAtomicIdempotentAndBounded(t *testing.T) {
	ctx := context.Background()
	s, h := fixture(t)

	if _, err := s.Set(ctx, "builder", "AUD-CLOUD3", 2); err != nil {
		t.Fatal(err)
	}
	writesAfterSet := h.writes

	merged, err := s.Merge(ctx, "builder", map[string]int{
		"CPU-7600":   1,
		"MB-B650M":   1,
		"AUD-CLOUD3": 1, // existing qty 2 must not be lowered
	})
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if h.writes != writesAfterSet+1 {
		t.Fatalf("expected single atomic write, got %d", h.writes-writesAfterSet)
	}
	if merged.Items["CPU-7600"] != 1 || merged.Items["MB-B650M"] != 1 || merged.Items["AUD-CLOUD3"] != 2 {
		t.Fatalf("unexpected merged items: %+v", merged.Items)
	}

	// Identical retry must be a zero-write idempotent no-op.
	writesBeforeRetry := h.writes
	again, err := s.Merge(ctx, "builder", map[string]int{"CPU-7600": 1, "MB-B650M": 1})
	if err != nil || !reflect.DeepEqual(again, merged) || h.writes != writesBeforeRetry {
		t.Fatalf("idempotent retry mutated cart: %+v writes=%d", again, h.writes-writesBeforeRetry)
	}

	// WATCH conflict retries cleanly.
	h.conflicts = 2
	if _, err := s.Merge(ctx, "builder", map[string]int{"RAM-32G": 1}); err != nil {
		t.Fatalf("merge retry after conflict: %v", err)
	}

	// Invalid inputs and MaxItems overflow must fail atomically with zero writes.
	beforeOverflow, _ := s.Get(ctx, "builder")
	writesBeforeOverflow := h.writes
	for _, bad := range []map[string]int{
		{},
		{"": 1},
		{"X": 0},
		{"X": cart.MaxQuantity + 1},
	} {
		if _, err := s.Merge(ctx, "builder", bad); !errors.Is(err, cart.ErrLimit) {
			t.Fatalf("expected ErrLimit for %+v, got %v", bad, err)
		}
	}
	overflow := map[string]int{}
	for i := range cart.MaxItems {
		overflow[fmt.Sprintf("SKU-%02d", i)] = 1
	}
	if _, err := s.Merge(ctx, "builder", overflow); !errors.Is(err, cart.ErrLimit) {
		t.Fatalf("expected ErrLimit on MaxItems overflow, got %v", err)
	}
	afterOverflow, _ := s.Get(ctx, "builder")
	if !reflect.DeepEqual(beforeOverflow, afterOverflow) || h.writes != writesBeforeOverflow {
		t.Fatal("failed merge mutated cart state")
	}
}
