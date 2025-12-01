# Fireblocks MPC Architecture Diagrams

## 🏗️ System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Bitcoin Taproot Wallet                    │
│                                                              │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │  Simple MPC  │  │ Fireblocks   │  │  Fireblocks  │     │
│  │  (Options    │  │     MPC      │  │   C++ lib    │     │
│  │    5-6)      │  │  (Options    │  │  (External)  │     │
│  │              │  │    8-9)      │  │              │     │
│  │  Additive    │  │   Shamir     │  │  GG18/GG20   │     │
│  │  Sharing     │  │   Secret     │  │    ECDSA     │     │
│  │              │  │   Sharing    │  │              │     │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘     │
│         │                 │                 │              │
│         └─────────────────┴─────────────────┘              │
│                           │                                │
│                           ▼                                │
│              ┌─────────────────────────┐                   │
│              │   Bitcoin Testnet API   │                   │
│              │  (Blockstream Esplora)  │                   │
│              └─────────────────────────┘                   │
└─────────────────────────────────────────────────────────────┘
```

## 🔑 Key Generation Flow (Fireblocks MPC)

```
┌─────────────────────────────────────────────────────────────┐
│                  Key Generation Process                      │
└─────────────────────────────────────────────────────────────┘

Step 1: Generate Polynomial
┌──────────────────────────────────────┐
│ f(x) = a₀ + a₁·x + a₂·x² + ... + aₜ₋₁·xᵗ⁻¹ │
│                                      │
│ a₀ = master secret (random)         │
│ a₁, a₂, ..., aₜ₋₁ = random coeffs   │
└──────────────┬───────────────────────┘
               │
               ▼
Step 2: Create VSS Commitments
┌──────────────────────────────────────┐
│ For each coefficient aᵢ:            │
│ Cᵢ = aᵢ · G (elliptic curve point)  │
│                                      │
│ C₀, C₁, C₂, ..., Cₜ₋₁               │
└──────────────┬───────────────────────┘
               │
               ▼
Step 3: Evaluate Polynomial
┌──────────────────────────────────────┐
│ For each participant i:              │
│ share_i = f(i)                       │
│                                      │
│ Participant 1: f(1)                  │
│ Participant 2: f(2)                  │
│ Participant 3: f(3)                  │
│ ...                                  │
└──────────────┬───────────────────────┘
               │
               ▼
Step 4: Apply Taproot Tweak
┌──────────────────────────────────────┐
│ t = H_tapTweak(P)                    │
│                                      │
│ Participant 1: x₁' = x₁ + t         │
│ Participant 2: x₂' = x₂             │
│ Participant 3: x₃' = x₃             │
│ ...                                  │
└──────────────┬───────────────────────┘
               │
               ▼
Step 5: Save Shares
┌──────────────────────────────────────┐
│ fireblocks_share_1.json              │
│ fireblocks_share_2.json              │
│ fireblocks_share_3.json              │
│ ...                                  │
│                                      │
│ Each contains:                       │
│ - Secret share                       │
│ - VSS commitments                    │
│ - Public key                         │
│ - Taproot address                    │
└──────────────────────────────────────┘
```

## 🔐 Signing Flow (4 Rounds)

```
┌─────────────────────────────────────────────────────────────┐
│                    Signing Protocol                          │
└─────────────────────────────────────────────────────────────┘

Round 1: Commitment Phase
┌─────────────┐  ┌─────────────┐  ┌─────────────┐
│Participant 1│  │Participant 2│  │Participant 3│
└──────┬──────┘  └──────┬──────┘  └──────┬──────┘
       │                │                │
       │ Generate k₁    │ Generate k₂    │ Generate k₃
       │ R₁ = k₁·G      │ R₂ = k₂·G      │ R₃ = k₃·G
       │                │                │
       │ Commit:        │ Commit:        │ Commit:
       │ H(R₁||sid)     │ H(R₂||sid)     │ H(R₃||sid)
       │                │                │
       └────────────────┴────────────────┘
                        │
                        ▼
              Commitments Exchanged

