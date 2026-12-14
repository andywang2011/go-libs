// Package types provides small generic helpers: ordered Min/Max, slice and map utilities, and Set.
package types

import "cmp"

// Ordered is the set of types that support the < and > operators. It is an
// alias of cmp.Ordered, so both spellings are interchangeable.
type Ordered = cmp.Ordered

// Max returns the largest of item and items. It mirrors the built-in max.
func Max[T Ordered](item T, items ...T) T {
	largest := item
	for _, v := range items {
		if largest < v {
			largest = v
		}
	}
	return largest
}

// Min returns the smallest of item and items. It mirrors the built-in min.
func Min[T Ordered](item T, items ...T) T {
	smallest := item
	for _, v := range items {
		if smallest > v {
			smallest = v
		}
	}
	return smallest
}
