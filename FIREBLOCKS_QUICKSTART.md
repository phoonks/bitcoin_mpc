# Fireblocks MPC Quick Start Guide

## 🚀 5-Minute Setup

### Step 1: Build the Wallet
```bash
go build -o taproot-wallet .
```

### Step 2: Generate a 2-of-3 Wallet
```bash
./taproot-wallet
# Select option: 8

# Input:
Enter total number of participants: 3
Enter threshold: 2
```

**Output:**
```
✅ Fireblocks-Style MPC Wallet Generated Successfully!

Taproot Address: tb1pcljmcqr3858gmxv6ag7f85vqld0kxcznw9z2zz96m94q7myk00ssv80jmn
Threshold: 2-of-3 (Shamir Secret Sharing)

✅ Participant 1 key share saved to: fireblocks_share_1.json
   ✓ Share 1 verified using VSS commitments
✅ Participant 2 key share saved to: fireblocks_share_2.json
   ✓ Share 2 verified using VSS commitments
✅ Participant 3 key share saved to: fireblocks_share_3.json
   ✓ Share 3 verified using VSS commitments
```

### Step 3: Fund the Wallet
1. Copy the Taproot address
2. Go to https://bitcoinfaucet.uo1.net/
3. Paste address and request testnet coins
4. Wait for confirmation (~10 minutes)

### Step 4: Send a Transaction
```bash
./taproot-wallet
# Select option: 9

# You can use ANY 2 of the 3 shares:
Enter number of participants signing: 2
Enter key share file for participant 1: fireblocks_share_1.json
Enter key share file for participant 2: fireblocks_share_3.json

# Enter transaction details:
Enter recipient address: tb1p...
Enter amount to send (in satoshis): 3000
Enter fee amount (in satoshis): 2000
```

**Output:**
```
🔥 Starting Fireblocks-Style MPC Signing Protocol...

🔥 Fireblocks Round 1: Commitment Phase
   ✓ Participant 1: Committed to nonce
   ✓ Participant 3: Committed to nonce

🔥 Fireblocks Round 2: Decommitment Phase
   ✓ Participant 1: Nonce verified
   ✓ Participant 3: Nonce verified

🔥 Fireblocks Round 3: Partial Signature Phase
   ✓ BIP-340 challenge computed
   ✓ Participant 1: Created partial signature (λ=3f5e...)
   ✓ Participant 3: Created partial signature (λ=c2a1...)

🔥 Fireblocks Round 4: Aggregation Phase
   ✓ Signature aggregated and verified!

✅ Fireblocks-Style MPC Signing Complete!

Signed Transaction Hex:
01000000000101...

Broadcast this transaction at: https://mempool.space/testnet/tx/push
```

### Step 5: Broadcast
```bash
./taproot-wallet
# Select option: 7

# Paste the transaction hex
# Transaction will be broadcast to Bitcoin testnet
```

## 🎯 Key Concepts

### Threshold Flexibility
```
2-of-3 wallet means:
✅ Participant 1 + 2 can sign
✅ Participant 1 + 3 can sign
✅ Participant 2 + 3 can sign
❌ Participant 1 alone cannot sign
❌ Participant 2 alone cannot sign
❌ Participant 3 alone cannot sign
```

### Share Verification
```
Each share is verified using VSS:
✓ Share is mathematically correct
✓ Share belongs to this wallet
✓ Dealer cannot cheat
```

### Lagrange Interpolation
```
When signing with participants {1, 3}:
λ₁ = 3/(3-1) = 1.5
λ₃ = 1/(1-3) = -0.5

Partial signatures use these coefficients
to reconstruct the complete signature
```

## 📊 Common Threshold Schemes

### 2-of-2 (Simple)
```
Use Case: Personal wallet with backup
Participants: You + Hardware Wallet
Security: Both needed to sign
```

### 2-of-3 (Recommended)
```
Use Case: Personal or small team
Participants: 3 devices/people
Security: Any 2 needed, can lose 1
```

### 3-of-5 (Corporate)
```
Use Case: Company treasury
Participants: 5 executives
Security: Any 3 needed, can lose 2
```

### 5-of-9 (DAO)
```
Use Case: Decentralized governance
Participants: 9 council members
Security: Majority (5) needed
```

