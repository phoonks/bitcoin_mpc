# Bitcoin Wallet Comparison: Single-Key vs MPC

## Executive Summary

This document compares traditional single-key Bitcoin wallets with MPC (Multi-Party Computation) wallets, helping you choose the right approach for your use case.

## Quick Comparison Table

| Feature | Single-Key Wallet | MPC Wallet (2-of-3) |
|---------|------------------|---------------------|
| **Security Level** | Medium | High |
| **Setup Complexity** | Simple | Complex |
| **Setup Time** | < 1 minute | 5-10 minutes |
| **Transaction Signing Time** | < 1 second | 2-5 seconds |
| **Transaction Fee** | Standard | Standard (same) |
| **On-chain Privacy** | Good | Good (identical) |
| **Single Point of Failure** | Yes ❌ | No ✅ |
| **Key Backup** | Single backup | Multiple shares |
| **Recovery Difficulty** | Easy | Moderate |
| **Operational Overhead** | Low | Medium-High |
| **Best For** | Personal use | Institutions |
| **Regulatory Compliance** | Basic | Strong |
| **Cost** | Low | Medium-High |

## Detailed Comparison

### 1. Security

#### Single-Key Wallet
```
Security Model:
┌─────────────────┐
│  Private Key    │  ← Single point of compromise
└─────────────────┘

Risks:
❌ Key theft = complete loss
❌ Key loss = permanent loss
❌ Malware/phishing vulnerability
❌ Single point of failure

Mitigations:
✅ Hardware wallet
✅ Strong encryption
✅ Secure backup
✅ Air-gapped storage
```

#### MPC Wallet (2-of-3)
```
Security Model:
┌─────────┐  ┌─────────┐  ┌─────────┐
│ Share 1 │  │ Share 2 │  │ Share 3 │
└─────────┘  └─────────┘  └─────────┘
     ↓            ↓            ↓
     └────────────┴────────────┘
              Threshold
           (Any 2 required)

Risks:
✅ 1 share theft = no loss
✅ 1 share loss = still functional
❌ 2+ shares compromised = loss
❌ 2+ shares lost = permanent loss

Mitigations:
✅ Geographic distribution
✅ HSM storage
✅ Access controls
✅ Audit logging
✅ No single point of failure
```

**Winner: MPC Wallet** - Significantly more secure due to distributed trust model

### 2. Setup and Usability

#### Single-Key Wallet
```
Setup Process:
1. Generate private key (1 second)
2. Derive address (instant)
3. Backup key (1 minute)
Total: ~2 minutes

Daily Operations:
- Send transaction: < 1 second
- Check balance: instant
- Backup: simple file copy
- Recovery: import private key

User Experience: ⭐⭐⭐⭐⭐
```

#### MPC Wallet
```
Setup Process:
1. Generate key shares (10 seconds)
2. Distribute shares securely (varies)
3. Setup HSMs/secure storage (hours-days)
4. Test signing (5 minutes)
5. Document procedures (30 minutes)
Total: Hours to days

Daily Operations:
- Send transaction: 2-5 seconds
- Check balance: instant
- Backup: multiple secure locations
- Recovery: coordinate multiple parties

User Experience: ⭐⭐⭐
```

**Winner: Single-Key Wallet** - Much simpler to set up and use

### 3. Cost Analysis

#### Single-Key Wallet
```
Setup Costs:
- Software: Free
- Hardware wallet (optional): $50-200
- Total: $0-200

Operational Costs:
- Transaction fees: Standard
- Maintenance: Minimal
- Annual cost: ~$0

Total 5-Year Cost: $0-200
```

#### MPC Wallet
```
Setup Costs:
- Software/licenses: $0-10,000
- HSMs (3x): $3,000-30,000
- Professional setup: $5,000-50,000
- Security audit: $10,000-100,000
- Total: $18,000-190,000

Operational Costs:
- Transaction fees: Standard (same)
- HSM maintenance: $1,000-5,000/year
- Personnel: $50,000-200,000/year
- Monitoring/tools: $5,000-20,000/year
- Annual cost: $56,000-225,000

Total 5-Year Cost: $298,000-1,315,000
```