Round 2: Decommitment Phase
┌─────────────┐  ┌─────────────┐  ┌─────────────┐
│Participant 1│  │Participant 2│  │Participant 3│
└──────┬──────┘  └──────┬──────┘  └──────┬──────┘
       │                │                │
       │ Reveal R₁      │ Reveal R₂      │ Reveal R₃
       │                │                │
       │ Verify:        │ Verify:        │ Verify:
       │ H(R₁||sid)     │ H(R₂||sid)     │ H(R₃||sid)
       │ matches        │ matches        │ matches
       │                │                │
       └────────────────┴────────────────┘
                        │
                        ▼
              All Nonces Verified

Round 3: Partial Signature Phase
┌─────────────┐  ┌─────────────┐  ┌─────────────┐
│Participant 1│  │Participant 2│  │Participant 3│
└──────┬──────┘  └──────┬──────┘  └──────┬──────┘
       │                │                │
       │ Compute:       │ Compute:       │ Compute:
       │ R = R₁+R₂+R₃   │ R = R₁+R₂+R₃   │ R = R₁+R₂+R₃
       │ e = H(R||P||m) │ e = H(R||P||m) │ e = H(R||P||m)
       │                │                │
       │ λ₁ = 3/2       │ λ₂ = -3        │ λ₃ = 3/2
       │                │                │
       │ s₁=k₁+e·λ₁·x₁' │ s₂=k₂+e·λ₂·x₂' │ s₃=k₃+e·λ₃·x₃'
       │                │                │
       └────────────────┴────────────────┘
                        │
                        ▼
           Partial Signatures Created

Round 4: Aggregation Phase
┌─────────────────────────────────────┐
│         Signature Aggregation        │
│                                     │
│  s = s₁ + s₂ + s₃                   │
│                                     │
│  Final Signature: (R, s)            │
│                                     │
│  Verify: s·G = R + e·P              │
│                                     │
│  ✓ Signature Valid!                 │
└─────────────────────────────────────┘
```

## 🔢 Lagrange Interpolation

```
┌─────────────────────────────────────────────────────────────┐
│              Lagrange Coefficient Computation                │
└─────────────────────────────────────────────────────────────┘

Example: 2-of-3 wallet, signing with participants {1, 3}

For Participant 1:
┌──────────────────────────────────────┐
│ λ₁ = ∏(j/(j-1)) for j ∈ {3}         │
│                                      │
│ λ₁ = 3/(3-1)                         │
│    = 3/2                             │
│    = 1.5                             │
└──────────────────────────────────────┘

For Participant 3:
┌──────────────────────────────────────┐
│ λ₃ = ∏(j/(j-3)) for j ∈ {1}         │
│                                      │
│ λ₃ = 1/(1-3)                         │
│    = 1/(-2)                          │
│    = -0.5                            │
└──────────────────────────────────────┘

Verification:
┌──────────────────────────────────────┐
│ λ₁·f(1) + λ₃·f(3) = f(0)            │
│                                      │
│ 1.5·f(1) + (-0.5)·f(3) = f(0)       │
│                                      │
│ This reconstructs the secret!        │
└──────────────────────────────────────┘
```

## 🔐 VSS Verification

```
┌─────────────────────────────────────────────────────────────┐
│           Verifiable Secret Sharing (VSS)                    │
└─────────────────────────────────────────────────────────────┘

Dealer Publishes Commitments:
┌──────────────────────────────────────┐
│ C₀ = a₀ · G                          │
│ C₁ = a₁ · G                          │
│ C₂ = a₂ · G                          │
│ ...                                  │
│ Cₜ₋₁ = aₜ₋₁ · G                      │
└──────────────────────────────────────┘
                │
                ▼
Participant i Receives: share_i = f(i)
                │
                ▼
