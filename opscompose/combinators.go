package opscompose

import (
	"context"
	"fmt"
)

// Pair is the product type for combining results from two independent steps.
type Pair[L any, R any] struct {
	Left  L
	Right R
}

// Id returns the identity morphism on A: A -> A.
func Id[A any]() Step[A, A] {
	return Step[A, A]{
		Name: "id",
		Run:  func(ctx context.Context, a A) (A, error) { return a, nil },
	}
}

// Fanout combines two steps with the same input type into one step that produces a Pair.
//
// Conceptually: given f: A->B and g: A->C, Fanout(f,g): A->(B×C)
func Fanout[A any, B any, C any](left Step[A, B], right Step[A, C]) Step[A, Pair[B, C]] {
	name := fmt.Sprintf("(%s || %s)", stepLabel(left.Name), stepLabel(right.Name))

	return Step[A, Pair[B, C]]{
		Name: name,
		Run: func(ctx context.Context, a A) (Pair[B, C], error) {
			// Note: intentionally sequential for now. If we later want true parallelism,
			// add a ParallelFanout variant that uses goroutines + context cancellation.
			b, err := safeRun(left, ctx, a)
			if err != nil {
				return Pair[B, C]{}, err
			}
			c, err := safeRun(right, ctx, a)
			if err != nil {
				return Pair[B, C]{}, err
			}
			return Pair[B, C]{Left: b, Right: c}, nil
		},
	}
}

// First projects the Left component of a Pair: (L×R) -> L.
func First[L any, R any]() Step[Pair[L, R], L] {
	return Step[Pair[L, R], L]{
		Name: "first",
		Run:  func(ctx context.Context, p Pair[L, R]) (L, error) { return p.Left, nil },
	}
}

// Second projects the Right component of a Pair: (L×R) -> R.
func Second[L any, R any]() Step[Pair[L, R], R] {
	return Step[Pair[L, R], R]{
		Name: "second",
		Run:  func(ctx context.Context, p Pair[L, R]) (R, error) { return p.Right, nil },
	}
}

// MapPair maps both sides of a Pair using two steps and returns a new Pair.
//
// Given f: L1->L2 and g: R1->R2, MapPair(f,g): (L1×R1)->(L2×R2)
func MapPair[L1 any, L2 any, R1 any, R2 any](fl Step[L1, L2], fr Step[R1, R2]) Step[Pair[L1, R1], Pair[L2, R2]] {
	name := fmt.Sprintf("mapPair(%s,%s)", stepLabel(fl.Name), stepLabel(fr.Name))

	return Step[Pair[L1, R1], Pair[L2, R2]]{
		Name: name,
		Run: func(ctx context.Context, p Pair[L1, R1]) (Pair[L2, R2], error) {
			l2, err := safeRun(fl, ctx, p.Left)
			if err != nil {
				return Pair[L2, R2]{}, err
			}
			r2, err := safeRun(fr, ctx, p.Right)
			if err != nil {
				return Pair[L2, R2]{}, err
			}
			return Pair[L2, R2]{Left: l2, Right: r2}, nil
		},
	}
}

// Const returns a step that ignores its input and always yields b.
// Useful for injecting configuration/thresholds into a pipeline.
func Const[A any, B any](name string, b B) Step[A, B] {
	return Step[A, B]{
		Name: stepLabel(name),
		Run:  func(ctx context.Context, _ A) (B, error) { return b, nil },
	}
}
