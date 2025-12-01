package indexer

import (
	"context"
	"taproot-wallet-poc/internal/utxo"
)

// Client handles communication with Ordinals Indexer API
type Client interface {
	// GetInscriptions retrieves inscription data for a specific UTXO
	GetInscriptions(ctx context.Context, txid string, vout uint32) ([]utxo.Inscription, error)

	// GetInscriptionsForAddress retrieves all inscriptions for an address
	GetInscriptionsForAddress(ctx context.Context, address string) (map[string][]utxo.Inscription, error)
}
