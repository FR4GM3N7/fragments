package main

import (
    "fmt"
)

func TruncateUTF8(s string, n int) string {
    if n <= 0 {
        return ""
    }
    runes := []rune(s)
    if len(runes) <= n {
        return s
    }
    return string(runes[:n])
}

func main() {
    fmt.Println(TruncateUTF8("Hello, 世界!", 5)) // Output: Hello
}