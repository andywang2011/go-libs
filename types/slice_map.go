package types

// SliceEqual reports whether a and b have the same length and elements in the same order.
func SliceEqual[T comparable](a, b []T) bool {
	la, lb := len(a), len(b)
	if la != lb {
		return false
	}
	// return reflect.DeepEqual(a, b) // reflection is slower; compare element-wise instead
	for i := 0; i < la; i++ {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// SliceToMap returns the elements of arr as a set-like map.
func SliceToMap[T comparable](arr []T) map[T]struct{} {
	m := make(map[T]struct{}, len(arr))
	for _, v := range arr {
		m[v] = struct{}{}
	}
	return m
}

// SliceToCountMap counts how many times each element occurs in arr.
func SliceToCountMap[T comparable](arr []T) map[T]int {
	m := make(map[T]int, len(arr))
	for _, v := range arr {
		m[v]++
	}
	return m
}

/*
Go 1.21 added std slices and maps packages for generic slice/map helpers;
prefer those for new code. The functions below remain for older callers.
*/

// SliceContain reports whether arr contains target.
func SliceContain[T comparable](arr []T, target T) bool {
	for _, v := range arr {
		if v == target {
			return true
		}
	}
	return false
}

// Keys returns the keys of m in unspecified order.
func Keys[M ~map[K]V, K comparable, V any](m M) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// Values returns the values of m in unspecified order.
func Values[M ~map[K]V, K comparable, V any](m M) []V {
	values := make([]V, 0, len(m))
	for _, v := range m {
		values = append(values, v)
	}
	return values
}
