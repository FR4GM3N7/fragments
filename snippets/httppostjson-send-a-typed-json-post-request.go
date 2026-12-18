package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "time"
)

type RequestData struct {
    Key   string `json:"key"`
    Value string `json:"value"`
}

type ResponseData struct {
    Success bool   `json:"success"`
    Message string `json:"message"`
}

func main() {
    url := "https://example.com/api"
    requestData := RequestData{
        Key:   "exampleKey",
        Value: "exampleValue",
    }

    jsonData, err := json.Marshal(requestData)
    if err != nil {
        fmt.Println("Error marshalling JSON:", err)
        return
    }

    client := &http.Client{
        Timeout: 10 * time.Second,
    }

    req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
    if err != nil {
        fmt.Println("Error creating request:", err)
        return
    }

    req.Header.Set("Content-Type", "application/json")

    resp, err := client.Do(req)
    if err != nil {
        fmt.Println("Error sending request:", err)
        return
    }
    defer resp.Body.Close()

    var responseData ResponseData
    err = json.NewDecoder(resp.Body).Decode(&responseData)
    if err != nil {
        fmt.Println("Error decoding response:", err)
        return
    }

    fmt.Printf("Response: %+v\n", responseData)
}