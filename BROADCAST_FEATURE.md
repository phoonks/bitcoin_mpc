# Built-in Transaction Broadcasting

## New Feature: Option 7

The wallet now includes built-in transaction broadcasting! No need to manually copy-paste to external websites.

## How to Use

### Step 1: Create a Transaction

Use any of the transaction creation options:
- Option 4: Send Transaction (Auto-fetch UTXOs)
- Option 6: Send Transaction with MPC Wallet

The program will output a signed transaction hex.

### Step 2: Broadcast the Transaction

```bash
go run *.go
# Select option 7
# Paste the transaction hex
# Press Enter
```

The program will:
1. Validate the transaction format
2. Broadcast to Blockstream Esplora API
3. Show you the transaction ID
4. Provide a link to view on mempool.space

## Example Usage

```
=== Bitcoin Taproot Wallet POC ===

📱 Single-Key Wallets:
1. Generate New Taproot Wallet (tb1p...)
2. Generate New SegWit Wallet (tb1q...)
3. Send Transaction (Manual UTXO)
4. Send Transaction (Auto-fetch UTXOs)

🔐 MPC/Multi-Sig Wallets:
5. Generate MPC Taproot Wallet (Threshold Signatures)
6. Send Transaction with MPC Wallet

📡 Broadcast:
7. Broadcast Transaction to Network

Select option (1-7): 7

=== Broadcast Transaction ===
This will broadcast your signed transaction to the Bitcoin testnet network.

Enter transaction hex: 01000000000101c2eb0f8b84be07e0443dfbbd54002f8dcbc849338304c235fd2b6826e065008d0000000000ffffffff0288130000000000002251202bd185efd4e53cfd5807289044b09a12164f3f0ace4417fd4fbb5d3efaff970dcd6005000000000022512061e4c3fd0a49b0a408c4b840e1b67708fec1dad9ccf8c3b23c99e89b3d76616e0140695828407659d7ec66bb887d08cc414d5c6ee8a05b4545cb65cf5e37e509b2324eb79d226dc379680655b3399c1e2a266ff1e4c82fb35eea85edf4ffa33ba3fa00000000

Transaction length: 222 bytes

Broadcasting to Blockstream Esplora API...

✅ Transaction Broadcast Successfully!

Transaction ID: 0aeb52c65a3a27fc6450948a4f2eee2d964a78d3d5ec8dd70b4ebc3108dc5c62

View transaction at:
  https://mempool.space/testnet/tx/0aeb52c65a3a27fc6450948a4f2eee2d964a78d3d5ec8dd70b4ebc3108dc5c62

⏳ Waiting for confirmation (usually 10-60 minutes on testnet)...
```

## Benefits

### Before (Manual Broadcasting)

1. Create transaction in program
2. Copy transaction hex
3. Open browser
4. Go to mempool.space/testnet/tx/push
5. Paste transaction hex
6. Click broadcast
7. Copy transaction ID
8. Go back to mempool.space to view

**Total: 8 steps**

### After (Built-in Broadcasting)

1. Create transaction in program
2. Select option 7
3. Paste transaction hex
4. Done! Transaction ID and link provided

**Total: 4 steps**

## Error Handling

The broadcast function provides helpful error messages:

### Invalid Signature
```
❌ Broadcast failed: mandatory-script-verify-flag-failed (Invalid Schnorr signature)

Possible reasons:
  - Invalid signature
  - UTXO already spent
  - Insufficient fee
  - Invalid transaction format

You can try broadcasting manually at:
  https://mempool.space/testnet/tx/push
```

### UTXO Already Spent
```
❌ Broadcast failed: bad-txns-inputs-missingorspent

Possible reasons:
  - Invalid signature
  - UTXO already spent  ← This one!
  - Insufficient fee
  - Invalid transaction format
```

### Network Error
```
❌ Broadcast failed: network error: connection timeout

You can try broadcasting manually at:
  https://mempool.space/testnet/tx/push
```

## Technical Details

### API Endpoint

