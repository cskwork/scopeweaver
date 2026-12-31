// Added by ScopeWeaver on 2027-01-01 to preserve the raw-input opt-in.
// Package rawinput carries registry metadata across the private SDK boundary.
// It is not part of a provider request or the model's input schema.
package rawinput

import (
	"context"
	"slices"
)

type key struct{}

// WithNames restricts raw input to this call's advertised, opted-in tools.
func WithNames(ctx context.Context, names []string) context.Context {
	return context.WithValue(ctx, key{}, names)
}

func Allows(ctx context.Context, name string) bool {
	names, _ := ctx.Value(key{}).([]string)
	return slices.Contains(names, name)
}
