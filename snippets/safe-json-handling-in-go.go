package main

import (
    "encoding/json"
    "net/http"
)

// SafeJSONResponse writes JSON response safely
func SafeJSONResponse(w http.ResponseWriter, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    if err := json.NewEncoder(w).Encode(data); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
    }
}

// DecodeJSONRequest decodes JSON request body safely
func DecodeJSONRequest(r *http.Request, v interface{}) error {
    if err := json.NewDecoder(r.Body).Decode(v); err != nil {
        return err
    }
    return nil
}

func main() {
    http.HandleFunc("/example", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }
        var reqBody struct {
            Name string `json:"name"`
            Age  int    `json:"age"`
        }
        if err := DecodeJSONRequest(r, &reqBody); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        SafeJSONResponse(w, reqBody)
    })
    http.ListenAndServe(":8080", nil)
}