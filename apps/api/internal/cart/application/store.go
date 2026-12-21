// Package application defines the cart persistence boundary.
package application

import (
	"context"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/cart/domain"
)

const (
	MaxQuantity = domain.MaxQuantity
	MaxItems    = domain.MaxItems
)

var (
	ErrConflict = domain.ErrConflict
	ErrLimit    = domain.ErrLimit
)

type State struct {
	Revision string         `json:"revision"`
	Items    map[string]int `json:"items"`
}

type Store interface {
	Get(context.Context, string) (State, error)
	Set(context.Context, string, string, int) (State, error)
	Merge(context.Context, string, map[string]int) (State, error)
	Clear(context.Context, string, string) error
}
