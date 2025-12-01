package coinselection

import "taproot-wallet-poc/internal/utxo"

// CoinSelector selects UTXOs for transaction construction
type CoinSelector interface {
	// SelectForPayment selects safe UTXOs for a standard Bitcoin payment
	// Only selects UTXOs where IsSafeToSpend is true
	SelectForPayment(targetAmount int64, feeRate float64, utxos []utxo.UTXO) ([]utxo.UTXO, error)

	// SelectForInscriptionTransfer selects UTXOs for transferring an inscription
	// Uses the inscribed UTXO as primary input and supplements with safe UTXOs if needed
	SelectForInscriptionTransfer(inscribedUTXO utxo.UTXO, feeRate float64, utxos []utxo.UTXO) ([]utxo.UTXO, error)
}

// SelectionStrategy defines the coin selection algorithm
type SelectionStrategy int

const (
	SmallestFirst  SelectionStrategy = iota // Minimize UTXO fragmentation
	LargestFirst                            // Minimize transaction size
	BranchAndBound                          // Optimize for exact match
)
