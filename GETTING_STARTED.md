# Getting Started with Bitcoin Taproot Wallet POC

## Installation

### Prerequisites
- Go 1.18 or later
- Internet connection (for API calls)

### Setup

```bash
# Clone the repository
git clone <repository-url>
cd bitcoin_mpc

# Install dependencies
go mod tidy

# Build the application
go build -o taproot-wallet .

# Run
./taproot-wallet
```

## Quick Start Guide

### Option 1: Traditional Single-Key Wallet

**Best for:** Personal use, testing, learning

```bash
./taproot-wallet
# Select option 1: Generate New Taproot Wallet

# Output:
# Private Key (WIF): cPp52snj8aUzCDgSiQ63RN36QpuaZmSxEGsQnxbbcSGCyQAf3uXZ
# Taproot Address: tb1pv8jv8lg2fxc2gzxyhpqwrdnhprlvrkkeenuv8v3un85fk0tkv9hqvssvmu

# ⚠️ Save your private key securely!
```

**Fund and Send:**
1. Fund address using testnet faucet
2. Wait for confirmation
3. Use option 4 (Auto-fetch UTXOs) to send transaction
4. Use option 7 to broadcast

### Option 2: MPC Threshold Wallet

**Best for:** Shared custody, enhanced security, institutional use

```bash
./taproot-wallet
# Select option 5: Generate MPC Wallet

# Enter: 3 participants, 2 threshold

# Output:
# mpc_share_1.json - Participant 1's share
# mpc_share_2.json - Participant 2's share
# mpc_share_3.json - Participant 3's share
# Taproot Address: tb1p...

# ⚠️ Distribute each share to corresponding participant!
# ⚠️ No one has the complete private key!
```

**Fund and Send:**
1. Fund address using testnet faucet
2. Wait for confirmation
3. Use option 6 with 2 key shares to send transaction
4. Use option 7 to broadcast

## Menu Options Explained

### 📱 Single-Key Wallets

**Option 1: Generate New Taproot Wallet**
- Creates a new P2TR address
- Outputs private key in WIF format
- Use for personal wallets

**Option 2: Generate New SegWit Wallet**
- Creates a new P2WPKH address (tb1q...)
- Legacy SegWit format
- Use for compatibility

**Option 3: Send Transaction (Manual UTXO)**
- ⚠️ Has known bug - NOT RECOMMENDED
- Manually enter UTXO details
- Use option 4 instead

**Option 4: Send Transaction (Auto-fetch UTXOs)**
- ✅ RECOMMENDED for single-key wallets
- Automatically fetches UTXOs from API
- Smart UTXO selection
- Automatic change handling

### 🔐 MPC Wallets

**Option 5: Generate MPC Wallet**
- Creates threshold wallet (M-of-N)
- No complete private key exists
- Outputs key share files for each participant

**Option 6: Send Transaction with MPC**
- ✅ RECOMMENDED for MPC wallets
- Load threshold number of key shares
- Automatic UTXO fetching
- Multi-round signing protocol

### 📡 Broadcast

**Option 7: Broadcast Transaction**
- Broadcasts signed transaction to network
- Uses Blockstream Esplora API
- Shows transaction ID on success

## Common Workflows

### Workflow 1: Personal Wallet (Single-Key)

```
1. Generate wallet (Option 1)
   ↓
2. Save private key securely
   ↓
3. Fund address (testnet faucet)
   ↓
4. Wait for confirmation
   ↓
5. Send transaction (Option 4)
   ↓
6. Broadcast (Option 7)
   ↓
7. Verify on block explorer
```

### Workflow 2: Shared Wallet (MPC 2-of-3)

```
1. Generate MPC wallet (Option 5)
   - Enter: 3 participants, 2 threshold
   ↓
2. Distribute key shares
   - mpc_share_1.json → Alice
   - mpc_share_2.json → Bob
   - mpc_share_3.json → Charlie
   ↓
3. Fund address (testnet faucet)
   ↓
4. Wait for confirmation
   ↓
5. Alice + Bob sign transaction (Option 6)
   - Load: mpc_share_1.json, mpc_share_2.json
   - Charlie not needed (threshold = 2)
   ↓
6. Broadcast (Option 7)
   ↓
7. Verify on block explorer
```

## Testnet Resources

### Faucets (Get Free Testnet Bitcoin)
- https://bitcoinfaucet.uo1.net/
- https://testnet-faucet.mempool.co/
- https://coinfaucet.eu/en/btc-testnet/

### Block Explorers
- https://mempool.space/testnet
- https://blockstream.info/testnet/

