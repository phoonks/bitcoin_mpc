# Quick Start Guide

## Installation

```bash
# Clone or download the project
cd bitcoin_mpc

# Install dependencies
go mod tidy

# Build the program
go build -o taproot-wallet .
```

## Running the Program

**Important**: Use one of these commands to run:

```bash
# Option 1: Run all Go files (recommended for development)
go run *.go

# Option 2: Build and run (recommended for production)
go build -o taproot-wallet .
./taproot-wallet

# Option 3: Run as package
go run .
```

**Don't use**: `go run main.go` (this will cause "undefined" errors)

## Quick Examples

### 1. Generate a Single-Key Taproot Wallet

```bash
./taproot-wallet
# Select option 1
# Save the private key and address
```

### 2. Generate an MPC Wallet (2-of-3)

```bash
./taproot-wallet
# Select option 5
# Enter: 3 (participants)
# Enter: 2 (threshold)
# Files created: mpc_share_1.json, mpc_share_2.json, mpc_share_3.json
```

### 3. Send Transaction (Auto-fetch UTXOs)

```bash
./taproot-wallet
# Select option 4
# Enter your private key (WIF)
# Program automatically fetches UTXOs
# Select UTXO, enter recipient and amount
# Copy transaction hex and broadcast
```

### 4. Send Transaction with MPC

```bash
./taproot-wallet
# Select option 6
# Enter: 2 (number of signers)
# Load: mpc_share_1.json
# Load: mpc_share_2.json
# Program automatically fetches UTXOs
# Select UTXO, enter recipient and amount
# Copy transaction hex and broadcast
```

## Funding Your Wallet

### Testnet Faucets

1. Go to a testnet faucet:
   - https://bitcoinfaucet.uo1.net/
   - https://testnet-faucet.mempool.co/

2. Enter your Taproot address (starts with `tb1p`)

3. Wait for confirmation (usually 10-60 minutes)

4. Verify on block explorer:
   - https://mempool.space/testnet

## Broadcasting Transactions

1. Copy the "Signed Transaction Hex" from the program output

2. Go to: https://mempool.space/testnet/tx/push

3. Paste the hex and click "Broadcast Transaction"

4. Save the transaction ID for tracking

## File Structure

```
bitcoin_mpc/
├── main.go                      # Main program
├── mpc_wallet.go               # MPC wallet implementation
├── go.mod                      # Go dependencies
├── go.sum                      # Dependency checksums
├── README.md                   # Project overview
├── POC.md                      # Complete guide
├── QUICKSTART.md              # This file
├── MPC_BEST_PRACTICES.md      # Security guide
├── MPC_QUICK_REFERENCE.md     # Quick reference
├── MPC_ARCHITECTURE.md        # Architecture diagrams
├── COMPARISON.md              # Wallet comparison
└── CHANGELOG.md               # Version history
```

## Common Issues

### Error: "undefined: generateMPCWallet"

**Problem**: Running `go run main.go` instead of `go run *.go`

**Solution**:
```bash
# Use one of these instead:
go run *.go
# or
go build -o taproot-wallet . && ./taproot-wallet
```

### Error: "cannot find package"

**Problem**: Missing dependencies

**Solution**:
```bash
go mod tidy
```

### Error: "No UTXOs found"

**Problem**: Address not funded or transaction not confirmed

**Solution**:
1. Verify address on block explorer
2. Wait for confirmation (10-60 minutes on testnet)
3. Try a different faucet

### Error: "Invalid Schnorr signature" when broadcasting

**Problem**: Signature verification failed

**Root Cause**: You used Option 3 (Manual UTXO) and the program calculated the wrong UTXO amount!

**Why This Happens**:
When you use Option 3, you enter:
- Send amount: 5000 sats
- Fee: 2000 sats

The program **incorrectly assumes** your UTXO has: 5000 + 2000 = 7000 sats

