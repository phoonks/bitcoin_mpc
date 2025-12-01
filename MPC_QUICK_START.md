# MPC Wallet Quick Start Guide

## What is MPC?

**MPC (Multi-Party Computation)** = The complete private key NEVER exists!

- Traditional wallet: 1 person has private key → Can sign alone
- MPC wallet: N people have shares → Need M people to sign together

## Quick Commands

### Build
```bash
go build -o taproot-wallet .
```

### Generate MPC Wallet (2-of-3)
```bash
./taproot-wallet
# Select option 5
# Enter: 3 participants, 2 threshold
# Result: mpc_share_1.json, mpc_share_2.json, mpc_share_3.json
```

### Send Transaction with MPC
```bash
./taproot-wallet
# Select option 6
# Provide 2 key share files (meets threshold)
# Enter recipient, amount, fee
# Transaction is signed using MPC protocol
```

## Key Concepts

### 1. No Complete Private Key
```
❌ Traditional: Private key exists → Anyone with it can sign
✅ MPC: Only shares exist → Need threshold to sign
```

### 2. Threshold Signatures
```
2-of-3 means:
- 3 total participants
- Any 2 can sign
- 1 alone cannot sign
```

### 3. Security Model
```
Attacker needs to compromise M participants (threshold)
If M=2, need to hack BOTH Alice AND Bob
If only Alice is hacked, funds are safe!
```

## File Structure

### Key Share File (mpc_share_N.json)
```json
{
  "participant_id": 1,
  "threshold": 2,
  "total_shares": 3,
  "secret_share": "hex...",     // This participant's share (xi)
  "public_key": "hex...",        // Aggregated public key (same for all)
  "address": "tb1p...",          // Taproot address (same for all)
  "share_pub_keys": [...]        // All share public keys
}
```

**Important:** 
- `secret_share` is different for each participant
- `public_key` and `address` are the same for all participants
- Each participant only has their share, NOT the complete key

## MPC Signing Protocol

### 4 Rounds (Automatic)

1. **Round 1: Nonce Commitment**
   - Each participant generates random nonce
   - Commits to it (prevents manipulation)

2. **Round 2: Nonce Reveal**
   - Participants reveal nonces
   - Verify they match commitments

3. **Round 3: Partial Signatures**
   - Each participant: si = ki + e * xi
   - Uses their secret share (xi)

4. **Round 4: Aggregation**
   - Combine: s = s1 + s2 + ... + sn
   - Final signature is valid!

## Common Questions

### Q: Where is the complete private key stored?
**A:** Nowhere! It never exists. Only shares exist.

### Q: Can one participant sign alone?
**A:** No! Need threshold number of participants.

### Q: What if I lose one key share?
**A:** If you have threshold shares, you can still sign. Example: In 2-of-3, losing 1 share is OK.

### Q: What if an attacker gets one share?
**A:** They cannot sign alone. Need threshold shares.

### Q: Does the transaction look different on-chain?
**A:** No! Looks identical to single-key Taproot transaction.

### Q: How is this different from multi-sig?
**A:** 
- Multi-sig: Multiple signatures on-chain (higher fees, less privacy)
- MPC: Single signature on-chain (same fees, better privacy)

## Security Best Practices

### ✅ DO:
- Store each key share on different devices
- Use encrypted storage for key shares
- Distribute shares to different geographic locations
- Test with small amounts first
- Keep backups of key shares

### ❌ DON'T:
- Store all shares in one location
- Share key shares via insecure channels
- Use threshold = 1 (defeats the purpose)
- Store shares in plain text
- Forget which share belongs to which participant

## Troubleshooting

### "Insufficient signers" error
- You need at least threshold number of key shares
- Example: 2-of-3 needs 2 shares, not 1

### "Key shares are from different wallets" error
- All key shares must be from the same wallet generation
- Don't mix shares from different wallets

### "Failed to aggregate signatures" error
- Ensure all participants are using the same transaction data
- Verify key shares are valid and not corrupted

## Example Workflow

```bash
# 1. Generate MPC wallet
./taproot-wallet  # Option 5
# Creates: mpc_share_1.json, mpc_share_2.json, mpc_share_3.json

# 2. Distribute shares
# Send mpc_share_1.json to Alice
# Send mpc_share_2.json to Bob
# Send mpc_share_3.json to Charlie

# 3. Fund the wallet
# Use testnet faucet to send tBTC to the address

# 4. Send transaction (Alice + Bob)
./taproot-wallet  # Option 6
# Load: mpc_share_1.json, mpc_share_2.json
# MPC signing happens automatically
# Transaction is signed without complete private key!

# 5. Broadcast
./taproot-wallet  # Option 7
# Paste transaction hex
# Transaction is broadcast to network
```

## Resources

- Full documentation: `POC.md`
- Detailed example: `MPC_EXAMPLE.md`
- Best practices: `MPC_BEST_PRACTICES.md` (if exists)
- Testnet faucet: https://bitcoinfaucet.uo1.net/
- Block explorer: https://mempool.space/testnet
