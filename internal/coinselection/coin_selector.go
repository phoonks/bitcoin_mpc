package coinselection

import (
	"sort"

	"taproot-wallet-poc/internal/utxo"
)

// Selector implements the CoinSelector interface
type Selector struct {
	strategy SelectionStrategy
}

// NewSelector creates a new coin selector with the specified strategy
func NewSelector(strategy SelectionStrategy) *Selector {
	return &Selector{
		strategy: strategy,
	}
}

// SelectForPayment selects safe UTXOs for a standard Bitcoin payment
func (s *Selector) SelectForPayment(targetAmount int64, feeRate float64, utxos []utxo.UTXO) ([]utxo.UTXO, error) {
	// Filter to only safe UTXOs
	safeUTXOs := filterSafeUTXOs(utxos)

	if len(safeUTXOs) == 0 {
		return nil, utxo.ErrNoSafeUTXOs
	}

	// Estimate fee (will be refined after selection)
	// Assume 1 input, 2 outputs initially
	estimatedFee := estimateFee(1, 2, feeRate)
	totalNeeded := targetAmount + estimatedFee

	// Sort UTXOs based on strategy
	sortedUTXOs := sortUTXOs(safeUTXOs, s.strategy)

	// Select UTXOs
	selected := []utxo.UTXO{}
	totalValue := int64(0)

	for _, u := range sortedUTXOs {
		selected = append(selected, u)
		totalValue += u.Value

		// Recalculate fee with actual number of inputs
		actualFee := estimateFee(len(selected), 2, feeRate)
		totalNeeded = targetAmount + actualFee

		if totalValue >= totalNeeded {
			return selected, nil
		}
	}

	return nil, utxo.ErrInsufficientFunds
}

// SelectForInscriptionTransfer selects UTXOs for transferring an inscription
func (s *Selector) SelectForInscriptionTransfer(inscribedUTXO utxo.UTXO, feeRate float64, utxos []utxo.UTXO) ([]utxo.UTXO, error) {
	// Start with the inscribed UTXO
	selected := []utxo.UTXO{inscribedUTXO}

	// Calculate fee needed (1 input for inscription, possibly 1-2 outputs)
	fee := estimateFee(1, 1, feeRate)

	// Check if inscribed UTXO value covers the fee
	if inscribedUTXO.Value >= fee {
		// Sufficient value, no need for additional inputs
		return selected, nil
	}

	// Need additional UTXOs to cover fee
	// Filter to safe UTXOs only
	safeUTXOs := filterSafeUTXOs(utxos)
	if len(safeUTXOs) == 0 {
		return nil, utxo.ErrNoSafeUTXOs
	}

	// Sort by smallest first to minimize input count
	sortedUTXOs := sortUTXOs(safeUTXOs, SmallestFirst)

	totalSupplemental := int64(0)
	for _, u := range sortedUTXOs {
		// Skip if it's the same as inscribed UTXO
		if u.TxID == inscribedUTXO.TxID && u.Vout == inscribedUTXO.Vout {
			continue
		}

		selected = append(selected, u)
		totalSupplemental += u.Value

		// Recalculate fee with actual input count
		actualFee := estimateFee(len(selected), 2, feeRate) // 2 outputs: inscription + change

		if totalSupplemental >= (actualFee - inscribedUTXO.Value) {
			return selected, nil
		}
	}

	return nil, utxo.ErrInsufficientFunds
}

// filterSafeUTXOs returns only UTXOs that are safe to spend
func filterSafeUTXOs(utxos []utxo.UTXO) []utxo.UTXO {
	safe := []utxo.UTXO{}
	for _, u := range utxos {
		if u.IsSafeToSpend {
			safe = append(safe, u)
		}
	}
	return safe
}

// sortUTXOs sorts UTXOs based on the selection strategy
func sortUTXOs(utxos []utxo.UTXO, strategy SelectionStrategy) []utxo.UTXO {
	sorted := make([]utxo.UTXO, len(utxos))
	copy(sorted, utxos)

	switch strategy {
	case SmallestFirst:
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].Value < sorted[j].Value
		})
	case LargestFirst:
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].Value > sorted[j].Value
		})
	case BranchAndBound:
		// For now, use largest first as a simple heuristic
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].Value > sorted[j].Value
		})
	}

	return sorted
}

// estimateFee calculates the estimated transaction fee
// Formula: (inputs * 148 + outputs * 34 + 10) * feeRate
func estimateFee(numInputs, numOutputs int, feeRate float64) int64 {
	// P2WPKH input: ~148 vbytes
	// P2WPKH output: ~34 vbytes
	// Overhead: ~10 vbytes
	vsize := numInputs*148 + numOutputs*34 + 10
	fee := float64(vsize) * feeRate
	return int64(fee)
}

// CalculateChange calculates the change amount
func CalculateChange(selectedUTXOs []utxo.UTXO, targetAmount int64, fee int64) int64 {
	totalInput := int64(0)
	for _, u := range selectedUTXOs {
		totalInput += u.Value
	}
	return totalInput - targetAmount - fee
}
