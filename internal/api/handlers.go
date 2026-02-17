package api

import (
    "encoding/json"
    "net/http"
)

func HealthHandler(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte(`{"status": "ok"}`))
}

func BlockchainHandler(w http.ResponseWriter, r *http.Request) {
    // For demo, return static response
    resp := map[string]string{"message": "Blockchain endpoint"}
    json.NewEncoder(w).Encode(resp)
}
