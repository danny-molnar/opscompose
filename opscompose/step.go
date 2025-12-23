package opscompose

import (
	"context"
	"fmt"
)

// Step is a typed transformation (a morphism) from A to B.
type Step[A any, B any] struct {
	Name string
	Run  func(ctx context.Context, a A) (B, error)
}

// New constructs a Step with a name and implementation.
func New[A any, B any](name string, fn func(ctx context.Context, a A) (B, error)) Step[A, B] {
	return Step[A, B]{Name: name, Run: fn}
}

// Compose composes two steps: (A -> B) then (B -> C) to produce (A -> C).
//
// Error semantics:
// - If the left step fails, the returned error is wrapped with the left step name.
// - If the right step fails, the returned error is wrapped with the right step name.
func Compose[A any, B any, C any](left Step[A, B], right Step[B, C]) Step[A, C] {
	name := joinNames(left.Name, right.Name)

	return Step[A, C]{
		Name: name,
		Run: func(ctx context.Context, a A) (C, error) {
			var zero C

			b, err := safeRun(left, ctx, a)
			if err != nil {
				return zero, err
			}

			c, err := safeRun(right, ctx, b)
			if err != nil {
				return zero, err
			}

			return c, nil
		},
	}
}

// Then is an alias for Compose, reads slightly nicer at call sites.
func Then[A any, B any, C any](left Step[A, B], right Step[B, C]) Step[A, C] {
	return Compose(left, right)
}

// WithName returns a copy of the step with a different name.
// Useful when reusing a step in multiple contexts (e.g., different diagrams).
func WithName[A any, B any](s Step[A, B], name string) Step[A, B] {
	s.Name = name
	return s
}

func safeRun[A any, B any](s Step[A, B], ctx context.Context, a A) (B, error) {
	var zero B
	if s.Run == nil {
		return zero, fmt.Errorf("%s: nil Run function", stepLabel(s.Name))
	}
	out, err := s.Run(ctx, a)
	if err != nil {
		return zero, fmt.Errorf("%s: %w", stepLabel(s.Name), err)
	}
	return out, nil
}

func joinNames(a, b string) string {
	la := stepLabel(a)
	lb := stepLabel(b)
	return la + " -> " + lb
}

func stepLabel(name string) string {
	if name == "" {
		return "step"
	}
	return name
}
