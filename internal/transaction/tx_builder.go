package transaction

import (
	"bytes"
	"encoding/hex"
	"fmt"

	"taproot-wallet-poc/internal/utxo"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcec/v2/ecdsa"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
)

// Builder implements the TransactionBuilder interface
type Builder struct {
	network *chaincfg.Params
}

// NewBuilder creates a new transaction builder
func NewBuilder(network *chaincfg.Params) *Builder {
	return &Builder{
		network: network,
	}
}

// BuildTransaction creates an unsigned transaction from selected UTXOs
func (b *Builder) BuildTransaction(inputs []utxo.UTXO, outputs []TxOutput) (*wire.MsgTx, error) {
	tx := wire.NewMsgTx(wire.TxVersion)

	// Add inputs
	for _, input := range inputs {
		txHash, err := chainhash.NewHashFromStr(input.TxID)
		if err != nil {
			return nil, fmt.Errorf("invalid txid %s: %w", input.TxID, err)
		}

		outPoint := wire.NewOutPoint(txHash, input.Vout)
		txIn := wire.NewTxIn(outPoint, nil, nil)
		txIn.Sequence = 0xfffffffd // Enable RBF
		tx.AddTxIn(txIn)
	}

	// Add outputs
	for _, output := range outputs {
		addr, err := btcutil.DecodeAddress(output.Address, b.network)
		if err != nil {
			return nil, fmt.Errorf("invalid address %s: %w", output.Address, err)
		}

		pkScript, err := txscript.PayToAddrScript(addr)
		if err != nil {
			return nil, fmt.Errorf("failed to create script: %w", err)
		}

		txOut := wire.NewTxOut(output.Value, pkScript)
		tx.AddTxOut(txOut)
	}

	return tx, nil
}

// SignTransaction signs a transaction with provided private keys
// Note: This is a simplified implementation for P2WPKH
func (b *Builder) SignTransaction(tx *wire.MsgTx, privKeys []*btcec.PrivateKey) error {
	if len(privKeys) != len(tx.TxIn) {
		return fmt.Errorf("number of private keys (%d) doesn't match number of inputs (%d)", len(privKeys), len(tx.TxIn))
	}

	for i, txIn := range tx.TxIn {
		// Get the corresponding public key
		pubKey := privKeys[i].PubKey()
		pubKeyHash := btcutil.Hash160(pubKey.SerializeCompressed())

		// Create P2WPKH script
		pkScript, err := txscript.NewScriptBuilder().
			AddOp(txscript.OP_0).
			AddData(pubKeyHash).
			Script()
		if err != nil {
			return fmt.Errorf("failed to create pkScript: %w", err)
		}

		// For signing, we need the actual UTXO value
		// This is a limitation - in production, you'd need to pass UTXO values
		// For now, we'll create a placeholder signature

		// Calculate witness signature hash
		sigHashes := txscript.NewTxSigHashes(tx, nil)
		sigHash, err := txscript.CalcWitnessSigHash(pkScript, sigHashes,
			txscript.SigHashAll, tx, i, 0) // Amount should be from UTXO
		if err != nil {
			return fmt.Errorf("failed to calculate sighash: %w", err)
		}

		// Sign the hash
		signature := ecdsa.Sign(privKeys[i], sigHash)
		sigBytes := append(signature.Serialize(), byte(txscript.SigHashAll))

		// Create witness
		txIn.Witness = wire.TxWitness{
			sigBytes,
			pubKey.SerializeCompressed(),
		}
	}

	return nil
}

// SerializeTransaction converts a signed transaction to bytes
func (b *Builder) SerializeTransaction(tx *wire.MsgTx) ([]byte, error) {
	var buf bytes.Buffer
	if err := tx.Serialize(&buf); err != nil {
		return nil, fmt.Errorf("failed to serialize transaction: %w", err)
	}
	return buf.Bytes(), nil
}

// GetTransactionHex returns the transaction as a hex string
func (b *Builder) GetTransactionHex(tx *wire.MsgTx) (string, error) {
	txBytes, err := b.SerializeTransaction(tx)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(txBytes), nil
}

// BroadcastTransaction broadcasts a transaction to the network
// This is a placeholder - in production, you'd use an actual broadcast service
func (b *Builder) BroadcastTransaction(txHex string) (string, error) {
	// Decode to get transaction ID
	txBytes, err := hex.DecodeString(txHex)
	if err != nil {
		return "", fmt.Errorf("invalid hex: %w", err)
	}

	tx := wire.NewMsgTx(wire.TxVersion)
	if err := tx.Deserialize(bytes.NewReader(txBytes)); err != nil {
		return "", fmt.Errorf("failed to deserialize: %w", err)
	}

	txid := tx.TxHash().String()

	// In production, you would broadcast via:
	// - Bitcoin Core RPC
	// - Electrum server
	// - Block explorer API (e.g., blockstream.info/api/tx)

	return txid, fmt.Errorf("broadcast not implemented - use bitcoin-cli sendrawtransaction %s", txHex)
}
