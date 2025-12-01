# How to Create the Correct Transaction

## Your Current Transaction (Invalid)

```
Input:  8d0065e0...febc2:0 (359,461 sats)
Output 0: 5,000 sats → tb1p90gc0hk5u57l6kq89y5ygv96zgt57lcq4ezq0l6ahd0a7lhlj7xsxqwz0d
Output 1: 352,461 sats → tb1pv8jv8lg2fxc2gzxyhpqwrdnhprlvrkkeenuv8v3un85fk0tkv9hqvssvmu (change)
Fee: 2,000 sats

Status: ❌ Invalid Schnorr signature
Reason: Signature calculated with wrong UTXO amount
```

## Why It Failed

The transaction structure is **correct**, but the **signature is invalid** because:

1. You used Option 3 (Manual UTXO)
2. Program assumed UTXO = 5000 + 2000 = 7,000 sats
3. Actual UTXO = 359,461 sats
4. Signature calculated with 7,000 sats ❌
5. Bitcoin network verifies with 359,461 sats ❌
6. Mismatch = Invalid signature

## Solution: Use Option 4

### Step-by-Step Instructions

#### Step 1: Run the Program

```bash
go run *.go
```

#### Step 2: Select Option 4

```
Select option (1-6): 4
```

#### Step 3: Enter Your Private Key

```
Enter your Private Key (WIF): [YOUR_PRIVATE_KEY_HERE]
```

**Note**: This should be the private key for address:
```
tb1pv8jv8lg2fxc2gzxyhpqwrdnhprlvrkkeenuv8v3un85fk0tkv9hqvssvmu
```

#### Step 4: Program Fetches UTXOs

```
Your Taproot Address: tb1pv8jv8lg2fxc2gzxyhpqwrdnhprlvrkkeenuv8v3un85fk0tkv9hqvssvmu
Fetching UTXOs from Blockstream Esplora API...

✅ Found 1 UTXO(s):
1. TxID: 8d0065e026682bfd35c204833349c8cb8d2f0054bdfb3d44e007be848b0febc2, Vout: 0, Amount: 359461 sats (Confirmed)

Total Balance: 359461 satoshis (0.00359461 BTC)
Confirmed Balance: 359461 satoshis (0.00359461 BTC)
```

#### Step 5: Enter Transaction Details

```
Enter recipient address: tb1p90gc0hk5u57l6kq89y5ygv96zgt57lcq4ezq0l6ahd0a7lhlj7xsxqwz0d
Enter amount to send (in satoshis): 5000
Enter fee amount (in satoshis, e.g., 2000): 2000
```

#### Step 6: Automatic UTXO Selection

```
🔍 Automatically selecting best UTXO...
✅ Selected UTXO: 8d0065e026682bfd:0 (359461 sats, Confirmed)

Change output: 352461 satoshis back to your address
```

#### Step 7: Transaction Signed

```
✅ Transaction Signed Successfully!

Input: 8d0065e026682bfd35c204833349c8cb8d2f0054bdfb3d44e007be848b0febc2:0 (359461 sats)
Output to recipient: 5000 sats
Change output: 352461 sats
Fee: 2000 sats

Signed Transaction Hex:
[NEW_VALID_TRANSACTION_HEX]
```

#### Step 8: Broadcast

1. Copy the new transaction hex
2. Go to: https://mempool.space/testnet/tx/push
3. Paste and broadcast
4. Success! ✅

## What's Different?

### Old Transaction (Invalid)
```
Signature calculated with: 7,000 sats ❌
Actual UTXO value: 359,461 sats
Result: Signature mismatch → Invalid
```

### New Transaction (Valid)
```
Signature calculated with: 359,461 sats ✅
Actual UTXO value: 359,461 sats
Result: Signature matches → Valid
```

## Quick Command

```bash
# Build and run
go build -o taproot-wallet .
./taproot-wallet

# Or run directly
go run *.go

# Select: 4
# Enter: Your private key
# Enter: tb1p90gc0hk5u57l6kq89y5ygv96zgt57lcq4ezq0l6ahd0a7lhlj7xsxqwz0d
# Enter: 5000
# Enter: 2000
# Copy and broadcast the new hex
```

## Verification Checklist

Before broadcasting, verify:

- [ ] Used Option 4 (Auto-fetch UTXOs)
- [ ] Program showed: "359461 sats"
- [ ] Change output: 352461 sats
- [ ] Fee: 2000 sats
- [ ] Total outputs: 357461 sats (5000 + 352461)
- [ ] Signature is 64 bytes
- [ ] Transaction hex is different from the old one

## Expected Result

```
Transaction ID: [NEW_TXID]
Status: ✅ Confirmed
Confirmations: 1, 2, 3...

Recipient receives: 5,000 sats
You keep (change): 352,461 sats
Fee paid: 2,000 sats
```

## Common Questions

### Q: Can I reuse the old transaction?
**A**: No, the signature is invalid and cannot be fixed. You must create a new transaction.

### Q: Will I lose my Bitcoin?
**A**: No, the UTXO is still unspent. Just create a new transaction with the correct signature.

### Q: Why not just fix the signature?
**A**: The signature is cryptographically bound to the transaction data. Changing the UTXO amount requires recalculating the entire signature.

### Q: How do I know the new transaction is correct?
**A**: Option 4 automatically uses the correct UTXO amount from the blockchain, ensuring the signature is valid.

### Q: What if I don't have the private key?
**A**: You need the private key to sign any transaction. If you don't have it, you cannot spend the UTXO.

## Troubleshooting

### Error: "No UTXOs found"
- Check that the address is correct
- Verify UTXO hasn't been spent
- Wait for confirmation if recently funded

### Error: "Failed to decode WIF"
- Check private key format
- Ensure it's for testnet (starts with 'c')
- Verify no extra spaces or characters

### Error: "Insufficient funds"
- Check amounts: send + fee ≤ UTXO value
- Reduce send amount or fee

## Summary

1. ❌ Old transaction: Invalid signature (wrong UTXO amount)
2. ✅ New transaction: Valid signature (correct UTXO amount)
3. 🔧 Solution: Use Option 4 (Auto-fetch UTXOs)
4. 📝 Same amounts: 5000 send, 2000 fee, 352461 change
5. ✨ Result: Transaction broadcasts successfully

## Need Help?

If you still have issues:
1. Check [WHY_SIGNATURE_FAILS.md](WHY_SIGNATURE_FAILS.md)
2. Use the helper script: `./create_transaction.sh <txid> <vout>`
3. Verify UTXO on: https://mempool.space/testnet

Good luck! 🚀
