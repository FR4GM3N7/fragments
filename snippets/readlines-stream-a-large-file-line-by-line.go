package main

import (
	"bufio"
	"fmt"
	"os"
)

func readLines(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return nil
}

func main() {
	if err := readLines("largefile.txt"); err != nil {
		fmt.Println("Error reading file:", err)
	}
}