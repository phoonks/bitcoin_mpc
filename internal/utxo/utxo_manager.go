package utxo

import (
	"context"
	"fmt"
	"log"
)

// ElectrumClient interface for querying UTXOs
type ElectrumClient interface {
	ListUnspent(ctx context.Context, address string) ([]UTXO, error)
	Close() error
}

// IndexerClient interface for fetching inscription metadata
type IndexerClient interface {
	GetInscriptions(ctx context.Context, txid string, vout uint32) ([]Inscription, error)
	GetInscriptionsForAddress(ctx context.Context, address string) (map[string][]Inscription, error)
}

// Manager implements the UTXOManager interface
type Manager struct {
	electrumClient ElectrumClient
	indexerClient  IndexerClient
	verbose        bool
}

// NewManager creates a new UTXO Manager
func NewManager(electrumClient ElectrumClient, indexerClient IndexerClient) *Manager {
	return &Manager{
		electrumClient: electrumClient,
		indexerClient:  indexerClient,
		verbose:        false,
	}
}

// SetVerbose enables or disables verbose logging
func (m *Manager) SetVerbose(enabled bool) {
	m.verbose = enabled
}

// FetchUTXOs retrieves all UTXOs for a given address with inscription data
func (m *Manager) FetchUTXOs(ctx context.Context, address string) ([]UTXO, error) {
	// Step 1: Fetch UTXOs from Electrum
	utxos, err := m.electrumClient.ListUnspent(ctx, address)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch UTXOs from electrum: %w", err)
	}

	if len(utxos) == 0 {
		return []UTXO{}, nil
	}

	if m.verbose {
		log.Printf("Fetched %d UTXOs from Electrum", len(utxos))
	}

	// Step 2: Enrich with inscription data from indexer (with graceful fallback)
	enriched := m.enrichWithInscriptionsGraceful(ctx, address, utxos)

	return enriched, nil
}

// enrichWithInscriptionsGraceful adds inscription metadata with graceful failure handling
func (m *Manager) enrichWithInscriptionsGraceful(ctx context.Context, address string, utxos []UTXO) []UTXO {
	// Try batch query first for efficiency
	inscriptionMap, err := m.indexerClient.GetInscriptionsForAddress(ctx, address)
	if err != nil {
		if m.verbose {
			log.Printf("⚠️  Batch inscription query failed: %v", err)
			log.Println("Trying individual queries...")
		}
		// If batch query fails, try individual queries
		enriched, err2 := m.enrichWithInscriptionsIndividual(ctx, utxos)
		if err2 != nil {
			if m.verbose {
				log.Printf("⚠️  Individual inscription queries failed: %v", err2)
				log.Println("⚠️  Ordinals Indexer unavailable - marking all UTXOs as safe to spend")
			}
			// If both fail, return UTXOs without inscription data (all marked as safe)
			return m.markAllAsSafe(utxos)
		}
		return enriched
	}

	enriched := make([]UTXO, len(utxos))

	for i, u := range utxos {
		enriched[i] = u

		// Look up inscriptions for this UTXO in the map
		key := fmt.Sprintf("%s:%d", u.TxID, u.Vout)
		if inscriptions, found := inscriptionMap[key]; found && len(inscriptions) > 0 {
			enriched[i].Inscriptions = inscriptions
			enriched[i].IsSafeToSpend = false
			if m.verbose {
				log.Printf("Found %d inscription(s) in UTXO %s:%d", len(inscriptions), u.TxID, u.Vout)
			}
		} else {
			enriched[i].Inscriptions = []Inscription{}
			enriched[i].IsSafeToSpend = true
		}
	}

	return enriched
}

// enrichWithInscriptionsIndividual fetches inscriptions one UTXO at a time
func (m *Manager) enrichWithInscriptionsIndividual(ctx context.Context, utxos []UTXO) ([]UTXO, error) {
	enriched := make([]UTXO, len(utxos))

	for i, u := range utxos {
		// Fetch inscription data for this UTXO
		inscriptions, err := m.indexerClient.GetInscriptions(ctx, u.TxID, u.Vout)
		if err != nil {
			// Return error to trigger graceful fallback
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

// markAllAsSafe marks all UTXOs as safe to spend (fallback when indexer is unavailable)
func (m *Manager) markAllAsSafe(utxos []UTXO) []UTXO {
	result := make([]UTXO, len(utxos))
	for i, u := range utxos {
		result[i] = u
		result[i].Inscriptions = []Inscription{}
		result[i].IsSafeToSpend = true
	}
	return result
}
