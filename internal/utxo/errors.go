package utxo

import "errors"

// Error types for UTXO management
var (
	ErrInsufficientFunds   = errors.New("insufficient funds for transaction")
	ErrNoSafeUTXOs         = errors.New("no safe UTXOs available")
	ErrIndexerUnavailable  = errors.New("ordinals indexer unavailable")
	ErrElectrumUnavailable = errors.New("electrum server unavailable")
	ErrInvalidAddress      = errors.New("invalid Bitcoin address")
	ErrSigningFailed       = errors.New("transaction signing failed")
)
