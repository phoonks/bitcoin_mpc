package utxo

import "fmt"

// Inscription represents an Ordinals inscription embedded in a UTXO
type Inscription struct {
	ID     string `json:"inscription_id"` // Unique inscription identifier
	Offset uint64 `json:"offset"`         // Byte offset within the UTXO
}

// UTXO represents an unspent transaction output with inscription awareness
type UTXO struct {
	// Core transaction data
	TxID         string `json:"txid"`          // Transaction hash
	Vout         uint32 `json:"vout"`          // Output index
	Value        int64  `json:"value"`         // Value in satoshis
	Address      string `json:"address"`       // Receiving address
	ScriptPubkey []byte `json:"script_pubkey"` // Locking script

	// Inscription data
	Inscriptions []Inscription `json:"inscriptions"`

	// Management flag
	IsSafeToSpend bool `json:"is_safe_to_spend"` // False if contains inscriptions
}

// Key returns a unique identifier for the UTXO
func (u *UTXO) Key() string {
	return fmt.Sprintf("%s:%d", u.TxID, u.Vout)
}

// HasInscriptions returns true if the UTXO contains any inscriptions
func (u *UTXO) HasInscriptions() bool {
	return len(u.Inscriptions) > 0
}
