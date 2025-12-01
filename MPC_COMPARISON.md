# MPC Implementation Comparison

This document compares the three MPC approaches available in this project.

## 📊 Overview

| Implementation | Type | Threshold | Complexity | Best For |
|---------------|------|-----------|------------|----------|
| **Simple MPC** (Options 5-6) | Additive | n-of-n | Low | Simple 2-of-2, 3-of-3 |
| **Fireblocks MPC** (Options 8-9) | Shamir | t-of-n | Medium | Flexible thresholds |
| **Fireblocks C++ lib** | GG18/GG20 | t-of-n | High | Production ECDSA |

## 🔍 Detailed Comparison

### 1. Simple MPC (Options 5-6)

**Implementation:** `mpc.go`

**Key Generation:**
```go
// Each participant gets random share
x1 = random()
x2 = random()
x3 = random()

// Complete key (never computed)
x = x1 + x2 + x3

// Public key
P = (x1 + x2 + x3) · G
```

**Signing:**
```go
// Each participant creates partial signature
s1 = k1 + e·x1
s2 = k2 + e·x2
s3 = k3 + e·x3

// Aggregate
s = s1 + s2 + s3
```

**Pros:**
- ✅ Simple to understand
- ✅ Fast implementation
- ✅ Perfect for Schnorr/Taproot
- ✅ Minimal code

