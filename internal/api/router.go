package api

import (
    "net/http"
)

func NewRouter() *http.ServeMux {
    mux := http.NewServeMux()
    mux.HandleFunc("/health", HealthHandler)
    mux.HandleFunc("/blockchain", BlockchainHandler)
    return mux
}
