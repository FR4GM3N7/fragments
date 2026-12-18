package main

import (
	"fmt"
)

func UniqueSlice[T comparable](s []T) []T {
	seen := make(map[T]bool)
	result := []T{}
	for _, item := range s {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}
	return result
}

func main() {
	original := []int{1, 2, 2, 3, 4, 4, 5}
	unique := UniqueSlice(original)
	fmt.Println(unique) // Output: [1 2 3 4 5]
}