package tests

import (
    "testing"
    "github.com/<your-username>/cosmos-sim/internal/blockchain"
)

func TestTransactionValidation(t *testing.T) {
    tx := blockchain.Transaction{From: "Alice", To: "Bob", Amount: 10}
    if !tx.IsValid() {
        t.Error("Transaction should be valid")
    }
}

func TestStateApplyTransaction(t *testing.T) {
    state := blockchain.State{"Alice": 100, "Bob": 50}
    tx := blockchain.Transaction{From: "Alice", To: "Bob", Amount: 30}
    state.ApplyTransaction(tx)
    if state["Alice"] != 70 || state["Bob"] != 80 {
        t.Error("Transaction not applied correctly")
    }
}
