package storage

import "taproot-wallet-poc/internal/utxo"

// Storage handles persistence of UTXO state
type Storage interface {
	// SaveUTXO persists a UTXO
	SaveUTXO(utxo *utxo.UTXO) error

	// SaveUTXOs persists multiple UTXOs
	SaveUTXOs(utxos []utxo.UTXO) error

	// LoadUTXOs retrieves all UTXOs for an address
	LoadUTXOs(address string) ([]utxo.UTXO, error)

	// LoadUTXO retrieves a specific UTXO
	LoadUTXO(txid string, vout uint32) (*utxo.UTXO, error)

	// DeleteUTXO removes a UTXO (when spent)
	DeleteUTXO(txid string, vout uint32) error
}
