# Automatic UTXO Selection Strategy

## Overview

The wallet now automatically selects the best UTXO for your transaction, eliminating the need for manual selection. This makes the process faster and more user-friendly.

## Selection Algorithm

### Strategy

The wallet uses a smart selection algorithm that prioritizes:

1. **Confirmed UTXOs** over unconfirmed
2. **Smallest UTXO** that covers the amount (minimizes change)
3. **Single input** transactions (simpler and cheaper)

### How It Works

```
Step 1: Separate UTXOs
├─ Confirmed UTXOs → Priority list
└─ Unconfirmed UTXOs → Fallback list

Step 2: Sort by Value
├─ Sort ascending (smallest first)
└─ [1000, 5000, 10000, 50000, 100000]

Step 3: Find Best Match
├─ Need: 7000 sats (5000 send + 2000 fee)
├─ Skip: 1000 (too small)
├─ Skip: 5000 (too small)
├─ Select: 10000 ✅ (smallest that covers)
└─ Change: 3000 sats

Step 4: Create Transaction
├─ Input: 10000 sats
├─ Output 1: 5000 sats (recipient)
├─ Output 2: 3000 sats (change)
└─ Fee: 2000 sats
```

## Benefits

### 1. Minimizes Change

By selecting the smallest UTXO that covers the amount, we minimize the change output:

```
Example: Need 7000 sats

Option A: Use 10000 sats UTXO
├─ Change: 3000 sats
└─ Efficient ✅

Option B: Use 100000 sats UTXO
├─ Change: 93000 sats
└─ Wasteful ❌
```

### 2. Prefers Confirmed UTXOs

Confirmed UTXOs are safer and more reliable:

```
Confirmed UTXO:
├─ Already in blockchain
├─ Cannot be double-spent
├─ Transaction will succeed ✅

Unconfirmed UTXO:
├─ Still in mempool
├─ Parent might be replaced (RBF)
├─ Transaction might fail ⚠️
```

### 3. Single Input Transactions

Using one UTXO keeps transactions simple and cheap:

```
Single Input:
├─ Smaller transaction size
├─ Lower fees
├─ Simpler to verify

Multiple Inputs:
├─ Larger transaction size
├─ Higher fees
├─ More complex
```

## Examples

### Example 1: Perfect Match

```
Available UTXOs:
1. 5000 sats (Confirmed)
2. 10000 sats (Confirmed)
3. 50000 sats (Confirmed)

Transaction:
- Send: 3000 sats
- Fee: 2000 sats
- Total needed: 5000 sats

Selected: UTXO #1 (5000 sats)
Reason: Exact match, no change needed
```

### Example 2: Minimize Change

```
Available UTXOs:
1. 8000 sats (Confirmed)
2. 15000 sats (Confirmed)
3. 100000 sats (Confirmed)

Transaction:
- Send: 5000 sats
- Fee: 2000 sats
- Total needed: 7000 sats

Selected: UTXO #1 (8000 sats)
Reason: Smallest that covers, only 1000 sats change
Change: 1000 sats
```

### Example 3: Prefer Confirmed

```
Available UTXOs:
1. 10000 sats (Unconfirmed)
2. 15000 sats (Confirmed)

Transaction:
- Send: 5000 sats
- Fee: 2000 sats
- Total needed: 7000 sats

Selected: UTXO #2 (15000 sats)
Reason: Confirmed is safer, even though larger
Change: 8000 sats
```

### Example 4: Fallback to Unconfirmed

```
Available UTXOs:
1. 10000 sats (Unconfirmed)
2. 5000 sats (Confirmed)

Transaction:
- Send: 7000 sats
- Fee: 2000 sats
- Total needed: 9000 sats

Selected: UTXO #1 (10000 sats)
Reason: Only UTXO large enough
Warning: ⚠️ Using unconfirmed UTXO
Change: 1000 sats
```

## User Experience

### Before (Manual Selection)

```
✅ Found 5 UTXO(s):
1. TxID: abc123..., Vout: 0, Amount: 5000 sats (Confirmed)
2. TxID: def456..., Vout: 1, Amount: 10000 sats (Confirmed)
3. TxID: ghi789..., Vout: 0, Amount: 50000 sats (Confirmed)
4. TxID: jkl012..., Vout: 2, Amount: 100000 sats (Confirmed)
5. TxID: mno345..., Vout: 0, Amount: 8000 sats (Unconfirmed)

Select UTXO to spend (enter number): ???
```

User must:
- Understand UTXO amounts
- Calculate which one to use
- Consider confirmation status
- Manually enter selection

### After (Automatic Selection)

