package electrum

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"taproot-wallet-poc/internal/utxo"

	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/txscript"
	electrum "github.com/checksum0/go-electrum/electrum"
)

// ElectrumClient wraps go-electrum functionality for UTXO queries
type ElectrumClient struct {
	client *electrum.Client
}

// NewElectrumClient creates a new Electrum client connection using TCP
func NewElectrumClient(ctx context.Context, serverAddr string) (*ElectrumClient, error) {
	client, err := electrum.NewClientTCP(ctx, serverAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to electrum server: %w", err)
	}

	return &ElectrumClient{
		client: client,
	}, nil
}

// ListUnspent retrieves all unspent outputs for an address
func (ec *ElectrumClient) ListUnspent(ctx context.Context, address string) ([]utxo.UTXO, error) {
	// Convert address to scripthash
	scripthash, err := addressToScripthash(address)
	if err != nil {
		return nil, fmt.Errorf("failed to convert address to scripthash: %w", err)
	}

	// Query Electrum for unspent outputs
	unspentList, err := ec.client.ListUnspent(ctx, scripthash)
	if err != nil {
		return nil, fmt.Errorf("failed to query electrum: %w", err)
	}

	// Convert to UTXO structs
	utxos := make([]utxo.UTXO, 0, len(unspentList))
	for _, unspent := range unspentList {
		u := utxo.UTXO{
			TxID:          unspent.Hash,
			Vout:          unspent.Position, // Position is the vout index (tx_pos)
			Value:         int64(unspent.Value),
			Address:       address,
			Inscriptions:  []utxo.Inscription{}, // Will be populated by indexer
			IsSafeToSpend: true,                 // Will be updated after checking inscriptions
		}
		utxos = append(utxos, u)
	}

	return utxos, nil
}

// Close closes the connection to the Electrum server
func (ec *ElectrumClient) Close() error {
	// The go-electrum client doesn't expose a Close method
	// Connection is managed internally
	return nil
}

// addressToScripthash converts a Bitcoin address to an Electrum scripthash
// Scripthash = sha256(scriptPubKey) in reverse byte order (hex)
func addressToScripthash(address string) (string, error) {
	// Decode the address
	addr, err := btcutil.DecodeAddress(address, nil)
	if err != nil {
		return "", fmt.Errorf("invalid address: %w", err)
	}

	// Get the script pubkey
	scriptPubKey, err := txscript.PayToAddrScript(addr)
	if err != nil {
		return "", fmt.Errorf("failed to create script: %w", err)
	}

	// Calculate sha256 hash
	hash := sha256.Sum256(scriptPubKey)

	// Reverse the bytes for Electrum format
	reversed := make([]byte, len(hash))
	for i := range hash {
		reversed[i] = hash[len(hash)-1-i]
	}

	return hex.EncodeToString(reversed), nil
}
