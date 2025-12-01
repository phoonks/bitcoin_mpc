package coinselection

import (
	"fmt"
	"sort"

	"taproot-wallet-poc/internal/utxo"
)

// ElectrumSelector implements Electrum's privacy-focused coin selection
// Priority: Privacy > Fees
// Strategy: Prevent address linkage, avoid dust, consolidate same-address UTXOs
type ElectrumSelector struct {
	dustThreshold int64 // Minimum economically spendable amount (default: 546 sats)
}

// NewElectrumSelector creates a new Electrum-style coin selector
func NewElectrumSelector() *ElectrumSelector {
	return &ElectrumSelector{
		dustThreshold: 546, // Standard dust threshold
	}
}

// SetDustThreshold sets the dust threshold for change outputs
func (s *ElectrumSelector) SetDustThreshold(threshold int64) {
	s.dustThreshold = threshold
}

// SelectForPayment selects UTXOs using Electrum's privacy-focused algorithm
// Multi-pass heuristic:
// 1. Try exact match (no change = best privacy)
// 2. Try single address consolidation (prevent linkage)
// 3. Try combinations avoiding dust change
// 4. Fallback to standard selection
func (s *ElectrumSelector) SelectForPayment(targetAmount int64, feeRate float64, utxos []utxo.UTXO) ([]utxo.UTXO, error) {
	// Filter to only safe UTXOs
	safeUTXOs := filterSafeUTXOs(utxos)

	if len(safeUTXOs) == 0 {
		return nil, utxo.ErrNoSafeUTXOs
	}

	// Pass 1: Try exact match (no change output = best privacy)
	fmt.Println("🔍 Pass 1: Looking for exact match...")
	if selected := s.tryExactMatch(safeUTXOs, targetAmount, feeRate); selected != nil {
		fmt.Println("✓ Found exact match - no change needed (best privacy)")
		return selected, nil
	}

	// Pass 2: Try single address consolidation (privacy-focused)
	fmt.Println("🔍 Pass 2: Trying single-address consolidation...")
	if selected := s.trySingleAddressConsolidation(safeUTXOs, targetAmount, feeRate); selected != nil {
		fmt.Println("✓ Using all UTXOs from same address (prevents linkage)")
		return selected, nil
	}

	// Pass 3: Try combinations avoiding dust change
	fmt.Println("🔍 Pass 3: Selecting combination avoiding dust...")
	if selected := s.tryAvoidDust(safeUTXOs, targetAmount, feeRate); selected != nil {
		fmt.Println("✓ Selected combination with acceptable change")
		return selected, nil
	}

	// Pass 4: Fallback to standard selection (largest first)
	fmt.Println("🔍 Pass 4: Fallback to standard selection...")
	return s.fallbackSelection(safeUTXOs, targetAmount, feeRate)
}

// tryExactMatch attempts to find a single UTXO or combination that matches exactly
// This is the best for privacy as it creates no change output
func (s *ElectrumSelector) tryExactMatch(utxos []utxo.UTXO, targetAmount int64, feeRate float64) []utxo.UTXO {
	// Try single UTXO exact match
	for _, u := range utxos {
		fee := estimateFee(1, 1, feeRate) // 1 input, 1 output (no change)
		fmt.Printf("  Checking UTXO %d sats: need %d sats (target %d + fee %d)\n", u.Value, targetAmount+fee, targetAmount, fee)
		if u.Value == targetAmount+fee {
			return []utxo.UTXO{u}
		}
	}

	// Try two UTXO combinations for exact match
	for i := 0; i < len(utxos); i++ {
		for j := i + 1; j < len(utxos); j++ {
			fee := estimateFee(2, 1, feeRate) // 2 inputs, 1 output
			total := utxos[i].Value + utxos[j].Value
			if total == targetAmount+fee {
				return []utxo.UTXO{utxos[i], utxos[j]}
			}
		}
	}

	return nil
}

// trySingleAddressConsolidation attempts to use all UTXOs from a single address
// This prevents address linkage and consolidates funds
func (s *ElectrumSelector) trySingleAddressConsolidation(utxos []utxo.UTXO, targetAmount int64, feeRate float64) []utxo.UTXO {
	// Group UTXOs by address
	addressGroups := make(map[string][]utxo.UTXO)
	for _, u := range utxos {
		addressGroups[u.Address] = append(addressGroups[u.Address], u)
	}

	// Try each address group
	for address, group := range addressGroups {
		// Skip single UTXO addresses (already tried in exact match)
		if len(group) < 2 {
			continue
		}

		// Calculate total value of all UTXOs from this address
		totalValue := int64(0)
		for _, u := range group {
			totalValue += u.Value
		}

		// Calculate fee for using all UTXOs from this address
		numOutputs := 2 // payment + change
		fee := estimateFee(len(group), numOutputs, feeRate)

		// Check if this address group can cover the payment
		if totalValue >= targetAmount+fee {
			change := totalValue - targetAmount - fee

			// Check if change is above dust threshold
			if change >= s.dustThreshold {
				fmt.Printf("  Using %d UTXOs from address %s...\n", len(group), address[:16]+"...")
				return group
			}
		}
	}

	return nil
}

