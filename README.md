# Bitcoin Taproot Wallet POC with MPC Support

A proof-of-concept Bitcoin wallet implementation in Go that supports both traditional single-key wallets and advanced Multi-Party Computation (MPC) threshold wallets for Taproot addresses.

## Features

### Single-Key Wallets
- ✅ Generate Taproot (P2TR) addresses
- ✅ Generate SegWit (P2WPKH) addresses
- ✅ Create and sign transactions
- ✅ Automatic UTXO fetching from Blockstream Esplora API
- ✅ Smart UTXO selection
- ✅ Automatic change output handling
- ✅ Transaction broadcasting

### MPC Wallets (Multi-Party Computation)
- 🔐 **No complete private key ever exists!**
- ✅ Distributed Key Generation (DKG)
- ✅ Threshold signatures (M-of-N)
- ✅ 4-round signing protocol
- ✅ Schnorr signatures for Taproot
- ✅ Same on-chain footprint as single-key
- ✅ Enterprise-grade security

## Quick Start

> 📖 **New to this project?** Start with [GETTING_STARTED.md](GETTING_STARTED.md) for a complete walkthrough!

### Installation

```bash
# Clone the repository
git clone <repository-url>
cd bitcoin_mpc

# Install dependencies
go mod tidy

# Build
go build -o taproot-wallet .
```

### Usage

```bash
./taproot-wallet
```

**Menu Options:**
1. Generate New Taproot Wallet (single-key)
2. Generate New SegWit Wallet (single-key)
3. Send Transaction (Manual UTXO)
4. Send Transaction (Auto-fetch UTXOs) - **Recommended**
5. Generate MPC Wallet (Threshold Signatures) - **No private key!**
6. Send Transaction with MPC (Auto-fetch UTXOs) - **Threshold signing**
7. Broadcast Transaction to Network

## MPC Wallet Example

### Generate 2-of-3 Threshold Wallet

```bash
./taproot-wallet
# Select option 5
# Enter: 3 participants, 2 threshold
```

**Result:**
- `mpc_share_1.json` - Alice's secret share (x1)
- `mpc_share_2.json` - Bob's secret share (x2)
- `mpc_share_3.json` - Charlie's secret share (x3)
- Taproot address (shared by all)

**Important:** The complete private key NEVER exists! Only shares exist.

### Sign Transaction (Alice + Bob)

```bash
./taproot-wallet
# Select option 6
# Load: mpc_share_1.json, mpc_share_2.json
# Enter recipient, amount, fee
# MPC signing protocol executes automatically
```

**What happens:**
1. Round 1: Nonce generation and commitment
2. Round 2: Nonce reveal and verification
3. Round 3: Partial signature creation (s1, s2)
4. Round 4: Signature aggregation (s = s1 + s2)

**Result:** Valid Schnorr signature without anyone having the complete private key!

## Documentation

- **[POC.md](POC.md)** - Complete documentation with all features
- **[MPC_QUICK_START.md](MPC_QUICK_START.md)** - Quick reference for MPC wallets
- **[MPC_EXAMPLE.md](MPC_EXAMPLE.md)** - Step-by-step example walkthrough

## Key Concepts

### Traditional Wallet vs MPC Wallet

| Feature | Traditional | MPC |
|---------|------------|-----|
| Private key exists | ✅ Yes | ❌ No (only shares) |
| Single point of failure | ✅ Yes | ❌ No |
| One person can sign | ✅ Yes | ❌ No (need threshold) |
| Compromise 1 key = loss | ✅ Yes | ❌ No |
| On-chain footprint | Same | Same |
| Security | Lower | Higher |

### MPC Security Model

**2-of-3 Threshold Example:**
- Alice has share x1 (cannot sign alone)
- Bob has share x2 (cannot sign alone)
- Charlie has share x3 (cannot sign alone)
- Any 2 together can sign
- Attacker needs to compromise 2 participants

## Technical Details

### Dependencies

```go
github.com/btcsuite/btcd/btcec/v2
github.com/btcsuite/btcd/btcutil
github.com/btcsuite/btcd/chaincfg
github.com/btcsuite/btcd/txscript
github.com/btcsuite/btcd/wire
```

### MPC Implementation

- **Key Generation:** Additive secret sharing with DKG
- **Signing:** 4-round threshold ECDSA protocol
- **Signature Format:** Schnorr (64 bytes: R || s)
- **Curve:** secp256k1
- **Address Type:** P2TR (Taproot)

### API Integration

- **Blockstream Esplora API:** Automatic UTXO fetching
- **Endpoint:** `https://blockstream.info/testnet/api`
- **Features:** Balance checking, UTXO discovery, transaction broadcasting

## Security Considerations

### ✅ DO:
- Store each MPC key share on different devices
- Use encrypted storage for key shares
- Test with small amounts on testnet first
- Keep backups of key shares
- Distribute shares geographically

### ❌ DON'T:
- Store all MPC shares in one location
- Use threshold = 1 (defeats the purpose)
- Share key shares via insecure channels
- Store shares in plain text
- Mix shares from different wallets

## Testnet Resources

- **Faucets:**
  - https://bitcoinfaucet.uo1.net/
  - https://testnet-faucet.mempool.co/
- **Block Explorer:** https://mempool.space/testnet
- **Transaction Push:** https://mempool.space/testnet/tx/push

## Production Considerations

This is a POC for educational purposes. For production:

1. **Use Proper DKG Protocols:**
   - GG18/GG20 for ECDSA
   - MuSig2 (BIP-327) for Schnorr
   - No trusted dealer

2. **Security Enhancements:**
   - Hardware Security Modules (HSM)
   - Secure communication channels (TLS 1.3)
   - Multi-factor authentication
   - Audit logging
   - Key rotation

3. **Libraries:**
   - `github.com/decred/dcrd/dcrec/secp256k1/v4/schnorr/musig2`
   - Binance TSS-lib
   - ZenGo Threshold-ECDSA

## Troubleshooting

### "Invalid Schnorr signature" (Option 3)
- **Problem:** Option 3 assumes UTXO value = send amount + fee
- **Solution:** Use Option 4 (auto-fetch) instead

### "Insufficient signers" (MPC)
- **Problem:** Not enough key shares loaded
- **Solution:** Load at least threshold number of shares

### "Key shares are from different wallets" (MPC)
- **Problem:** Mixing shares from different wallet generations
- **Solution:** Use shares from the same wallet generation

## License

[Your License Here]

## Contributing

Contributions are welcome! Please read the contributing guidelines first.

## Disclaimer

This is a proof-of-concept for educational purposes. Use at your own risk. Always test on testnet before using real Bitcoin.

## Contact

[Your Contact Information]
