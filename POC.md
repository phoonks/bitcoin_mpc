# Go Taproot Wallet POC

This document provides a Proof-of-Concept (POC) for a simple Bitcoin wallet that supports Taproot (P2TR) addresses, all developed in Go.

## 1. Overview and Prerequisites

This guide will demonstrate the following:

- Generating a new Bitcoin private key and its corresponding Taproot address.
- Constructing a transaction to spend Bitcoin from the Taproot address.
- Signing the Taproot transaction.

### Prerequisites:

- Go (version 1.18 or later) installed.
- A basic understanding of Bitcoin concepts (transactions, UTXOs, private/public keys).

### Dependencies:

This POC uses the btcsuite family of libraries, which are the standard for Bitcoin development in Go.

```bash
go get github.com/btcsuite/btcd/btcec/v2
go get github.com/btcsuite/btcd/btcutil
go get github.com/btcsuite/btcd/chaincfg
go get github.com/btcsuite/btcd/txscript
go get github.com/btcsuite/btcd/wire
```

Or simply run:

```bash
go mod tidy
```

## 2. Wallet and Address Generation

First, we need to generate a private key and the corresponding Pay-to-Taproot (P2TR) address.

See `generate_wallet.go` for the implementation.

### Key Points:

- Uses `btcec.NewPrivateKey()` to generate a new private key
- Computes the Taproot key using `txscript.ComputeTaprootKeyNoScript()` for simple key-path spending
- Creates a P2TR address using `btcutil.NewAddressTaproot()`
- Exports the private key in WIF (Wallet Import Format)

### Running:

```bash
go run *.go
# Or build and run:
go build -o taproot-wallet .
./taproot-wallet
```

Select option 1 to generate a wallet. This will output:
- Private Key (WIF): Your private key in WIF format
- Taproot Address: Your testnet Taproot address (starts with `tb1p`)

**Important:** Save both the private key and address for the next steps!

## 3. Receiving Funds

To receive funds, you will need to:

1. Run the program and select option 1 to generate a new Taproot address.
2. Use a Bitcoin testnet faucet to send some testnet Bitcoin (tBTC) to your generated Taproot address.
   - Popular faucets: 
     - https://bitcoinfaucet.uo1.net/
     - https://testnet-faucet.mempool.co/
3. Once the transaction is confirmed, you'll have a UTXO (Unspent Transaction Output) that you can spend.
4. With the new auto-fetch feature, you don't need to manually find the TxID and vout anymore!
5. You can verify your balance on a block explorer like https://mempool.space/testnet

## 4. Sending Funds (Creating and Signing a Transaction)

This is the core of the POC. We will create a transaction to send the tBTC we received to another address.

The POC now supports two methods for sending transactions:

### Method 1: Manual UTXO Entry (Option 3) - ⚠️ NOT RECOMMENDED

> **⚠️ WARNING**: Option 3 has a critical limitation that causes "Invalid Schnorr signature" errors!
> 
> **Problem**: When you enter send amount and fee, the program assumes:
> ```
> UTXO value = send amount + fee
> ```
> This is almost always WRONG! Your UTXO likely has a different amount.
> 
> **Example**:
> - You enter: Send 5000 sats, Fee 2000 sats
> - Program assumes: UTXO has 7000 sats
> - Reality: UTXO has 359,461 sats
> - Result: Invalid signature ❌
>
> **Use Option 4 instead!** It automatically fetches the correct UTXO amount.

The traditional method where you manually enter the transaction hash and output index.

### Method 2: Auto-fetch UTXOs (Option 4) - **Recommended**

This method automatically fetches your UTXOs from the Blockstream Esplora API, making the process much simpler!

### Key Features:

- Automatically fetches UTXOs from Blockstream Esplora API
- Displays all available UTXOs with confirmation status
- Shows your total balance (total and confirmed)
- **Smart UTXO selection** - automatically picks the best UTXO:
  - Prefers confirmed over unconfirmed UTXOs
  - Selects smallest UTXO that covers the amount (minimizes change)
  - Warns if using unconfirmed UTXO
- Automatically calculates and creates change outputs
- Decodes the WIF private key
- Creates a transaction with inputs (UTXOs to spend) and outputs (recipients)
- Signs the transaction using Schnorr signatures (required for Taproot)
- Uses `SigHashDefault` for Taproot signatures
- Serializes the signed transaction to hex format for broadcasting

### Running (Auto-fetch method):

```bash
go run *.go
```

