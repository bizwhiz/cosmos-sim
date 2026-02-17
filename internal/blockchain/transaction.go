package blockchain

type Transaction struct {
    From   string
    To     string
    Amount int
}

// Simple transaction validation
func (t Transaction) IsValid() bool {
    return t.Amount > 0 && t.From != "" && t.To != ""
}