The broadcast function uses Blockstream's Esplora API:

```
POST https://blockstream.info/testnet/api/tx
Content-Type: text/plain
Body: <transaction_hex>
```

### Response

**Success (HTTP 200):**
```
Response body: <transaction_id>
```

**Error (HTTP 400/500):**
```json
{
  "message": "Error description"
}
```

### Implementation

```go
func broadcastToBlockstream(txHex string) (string, error) {
    url := "https://blockstream.info/testnet/api/tx"
    
    resp, err := http.Post(url, "text/plain", strings.NewReader(txHex))
    if err != nil {
        return "", fmt.Errorf("network error: %v", err)
    }
    defer resp.Body.Close()
    
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return "", fmt.Errorf("failed to read response: %v", err)
    }
    
    if resp.StatusCode != http.StatusOK {
        return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
    }
    
    return string(body), nil
}
```

## Complete Workflow

### Single-Key Transaction

```bash
# Step 1: Create transaction
go run *.go
# Select: 4
# Enter: Private key
# Enter: Recipient, amount, fee
# Copy: Transaction hex

# Step 2: Broadcast
go run *.go
# Select: 7
# Paste: Transaction hex
# Result: Transaction ID and link
```

### MPC Transaction

```bash
# Step 1: Create transaction
go run *.go
# Select: 6
# Load: Key shares
# Enter: Recipient, amount, fee
# Copy: Transaction hex

# Step 2: Broadcast
go run *.go
# Select: 7
# Paste: Transaction hex
# Result: Transaction ID and link
```

## Fallback Options

If the built-in broadcast fails, you can still use:

1. **Mempool.space** (Recommended)
   - https://mempool.space/testnet/tx/push
   - User-friendly interface
   - Shows detailed error messages

2. **Blockstream Explorer**
   - https://blockstream.info/testnet/tx/push
   - Official Blockstream service

3. **Bitcoin Core RPC**
   ```bash
   bitcoin-cli -testnet sendrawtransaction <tx_hex>
   ```

## Troubleshooting

### "Transaction length: 0 bytes"
**Problem**: Empty transaction hex
**Solution**: Make sure you copied the complete hex string

### "HTTP 400: Bad Request"
**Problem**: Invalid transaction format
**Solution**: Verify the transaction hex is correct

### "Network error: connection timeout"
**Problem**: Cannot reach API
**Solution**: Check internet connection, try again later

### "Invalid Schnorr signature"
**Problem**: Signature doesn't match
**Solution**: Recreate transaction with correct private key

## Security Notes

### What Gets Sent

When you broadcast:
- ✅ Signed transaction (public data)
- ✅ Transaction ID (public)
- ❌ Private key (NEVER sent)
- ❌ Personal information (NEVER sent)

### Privacy

Broadcasting reveals:
- Transaction inputs (UTXOs being spent)
- Transaction outputs (recipients and amounts)
- Your IP address (to the API server)

This is the same information revealed when broadcasting manually.

### Safety

The broadcast function:
- ✅ Only sends the transaction hex
- ✅ Uses HTTPS (encrypted connection)
- ✅ Doesn't store any data
- ✅ Doesn't require authentication

## Future Enhancements

Potential improvements:

1. **Multiple API Support**
   - Try multiple APIs if one fails
   - Fallback to different services

2. **Transaction Validation**
   - Verify signature before broadcasting
   - Check fee reasonableness
   - Warn about potential issues

3. **Confirmation Tracking**
   - Monitor transaction status
   - Notify when confirmed
   - Show confirmation count

4. **Batch Broadcasting**
   - Broadcast multiple transactions
   - Queue management
   - Retry failed broadcasts

## Summary

The built-in broadcast feature:

✅ **Convenient**: Broadcast directly from the program
✅ **Fast**: No need to open browser
✅ **Reliable**: Uses Blockstream's API
✅ **Informative**: Shows transaction ID and link
✅ **Safe**: Only sends public transaction data

Now you can create AND broadcast transactions all from one program! 🚀