**Winner: Single-Key Wallet** - Dramatically lower cost

### 4. Transaction Characteristics

#### Both Wallets (Identical)
```
On-chain Appearance:
- Transaction size: Same
- Fee calculation: Same
- Privacy level: Same (Taproot)
- Confirmation time: Same
- UTXO management: Same

Example Transaction:
Input:  tb1p... (Taproot address)
Output: tb1p... (recipient)
Change: tb1p... (sender)
Fee:    2000 sats

On-chain, MPC and single-key are indistinguishable!
```

**Winner: Tie** - Identical on-chain characteristics

### 5. Disaster Recovery

#### Single-Key Wallet
```
Scenario 1: Key Lost
├─ Have backup? → ✅ Restore
└─ No backup?   → ❌ Funds lost forever

Scenario 2: Key Stolen
└─ ❌ Funds stolen, cannot recover

Scenario 3: Key Corrupted
├─ Have backup? → ✅ Restore
└─ No backup?   → ❌ Funds lost

Recovery Success Rate: 50% (if backed up)
```

#### MPC Wallet (2-of-3)
```
Scenario 1: 1 Share Lost
└─ ✅ Still functional (2 shares remain)

Scenario 2: 1 Share Stolen
└─ ✅ Funds safe (need 2 shares)

Scenario 3: 2 Shares Lost
└─ ❌ Funds lost forever

Scenario 4: 2 Shares Stolen
└─ ❌ Funds stolen

Recovery Success Rate: 90% (threshold design)
```

**Winner: MPC Wallet** - Better fault tolerance

### 6. Regulatory Compliance

#### Single-Key Wallet
```
Compliance Features:
❌ No separation of duties
❌ Single person control
❌ Limited audit trail
❌ No multi-party approval
✅ Simple to audit

Suitable For:
- Personal use
- Small businesses
- Low regulatory requirements
```

#### MPC Wallet
```
Compliance Features:
✅ Separation of duties
✅ Multi-party approval
✅ Comprehensive audit logs
✅ Access controls
✅ Geographic distribution
✅ Meets institutional standards

Suitable For:
- Exchanges
- Custodians
- Financial institutions
- Regulated entities
- Corporate treasuries
```

**Winner: MPC Wallet** - Meets institutional compliance requirements

### 7. Performance

#### Single-Key Wallet
```
Key Generation:    < 1 second
Address Derivation: < 1 ms
Transaction Build:  < 100 ms
Signing:           < 10 ms
Broadcast:         < 500 ms
Total:             < 1 second

Throughput: 100+ tx/second
```

#### MPC Wallet (2-of-3)
```
Key Generation:    10 seconds
Address Derivation: < 1 ms
Transaction Build:  < 100 ms
UTXO Fetch:        500 ms
Round 1 (Commit):  500 ms
Round 2 (Reveal):  500 ms
Round 3 (Sign):    500 ms
Round 4 (Aggregate): 100 ms
Verification:      100 ms
Broadcast:         500 ms
Total:             2-5 seconds

Throughput: 10-20 tx/second
```

**Winner: Single-Key Wallet** - Faster signing

### 8. Privacy Considerations

#### Single-Key Wallet
```
Privacy Strengths:
✅ No external coordination
✅ No communication metadata
✅ Simple UTXO management

Privacy Risks:
❌ Address reuse if not careful
❌ UTXO consolidation patterns
❌ Timing analysis
```

#### MPC Wallet
```
Privacy Strengths:
✅ Same on-chain footprint
✅ No multi-sig reveal

Privacy Risks:
❌ Coordination metadata
❌ Multiple parties know address
❌ Communication patterns
❌ More complex UTXO management
```

**Winner: Tie** - Different trade-offs

## Use Case Recommendations

### Choose Single-Key Wallet If:

