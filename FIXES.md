# Bug Fixes and Improvements

## Issue: "Invalid Schnorr signature" Error

### Problem
Users were getting "Invalid Schnorr signature" errors when broadcasting transactions created with the wallet.

### Root Causes

1. **Inconsistent PrevOutputFetcher Usage**
   - The code was creating two separate `NewCannedPrevOutputFetcher` instances
   - One for `NewTxSigHashes` and another for `CalcTaprootSignatureHash`
   - This could lead to inconsistent state

2. **Manual UTXO Amount Entry**
   - When using option 3 (Manual UTXO), users might enter incorrect UTXO amounts
   - The signature hash depends on the exact UTXO value
   - Wrong amount = wrong sighash = invalid signature

### Solutions Implemented

#### 1. Fixed PrevOutputFetcher Usage

**Before:**
```go
// Creating two separate fetchers
sigHashes := txscript.NewTxSigHashes(tx, txscript.NewCannedPrevOutputFetcher(
    fromPkScript,
    int64(sendAmount+feeAmount),
))

sigHash, err := txscript.CalcTaprootSignatureHash(
    sigHashes,
    txscript.SigHashDefault,
    tx,
    0,
    txscript.NewCannedPrevOutputFetcher(prevOut.PkScript, prevOut.Value),
)
```

**After:**
```go
// Create single fetcher and reuse it
prevOut := &wire.TxOut{
    Value:    int64(sendAmount + feeAmount),
    PkScript: fromPkScript,
}

prevOutputFetcher := txscript.NewCannedPrevOutputFetcher(
    prevOut.PkScript,
    prevOut.Value,
)

sigHashes := txscript.NewTxSigHashes(tx, prevOutputFetcher)

sigHash, err := txscript.CalcTaprootSignatureHash(
    sigHashes,
    txscript.SigHashDefault,
    tx,
    0,
    prevOutputFetcher,  // Reuse the same fetcher
)
```

#### 2. Recommend Auto-Fetch Feature

The auto-fetch feature (option 4) automatically retrieves the correct UTXO amount from the blockchain, eliminating user error.

**Benefits:**
- ✅ Correct UTXO amounts automatically
- ✅ No manual entry errors
- ✅ Shows confirmation status
- ✅ Displays all available UTXOs

### Files Modified

1. **main.go**
   - Fixed `sendTransaction()` function
   - Fixed `sendTransactionAuto()` function

2. **mpc_wallet.go**
   - Fixed `sendTransactionMPC()` function

3. **QUICKSTART.md**
   - Added troubleshooting section for signature errors

## Other Fixes

### Issue: "undefined: generateMPCWallet"

**Problem**: Running `go run main.go` only compiled main.go, not mpc_wallet.go

**Solution**: Updated all documentation to use `go run *.go` or `go build .`

**Files Updated:**
- README.md
- POC.md
- QUICKSTART.md
- MPC_QUICK_REFERENCE.md
- CHANGELOG.md

### Issue: MPC Key Generation Panic

**Problem**: `computeAggregatedPublicKey` was returning nil pointer

**Root Cause**: Incorrect use of btcec v2 API for key aggregation

**Solution**: Fixed the key aggregation to properly sum private keys and derive public key

**Before:**
```go
privKey, pubKey := btcec.PrivKeyFromBytes(aggregatedKey.Bytes())
_ = privKey
return pubKey  // Could be nil
```

**After:**
```go
// Pad to 32 bytes if needed
keyBytes := aggregatedScalar.Bytes()
if len(keyBytes) < 32 {
    padded := make([]byte, 32)
    copy(padded[32-len(keyBytes):], keyBytes)
    keyBytes = padded
}

aggregatedPrivKey, _ := btcec.PrivKeyFromBytes(keyBytes)
return aggregatedPrivKey.PubKey()  // Always valid
```

### Issue: Input Reading in MPC Wallet

**Problem**: `fmt.Scanf` not working properly with stdin redirection

**Solution**: Changed to use `bufio.Reader` consistently with `strconv.Atoi`

**Before:**
```go
var totalShares int
fmt.Scanf("%d", &totalShares)
reader.ReadString('\n')
```

**After:**
```go
totalSharesStr, _ := reader.ReadString('\n')
totalSharesStr = strings.TrimSpace(totalSharesStr)
totalShares, err := strconv.Atoi(totalSharesStr)
if err != nil {
    log.Fatalf("Invalid number of participants: %v", err)
}
```

## Testing Recommendations

