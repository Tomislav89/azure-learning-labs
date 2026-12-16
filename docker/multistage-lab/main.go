package main

import (
    "fmt"
    "log"
    "net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Hello from Docker Multi-stage Build Lab!")
}

func main() {
    http.HandleFunc("/", helloHandler)

    log.Println("Server listening on port 8080")

    log.Fatal(http.ListenAndServe(":8080", nil))
}
