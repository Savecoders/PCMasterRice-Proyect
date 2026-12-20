package application_test

import (
	"context"
	"errors"
	"testing"

	app "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/waitlist/application"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/waitlist/domain"
)

type fakeRepo struct {
	calls int
	items []app.Subscription
	sub   app.Subscription
	added bool
	err   error
}

func (f *fakeRepo) Subscribe(_ context.Context, _, _ string) (app.Subscription, bool, error) {
	f.calls++
	return f.sub, f.added, f.err
}
func (f *fakeRepo) Cancel(_ context.Context, _, _ string) error { f.calls++; return f.err }
func (f *fakeRepo) GetBySKU(_ context.Context, _, _ string) (app.Subscription, error) {
	f.calls++
	return f.sub, f.err
}
func (f *fakeRepo) ListByOwner(_ context.Context, _ string) ([]app.Subscription, error) {
	f.calls++
	return f.items, f.err
}

func TestServiceValidationAndNilNormalization(t *testing.T) {
	t.Parallel()
	t.Run("rejects malformed inputs before calling repository", func(t *testing.T) {
		t.Parallel()
		repo := &fakeRepo{}
		svc := app.NewService(repo)
		if _, _, err := svc.Subscribe(context.Background(), "", "GPU-4070"); !errors.Is(err, domain.ErrInvalidRequest) {
			t.Fatalf("subscribe empty owner: %v", err)
		}
		if _, _, err := svc.Subscribe(context.Background(), "demo-shopper", "bad"); !errors.Is(err, domain.ErrInvalidRequest) {
			t.Fatalf("subscribe bad sku: %v", err)
		}
		if err := svc.Cancel(context.Background(), "demo-shopper", "bad"); !errors.Is(err, domain.ErrInvalidRequest) {
			t.Fatalf("cancel bad sku: %v", err)
		}
		if _, err := svc.Get(context.Background(), "demo-shopper", "bad"); !errors.Is(err, domain.ErrInvalidRequest) {
			t.Fatalf("get bad sku: %v", err)
		}
		if _, err := svc.List(context.Background(), ""); !errors.Is(err, domain.ErrInvalidRequest) {
			t.Fatalf("list empty owner: %v", err)
		}
		if repo.calls != 0 {
			t.Fatalf("repository called %d times on invalid input", repo.calls)
		}
	})

	t.Run("normalizes nil list slice to empty slice", func(t *testing.T) {
		t.Parallel()
		svc := app.NewService(&fakeRepo{items: nil})
		items, err := svc.List(context.Background(), "demo-shopper")
		if err != nil || items == nil || len(items) != 0 {
			t.Fatalf("got items=%#v err=%v", items, err)
		}
	})
}
