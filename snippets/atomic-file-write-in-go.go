package main

import (
    "io/ioutil"
    "os"
    "path/filepath"
)

func WriteFileAtomic(filename string, data []byte) error {
    tempFile, err := ioutil.TempFile(filepath.Dir(filename), filepath.Base(filename)+".tmp")
    if err != nil {
        return err
    }
    defer os.Remove(tempFile.Name())

    if _, err := tempFile.Write(data); err != nil {
        return err
    }

    if err := tempFile.Close(); err != nil {
        return err
    }

    return os.Rename(tempFile.Name(), filename)
}

func main() {
    data := []byte("Hello, world!")
    err := WriteFileAtomic("example.txt", data)
    if err != nil {
        panic(err)
    }
}