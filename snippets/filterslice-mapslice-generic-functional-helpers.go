package main

import (
	"fmt"
)

// FilterSlice filters a slice of T using a predicate function.
func FilterSlice[T any](s []T, predicate func(T) bool) []T {
	result := make([]T, 0)
	for _, v := range s {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

// MapSlice transforms a slice of T into a slice of U using a transformation function.
func MapSlice[T, U any](s []T, transform func(T) U) []U {
	result := make([]U, len(s))
	for i, v := range s {
		result[i] = transform(v)
	}
	return result
}

func main() {
	// Example usage
	numbers := []int{1, 2, 3, 4, 5}
	filtered := FilterSlice(numbers, func(n int) bool { return n%2 == 0 })
	mapped := MapSlice(numbers, func(n int) string { return fmt.Sprintf("%d", n*2) })
	fmt.Println(filtered) // Output: [2 4]
	fmt.Println(mapped)   // Output: [2 4 6 8 10]
}