// tryAvoidDust selects UTXOs while avoiding dust change outputs
func (s *ElectrumSelector) tryAvoidDust(utxos []utxo.UTXO, targetAmount int64, feeRate float64) []utxo.UTXO {
	// Sort by value (largest first) for better combinations
	sorted := make([]utxo.UTXO, len(utxos))
	copy(sorted, utxos)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Value > sorted[j].Value
	})

	// Try combinations starting with largest UTXOs
	for i := 0; i < len(sorted); i++ {
		selected := []utxo.UTXO{sorted[i]}
		totalValue := sorted[i].Value

		// Add more UTXOs if needed
		for j := i + 1; j < len(sorted); j++ {
			fee := estimateFee(len(selected)+1, 2, feeRate)
			needed := targetAmount + fee

			if totalValue >= needed {
				// Check change amount
				change := totalValue - targetAmount - fee

				// Accept if change is either:
				// 1. Above dust threshold, or
				// 2. Zero (exact match)
				if change >= s.dustThreshold || change == 0 {
					return selected
				}
				// Change is dust, try adding one more UTXO to increase change
			}

			// Add next UTXO
			selected = append(selected, sorted[j])
			totalValue += sorted[j].Value
		}

		// Check final combination
		fee := estimateFee(len(selected), 2, feeRate)
		if totalValue >= targetAmount+fee {
			change := totalValue - targetAmount - fee
			if change >= s.dustThreshold {
				return selected
			}
		}
	}

	return nil
}

// fallbackSelection is the final fallback using largest-first strategy
func (s *ElectrumSelector) fallbackSelection(utxos []utxo.UTXO, targetAmount int64, feeRate float64) ([]utxo.UTXO, error) {
	// Sort by value (largest first)
	sorted := make([]utxo.UTXO, len(utxos))
	copy(sorted, utxos)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Value > sorted[j].Value
	})

	selected := []utxo.UTXO{}
	totalValue := int64(0)

	for _, u := range sorted {
		selected = append(selected, u)
		totalValue += u.Value

		// Recalculate fee with actual number of inputs
		fee := estimateFee(len(selected), 2, feeRate)
		totalNeeded := targetAmount + fee

		if totalValue >= totalNeeded {
			return selected, nil
		}
	}

	return nil, utxo.ErrInsufficientFunds
}

// SelectForInscriptionTransfer selects UTXOs for transferring an inscription
// Uses the inscribed UTXO as primary input and supplements with safe UTXOs
func (s *ElectrumSelector) SelectForInscriptionTransfer(inscribedUTXO utxo.UTXO, feeRate float64, utxos []utxo.UTXO) ([]utxo.UTXO, error) {
	// Start with the inscribed UTXO
	selected := []utxo.UTXO{inscribedUTXO}

	// Calculate fee needed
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
	sort.Slice(safeUTXOs, func(i, j int) bool {
		return safeUTXOs[i].Value < safeUTXOs[j].Value
	})

	totalSupplemental := int64(0)
	for _, u := range safeUTXOs {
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

// GetSelectionSummary returns a summary of the selection for display
func GetSelectionSummary(selected []utxo.UTXO, targetAmount int64, feeRate float64) string {
	totalValue := int64(0)
	addressCount := make(map[string]int)

	for _, u := range selected {
		totalValue += u.Value
		addressCount[u.Address]++
	}

	// Calculate fee and change - check if we have exact match (no change output)
	feeWith2Outputs := estimateFee(len(selected), 2, feeRate)
	changeWith2Outputs := totalValue - targetAmount - feeWith2Outputs

	// If change would be 0 or negative, this is an exact match with 1 output
	var fee, change int64
	var numOutputs int
	if changeWith2Outputs <= 0 {
		numOutputs = 1
		fee = estimateFee(len(selected), 1, feeRate)
		change = totalValue - targetAmount - fee
	} else {
		numOutputs = 2
		fee = feeWith2Outputs
		change = changeWith2Outputs
	}

	summary := fmt.Sprintf("Selected %d UTXO(s) from %d address(es)\n", len(selected), len(addressCount))
	summary += fmt.Sprintf("Total input: %d sats\n", totalValue)
	summary += fmt.Sprintf("Payment: %d sats\n", targetAmount)
	summary += fmt.Sprintf("Fee: %d sats (%.2f sat/vB)\n", fee, feeRate)
	if numOutputs == 1 {
		summary += fmt.Sprintf("Change: 0 sats (no change output)\n")
	} else {
		summary += fmt.Sprintf("Change: %d sats\n", change)
	}

	if len(addressCount) == 1 {
		summary += "\n✓ Privacy: All UTXOs from same address (prevents linkage)"
	}
	if change == 0 {
		summary += "\n✓ Privacy: No change output (best privacy)"
	} else if change < 546 {
		summary += "\n⚠️  Warning: Change below dust threshold"
	}

	return summary
}
