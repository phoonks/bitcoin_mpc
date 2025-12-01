# Why "Invalid Schnorr Signature" Happens and How to Fix It

## TL;DR

**Problem**: Using Option 3 (Manual UTXO) causes signature failures

**Solution**: Use Option 4 (Auto-fetch UTXOs) instead

## Your Specific Case

### What You Did (Option 3 - Manual):
```
1. Selected Option 3
2. Entered TX: 8d0065e026682bfd35c204833349c8cb8d2f0054bdfb3d44e007be848b0febc2
3. Entered Vout: 0
4. Entered send amount: 5000 sats
5. Entered fee: 2000 sats
```

### What the Program Assumed:
```
UTXO Value = Send Amount + Fee
UTXO Value = 5000 + 2000 = 7000 sats  ❌ WRONG!
```

### The Reality:
```
Actual UTXO Value = 359,461 sats  ✅ (from blockchain)
```

### Why It Failed:
```
1. Program calculated signature hash using 7,000 sats
2. Bitcoin network verified signature using 359,461 sats
3. Different amounts = different signature hash
4. Signature verification failed
5. Error: "Invalid Schnorr signature"
```

## Understanding Taproot Signatures

### How Taproot Signatures Work

```
Step 1: Build Transaction
├─ Input: Previous UTXO
├─ Output 1: Recipient (5000 sats)
└─ Output 2: Change (352461 sats)

Step 2: Calculate Signature Hash
├─ Include: All transaction data
├─ Include: UTXO scriptPubKey
├─ Include: UTXO value ← CRITICAL!
└─ Result: 32-byte hash

Step 3: Sign
├─ Sign the hash with private key
└─ Result: 64-byte Schnorr signature

Step 4: Verify (by Bitcoin network)
├─ Recalculate signature hash
├─ Use ACTUAL UTXO value from blockchain
├─ Verify signature matches
└─ If hash different → Signature invalid!
```

### Why UTXO Amount Matters

The UTXO amount is included in the signature hash to prevent:

1. **Fee Manipulation Attack**
   ```
   Attacker changes: 359461 sats → 1000 sats
   Without amount in sighash: Signature still valid
   With amount in sighash: Signature invalid ✅
   ```

2. **Amount Substitution Attack**
   ```
   Attacker swaps UTXO with different amount
   Signature becomes invalid ✅
   ```

This is a security feature! But it means you MUST use the exact UTXO amount.

## The Two Options Compared

### Option 3: Manual UTXO (Broken)

```
User Input:
├─ TX Hash: abc123...
├─ Vout: 0
├─ Send Amount: 5000
└─ Fee: 2000

Program Logic:
├─ Assumes UTXO = 5000 + 2000 = 7000  ❌
├─ Creates outputs:
│   ├─ Output 1: 5000 sats (recipient)
│   └─ (No change output!)
├─ Calculates sighash with 7000 sats
└─ Signs with wrong amount

Result: Invalid signature ❌
```

### Option 4: Auto-fetch UTXOs (Correct)

```
User Input:
├─ Private Key: cXXXXXX...
└─ (Program derives address)

Program Logic:
├─ Fetches UTXOs from blockchain API
├─ Gets ACTUAL amount: 359461 sats  ✅
├─ Shows user all UTXOs
├─ User selects UTXO
├─ User enters: Send 5000, Fee 2000
├─ Creates outputs:
│   ├─ Output 1: 5000 sats (recipient)
│   └─ Output 2: 352461 sats (change)
├─ Calculates sighash with 359461 sats  ✅
└─ Signs with correct amount

Result: Valid signature ✅
```

## Step-by-Step: How to Create Valid Transaction

### Step 1: Check Your UTXO

```bash
# Use the helper script
./create_transaction.sh 8d0065e026682bfd35c204833349c8cb8d2f0054bdfb3d44e007be848b0febc2 0

# Output shows:
# Value: 359461 sats  ← This is what you need!
```

### Step 2: Run the Program

```bash
go run *.go
```

### Step 3: Select Option 4

```
Select option (1-6): 4
```

### Step 4: Enter Your Private Key

```
Enter your Private Key (WIF): cPp52snj8aUzCDgSiQ63RN36QpuaZmSxEGsQnxbbcSGCyQAf3uXZ
```

### Step 5: Program Fetches UTXOs

```
Your Taproot Address: tb1pv8jv8lg2fxc2gzxyhpqwrdnhprlvrkkeenuv8v3un85fk0tkv9hqvssvmu
Fetching UTXOs from Blockstream Esplora API...

✅ Found 1 UTXO(s):
1. TxID: 8d0065e0...febc2, Vout: 0, Amount: 359461 sats (Confirmed)

Total Balance: 359461 satoshis (0.00359461 BTC)
Confirmed Balance: 359461 satoshis (0.00359461 BTC)
```

### Step 6: Enter Transaction Details

```
Enter recipient address: tb1p90gc0hk5u57l6kq89y5ygv96zgt57lcq4ezq0l6ahd0a7lhlj7xsxqwz0d
Enter amount to send (in satoshis): 5000
Enter fee amount (in satoshis, e.g., 2000): 2000

🔍 Automatically selecting best UTXO...
✅ Selected UTXO: 8d0065e026682bfd:0 (359461 sats, Confirmed)
```