## 🔐 Security Best Practices

### 1. Store Shares Separately
```
❌ Bad: All shares on same computer
✅ Good: 
   - Share 1: Hardware wallet
   - Share 2: Cloud HSM
   - Share 3: Bank safe deposit box
```

### 2. Verify Shares
```
Always check the verification message:
✓ Share 1 verified using VSS commitments

If verification fails, regenerate wallet!
```

### 3. Test First
```
1. Generate wallet
2. Fund with small amount (0.0001 BTC)
3. Test transaction
4. Verify on block explorer
5. Then use for larger amounts
```

### 4. Backup Strategy
```
For 2-of-3 wallet:
- Keep 2 shares accessible
- Keep 1 share in cold storage
- Can lose 1 share without losing funds
```

## 🐛 Troubleshooting

### Error: "Share verification failed"
```
Cause: Share file corrupted or invalid
Solution: Regenerate wallet (option 8)
```

### Error: "Insufficient signers"
```
Cause: Not enough participants
Solution: Load more shares (need threshold)
```

### Error: "Key shares are from different wallets"
```
Cause: Mixing shares from different wallets
Solution: Use shares from same generation
```

### Error: "Signature verification failed"
```
Cause: Internal error in signing
Solution: Try again, check shares are correct
```

## 📈 Advanced Usage

### Generate 3-of-5 Wallet
```bash
./taproot-wallet
# Option 8

Enter total number of participants: 5
Enter threshold: 3

# Creates: fireblocks_share_1.json through fireblocks_share_5.json
# Any 3 can sign transactions
```

### Sign with Different Combinations
```bash
# Combination 1: Participants 1, 2, 3
./taproot-wallet # Option 9
fireblocks_share_1.json
fireblocks_share_2.json
fireblocks_share_3.json

# Combination 2: Participants 2, 4, 5
./taproot-wallet # Option 9
fireblocks_share_2.json
fireblocks_share_4.json
fireblocks_share_5.json

# Both produce valid signatures!
```

### Verify Share Integrity
```bash
# Check share file
cat fireblocks_share_1.json

# Should contain:
{
  "participant_id": 1,
  "threshold": 2,
  "total_shares": 3,
  "commitments": [...],  // VSS commitments
  ...
}
```

## 🎓 Learning Exercises

### Exercise 1: Basic 2-of-2
```
1. Generate 2-of-2 wallet
2. Fund with 10,000 sats
3. Send 5,000 sats using both shares
4. Verify on mempool.space
```

### Exercise 2: Flexible 2-of-3
```
1. Generate 2-of-3 wallet
2. Fund with 15,000 sats
3. Send 5,000 sats using shares 1+2
4. Send 5,000 sats using shares 1+3
5. Send 5,000 sats using shares 2+3
```

### Exercise 3: Corporate 3-of-5
```
1. Generate 3-of-5 wallet
2. Simulate 5 executives
3. Practice different signing combinations
4. Understand threshold flexibility
```

## 📚 Next Steps

1. **Read the full documentation:**
   - `FIREBLOCKS_MPC_README.md` - Complete guide
   - `MPC_COMPARISON.md` - Compare implementations

2. **Understand the math:**
   - Shamir Secret Sharing
   - Lagrange interpolation
   - Verifiable Secret Sharing

3. **Explore the code:**
   - `mpc_fireblocks.go` - Implementation
   - See how VSS works
   - Understand Lagrange coefficients

4. **Production considerations:**
   - Distributed key generation
   - Hardware security modules
   - Key refresh protocols

## ✅ Checklist

Before using in production:

- [ ] Understand threshold scheme
- [ ] Test with small amounts
- [ ] Verify shares using VSS
- [ ] Store shares separately
- [ ] Have backup strategy
- [ ] Document share locations
- [ ] Test recovery process
- [ ] Monitor transactions
- [ ] Regular security audits

## 🎉 Success!

You now have a working Fireblocks-style MPC wallet with:
- ✅ Flexible threshold schemes
- ✅ Shamir Secret Sharing
- ✅ Verifiable shares (VSS)
- ✅ Lagrange interpolation
- ✅ BIP-340 Schnorr signatures
- ✅ Bitcoin Taproot compatible

Happy signing! 🚀
