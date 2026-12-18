package main

import (
	"fmt"
)

type Person struct {
	Name string
	Age  int
}

func GroupBy(slice []Person, keySelector func(Person) string) map[string][]Person {
	result := make(map[string][]Person)
	for _, item := range slice {
		key := keySelector(item)
		result[key] = append(result[key], item)
	}
	return result
}

func main() {
	persons := []Person{
		{Name: "Alice", Age: 25},
		{Name: "Bob", Age: 30},
		{Name: "Charlie", Age: 25},
	}

grouped := GroupBy(persons, func(p Person) string { return fmt.Sprintf("Age%d", p.Age) })

	fmt.Println(grouped)
}