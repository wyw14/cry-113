package arm

import (
	"sync"

	"github.com/google/uuid"
)

type ReceiptBook struct {
	mu          sync.RWMutex
	connections map[uuid.UUID]ConnectionReceipt
	drains      map[uuid.UUID]DrainResult
}

func NewReceiptBook() *ReceiptBook {
	return &ReceiptBook{connections: make(map[uuid.UUID]ConnectionReceipt), drains: make(map[uuid.UUID]DrainResult)}
}

func (b *ReceiptBook) RecordConnection(receipt ConnectionReceipt) {
	b.mu.Lock()
	b.connections[receipt.TransferID] = receipt
	b.mu.Unlock()
}

func (b *ReceiptBook) RecordDrain(result DrainResult) {
	b.mu.Lock()
	b.drains[result.TransferID] = result
	b.mu.Unlock()
}

func (b *ReceiptBook) Connection(transferID uuid.UUID) (ConnectionReceipt, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	receipt, ok := b.connections[transferID]
	return receipt, ok
}

func (b *ReceiptBook) Drain(transferID uuid.UUID) (DrainResult, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	result, ok := b.drains[transferID]
	return result, ok
}
