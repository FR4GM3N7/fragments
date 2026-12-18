package main

import (
    "fmt"
)

func sliceDiff(sliceA, sliceB []int) []int {
    diff := []int{}
    mapB := make(map[int]bool)
    for _, v := range sliceB {
        mapB[v] = true
    }
    for _, v := range sliceA {
        if !mapB[v] {
            diff = append(diff, v)
        }
    }
    return diff
}

func main() {
    sliceA := []int{1, 2, 3, 4, 5}
    sliceB := []int{4, 5, 6, 7, 8}
    result := sliceDiff(sliceA, sliceB)
    fmt.Println(result) // Output: [1 2 3]
}