// Package application defines the cart persistence boundary.
package application

import (
	"context"
	"errors"
)

const (
	MaxQuantity = 10
	MaxItems    = 24
)

var (
	ErrConflict = errors.New("cart revision conflict")
	ErrLimit    = errors.New("cart limit exceeded")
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
