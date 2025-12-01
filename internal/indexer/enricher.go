package indexer

import (
	"context"
	"fmt"

	"taproot-wallet-poc/internal/utxo"
)

// EnrichUTXOsWithInscriptions adds inscription metadata to UTXOs
func EnrichUTXOsWithInscriptions(ctx context.Context, client Client, utxos []utxo.UTXO) ([]utxo.UTXO, error) {
	enriched := make([]utxo.UTXO, len(utxos))

	for i, u := range utxos {
		// Fetch inscription data for this UTXO
		inscriptions, err := client.GetInscriptions(ctx, u.TxID, u.Vout)
		if err != nil {
			return nil, fmt.Errorf("failed to get inscriptions for %s:%d: %w", u.TxID, u.Vout, err)
		}

		// Update UTXO with inscription data
		enriched[i] = u
		enriched[i].Inscriptions = inscriptions

		// Set IsSafeToSpend flag based on inscription presence
		if len(inscriptions) > 0 {
			enriched[i].IsSafeToSpend = false
		} else {
			enriched[i].IsSafeToSpend = true
		}
	}

	return enriched, nil
}

// EnrichUTXOsWithInscriptionsBatch adds inscription metadata using batch address query
// This is more efficient when fetching inscriptions for many UTXOs from the same address
func EnrichUTXOsWithInscriptionsBatch(ctx context.Context, client Client, address string, utxos []utxo.UTXO) ([]utxo.UTXO, error) {
	// Fetch all inscriptions for the address at once
	inscriptionMap, err := client.GetInscriptionsForAddress(ctx, address)
	if err != nil {
		// If batch query fails, fall back to individual queries
		return EnrichUTXOsWithInscriptions(ctx, client, utxos)
	}

	enriched := make([]utxo.UTXO, len(utxos))

	for i, u := range utxos {
		enriched[i] = u

		// Look up inscriptions for this UTXO in the map
		key := fmt.Sprintf("%s:%d", u.TxID, u.Vout)
		if inscriptions, found := inscriptionMap[key]; found {
			enriched[i].Inscriptions = inscriptions
			enriched[i].IsSafeToSpend = false
		} else {
			enriched[i].Inscriptions = []utxo.Inscription{}
			enriched[i].IsSafeToSpend = true
		}
	}

	return enriched, nil
}