### Step 7: Program Creates Transaction

```
Change output: 352461 satoshis back to your address

🔐 Starting signing process...
✅ Transaction Signed Successfully!

Input: 8d0065e0...febc2:0 (359461 sats)
Output to recipient: 5000 sats
Change output: 352461 sats
Fee: 2000 sats

Signed Transaction Hex:
01000000000101c2eb0f8b84be07e0443dfbbd54002f8dcbc849338304c235fd2b6826e065008d0000000000ffffffff0288130000000000002251202bd185efd4e53cfd5807289044b09a12164f3f0ace4417fd4fbb5d3efaff970dcd6005000000000022512061e4c3fd0a49b0a408c4b840e1b67708fec1dad9ccf8c3b23c99e89b3d76616e0140[VALID_SIGNATURE_HERE]00000000
```

### Step 9: Broadcast

```
1. Copy the transaction hex
2. Go to: https://mempool.space/testnet/tx/push
3. Paste and broadcast
4. Success! ✅
```

## Verification Checklist

Before broadcasting, verify:

- [ ] Used Option 4 (Auto-fetch UTXOs)
- [ ] Program showed correct UTXO amount (359461 sats)
- [ ] Change output created (352461 sats)
- [ ] Total outputs = UTXO - Fee (357461 = 359461 - 2000)
- [ ] Signature is 64 bytes
- [ ] Transaction hex looks correct

## Common Mistakes

### ❌ Mistake 1: Using Option 3
```
Problem: Program assumes wrong UTXO amount
Solution: Use Option 4
```

### ❌ Mistake 2: Wrong Private Key
```
Problem: Private key doesn't match address
Solution: Verify address matches UTXO address
```

### ❌ Mistake 3: UTXO Already Spent
```
Problem: Trying to spend already-spent UTXO
Solution: Check on block explorer first
```

### ❌ Mistake 4: Unconfirmed UTXO
```
Problem: UTXO not confirmed yet
Solution: Wait for confirmation (10-60 min on testnet)
```

## Technical Details

### Signature Hash Calculation (BIP-341)

```python
def calc_taproot_sighash(tx, input_index, utxo_value, utxo_script):
    """
    Calculate Taproot signature hash
    
    The UTXO value is included in the hash!
    """
    hash_data = b''
    
    # Epoch (0x00)
    hash_data += bytes([0x00])
    
    # Hash type (0x00 for SigHashDefault)
    hash_data += bytes([0x00])
    
    # Transaction version
    hash_data += tx.version.to_bytes(4, 'little')
    
    # Locktime
    hash_data += tx.locktime.to_bytes(4, 'little')
    
    # ... more fields ...
    
    # UTXO value ← THIS IS CRITICAL!
    hash_data += utxo_value.to_bytes(8, 'little')
    
    # UTXO scriptPubKey
    hash_data += utxo_script
    
    # ... more fields ...
    
    # Hash everything
    return sha256(sha256(hash_data))
```

If `utxo_value` is wrong, the entire hash is wrong!

### Why Option 3 Fails

```go
// Option 3 code (BROKEN)
sendAmount := 5000
feeAmount := 2000

// WRONG ASSUMPTION!
utxoValue := sendAmount + feeAmount  // = 7000

// This creates wrong signature hash
sigHash := CalcTaprootSignatureHash(
    tx,
    0,
    utxoValue,  // ← WRONG VALUE!
    pkScript,
)
```

### Why Option 4 Works

```go
// Option 4 code (CORRECT)
// Fetch from blockchain
utxos := fetchUTXOs(address)
selectedUTXO := utxos[userSelection]

// Use ACTUAL value from blockchain
utxoValue := selectedUTXO.Value  // = 359461 ✅

// This creates correct signature hash
sigHash := CalcTaprootSignatureHash(
    tx,
    0,
    utxoValue,  // ← CORRECT VALUE!
    pkScript,
)
```

## Summary

### The Problem
Option 3 assumes `UTXO = Send + Fee`, which is almost never correct.

### The Solution
Option 4 fetches the actual UTXO amount from the blockchain.

### The Fix
**Always use Option 4 (Auto-fetch UTXOs)**

### Quick Reference

```bash
# Check UTXO amount
./create_transaction.sh <txid> <vout>

# Create transaction
go run *.go
# Select Option 4
# Follow prompts
# Broadcast transaction hex
```

## Need Help?

If you still get signature errors after using Option 4:

1. Verify private key matches address
2. Check UTXO is confirmed
3. Ensure UTXO not already spent
4. Try with a fresh UTXO from faucet

## References

- [BIP-341: Taproot](https://github.com/bitcoin/bips/blob/master/bip-0341.mediawiki)
- [BIP-340: Schnorr Signatures](https://github.com/bitcoin/bips/blob/master/bip-0340.mediawiki)
- Signature Hash Calculation: BIP-341 Section "Signature Validation"