But your actual UTXO might have 359,461 sats!

The signature is calculated with the wrong amount, causing it to fail.

**Solution - Use Option 4 (Auto-fetch UTXOs)**:
```bash
go run *.go
# Select Option 4 (NOT Option 3!)
# Enter your private key
# Program automatically fetches correct UTXO amount
# Select the UTXO
# Enter send amount and fee
# Signature will be correct!
```

**Why Option 4 Works**:
- ✅ Fetches actual UTXO amount from blockchain (e.g., 359,461 sats)
- ✅ Calculates signature with correct amount
- ✅ Creates proper change output
- ✅ Transaction broadcasts successfully

**Helper Script**:
```bash
./create_transaction.sh <txid> <vout>
# Shows you the correct UTXO amount
# Reminds you to use Option 4
```

### Error: "Insufficient signers"

**Problem**: Not enough key shares loaded for MPC wallet

**Solution**:
- Load at least threshold number of shares
- For 2-of-3, load at least 2 shares

## Menu Options

```
📱 Single-Key Wallets:
1. Generate New Taproot Wallet (tb1p...)
2. Generate New SegWit Wallet (tb1q...)
3. Send Transaction (Manual UTXO)
4. Send Transaction (Auto-fetch UTXOs)

🔐 MPC/Multi-Sig Wallets:
5. Generate MPC Taproot Wallet (Threshold Signatures)
6. Send Transaction with MPC Wallet
```

## Typical Workflow

### For Single-Key Wallet:

1. **Generate wallet** (Option 1)
   ```
   Private Key: cXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX
   Address: tb1pXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX
   ```

2. **Fund address** using testnet faucet

3. **Wait for confirmation** (check on mempool.space/testnet)

4. **Send transaction** (Option 4)
   - Enter private key
   - Enter recipient, amount, and fee
   - Program automatically selects best UTXO
   - Broadcast transaction hex

### For MPC Wallet:

1. **Generate MPC wallet** (Option 5)
   ```
   Participants: 3
   Threshold: 2
   Output: mpc_share_1.json, mpc_share_2.json, mpc_share_3.json
   Address: tb1pXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX
   ```

2. **Distribute shares** securely to participants

3. **Fund MPC address** using testnet faucet

4. **Wait for confirmation**

5. **Send transaction** (Option 6)
   - Load 2 key share files (meets threshold)
   - Enter recipient, amount, and fee
   - Program automatically selects best UTXO
   - Broadcast transaction hex

## Security Reminders

### For Single-Key Wallets:
- ✅ Save private key securely
- ✅ Never share private key
- ✅ Use hardware wallet for large amounts
- ✅ Test on testnet first

### For MPC Wallets:
- ✅ Store shares in different locations
- ✅ Encrypt key share files
- ✅ Use HSM for production
- ✅ Never store all shares together
- ✅ This is a POC - use proper MPC libraries for production

## Next Steps

1. **Read the documentation**:
   - [POC.md](POC.md) - Complete implementation guide
   - [MPC_BEST_PRACTICES.md](MPC_BEST_PRACTICES.md) - Security guide

2. **Test on testnet**:
   - Generate wallets
   - Fund with small amounts
   - Practice sending transactions

3. **For production**:
   - Use proper MPC/TSS libraries
   - Implement HSM storage
   - Conduct security audit
   - Follow best practices

## Support

- Check [POC.md](POC.md) for detailed instructions
- See [MPC_QUICK_REFERENCE.md](MPC_QUICK_REFERENCE.md) for troubleshooting
- Review [COMPARISON.md](COMPARISON.md) to choose wallet type

## Disclaimer

⚠️ **Educational POC Only**

This is a Proof-of-Concept for educational purposes. Do NOT use in production without:
- Professional security audit
- Proper MPC/TSS library implementation
- HSM integration
- Comprehensive testing
- Security hardening

Use at your own risk. No warranty provided.
