// Package types provides small generic helpers: ordered Min/Max, slice and map utilities, and Set.
package types

/*
Go 1.21 stdlib cmp defines the Ordered constraint; this package mirrors it for pre-1.21 builds.
*/

// Ordered is the set of types that support the < and > operators.
type Ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 | ~string
}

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
