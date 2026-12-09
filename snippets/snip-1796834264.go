package main

import "fmt"

func swapItems(arr1, arr2 *[]int, i, j int) {
    (*arr1)[i], (*arr2)[j] = (*arr2)[j], (*arr1)[i]
}

func main() {
    arr1 := []int{1, 2, 3}
    arr2 := []int{4, 5, 6}
    swapItems(&arr1, &arr2, 0, 1)
    fmt.Println(arr1, arr2)
}