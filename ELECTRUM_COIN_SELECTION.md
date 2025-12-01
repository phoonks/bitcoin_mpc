# Electrum-Style Coin Selection Implementation

## Overview

I've implemented Electrum's privacy-focused coin selection algorithm that prioritizes **Privacy > Fees**. This follows Electrum wallet's philosophy of protecting user privacy even if it means slightly higher transaction fees.

## 🛡️ Core Philosophy

**Priority: Privacy Over Fees**

Electrum's primary goal is to prevent observers from linking your addresses together. The algorithm makes strategic decisions to minimize information leakage.

## 🧮 Multi-Pass Heuristic Algorithm

The selection process uses a 4-pass approach:

### Pass 1: Exact Match (Best Privacy)
- Tries to find a single UTXO or combination that matches exactly
- **No change output = Best privacy**
- Prevents creating traceable change

### Pass 2: Single Address Consolidation
- Uses all UTXOs from the same address
- **Prevents address linkage**
- Reasoning: If one UTXO from an address is spent, all UTXOs on that address are already linked
- Consolidates linked funds into a single clean change output

### Pass 3: Avoid Dust Change
- Selects combinations that avoid creating dust outputs
- Ensures change is economically spendable
- Prevents wallet fragmentation

### Pass 4: Fallback Selection
- Standard largest-first selection if other passes fail
- Ensures transaction can always be created

## 📊 Implementation Details

### Key Features

```go
type ElectrumSelector struct {
    dustThreshold int64 // Default: 546 sats
}
```

**Methods:**
- `SelectForPayment()` - Main selection algorithm
- `tryExactMatch()` - Pass 1 implementation
- `trySingleAddressConsolidation()` - Pass 2 implementation
- `tryAvoidDust()` - Pass 3 implementation
- `fallbackSelection()` - Pass 4 implementation

### Privacy Benefits

1. **Address Consolidation**
   ```
   If you have 3 UTXOs on address A:
   - UTXO1: 10,000 sats
   - UTXO2: 5,000 sats
   - UTXO3: 3,000 sats
   
   When sending 8,000 sats, Electrum will use ALL 3 UTXOs
   instead of just UTXO1, preventing future linkage.
   ```

2. **No Change = Best Privacy**
   ```
   If you need to send 10,000 sats + 500 fee = 10,500 sats
   And you have a UTXO with exactly 10,500 sats
   → Use it! No change output means no traceable link.
   ```

3. **Dust Avoidance**
   ```
   Avoids creating change < 546 sats (dust threshold)
   Dust outputs are:
   - Uneconomical to spend
   - Create wallet fragmentation
   - Provide tracking opportunities
   ```

## 🎯 Usage in Your Wallet

### Option 10: Fetch UTXOs with Demo

```bash
./bitcoin-wallet
# Select option 10
# Enter your address
# When prompted, choose 'y' to see Electrum selection demo
# Enter amount and fee rate
```

**Example Output:**
```
🔍 Pass 1: Looking for exact match...
🔍 Pass 2: Trying single-address consolidation...
  Using 3 UTXOs from address tb1p...
✓ Using all UTXOs from same address (prevents linkage)

✅ Selection Complete!

Selected 3 UTXO(s) from 1 address(es)
Total input: 18000 sats
Payment: 10000 sats
Fee: 678 sats (1.50 sat/vB)
Change: 7322 sats

✓ Privacy: All UTXOs from same address (prevents linkage)
```

### Option 11: Send Transaction

```bash
./bitcoin-wallet
# Select option 11
# Follow prompts
# Electrum selector is used automatically
```

## 📈 Selection Examples

### Example 1: Exact Match (Best Case)

**Scenario:**
- Need: 10,000 sats + 500 fee = 10,500 sats
- Have: UTXO with 10,500 sats

**Result:**
```
✓ Found exact match - no change needed (best privacy)
Selected: 1 UTXO
Change: 0 sats
Privacy: ★★★★★ (No change output)
```

### Example 2: Address Consolidation

**Scenario:**
- Need: 8,000 sats
- Have: 3 UTXOs on same address (10k, 5k, 3k sats)

**Result:**
```
✓ Using all UTXOs from same address (prevents linkage)
Selected: 3 UTXOs from 1 address
Total: 18,000 sats
Change: 9,322 sats
Privacy: ★★★★☆ (Consolidates linked funds)
```

### Example 3: Dust Avoidance

**Scenario:**
- Need: 10,000 sats
- Have: UTXOs of 10,100 and 5,000 sats

