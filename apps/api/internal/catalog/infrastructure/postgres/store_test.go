package postgres

import (
	"context"
	"math"
	"testing"
)

func TestPageWindow(t *testing.T) {
	for _, tc := range []struct {
		input, page int
		offset      int64
	}{{-1, 1, 0}, {0, 1, 0}, {1, 1, 0}, {2, 2, 24}, {3, 3, 48}, {math.MaxInt, math.MaxInt, math.MaxInt64}} {
		page, offset := pageWindow(tc.input)
		if page != tc.page || offset != tc.offset {
			t.Fatalf("pageWindow(%d) = %d,%d; want %d,%d", tc.input, page, offset, tc.page, tc.offset)
		}
	}
}
func TestFindEmptyDoesNotRequireDatabase(t *testing.T) {
	for _, skus := range [][]string{nil, {}} {
		got, err := New(nil).Find(context.Background(), skus)
		if err != nil || got == nil || len(got) != 0 {
			t.Fatalf("Find empty: %v %v", got, err)
		}
	}
}