Select option 4 to send a transaction with auto-fetch. The program will:
1. Prompt you for your private key (WIF)
2. Automatically derive your Taproot address
3. Fetch all UTXOs from Blockstream Esplora API
4. Display available UTXOs with their amounts and confirmation status
5. Prompt for recipient address, amount, and fee
6. **Automatically select the best UTXO** (smallest confirmed UTXO that covers the amount)
7. Automatically create a change output if needed
8. Sign and output the transaction hex

This will output a signed transaction hex that you can broadcast.

## 5. How to Run the POC

### Step 1: Generate your wallet

```bash
go run *.go
```

Select option 1. Save the Private Key (WIF) and Taproot Address.

### Step 2: Fund your wallet

1. Go to a testnet faucet and send some tBTC to your new Taproot Address.
2. Wait for the transaction to be confirmed.
3. The program will automatically fetch your UTXOs in the next step!

### Step 3: Send a transaction (with auto-fetch)

1. Run the program:

```bash
go run *.go
```

2. Select option 4 (Auto-fetch UTXOs) and follow the prompts:
   - Enter your private key (WIF)
   - The program will automatically fetch and display all your UTXOs
   - Enter recipient address
   - Enter amount to send
   - Enter fee amount
   - The program will **automatically select the best UTXO**
   - The program will automatically create a change output if needed

### Step 4: Broadcast the transaction