Participant i Verifies:
┌──────────────────────────────────────┐
│ Compute: share_i · G                 │
│                                      │
│ Expected:                            │
│ C₀ + C₁·i + C₂·i² + ... + Cₜ₋₁·iᵗ⁻¹  │
│                                      │
│ Verify: share_i·G == Expected        │
│                                      │
│ ✓ Share is valid!                    │
└──────────────────────────────────────┘
```

## 🌳 Threshold Schemes Visualization

```
┌─────────────────────────────────────────────────────────────┐
│                    2-of-3 Wallet                             │
└─────────────────────────────────────────────────────────────┘

Participants:
┌─────────┐  ┌─────────┐  ┌─────────┐
│ Share 1 │  │ Share 2 │  │ Share 3 │
└────┬────┘  └────┬────┘  └────┬────┘
     │            │            │
     └────────────┴────────────┘
                  │
         Any 2 can sign ✓

Valid Combinations:
┌─────────────────────────────────────┐
│ ✓ Share 1 + Share 2                 │
│ ✓ Share 1 + Share 3                 │
│ ✓ Share 2 + Share 3                 │
│                                     │
│ ✗ Share 1 alone                     │
│ ✗ Share 2 alone                     │
│ ✗ Share 3 alone                     │
└─────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│                    3-of-5 Wallet                             │
└─────────────────────────────────────────────────────────────┘

Participants:
┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐
│ 1 │ │ 2 │ │ 3 │ │ 4 │ │ 5 │
└─┬─┘ └─┬─┘ └─┬─┘ └─┬─┘ └─┬─┘
  └─────┴─────┴─────┴─────┘
              │
     Any 3 can sign ✓

Example Combinations:
┌─────────────────────────────────────┐
│ ✓ Shares 1, 2, 3                    │
│ ✓ Shares 1, 3, 5                    │
│ ✓ Shares 2, 4, 5                    │
│ ... (10 total combinations)         │
│                                     │
│ ✗ Shares 1, 2 (only 2)              │
│ ✗ Share 1 alone                     │
└─────────────────────────────────────┘
```

## 🔄 Transaction Flow

```
┌─────────────────────────────────────────────────────────────┐
│              Complete Transaction Flow                       │
└─────────────────────────────────────────────────────────────┘

1. Generate Wallet
   ┌──────────────┐
   │ Option 8     │
   │ Generate     │
   │ Fireblocks   │
   │ MPC Wallet   │
   └──────┬───────┘
          │
          ▼
   ┌──────────────┐
   │ 3 shares     │
   │ created      │
   └──────┬───────┘
          │
          ▼
2. Fund Wallet
   ┌──────────────┐
   │ Get address  │
   │ from share   │
   └──────┬───────┘
          │
          ▼
   ┌──────────────┐
   │ Use faucet   │
   │ to fund      │
   └──────┬───────┘
          │
          ▼
   ┌──────────────┐
   │ Wait for     │
   │ confirmation │
   └──────┬───────┘
          │
          ▼
3. Create Transaction
   ┌──────────────┐
   │ Option 9     │
   │ Send with    │
   │ Fireblocks   │
   │ MPC          │
   └──────┬───────┘
          │
          ▼
   ┌──────────────┐
   │ Load 2       │
   │ shares       │
   └──────┬───────┘
          │
          ▼
   ┌──────────────┐
   │ Fetch UTXOs  │
   │ from API     │
   └──────┬───────┘
          │
          ▼
   ┌──────────────┐
   │ Enter        │
   │ recipient &  │
   │ amount       │
   └──────┬───────┘
          │
          ▼
4. Sign Transaction
   ┌──────────────┐
   │ 4-round      │
   │ MPC signing  │
   │ protocol     │
   └──────┬───────┘
          │
          ▼
   ┌──────────────┐
   │ Schnorr      │
   │ signature    │
   │ created      │
   └──────┬───────┘
          │
          ▼
5. Broadcast
   ┌──────────────┐
   │ Option 7     │
   │ Broadcast    │
   │ to network   │
   └──────┬───────┘
          │
          ▼
   ┌──────────────┐
   │ Transaction  │
   │ confirmed    │
   └──────────────┘
