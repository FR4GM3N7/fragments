package main

import (
    "fmt"
)

type Person struct {
    Name string
    Age  int
}

func findPersonByName(people []Person, name string) *Person {
    for _, person := range people {
        if person.Name == name {
            return &person
        }
    }
    return nil
}

func main() {
    people := []Person{
        {Name: "Alice", Age: 30},
        {Name: "Bob", Age: 25},
        {Name: "Charlie", Age: 35},
    }

    person := findPersonByName(people, "Bob")
    if person != nil {
        fmt.Printf("Found: %+v\n", *person)
    } else {
        fmt.Println("Person not found")
    }
}