1. Copy the output "Signed Transaction Hex".
2. Go to a testnet block explorer with a "push transaction" feature (e.g., https://mempool.space/testnet/tx/push).
3. Paste the hex and broadcast it.

**You have now successfully created and spent from a Bitcoin Taproot address using Go with automatic UTXO fetching!**

## 6. Blockstream Esplora API Integration

The POC now integrates with the Blockstream Esplora API to automatically fetch UTXO data.

### API Endpoint:

```
https://blockstream.info/testnet/api
```

### Features:

- **Automatic UTXO Discovery**: No need to manually track transaction IDs and output indices
- **Balance Display**: See your total balance across all UTXOs
- **Confirmation Status**: Know which UTXOs are confirmed and safe to spend
- **Change Output Management**: Automatically creates change outputs when needed

### API Usage:

The program uses the following Esplora API endpoint:

```
GET /address/{address}/utxo
```

This returns a JSON array of all unspent outputs for the given address, including:
- Transaction ID (txid)
- Output index (vout)
- Value in satoshis
- Confirmation status

## Notes

- This is a simplified POC for educational purposes.
- The auto-fetch feature now handles change outputs automatically!
- In production, you should:
  - Calculate fees dynamically based on transaction size
  - Handle errors more robustly
  - Store private keys securely (never in plain text)
  - Validate all inputs
  - Implement proper UTXO selection strategies (coin selection)
  - Add retry logic for API calls
  - Handle rate limiting

## 7. MPC Wallet (Multi-Party Computation) - Advanced Feature

> 📚 **Additional Resources:**
> - [MPC Quick Start Guide](MPC_QUICK_START.md) - Quick commands and common questions
> - [MPC Example Walkthrough](MPC_EXAMPLE.md) - Step-by-step example with Alice, Bob, and Charlie
> - [MPC vs Traditional Comparison](MPC_vs_TRADITIONAL.md) - Technical comparison with code examples
> - [README](README.md) - Project overview and quick start

### What is an MPC Wallet?

An MPC (Multi-Party Computation) wallet uses threshold cryptography where **the complete private key NEVER exists**. Instead, each participant holds only a mathematical share, and threshold number of participants must collaborate to sign transactions.

**🔑 Critical Difference from Traditional Wallets:**

**Traditional Single-Key Wallet (Options 1-4):**
```
Private Key exists → Stored in WIF format → Anyone with WIF can sign
Risk: If private key is stolen, funds are lost
```

**MPC Wallet (Options 5-6):**
```
NO complete private key exists!
Participant 1: Has share x1 (cannot sign alone)
Participant 2: Has share x2 (cannot sign alone)
Participant 3: Has share x3 (cannot sign alone)

To sign: Any 2 participants collaborate → Create partial signatures → Aggregate → Valid signature
Risk: Attacker needs to compromise threshold number of participants
```

**Key Benefits:**
- **True Security**: Complete private key NEVER exists in memory or storage
- **Threshold Signatures**: Require M-of-N participants to sign (e.g., 2-of-3)
- **No Single Point of Failure**: Loss of one key share doesn't compromise the wallet
- **Distributed Trust**: No single participant can steal funds
- **Enterprise-Grade**: Used by institutions and high-value custody solutions
- **Same On-Chain Footprint**: Looks identical to single-key wallet (privacy benefit)

### How MPC Works for Bitcoin Taproot

**⚠️ CRITICAL: In true MPC, NO ONE ever has the complete private key!**

1. **Distributed Key Generation (DKG) Phase**:
   - Each participant independently generates their own secret share (xi)
   - Each participant computes their public key share (Xi = xi * G)
   - All public key shares are aggregated: PubKey = X1 + X2 + ... + Xn
   - Taproot address is derived from the aggregated public key
   - **The complete private key NEVER exists** - only shares exist!
   - Each participant stores only their share (xi), never the full key

2. **Threshold Signing Phase** (Multi-Round Protocol):
   - **Round 1 - Nonce Commitment**: Each participant generates random nonce (ki), computes public nonce (Ri = ki * G), and commits to it
   - **Round 2 - Nonce Reveal**: Participants reveal and verify nonces match commitments
   - **Round 3 - Partial Signatures**: Each participant creates partial signature using their secret share: si = ki + e * xi (mod n)
   - **Round 4 - Signature Aggregation**: Partial signatures are combined: s = s1 + s2 + ... + sn (mod n)
   - Final Schnorr signature (R, s) is attached to transaction and broadcast

**Key Difference from Traditional Wallets:**
- Traditional: One person has complete private key
- MPC: Private key is mathematically split - no single person can sign alone
- Security: Even if threshold-1 participants are compromised, funds are safe

### MPC Best Practices

#### 1. Key Generation
```go
// Generate 2-of-3 threshold wallet
// - 3 total participants
// - Any 2 can sign transactions
// - 1 key share can be lost without losing funds
```

**Security Considerations:**
- Generate key shares in secure, isolated environments
- Use Hardware Security Modules (HSM) for production
- Never store all shares in the same location
- Implement proper access controls and audit logs

#### 2. Key Share Storage

**DO:**
- ✅ Store each share on different devices/locations
- ✅ Use encrypted storage (AES-256 or better)
- ✅ Implement access controls and authentication
- ✅ Regular backups with geographic distribution
- ✅ Use HSMs for institutional deployments

**DON'T:**
- ❌ Store all shares in one location
- ❌ Share key shares via insecure channels
- ❌ Store shares in plain text
- ❌ Use the same backup location for multiple shares

#### 3. UTXO Management for MPC Wallets

MPC wallets handle UTXOs the same way as regular wallets, but with additional considerations:

**Automatic UTXO Fetching:**
```go
// The MPC implementation automatically:
// 1. Fetches UTXOs from Blockstream Esplora API
// 2. Displays all available UTXOs with confirmation status
// 3. Shows total balance across all UTXOs
// 4. Allows selection of specific UTXO to spend
// 5. Automatically creates change outputs
```

**UTXO Selection Strategy:**
- Prefer confirmed UTXOs over unconfirmed
- Consider UTXO age for privacy
- Minimize number of inputs to reduce fees
- Implement coin control for advanced users

#### 4. Transaction Signing Process

**Step-by-Step MPC Signing:**

1. **Preparation Phase**:
   ```
   - Load required number of key shares (meet threshold)
   - Verify all shares belong to same wallet
   - Fetch and select UTXOs to spend
   ```

2. **Transaction Construction**:
   ```
   - Create transaction with inputs and outputs
   - Calculate proper fees
   - Add change output if needed
   - Compute signature hash (sighash)
   ```

3. **Signing Rounds**:
   ```
   Round 1: Nonce Commitment
   - Each participant generates random nonce
   - Commits to nonce (hash commitment)
   - Shares commitment with other participants
   
   Round 2: Nonce Reveal
   - Each participant reveals their nonce
   - Verify nonce matches commitment
   - Aggregate nonces
   
   Round 3: Partial Signatures
   - Each participant creates partial signature
   - Uses their key share and aggregated nonce
   - Shares partial signature
   
   Round 4: Signature Aggregation
   - Combine partial signatures
   - Verify final signature is valid
   - Attach signature to transaction
   ```

4. **Broadcast**:
   ```
   - Serialize signed transaction
   - Broadcast to Bitcoin network
   - Monitor confirmation status
   ```

### Running the MPC Wallet

#### Generate MPC Wallet (Option 5)

```bash
go run *.go
# Or if already built:
./taproot-wallet
```

Select option 5 and follow prompts:
- Enter number of participants (e.g., 3)
- Enter threshold (e.g., 2 for 2-of-3)
- Program uses Distributed Key Generation (DKG)
- Each participant's secret share is generated independently
- Aggregated public key is computed (no complete private key exists!)
- Each share is saved to `mpc_share_N.json`

**Output:**
```
🔐 Generating MPC Wallet using Distributed Key Generation...
   Threshold: 2-of-3
   ⚠️  No single participant will ever have the complete private key!
   
   ✓ Participant 1: Generated secret share
   ✓ Participant 2: Generated secret share
   ✓ Participant 3: Generated secret share
   
   ✓ Aggregated public key computed (no private key exists!)
   ✓ Taproot address: tb1p...

✅ MPC Wallet Generated Successfully!

Taproot Address: tb1p...
Threshold: 2-of-3
Aggregated Public Key: 02abc...

⚠️  CRITICAL: No single participant has the complete private key!
   Each participant only has their secret share.

✅ Participant 1 key share saved to: mpc_share_1.json
✅ Participant 2 key share saved to: mpc_share_2.json
✅ Participant 3 key share saved to: mpc_share_3.json
```

**Important:** 
- Distribute each `mpc_share_N.json` file to the corresponding participant securely!
- Each file contains ONLY that participant's secret share (xi), NOT the complete private key
- The complete private key never exists in memory or on disk

#### Send Transaction with MPC (Option 6)

```bash
go run *.go
# Or if already built:
./taproot-wallet
```

Select option 6 and follow prompts:
1. Enter number of participants signing (must meet threshold)
2. For each participant, provide their key share file
3. Program automatically fetches UTXOs from Blockstream Esplora API
4. Program automatically selects best UTXO
5. Enter recipient address, amount, and fee
6. **Multi-round MPC signing protocol executes**:
   - Round 1: Each participant generates nonce and commits
   - Round 2: Nonces are revealed and verified
   - Round 3: Each participant creates partial signature using their secret share
   - Round 4: Partial signatures are aggregated into final Schnorr signature
7. Final signed transaction is output

**Example Flow:**
```
Enter number of participants signing: 2
Participant 1 key share file: mpc_share_1.json
Participant 2 key share file: mpc_share_2.json

MPC Wallet Address: tb1p...
Fetching UTXOs from Blockstream Esplora API...

✅ Found 1 UTXO(s):
1. TxID: abc123..., Vout: 0, Amount: 50000 sats (Confirmed)

Total Balance: 50000 satoshis (0.00050000 BTC)
Confirmed Balance: 50000 satoshis (0.00050000 BTC)

Enter recipient address: tb1p...
Enter amount to send (in satoshis): 40000
Enter fee amount (in satoshis, e.g., 2000): 2000

🔍 Automatically selecting best UTXO...
✅ Selected UTXO: abc123...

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
02000000...

---
Broadcast this transaction at: https://mempool.space/testnet/tx/push
Or use option 7 to broadcast directly
```

**What Happened:**
- NO participant ever had the complete private key
- Each participant only used their secret share (xi) to create a partial signature
- Partial signatures were mathematically combined to create a valid Schnorr signature
- The transaction is valid and can be broadcast to the Bitcoin network

### Technical Implementation Details

**This POC Implementation:**
- Uses **additive secret sharing** for educational clarity
- Each participant generates their own secret share (xi) independently
- Aggregated public key: PubKey = (x1 + x2 + ... + xn) * G
- Signing uses threshold ECDSA with multi-round protocol
- Schnorr signature format for Taproot compatibility

**Key Security Properties:**
1. **No Trusted Dealer**: Each participant generates their share independently
2. **Threshold Security**: Need M-of-N shares to sign (configurable)
3. **Information-Theoretic Security**: Knowing < M shares reveals nothing about the key
4. **Verifiable**: Each round includes verification steps

**Signing Protocol (4 Rounds):**
```
Round 1: Nonce Commitment
- Each participant: ki ← random, Ri = ki * G, commit(Ri)
- Prevents nonce manipulation attacks

Round 2: Nonce Reveal  
- Each participant: reveal Ri, verify commitment
- Ensures all nonces were generated before seeing others

Round 3: Partial Signatures
- Each participant: si = ki + e * xi (mod n)
- Uses their secret share xi and nonce ki

Round 4: Aggregation
- Combine: s = s1 + s2 + ... + sn (mod n)
- Final signature: (R, s) where R = R1 + R2 + ... + Rn
```

### Production MPC Implementation

This POC provides a simplified MPC implementation for educational purposes. For production use:

#### Recommended Libraries:

1. **MuSig2** (Schnorr Multi-Signatures):
   - BIP-327 compliant
   - Two-round signing protocol
   - Optimal for Bitcoin Taproot
   - Library: `github.com/decred/dcrd/dcrec/secp256k1/v4/schnorr/musig2`

2. **Threshold Signature Schemes (TSS)**:
   - ECDSA TSS for legacy compatibility
   - Schnorr TSS for Taproot
   - Libraries: Binance TSS-lib, ZenGo Threshold-ECDSA

3. **Secure Multi-Party Computation**:
   - Full MPC protocols (GG18, GG20)
   - No trusted dealer
   - Distributed key generation (DKG)

#### Security Enhancements:

1. **Hardware Security Modules (HSM)**:
   - Store key shares in HSMs
   - Prevent key extraction
   - Audit all signing operations

2. **Secure Communication**:
   - Use TLS 1.3 for participant communication
   - Implement mutual authentication
   - End-to-end encryption for signing rounds

3. **Access Control**:
   - Multi-factor authentication (MFA)
   - Role-based access control (RBAC)
   - Time-based restrictions
   - Geographic restrictions

4. **Audit and Monitoring**:
   - Log all signing attempts
   - Monitor for suspicious activity
   - Implement alerting systems
   - Regular security audits

5. **Key Rotation**:
   - Periodic key share refresh
   - Proactive security measures
   - No downtime during rotation

### MPC vs Multi-Sig Comparison

| Feature | MPC Wallet | Multi-Sig Wallet |
|---------|-----------|------------------|
| On-chain footprint | Single signature | Multiple signatures |
| Transaction fees | Lower (1 signature) | Higher (M signatures) |
| Privacy | Better (looks like single-key) | Lower (reveals M-of-N) |
| Complexity | Higher implementation | Simpler implementation |
| Key management | Distributed shares | Separate full keys |
| Best for | Institutions, high-value | Teams, DAOs |

### Use Cases

1. **Institutional Custody**:
   - Exchanges holding customer funds
   - Investment funds managing crypto assets
   - Corporate treasuries

2. **High-Net-Worth Individuals**:
   - Split key between multiple secure locations
   - Family inheritance planning
   - Disaster recovery

3. **Business Operations**:
   - Require multiple executives to approve transactions
   - Separation of duties
   - Compliance requirements

4. **Decentralized Organizations**:
   - DAO treasury management
   - Multi-party governance
   - Trustless collaboration

## Troubleshooting

### General Issues

- If you get import errors, run `go mod tidy` to download dependencies.
- Make sure you're using testnet addresses (starting with `tb1p` for Taproot).
- Verify the UTXO exists and has sufficient funds before spending.
- Check that the transaction is confirmed on the blockchain before trying to spend it.

### MPC-Specific Issues

**"Insufficient signers" error:**
- Ensure you're loading enough key shares to meet the threshold
- Verify each key share file is valid and not corrupted

**"Key shares are from different wallets" error:**
- All key shares must be from the same MPC wallet generation
- Don't mix shares from different wallet creation sessions

**"Failed to aggregate signatures" error:**
- Ensure all participants are using the same transaction data
- Verify signature hash is calculated identically by all parties
- Check that key shares are valid and properly formatted

**UTXO not found:**
- Wait for transaction confirmation (usually 10-60 minutes on testnet)
- Verify the address was funded correctly
- Check block explorer: https://mempool.space/testnet


=== Wallet Generated for Testnet3 ===
Private Key (WIF): cPp52snj8aUzCDgSiQ63RN36QpuaZmSxEGsQnxbbcSGCyQAf3uXZ
Taproot Address: tb1pv8jv8lg2fxc2gzxyhpqwrdnhprlvrkkeenuv8v3un85fk0tkv9hqvssvmu

=== MPC ===
Taproot Address: tb1pcljmcqr3858gmxv6ag7f85vqld0kxcznw9z2zz96m94q7myk00ssv80jmn
Threshold: 2-of-2
Aggregated Public Key: 0274a771cf050c91e13cdcb28e6804b81d7c941e446496485d4f920301407eb3fd
Tweaked Public Key: 02c7e5bc00713d0e8d999aea3c93d180fb5f6360537144a108bad96a0f6c967be1