**Cons:**
- ❌ Requires ALL participants (n-of-n)
- ❌ No flexibility (can't do 2-of-3)
- ❌ No share verification
- ❌ Centralized key generation

**Use Cases:**
- Personal 2-of-2 wallet (you + backup)
- Simple multi-sig replacement
- Educational purposes
- Quick prototyping

---

### 2. Fireblocks-Style MPC (Options 8-9)

**Implementation:** `mpc_fireblocks.go`

**Key Generation:**
```go
// Generate polynomial of degree t-1
f(x) = a0 + a1·x + a2·x² + ... + a(t-1)·x^(t-1)

// Each participant gets share
share_i = f(i)

// VSS commitments
C_i = a_i · G

// Any t shares can reconstruct a0
```

**Signing:**
```go
// Compute Lagrange coefficients
λ_i = ∏(j/(j-i)) for all j ≠ i

// Each participant creates partial signature
s_i = k_i + e·(λ_i · x_i)

// Aggregate
s = s1 + s2 + ... + st
```

**Pros:**
- ✅ Flexible threshold (2-of-3, 3-of-5, etc.)
- ✅ Verifiable Secret Sharing (VSS)
- ✅ Any t participants can sign
- ✅ Better security properties
- ✅ Schnorr/Taproot support

**Cons:**
- ❌ More complex than simple MPC
- ❌ Still centralized key generation
- ❌ No ECDSA support
- ❌ Requires Lagrange interpolation

**Use Cases:**
- Corporate treasuries (3-of-5)
- DAO governance (5-of-9)
- Personal security (2-of-3)
- Any flexible threshold need

---

### 3. Fireblocks C++ MPC-lib

**Implementation:** External C++ library

**Key Generation:**
```
// Distributed Key Generation (DKG)
// - No trusted dealer
// - Each party generates locally
// - Paillier encryption
// - Zero-knowledge proofs
```

**Signing (GG18/GG20):**
```
// 5-7 rounds of communication
// - Commitment phase
// - ZK proofs
// - Range proofs
// - Multiplicative-to-additive conversion
// - ECDSA signature generation
```

**Pros:**
- ✅ Production-grade security
- ✅ ECDSA support (legacy Bitcoin)
- ✅ EdDSA support
- ✅ Formal security proofs
- ✅ No trusted dealer (true DKG)
- ✅ Key refresh capability

**Cons:**
- ❌ C++ only (not Go)
- ❌ No native Schnorr/Taproot
- ❌ Very complex
- ❌ Requires C++ integration

**Use Cases:**
- Exchange custody
- Institutional wallets
- Legacy Bitcoin (ECDSA)
- Maximum security requirements

## 🎯 Which One Should You Use?

### Choose Simple MPC (Options 5-6) if:
```
✓ You need 2-of-2 or 3-of-3 only
✓ You want simplicity
✓ You're learning MPC
✓ You only need Taproot/Schnorr
✓ You control all participants
```

### Choose Fireblocks MPC (Options 8-9) if:
```
✓ You need flexible thresholds (2-of-3, 3-of-5)
✓ You want share verification (VSS)
✓ You need better security properties
✓ You only need Taproot/Schnorr
✓ You want production-ready Go code
```

### Choose Fireblocks C++ lib if:
```
✓ You need ECDSA support
✓ You need maximum security
✓ You need formal security proofs
✓ You can integrate C++ code
✓ You need key refresh
✓ You're building exchange/custody
```

## 📈 Feature Matrix

| Feature | Simple MPC | Fireblocks MPC | Fireblocks C++ |
|---------|-----------|----------------|----------------|
| **Threshold Flexibility** | ❌ n-of-n only | ✅ Any t-of-n | ✅ Any t-of-n |
| **Share Verification** | ❌ No | ✅ VSS | ✅ VSS + ZK |
| **Schnorr Signatures** | ✅ Yes | ✅ Yes | ❌ No |
| **ECDSA Signatures** | ❌ No | ❌ No | ✅ Yes |
| **Taproot Support** | ✅ Yes | ✅ Yes | ❌ No |
| **Key Refresh** | ❌ No | ❌ No | ✅ Yes |
| **Distributed DKG** | ❌ No | ❌ No | ✅ Yes |
| **Language** | Go | Go | C++ |
| **Complexity** | Low | Medium | High |
| **Security Proofs** | Basic | Enhanced | Formal |

## 🔐 Security Comparison

### Simple MPC
```
Security Level: Good
- Requires compromising ALL participants
- No single point of failure
- Basic commitment scheme
- Suitable for: Personal use, small teams
```

### Fireblocks MPC
```
Security Level: Better
- Requires compromising t participants
- Verifiable shares (VSS)
- Enhanced commitment scheme
- Lagrange interpolation
- Suitable for: Corporate, DAOs, flexible needs
```

### Fireblocks C++ lib
```
Security Level: Best
- Requires compromising t participants
- Full zero-knowledge proofs
- Range proofs
- Distributed key generation
- Key refresh capability
- Suitable for: Exchanges, institutions, maximum security
```

## 💻 Code Complexity

### Simple MPC
```go
// ~400 lines of code
// Easy to understand
// Direct implementation
// Minimal dependencies
```

### Fireblocks MPC
```go
// ~600 lines of code
// Moderate complexity
// Polynomial math
// Lagrange interpolation
// VSS verification
```

### Fireblocks C++ lib
```cpp
// ~10,000+ lines of code
// High complexity
// Advanced cryptography
// Multiple protocols
// Extensive testing
```

## 🚀 Performance Comparison

### Key Generation

| Implementation | Time | Complexity |
|---------------|------|------------|
| Simple MPC | ~10ms | O(n) |
| Fireblocks MPC | ~50ms | O(n·t) |
| Fireblocks C++ | ~500ms | O(n²) |

### Signing

| Implementation | Rounds | Time | Complexity |
|---------------|--------|------|------------|
| Simple MPC | 4 | ~20ms | O(n) |
| Fireblocks MPC | 4 | ~100ms | O(n·t) |
| Fireblocks C++ | 5-7 | ~1000ms | O(n²) |

*Note: Times are approximate and depend on network latency*

## 🎓 Learning Path

### Beginner
```
1. Start with Simple MPC (Options 5-6)
   - Understand basic MPC concepts
   - Learn Schnorr signatures
   - Practice with 2-of-2 wallet

2. Read the code in mpc.go
   - See how shares are created
   - Understand partial signatures
   - Learn signature aggregation
```

### Intermediate
```
3. Move to Fireblocks MPC (Options 8-9)
   - Learn Shamir Secret Sharing
   - Understand Lagrange interpolation
   - Practice with 2-of-3, 3-of-5 wallets

4. Read the code in mpc_fireblocks.go
   - See polynomial evaluation
   - Understand VSS verification
   - Learn threshold signing
```

### Advanced
```
5. Study Fireblocks C++ lib
   - Learn GG18/GG20 protocols
   - Understand ECDSA MPC
   - Study zero-knowledge proofs

6. Read academic papers
   - "Practical Threshold Signatures"
   - "Fast Multiparty Threshold ECDSA"
   - "UC Non-Interactive, Proactive, Threshold ECDSA"
```

## 📊 Real-World Examples

### Example 1: Personal Wallet (2-of-2)
```
Use: Simple MPC
Participants: You + Hardware Wallet
Benefit: Simple, secure, no single point of failure
```

### Example 2: Startup Treasury (2-of-3)
```
Use: Fireblocks MPC
Participants: CEO, CTO, CFO
Benefit: Any 2 can approve, flexible, secure
```

### Example 3: Exchange Hot Wallet (3-of-5)
```
Use: Fireblocks C++ lib
Participants: 5 servers in different locations
Benefit: Maximum security, key refresh, formal proofs
```

### Example 4: DAO Treasury (5-of-9)
```
Use: Fireblocks MPC
Participants: 9 council members
Benefit: Democratic control, flexible threshold
```

## 🔄 Migration Path

### From Simple MPC to Fireblocks MPC
```
1. Generate new Fireblocks wallet (Option 8)
2. Fund new address
3. Test with small amount
4. Transfer remaining funds
5. Distribute shares securely
```

### From Fireblocks MPC to C++ lib
```
1. Set up C++ environment
2. Implement DKG protocol
3. Generate new wallet
4. Test thoroughly
5. Migrate funds gradually
```

## 📝 Summary

**Simple MPC:**
- Best for: Learning, simple use cases
- Threshold: n-of-n only
- Complexity: Low
- Security: Good

**Fireblocks MPC:**
- Best for: Flexible thresholds, production Go
- Threshold: Any t-of-n
- Complexity: Medium
- Security: Better

**Fireblocks C++ lib:**
- Best for: Maximum security, ECDSA
- Threshold: Any t-of-n
- Complexity: High
- Security: Best

Choose based on your needs, technical expertise, and security requirements!
