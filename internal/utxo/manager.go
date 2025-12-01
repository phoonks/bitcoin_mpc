package utxo

import "context"

// UTXOManager handles UTXO retrieval and inscription detection
type UTXOManager interface {
	// FetchUTXOs retrieves all UTXOs for a given address with inscription data
	FetchUTXOs(ctx context.Context, address string) ([]UTXO, error)
}