```
✅ Found 5 UTXO(s):
1. TxID: abc123..., Vout: 0, Amount: 5000 sats (Confirmed)
2. TxID: def456..., Vout: 1, Amount: 10000 sats (Confirmed)
3. TxID: ghi789..., Vout: 0, Amount: 50000 sats (Confirmed)
4. TxID: jkl012..., Vout: 2, Amount: 100000 sats (Confirmed)
5. TxID: mno345..., Vout: 0, Amount: 8000 sats (Unconfirmed)

Total Balance: 173000 satoshis
Confirmed Balance: 165000 satoshis

Enter recipient address: tb1p...
Enter amount to send: 5000
Enter fee: 2000

🔍 Automatically selecting best UTXO...
✅ Selected UTXO: def456...:1 (10000 sats, Confirmed)
```

User only needs to:
- Enter recipient and amounts
- Program handles the rest

## Edge Cases

### Case 1: No Suitable UTXO

```
Available UTXOs:
1. 5000 sats (Confirmed)

Transaction needs: 7000 sats

Result: ❌ No suitable UTXO found
Message: "Need 7000 sats, but largest confirmed UTXO has less"
```

### Case 2: All Unconfirmed

```
Available UTXOs:
1. 10000 sats (Unconfirmed)
2. 20000 sats (Unconfirmed)

Transaction needs: 7000 sats

Result: ✅ Selected UTXO #1
Warning: ⚠️ Using unconfirmed UTXO
```

### Case 3: Multiple Small UTXOs

```
Available UTXOs:
1. 2000 sats (Confirmed)
2. 3000 sats (Confirmed)
3. 4000 sats (Confirmed)

Transaction needs: 7000 sats

Result: ❌ No single UTXO covers amount
Note: Future enhancement could combine multiple UTXOs
```

## Future Enhancements

### 1. Multiple Input Selection

Combine multiple UTXOs when needed:

```
Available: [2000, 3000, 4000]
Need: 7000

Solution: Combine 3000 + 4000 = 7000
```

### 2. Branch and Bound

Optimal UTXO selection algorithm used by Bitcoin Core:

```
Find combination that:
- Covers the amount
- Minimizes waste
- Reduces UTXO set
```

### 3. Privacy-Focused Selection

Consider privacy implications:

```
- Avoid address reuse
- Minimize UTXO consolidation
- Consider timing analysis
```

### 4. Fee Optimization

Adjust selection based on fee rates:

```
High fees: Prefer single large UTXO
Low fees: OK to combine multiple UTXOs
```

## Configuration

Currently, the selection is automatic with no configuration needed. Future versions could add:

```
Options:
- Prefer confirmed only (reject unconfirmed)
- Minimum confirmations required
- Maximum change amount
- Privacy mode
```

## Code Implementation

### Main Function

```go
func selectBestUTXO(utxos []UTXO, amountNeeded int64) *UTXO {
    // Separate confirmed and unconfirmed
    confirmed := filterConfirmed(utxos)
    unconfirmed := filterUnconfirmed(utxos)
    
    // Try confirmed first
    if selected := findBestMatch(confirmed, amountNeeded); selected != nil {
        return selected
    }
    
    // Fallback to unconfirmed
    if selected := findBestMatch(unconfirmed, amountNeeded); selected != nil {
        warn("Using unconfirmed UTXO")
        return selected
    }
    
    return nil
}
```

### Best Match Algorithm

```go
func findBestMatch(utxos []UTXO, amountNeeded int64) *UTXO {
    // Sort by value (ascending)
    sort.Slice(utxos, func(i, j int) bool {
        return utxos[i].Value < utxos[j].Value
    })
    
    // Find smallest UTXO that covers amount
    for _, utxo := range utxos {
        if utxo.Value >= amountNeeded {
            return &utxo
        }
    }
    
    return nil
}
```

## Testing

### Test Cases

1. **Single perfect match**
   - Input: [7000], Need: 7000
   - Expected: Select 7000

2. **Multiple options**
   - Input: [5000, 10000, 20000], Need: 7000
   - Expected: Select 10000

3. **Prefer confirmed**
   - Input: [10000 unconfirmed, 15000 confirmed], Need: 7000
   - Expected: Select 15000 confirmed

4. **No suitable UTXO**
   - Input: [5000], Need: 7000
   - Expected: Return nil

5. **All too small**
   - Input: [1000, 2000, 3000], Need: 7000
   - Expected: Return nil

## Summary

The automatic UTXO selection:

✅ Simplifies user experience
✅ Minimizes change outputs
✅ Prefers confirmed UTXOs
✅ Optimizes transaction efficiency
✅ Handles edge cases gracefully

Users no longer need to understand UTXO management - the wallet handles it automatically!
