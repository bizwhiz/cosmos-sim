package main

import (
    "log"
    "net/http"
    "github.com/<your-username>/cosmos-sim/internal/api"
)

func main() {
    router := api.NewRouter()
    log.Println("Server running on :8080")
    log.Fatal(http.ListenAndServe(":8080", router))
}
