package main

import (
    "net/http"
)

func RecoverMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer func() {
            if r := recover(); r != nil {
                http.Error(w, "Internal Server Error", http.StatusInternalServerError)
            }
        }()
        next.ServeHTTP(w, r)
    })
}

func main() {
    http.Handle("/", RecoverMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        panic("Oops!")
    })))
    http.ListenAndServe(":8080", nil)
}