**Result:**
```
✓ Selected combination with acceptable change
Selected: 2 UTXOs
Change: 4,422 sats (above dust threshold)
Privacy: ★★★☆☆ (Acceptable change)
```

## 🔒 Privacy vs Fees Trade-off

### Electrum's Approach

| Scenario | Privacy Priority | Fee Impact |
|----------|-----------------|------------|
| Exact match | ★★★★★ | Optimal |
| Address consolidation | ★★★★☆ | Higher (more inputs) |
| Dust avoidance | ★★★☆☆ | Moderate |
| Standard selection | ★★☆☆☆ | Lower |

### Why Higher Fees for Privacy?

**Address Consolidation Example:**
```
Without privacy focus:
- Use 1 UTXO (10,000 sats)
- Fee: ~226 sats
- Total cost: 10,226 sats

With privacy focus (Electrum):
- Use 3 UTXOs from same address
- Fee: ~678 sats (3 inputs)
- Total cost: 10,678 sats
- Extra cost: 452 sats

Privacy benefit: Prevents linking remaining 2 UTXOs
```

## 🎛️ Configuration

### Dust Threshold

```go
selector := coinselection.NewElectrumSelector()
selector.SetDustThreshold(546) // Default
```

Standard dust threshold: **546 satoshis**

### Selection Strategy

The Electrum selector automatically chooses the best strategy based on:
1. Available UTXOs
2. Target amount
3. Address distribution
4. Change requirements

## 🆚 Comparison with Other Strategies

### Electrum vs Simple Selection

| Feature | Electrum | Simple (Largest First) |
|---------|----------|----------------------|
| Privacy | High | Low |
| Fees | Moderate-High | Low |
| Address linkage | Prevented | Possible |
| Dust creation | Avoided | Possible |
| Change outputs | Minimized | Standard |

### When to Use Each

**Use Electrum Selector:**
- Privacy is important
- You have multiple UTXOs per address
- You want to consolidate funds
- You're okay with slightly higher fees

**Use Simple Selector:**
- Fees are critical
- Privacy is less important
- You need minimum transaction size
- You have single UTXOs per address

## 🔧 Technical Implementation

### File Structure

```
internal/coinselection/
├── selector.go              # Original interface
├── coin_selector.go         # Simple strategies
└── electrum_selector.go     # Electrum implementation (NEW)
```

### Key Functions

```go
// Main selection method
func (s *ElectrumSelector) SelectForPayment(
    targetAmount int64, 
    feeRate float64, 
    utxos []utxo.UTXO
) ([]utxo.UTXO, error)

// Get human-readable summary
func GetSelectionSummary(
    selected []utxo.UTXO, 
    targetAmount int64, 
    feeRate float64
) string
```

## 📝 Integration Points

### In main.go

1. **Option 10** - Interactive demo
   - Shows selection process
   - Explains privacy benefits
   - Displays detailed summary

2. **Option 11** - Automatic use
   - Uses Electrum selector by default
   - Protects Ordinals inscriptions
   - Optimizes for privacy

## 🎓 Learning Resources

### Understanding the Algorithm

1. **Exact Match**: No change = no tracking
2. **Address Consolidation**: Spend all linked coins together
3. **Dust Avoidance**: Keep change economically spendable
4. **Fallback**: Always complete the transaction

### Privacy Principles

- **Address Reuse**: Bad for privacy
- **Change Outputs**: Create tracking opportunities
- **UTXO Consolidation**: Reduces future linkage
- **Dust**: Fragments wallet and enables tracking

## ✅ Benefits

✅ **Privacy-First** - Protects against address linkage  
✅ **Smart Consolidation** - Cleans up address reuse  
✅ **Dust Prevention** - Avoids unspendable outputs  
✅ **Flexible** - Falls back when needed  
✅ **Transparent** - Shows reasoning for selection  

## ⚠️ Considerations

⚠️ **Higher Fees** - Privacy costs more in transaction fees  
⚠️ **More Inputs** - Larger transaction size  
⚠️ **Consolidation** - May use more UTXOs than minimum  

## 🚀 Future Enhancements

Potential improvements:
- [ ] CoinJoin integration
- [ ] Custom privacy levels
- [ ] Fee optimization mode
- [ ] Manual override options
- [ ] Privacy scoring system

## 📚 References

- Electrum Wallet: https://electrum.org/
- Bitcoin Privacy: https://en.bitcoin.it/wiki/Privacy
- UTXO Management: Best practices for privacy

---

**Implementation Status:** ✅ Complete and Integrated

The Electrum-style coin selection is now fully integrated into your Bitcoin wallet with options 10 and 11!
