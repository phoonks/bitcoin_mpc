package electrum

import (
	"context"
	"taproot-wallet-poc/internal/utxo"
)

// Client wraps go-electrum functionality for UTXO queries
type Client interface {
	// ListUnspent retrieves all unspent outputs for an address
	ListUnspent(ctx context.Context, address string) ([]utxo.UTXO, error)

	// Close closes the connection to the Electrum server
	Close() error
}
