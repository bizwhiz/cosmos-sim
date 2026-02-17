package blockchain

// State simulates accounts balance
type State map[string]int

func (s State) ApplyTransaction(t Transaction) {
    s[t.From] -= t.Amount
    s[t.To] += t.Amount
}