✅ Personal Bitcoin holdings
✅ Small to medium amounts (< $100k)
✅ You trust yourself with security
✅ Low regulatory requirements
✅ Need simple, fast operations
✅ Limited budget
✅ Learning/development
✅ Frequent transactions

**Example Users:**
- Individual Bitcoin holders
- Freelancers
- Small businesses
- Developers
- Hobbyists

### Choose MPC Wallet If:

✅ Institutional custody
✅ Large amounts (> $1M)
✅ Regulatory compliance required
✅ Multiple stakeholders
✅ Need separation of duties
✅ Can afford operational overhead
✅ Security is paramount
✅ Infrequent but high-value transactions

**Example Users:**
- Cryptocurrency exchanges
- Custodial services
- Corporate treasuries
- Investment funds
- DAOs with large treasuries
- Family offices

## Hybrid Approach

Many organizations use both:

```
┌─────────────────────────────────────┐
│         Organization Wallet         │
├─────────────────────────────────────┤
│                                     │
│  Hot Wallet (Single-Key)            │
│  - Daily operations                 │
│  - Small amounts                    │
│  - Fast transactions                │
│  - Amount: 1-5% of total            │
│                                     │
│  Cold Storage (MPC)                 │
│  - Long-term holdings               │
│  - Large amounts                    │
│  - Infrequent access                │
│  - Amount: 95-99% of total          │
│                                     │
└─────────────────────────────────────┘
```

## Migration Path

### From Single-Key to MPC

```
Phase 1: Planning (1-2 weeks)
- Assess requirements
- Choose threshold (e.g., 2-of-3)
- Select participants
- Budget approval

Phase 2: Setup (2-4 weeks)
- Procure HSMs
- Setup infrastructure
- Generate MPC wallet
- Test signing

Phase 3: Testing (1-2 weeks)
- Test with small amounts
- Verify all participants can sign
- Test recovery procedures
- Document processes

Phase 4: Migration (1 day)
- Transfer funds to MPC wallet
- Verify receipt
- Secure old wallet
- Update documentation

Phase 5: Operations (Ongoing)
- Monitor transactions
- Regular audits
- Participant training
- Continuous improvement
```

## Cost-Benefit Analysis

### Break-Even Analysis

```
MPC wallet makes financial sense when:

Annual Cost of MPC: $56,000 - $225,000
Risk of Single-Key Loss: 1-5% per year
Break-even Amount: $1.1M - $22.5M

If holdings > break-even amount:
→ MPC wallet is cost-effective

If holdings < break-even amount:
→ Single-key with good security practices
```

### Risk-Adjusted Returns

```
Single-Key Wallet:
- Annual risk of loss: 2-5%
- $1M holdings
- Expected annual loss: $20k-50k

MPC Wallet:
- Annual risk of loss: 0.1-0.5%
- $1M holdings
- Expected annual loss: $1k-5k
- Annual cost: $56k-225k
- Net cost: $52k-224k

For $1M: Single-key is cheaper
For $10M: MPC becomes attractive
For $100M: MPC is essential
```

## Conclusion

### Single-Key Wallet: Best For
- 🏠 Personal use
- 💰 Smaller amounts
- ⚡ Speed and simplicity
- 📚 Learning and development

### MPC Wallet: Best For
- 🏢 Institutional use
- 💎 Large amounts
- 🔒 Maximum security
- 📋 Regulatory compliance

### The Right Choice Depends On:
1. **Amount at stake** - Higher value → MPC
2. **Regulatory requirements** - Regulated → MPC
3. **Risk tolerance** - Low tolerance → MPC
4. **Operational capacity** - Can manage complexity → MPC
5. **Budget** - Limited → Single-key

### General Guidelines:

| Holdings | Recommendation |
|----------|---------------|
| < $10k | Single-key |
| $10k - $100k | Single-key with hardware wallet |
| $100k - $1M | Consider MPC if institutional |
| $1M - $10M | MPC recommended |
| > $10M | MPC essential |

Remember: This POC demonstrates both approaches for educational purposes. Production deployments require professional security review and proper implementation.
