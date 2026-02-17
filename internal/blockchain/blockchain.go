package blockchain

import "sync"

// Blockchain represents a simple chain
type Blockchain struct {
    Blocks []Block
    Mutex  sync.Mutex
}

// Block represents a block in the chain
type Block struct {
    Index        int
    Transactions []Transaction
    Validator    string
}

// NewBlockchain initializes a chain
func NewBlockchain() *Blockchain {
    return &Blockchain{
        Blocks: []Block{},
    }
}

// AddBlock adds a block to the chain
func (bc *Blockchain) AddBlock(b Block) {
    bc.Mutex.Lock()
    defer bc.Mutex.Unlock()
    bc.Blocks = append(bc.Blocks, b)
}
