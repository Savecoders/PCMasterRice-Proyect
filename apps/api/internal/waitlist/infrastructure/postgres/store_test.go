package postgres

import (
	"errors"
	"testing"
	"time"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/waitlist/domain"
	"github.com/jackc/pgx/v5"
)

type fakeRow struct {
	values []any
	err    error
}

func (f fakeRow) Scan(dest ...any) error {
	if f.err != nil {
		return f.err
	}
	for i := range dest {
		switch d := dest[i].(type) {
		case *string:
			*d = f.values[i].(string)
		case *int64:
			*d = f.values[i].(int64)
		case *int:
			*d = f.values[i].(int)
		case **string:
			*d = f.values[i].(*string)
		case *time.Time:
			*d = f.values[i].(time.Time)
		}
	}
	return nil
}

func TestScanSubscription(t *testing.T) {
	t.Parallel()
	eta := "2027-01-15"
	ts := time.Date(2026, 12, 20, 15, 30, 0, 0, time.FixedZone("UTC-5", -5*3600))
	got, err := scanSubscription(fakeRow{
		values: []any{
			"GPU-4070",
			"Gigabyte GeForce RTX 4070",
			"Gigabyte",
			"Tarjetas gráficas",
			int64(54900),
			0,
			&eta,
			"WAITING",
			2,
			4,
			ts,
		},
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if got.SKU != "GPU-4070" || got.Position != 2 || got.QueueLength != 4 || got.CreatedAt != "2026-12-20T20:30:00Z" {
		t.Fatalf("unexpected subscription: %+v", got)
	}
	if got.RestockETA == nil || *got.RestockETA != eta {
		t.Fatalf("unexpected eta: %v", got.RestockETA)
	}

	if _, err := scanSubscription(fakeRow{err: pgx.ErrNoRows}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("err = %v, want domain.ErrNotFound", err)
	}
}
