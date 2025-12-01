# MPC Wallet Example - Step by Step

This document demonstrates how to use the MPC wallet feature with a concrete example.

## Scenario

Alice, Bob, and Charlie want to create a shared Bitcoin wallet where any 2 of them can approve transactions (2-of-3 threshold).

**Important:** In this MPC wallet, NO ONE will have the complete private key!

## Step 1: Generate MPC Wallet

Run the program and select option 5:

```bash
./taproot-wallet
```

```
Select option (1-7): 5

=== Generate MPC Wallet ===
This will create a threshold wallet where NO ONE has the complete private key!

Enter total number of participants (e.g., 3): 3
Enter threshold (minimum signers required, e.g., 2): 2

🔐 Generating MPC Wallet using Distributed Key Generation...
   Threshold: 2-of-3
   ⚠️  No single participant will ever have the complete private key!
   
   ✓ Participant 1: Generated secret share
   ✓ Participant 2: Generated secret share
   ✓ Participant 3: Generated secret share
   
   ✓ Aggregated public key computed (no private key exists!)
   ✓ Taproot address: tb1pexampleaddress...

✅ MPC Wallet Generated Successfully!

Taproot Address: tb1pexampleaddress...
Threshold: 2-of-3
Aggregated Public Key: 02abc123...

⚠️  CRITICAL: No single participant has the complete private key!
   Each participant only has their secret share.

✅ Participant 1 key share saved to: mpc_share_1.json
✅ Participant 2 key share saved to: mpc_share_2.json
✅ Participant 3 key share saved to: mpc_share_3.json
```

## Step 2: Distribute Key Shares

**Securely distribute the files:**
- Send `mpc_share_1.json` to Alice
- Send `mpc_share_2.json` to Bob
- Send `mpc_share_3.json` to Charlie

**What each file contains:**
```json
{
  "participant_id": 1,
  "threshold": 2,
  "total_shares": 3,
  "secret_share": "a1b2c3...",  // Alice's secret share (x1) - NOT the complete key!
  "public_key": "02abc123...",   // Aggregated public key (same for all)
  "address": "tb1pexample...",   // Taproot address (same for all)
  "share_pub_keys": [...]        // Public keys of all shares
}
```

**Security Note:** 
- Alice only has x1 (cannot sign alone)
- Bob only has x2 (cannot sign alone)
- Charlie only has x3 (cannot sign alone)
- Any 2 of them together can sign transactions

## Step 3: Fund the Wallet

1. Go to a Bitcoin testnet faucet: https://bitcoinfaucet.uo1.net/
2. Enter the Taproot address: `tb1pexampleaddress...`
3. Request testnet Bitcoin
4. Wait for confirmation (10-60 minutes)

## Step 4: Send a Transaction (Alice + Bob)

Alice and Bob decide to send 40,000 sats to a recipient. Charlie is not involved.

Run the program and select option 6:

```bash
./taproot-wallet
```

```
Select option (1-7): 6

=== Send Transaction with MPC ===
This will create and sign a transaction using threshold signatures.

Enter number of participants signing (must meet threshold): 2
Enter key share file for participant 1 (e.g., mpc_share_1.json): mpc_share_1.json
Enter key share file for participant 2 (e.g., mpc_share_2.json): mpc_share_2.json

MPC Wallet Address: tb1pexampleaddress...
Fetching UTXOs from Blockstream Esplora API...

✅ Found 1 UTXO(s):
1. TxID: abc123..., Vout: 0, Amount: 50000 sats (Confirmed)

Total Balance: 50000 satoshis (0.00050000 BTC)
Confirmed Balance: 50000 satoshis (0.00050000 BTC)

Enter recipient address: tb1precipientaddress...
Enter amount to send (in satoshis): 40000
Enter fee amount (in satoshis, e.g., 2000): 2000

🔍 Automatically selecting best UTXO...
✅ Selected UTXO: abc123...:0 (50000 sats, Confirmed)

Change output: 8000 satoshis back to your address

🔐 Starting MPC Signing Protocol...
   Signers: 2 participants
   Threshold: 2-of-3

🔄 Round 1: Nonce Generation and Commitment
   ✓ Participant 1: Generated nonce and commitment
   ✓ Participant 2: Generated nonce and commitment

🔄 Round 2: Nonce Reveal and Verification
   ✓ Participant 1: Nonce verified
   ✓ Participant 2: Nonce verified

🔄 Round 3: Partial Signature Generation
   ✓ Participant 1: Created partial signature
   ✓ Participant 2: Created partial signature

🔄 Round 4: Signature Aggregation
   ✓ Signatures aggregated successfully

✅ MPC Signing Complete!

=== MPC Transaction Signed Successfully ===
Input: abc123...:0 (50000 sats)
Output to recipient: 40000 sats
Change output: 8000 sats
Fee: 2000 sats

Signed Transaction Hex:
0200000001abc123...

---
Broadcast this transaction at: https://mempool.space/testnet/tx/push
Or use option 7 to broadcast directly
```

## Step 5: Broadcast Transaction

Select option 7 and paste the transaction hex to broadcast it to the network.

## What Just Happened?

1. **Key Generation:**
   - Alice generated secret share x1
   - Bob generated secret share x2
   - Charlie generated secret share x3
   - Aggregated public key = (x1 + x2 + x3) * G
   - **The complete private key (x1 + x2 + x3) NEVER existed!**

2. **Signing:**
   - Alice created partial signature: s1 = k1 + e * x1
   - Bob created partial signature: s2 = k2 + e * x2
   - Combined: s = s1 + s2 (mod n)
   - Final signature (R, s) is valid for the aggregated public key
   - **Neither Alice nor Bob ever had the complete private key!**

3. **Security:**
   - Charlie was not involved, but funds are still secure
   - An attacker would need to compromise BOTH Alice AND Bob
   - If only Alice OR Bob is compromised, funds are safe

## Alternative Scenarios

### Scenario 2: Bob + Charlie Sign (Alice not involved)
- Bob provides `mpc_share_2.json`
- Charlie provides `mpc_share_3.json`
- Transaction is signed successfully
- Alice doesn't need to participate

### Scenario 3: Only Alice Tries to Sign (FAILS)
- Alice only has `mpc_share_1.json`
- Threshold is 2, but only 1 participant
- **Transaction CANNOT be signed**
- This is the security guarantee of MPC!

## Key Takeaways

✅ **No Complete Private Key:** The full private key never exists anywhere
✅ **Threshold Security:** Need M-of-N participants to sign
✅ **Distributed Trust:** No single point of failure
✅ **Same as Single-Key On-Chain:** Transaction looks identical to regular Taproot transaction
✅ **Flexible:** Different combinations of participants can sign

## Comparison with Traditional Wallet

| Feature | Traditional Wallet | MPC Wallet |
|---------|-------------------|------------|
| Private key exists | ✅ Yes (in WIF) | ❌ No (only shares) |
| Single point of failure | ✅ Yes | ❌ No |
| One person can sign | ✅ Yes | ❌ No (need threshold) |
| Compromise 1 key = loss | ✅ Yes | ❌ No (need threshold) |
| On-chain footprint | Same | Same |
| Privacy | Same | Same |
| Security | Lower | Higher |

## Next Steps

1. Try generating your own MPC wallet
2. Fund it with testnet Bitcoin
3. Practice signing with different combinations of participants
4. Understand that the complete private key never exists!