```

## 🔐 Security Model

```
┌─────────────────────────────────────────────────────────────┐
│                    Security Layers                           │
└─────────────────────────────────────────────────────────────┘

Layer 1: Threshold Security
┌──────────────────────────────────────┐
│ Need t shares to sign                │
│ Attacker must compromise t locations │
│ Can tolerate n-t lost shares         │
└──────────────┬───────────────────────┘
               │
               ▼
Layer 2: Verifiable Shares
┌──────────────────────────────────────┐
│ VSS commitments verify shares        │
│ Detect invalid shares                │
│ Prevent dealer fraud                 │
└──────────────┬───────────────────────┘
               │
               ▼
Layer 3: Commitment Scheme
┌──────────────────────────────────────┐
│ Commit before revealing nonces       │
│ Prevents nonce manipulation          │
│ Ensures protocol fairness            │
└──────────────┬───────────────────────┘
               │
               ▼
Layer 4: Session Security
┌──────────────────────────────────────┐
│ Unique session ID per signing        │
│ Fresh nonces each time               │
│ Prevents replay attacks              │
└──────────────┬───────────────────────┘
               │
               ▼
Layer 5: Cryptographic Primitives
┌──────────────────────────────────────┐
│ BIP-340 Schnorr signatures           │
│ Taproot key tweaking                 │
│ Secure hash functions                │
└──────────────────────────────────────┘
```

## 📊 Data Flow

```
┌─────────────────────────────────────────────────────────────┐
│                      Data Flow Diagram                       │
└─────────────────────────────────────────────────────────────┘

Key Generation:
Random → Polynomial → Shares → VSS → Taproot → JSON Files

Signing:
JSON Files → Load Shares → Verify VSS → 4 Rounds → Signature

Broadcasting:
Signature → Transaction → Esplora API → Bitcoin Network

Verification:
Block Explorer → Confirmation → Success!
```

## 🎯 Component Interaction

```
┌─────────────────────────────────────────────────────────────┐
│                  Component Architecture                      │
└─────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────┐
│                         main.go                          │
│  ┌────────────────────────────────────────────────────┐  │
│  │              CLI Interface                         │  │
│  │  - Menu system                                     │  │
│  │  - User input handling                             │  │
│  │  - Transaction construction                        │  │
│  └────────────┬───────────────────────────────────────┘  │
└───────────────┼──────────────────────────────────────────┘
                │
                ▼
┌──────────────────────────────────────────────────────────┐
│                   mpc_fireblocks.go                      │
│  ┌────────────────────────────────────────────────────┐  │
│  │         Fireblocks MPC Implementation              │  │
│  │  - Shamir Secret Sharing                           │  │
│  │  - VSS verification                                │  │
│  │  - Lagrange interpolation                          │  │
│  │  - 4-round signing protocol                        │  │
│  └────────────┬───────────────────────────────────────┘  │
└───────────────┼──────────────────────────────────────────┘
                │
                ▼
┌──────────────────────────────────────────────────────────┐
│                  btcsuite Libraries                      │
│  ┌────────────────────────────────────────────────────┐  │
│  │  - btcec/v2: Elliptic curve operations            │  │
│  │  - schnorr: BIP-340 signatures                     │  │
│  │  - txscript: Taproot support                       │  │
│  │  - chaincfg: Network parameters                    │  │
│  └────────────┬───────────────────────────────────────┘  │
└───────────────┼──────────────────────────────────────────┘
                │
                ▼
┌──────────────────────────────────────────────────────────┐
│                  Bitcoin Testnet                         │
│  ┌────────────────────────────────────────────────────┐  │
│  │  - Blockstream Esplora API                         │  │
│  │  - UTXO fetching                                   │  │
│  │  - Transaction broadcasting                        │  │
│  └────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────┘
```

This architecture provides a clear separation of concerns and modular design for the Fireblocks-style MPC implementation!
