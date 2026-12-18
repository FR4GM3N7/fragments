package main

import (
    "fmt"
    "os"
    "path/filepath"
)

func WalkFilesByExt(root string, exts []string) ([]string, error) {
    var files []string
    err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }
        for _, ext := range exts {
            if filepath.Ext(path) == ext {
                files = append(files, path)
            }
        }
        return nil
    })
    return files, err
}

func main() {
    root := "/path/to/search"
    exts := []string{".txt", ".go"}
    files, err := WalkFilesByExt(root, exts)
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    for _, file := range files {
        fmt.Println(file)
    }
}