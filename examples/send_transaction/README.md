# Send Bitcoin Transaction with Ordinals Protection

This example demonstrates how to create and send Bitcoin transactions while protecting Ordinals inscriptions.

## Features

✅ **Ordinals Protection** - Automatically excludes inscribed UTXOs from selection  
✅ **Coin Selection** - Smart UTXO selection with multiple strategies  
✅ **Fee Estimation** - Accurate fee calculation based on transaction size  
✅ **Change Handling** - Automatic change output creation  
✅ **Testnet & Mainnet** - Auto-detects network from address  
✅ **Unsigned/Signed** - Can create unsigned or signed transactions  

## Usage

### Build

```bash
go build -o send_tx examples/send_transaction/main.go
```

### Create Unsigned Transaction

```bash
./send_tx <from-address> <to-address> <amount-sats> <fee-rate>
```

**Example:**
```bash
./send_tx tb1pv8jv8lg2fxc2gzxyhpqwrdnhprlvrkkeenuv8v3un85fk0tkv9hqvssvmu \
          tb1qw508d6qejxtdg4y5r3zarvary0c5xw7kxpjzsx \
          10000 \
          1.5
```

### Create and Sign Transaction

```bash
./send_tx <from-address> <to-address> <amount-sats> <fee-rate> <private-key-hex>
```

**Example:**
```bash
./send_tx tb1p... tb1q... 10000 1.5 your_private_key_in_hex
```

## Parameters

| Parameter | Description | Example |
|-----------|-------------|---------|
| `from-address` | Your Bitcoin address (source) | `tb1p...` |
| `to-address` | Recipient address | `tb1q...` |
| `amount-sats` | Amount in satoshis | `10000` |
| `fee-rate` | Fee rate in sat/vbyte | `1.5` |
| `private-key` | (Optional) Private key hex | `abc123...` |

## Output Example

```
🔧 Using TESTNET configuration

═══════════════════════════════════════════
📤 Bitcoin Transaction Builder
═══════════════════════════════════════════
From:      tb1pv8jv8lg2fxc2gzxyhpqwrdnhprlvrkkeenuv8v3un85fk0tkv9hqvssvmu
To:        tb1qw508d6qejxtdg4y5r3zarvary0c5xw7kxpjzsx
Amount:    10000 sats (0.00010000 BTC)
Fee Rate:  1.50 sat/vbyte
═══════════════════════════════════════════

📡 Step 1: Fetching UTXOs...
✓ Found 4 UTXOs
  Total value: 328654 sats (0.00328654 BTC)
  Safe UTXOs: 4

🎯 Step 2: Selecting coins...
✓ Selected 1 UTXO(s)
  1. 4ea464f3017342... - 243461 sats
  Estimated fee: 226 sats
  Change: 233235 sats

🔨 Step 3: Building transaction...
✓ Added change output: 233235 sats
✓ Transaction built with 1 input(s) and 2 output(s)

⚠️  Step 4: Skipping signing (no private key provided)

📦 Step 5: Serializing transaction...
✓ Transaction serialized (85 bytes)

═══════════════════════════════════════════
✅ Transaction Ready
═══════════════════════════════════════════
Transaction ID: abc123...

Raw Transaction (hex):
0200000001...

⚠️  Transaction is UNSIGNED
To sign and broadcast, run again with your private key
═══════════════════════════════════════════
💾 Transaction saved to: tx_abc123.hex
```

## How It Works

### Step 1: Fetch UTXOs

Connects to Electrum server and Ordinals Indexer to fetch all UTXOs with inscription data.

### Step 2: Coin Selection

- Filters out inscribed UTXOs (protects Ordinals)
- Selects sufficient UTXOs to cover amount + fees
- Uses "Largest First" strategy by default

### Step 3: Build Transaction

- Creates transaction inputs from selected UTXOs
- Creates output to recipient
- Creates change output if needed (dust threshold: 546 sats)

### Step 4: Sign Transaction (Optional)

If private key is provided:
- Signs each input with the private key
- Creates witness data for SegWit transactions

### Step 5: Serialize

Converts transaction to hex format ready for broadcasting.

## Broadcasting

### Using Bitcoin Core

**Testnet:**
```bash
bitcoin-cli -testnet sendrawtransaction <tx-hex>
```

**Mainnet:**
```bash
bitcoin-cli sendrawtransaction <tx-hex>
```

### Using Blockstream API

**Testnet:**
```bash
curl -X POST https://blockstream.info/testnet/api/tx -d '<tx-hex>'
```

**Mainnet:**
```bash
curl -X POST https://blockstream.info/api/tx -d '<tx-hex>'
```

### Using Electrum

```bash
electrum broadcast <tx-hex>
```

## Ordinals Protection

The system automatically:

1. **Detects inscriptions** in UTXOs via Ordinals Indexer
2. **Marks inscribed UTXOs** as unsafe to spend
3. **Excludes them** from coin selection
4. **Protects valuable assets** from accidental spending

If an inscribed UTXO is detected:
```
⚠️  Inscribed UTXOs: 1 (will be protected)
```

## Fee Calculation

Fee is calculated based on transaction size:

```
vsize = (inputs × 148) + (outputs × 34) + 10
fee = vsize × fee_rate
```

**Example:**
- 1 input, 2 outputs: ~226 vbytes
- At 1.5 sat/vbyte: ~339 sats fee

## Change Handling

- **Change > 546 sats**: Creates change output
- **Change ≤ 546 sats**: Adds to fee (dust threshold)
- **Change = 0**: Perfect match, no change needed

## Security Notes

⚠️ **Private Key Safety:**
- Never share your private key
- Use hardware wallets for mainnet
- Test on testnet first

⚠️ **Inscription Protection:**
- System protects inscriptions automatically
- If indexer is unavailable, all UTXOs marked as safe
- Verify inscription status independently for valuable assets

⚠️ **Fee Rates:**
- Check current network fees before sending
- Testnet: 1-2 sat/vbyte usually sufficient
- Mainnet: Check mempool.space for current rates

## Troubleshooting

### "Insufficient funds"

- Check your address has enough balance
- Ensure fee rate isn't too high
- Verify UTXOs aren't all inscribed

### "Failed to connect to Electrum"

- Try a different Electrum server
- Check your internet connection
- Verify network (testnet vs mainnet)

### "Invalid address"

- Ensure addresses match the network
- Testnet addresses start with `tb1`, `tm`, or `tn`
- Mainnet addresses start with `bc1`, `1`, or `3`

## Examples

### Send 0.0001 BTC on Testnet

```bash
./send_tx tb1p... tb1q... 10000 1.5
```

### Send with Custom Fee Rate

```bash
./send_tx tb1p... tb1q... 50000 5.0
```

### Create Signed Transaction

```bash
./send_tx tb1p... tb1q... 10000 1.5 your_private_key_hex
```

## Next Steps

1. Test on testnet first
2. Verify transaction details before broadcasting
3. Save transaction hex for records
4. Monitor transaction confirmation
5. Keep transaction ID for tracking
