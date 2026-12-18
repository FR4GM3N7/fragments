package main

import (
    "encoding/csv"
    "fmt"
    "os"
    "strconv"
)

type Person struct {
    Name string `csv:"name"`
    Age  int    `csv:"age"`
}

func main() {
    file, err := os.Open("people.csv")
    if err != nil {
        fmt.Println("Error opening file:", err)
        return
    }
    defer file.Close()

    reader := csv.NewReader(file)
    records, err := reader.ReadAll()
    if err != nil {
        fmt.Println("Error reading CSV:", err)
        return
    }

    people := []Person{}
    for i, record := range records {
        if i == 0 {
            continue // Skip header row
        }
        person := Person{
            Name: record[0],
            Age:  atoi(record[1]),
        }
        people = append(people, person)
    }

    fmt.Println(people)
}

func atoi(s string) int {
    i, _ := strconv.Atoi(s)
    return i
}