### Transaction Broadcasting
- https://mempool.space/testnet/tx/push
- Or use option 7 in the application

## Understanding Your Wallet

### Single-Key Wallet Files

**Private Key (WIF):**
```
cPp52snj8aUzCDgSiQ63RN36QpuaZmSxEGsQnxbbcSGCyQAf3uXZ
```
- This IS the complete private key
- Anyone with this can spend your funds
- Keep it secret and secure!

**Taproot Address:**
```
tb1pv8jv8lg2fxc2gzxyhpqwrdnhprlvrkkeenuv8v3un85fk0tkv9hqvssvmu
```
- Share this to receive funds
- Derived from your public key
- Safe to share publicly

### MPC Wallet Files

**Key Share File (mpc_share_1.json):**
```json
{
  "participant_id": 1,
  "threshold": 2,
  "total_shares": 3,
  "secret_share": "a1b2c3...",
  "public_key": "02abc123...",
  "address": "tb1p...",
  "share_pub_keys": [...]
}
```

**Important:**
- `secret_share` - This participant's share (NOT complete key!)
- `public_key` - Aggregated public key (same for all)
- `address` - Taproot address (same for all)
- Each participant has different `secret_share`
- No one has the complete private key!

## Security Best Practices

### For Single-Key Wallets

✅ **DO:**
- Store private key in encrypted storage
- Keep multiple backups in different locations
- Never share your private key
- Test with small amounts first

❌ **DON'T:**
- Store private key in plain text
- Email or message your private key
- Use the same key for mainnet and testnet
- Store large amounts without proper security

### For MPC Wallets

✅ **DO:**
- Store each key share on different devices
- Distribute shares to different participants
- Keep shares in different geographic locations
- Test the signing process before funding
- Keep backups of all shares

❌ **DON'T:**
- Store all shares in one location
- Give multiple shares to one person
- Use threshold = 1 (defeats the purpose)
- Mix shares from different wallets
- Forget which share belongs to which participant

## Troubleshooting

### "No UTXOs found"
**Problem:** Address has no funds
**Solution:** Fund the address using a testnet faucet and wait for confirmation

### "Invalid Schnorr signature" (Option 3)
**Problem:** Option 3 has a bug with UTXO amount calculation
**Solution:** Use option 4 (Auto-fetch) instead

### "Insufficient signers" (MPC)
**Problem:** Not enough key shares loaded
**Solution:** Load at least threshold number of shares (e.g., 2 for 2-of-3)

### "Key shares are from different wallets" (MPC)
**Problem:** Mixing shares from different wallet generations
**Solution:** Use shares from the same wallet generation (same `public_key`)

### "Transaction broadcast failed"
**Problem:** Various reasons (invalid signature, UTXO spent, low fee)
**Solution:** 
- Verify UTXO is confirmed
- Check fee is sufficient (2000+ sats)
- Try broadcasting manually at mempool.space

## Learning Path

### Beginner
1. Read [README.md](README.md) - Project overview
2. Generate single-key wallet (Option 1)
3. Fund and send transaction (Option 4)
4. Understand basic Bitcoin transactions

### Intermediate
1. Read [POC.md](POC.md) - Complete documentation
2. Generate MPC wallet (Option 5)
3. Understand threshold signatures
4. Send MPC transaction (Option 6)

### Advanced
1. Read [MPC_vs_TRADITIONAL.md](MPC_vs_TRADITIONAL.md) - Technical comparison
2. Read [IMPLEMENTATION_SUMMARY.md](IMPLEMENTATION_SUMMARY.md) - Implementation details
3. Study the code in `mpc.go`
4. Understand the 4-round signing protocol

## Next Steps

After completing this guide:

1. **Experiment:** Try different threshold configurations (2-of-3, 3-of-5, etc.)
2. **Learn:** Read the technical documentation to understand how it works
3. **Contribute:** Suggest improvements or report issues
4. **Build:** Use this as a foundation for your own projects

## Support

- **Documentation:** See [POC.md](POC.md) for complete documentation
- **Examples:** See [MPC_EXAMPLE.md](MPC_EXAMPLE.md) for step-by-step walkthrough
- **Quick Reference:** See [MPC_QUICK_START.md](MPC_QUICK_START.md) for commands

## Disclaimer

⚠️ **This is a proof-of-concept for educational purposes.**

- Use only on Bitcoin testnet
- Do not use for real Bitcoin (mainnet)
- Not audited for production use
- Test thoroughly before any real-world use

## Happy Learning! 🚀

You now have a working Bitcoin Taproot wallet with MPC support. Experiment, learn, and understand how threshold cryptography works in practice!
