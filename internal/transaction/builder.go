package transaction

import (
	"taproot-wallet-poc/internal/utxo"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/wire"
)

// TransactionBuilder constructs and signs Bitcoin transactions
type TransactionBuilder interface {
	// BuildTransaction creates an unsigned transaction from selected UTXOs
	BuildTransaction(inputs []utxo.UTXO, outputs []TxOutput) (*wire.MsgTx, error)

	// SignTransaction signs a transaction with provided private keys
	SignTransaction(tx *wire.MsgTx, privKeys []*btcec.PrivateKey) error

	// SerializeTransaction converts a signed transaction to bytes
	SerializeTransaction(tx *wire.MsgTx) ([]byte, error)
}

// TxOutput represents a transaction output
type TxOutput struct {
	Address string // Recipient address
	Value   int64  // Amount in satoshis
}