### For Single-Key Wallets

1. **Always use Option 4 (Auto-fetch UTXOs)**
   - Eliminates manual entry errors
   - Ensures correct UTXO amounts
   - Shows confirmation status

2. **Verify on Testnet First**
   - Test with small amounts
   - Verify transaction broadcasts successfully
   - Check confirmation on block explorer

3. **Common Mistakes to Avoid**
   - ❌ Using wrong UTXO amount
   - ❌ Using wrong private key
   - ❌ Spending unconfirmed UTXOs
   - ❌ Spending already-spent UTXOs

### For MPC Wallets

1. **Test Key Generation**
   ```bash
   go run *.go
   # Select option 5
   # Enter: 3 participants, 2 threshold
   # Verify 3 JSON files created
   ```

2. **Verify Key Shares**
   ```bash
   cat mpc_share_1.json
   # Check all fields are present
   # Verify address matches across all shares
   ```

3. **Test Signing**
   - Fund the MPC address
   - Wait for confirmation
   - Use option 6 with 2 key shares
   - Verify transaction broadcasts

## Signature Verification Checklist

Before broadcasting a transaction, verify:

- [ ] Using correct private key for the address
- [ ] UTXO amount is exact (use auto-fetch)
- [ ] UTXO is confirmed on blockchain
- [ ] UTXO hasn't been spent already
- [ ] Recipient address is valid
- [ ] Fee is reasonable (not too high or too low)
- [ ] Change output created if needed

## How Taproot Signatures Work

### Key-Path Spending (What We Use)

```
1. Create transaction with inputs and outputs
2. Calculate signature hash (sighash):
   - Includes all transaction data
   - Includes UTXO amount (critical!)
   - Includes UTXO scriptPubKey
3. Sign sighash with private key (Schnorr)
4. Attach 64-byte signature to witness
5. Broadcast transaction
```

### Why UTXO Amount Matters

The signature hash includes the UTXO value to prevent:
- Fee manipulation attacks
- Amount substitution attacks

**If the amount is wrong:**
```
Correct amount: 50000 sats
Wrong amount:   49000 sats
→ Different sighash
→ Different signature
→ Signature verification fails
→ "Invalid Schnorr signature" error
```

### Signature Format

**Taproot Key-Path Spend:**
```
Witness: [64-byte Schnorr signature]
```

**NOT:**
```
Witness: [64-byte signature + 1-byte sighash type]  ❌
```

For Taproot with `SigHashDefault`, we don't append the sighash byte.

## Debugging Tips

### Enable Verbose Output

Add debug prints to see what's happening:

```go
fmt.Printf("UTXO Amount: %d\n", utxoAmount)
fmt.Printf("PkScript: %x\n", pkScript)
fmt.Printf("SigHash: %x\n", sigHash)
fmt.Printf("Signature: %x\n", signature.Serialize())
```

### Verify Transaction Structure

```bash
# Decode transaction hex
bitcoin-cli -testnet decoderawtransaction "YOUR_TX_HEX"
```

### Check UTXO on Block Explorer

1. Go to https://mempool.space/testnet
2. Search for your address
3. Verify UTXO exists and amount
4. Check if already spent

## Future Improvements

### Potential Enhancements

1. **Better Error Messages**
   - Show which field is incorrect
   - Suggest fixes automatically

2. **Transaction Validation**
   - Verify signature before broadcasting
   - Check fee reasonableness
   - Warn about dust outputs

3. **UTXO Management**
   - Track spent UTXOs
   - Prevent double-spending attempts
   - Suggest optimal UTXO selection

4. **Testing Framework**
   - Unit tests for signing
   - Integration tests with testnet
   - Signature verification tests

## References

- [BIP-340: Schnorr Signatures](https://github.com/bitcoin/bips/blob/master/bip-0340.mediawiki)
- [BIP-341: Taproot](https://github.com/bitcoin/bips/blob/master/bip-0341.mediawiki)
- [BIP-342: Validation of Taproot Scripts](https://github.com/bitcoin/bips/blob/master/bip-0342.mediawiki)

## Summary

The main fixes ensure:
1. ✅ Consistent prevOutputFetcher usage
2. ✅ Correct UTXO amounts with auto-fetch
3. ✅ Proper MPC key generation
4. ✅ Reliable input reading
5. ✅ Better documentation and troubleshooting

**Recommendation**: Always use Option 4 (Auto-fetch UTXOs) to avoid manual entry errors and ensure correct signature generation.
