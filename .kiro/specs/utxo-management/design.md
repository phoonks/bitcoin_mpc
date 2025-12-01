# Design Document: UTXO Management Module

## Overview

The UTXO Management Module is a Golang-based system that provides comprehensive management of Bitcoin unspent transaction outputs with special handling for Ordinals inscriptions. The module integrates with external Ordinals indexer APIs to fetch UTXO data, implements intelligent coin selection algorithms, and provides transaction construction capabilities while protecting valuable inscriptions from accidental spending.

The system is designed as a modular, reusable library that can be integrated into Bitcoin wallet applications requiring advanced UTXO management and Ordinals awareness.

## Architecture

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                     Wallet Application                       │
└───────────────────────────┬─────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────┐
│                  UTXO Management Module                      │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │   UTXO       │  │     Coin     │  │ Transaction  │     │
│  │   Manager    │──│   Selection  │──│   Builder    │     │
│  │              │  │    Engine    │  │              │     │
│  └──────┬───────┘  └──────────────┘  └──────────────┘     │
│         │                                                    │
│  ┌──────▼───────┐                                          │
│  │   Storage    │                                          │
│  │   Layer      │                                          │
│  └──────────────┘                                          │
└───────────────────────────┬─────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────┐
│              External Services & Dependencies                │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │  Ordinals    │  │    btcd      │  │   Local      │     │
│  │  Indexer API │  │   Library    │  │   Storage    │     │
│  └──────────────┘  └──────────────┘  └──────────────┘     │
└─────────────────────────────────────────────────────────────┘
```

### Component Responsibilities

1. **UTXO Manager**: Orchestrates UTXO fetching, storage, and state management
2. **Coin Selection Engine**: Implements algorithms for selecting appropriate UTXOs for transactions
3. **Transaction Builder**: Constructs and signs Bitcoin transactions
4. **Storage Layer**: Persists UTXO state and user preferences

## Components and Interfaces

### 1. Data Models

#### Inscription Structure
```go
// Inscription represents an Ordinals inscription embedded in a UTXO
type Inscription struct {
    ID     string `json:"inscription_id"` // Unique inscription identifier
    Offset uint64 `json:"offset"`         // Byte offset within the UTXO
}
```

#### UTXO Structure
```go
// UTXO represents an unspent transaction output with inscription awareness
type UTXO struct {
    // Core transaction data
    TxID         string `json:"txid"`          // Transaction hash
    Vout         uint32 `json:"vout"`          // Output index
    Value        int64  `json:"value"`         // Value in satoshis
    Address      string `json:"address"`       // Receiving address
    ScriptPubkey []byte `json:"script_pubkey"` // Locking script
    
    // Inscription data
    Inscriptions []Inscription `json:"inscriptions"`
    
    // Management flags
    IsSafeToSpend bool `json:"is_safe_to_spend"` // False if contains inscriptions
    IsFrozen      bool `json:"is_frozen"`        // User-controlled lock
}

// Key returns a unique identifier for the UTXO
func (u *UTXO) Key() string {
    return fmt.Sprintf("%s:%d", u.TxID, u.Vout)
}

// HasInscriptions returns true if the UTXO contains any inscriptions
func (u *UTXO) HasInscriptions() bool {
    return len(u.Inscriptions) > 0
}
```

### 2. UTXO Manager

#### Interface
```go
// UTXOManager handles UTXO retrieval, storage, and state management
type UTXOManager interface {
    // FetchUTXOs retrieves all UTXOs for a given address
    FetchUTXOs(ctx context.Context, address string) ([]UTXO, error)
    
    // GetUTXOs returns all stored UTXOs for an address
    GetUTXOs(address string) ([]UTXO, error)
    
    // GetUTXO returns a specific UTXO by transaction ID and output index
    GetUTXO(txid string, vout uint32) (*UTXO, error)
    
    // FreezeUTXO marks a UTXO as frozen
    FreezeUTXO(txid string, vout uint32) error
    
    // UnfreezeUTXO removes the frozen flag from a UTXO
    UnfreezeUTXO(txid string, vout uint32) error
    
    // RefreshUTXOs updates UTXO data from the indexer
    RefreshUTXOs(ctx context.Context, address string) error
}
```

#### Implementation Details
- Uses go-electrum client to query transaction history and UTXOs from Electrum servers
- Converts Bitcoin address to scripthash for Electrum queries
- Uses HTTP client to fetch inscription metadata from Ordinals Indexer API
- Implements retry logic with exponential backoff for API failures
- Caches UTXO data in memory for fast access
- Delegates persistence to Storage Layer
- Initializes IsSafeToSpend flag based on inscription presence
- Loads frozen state from persistent storage on initialization

**UTXO Fetching Flow:**
1. Convert address to scripthash: `sha256(scriptPubKey)`
2. Query Electrum: `blockchain.scripthash.listunspent(scripthash)`
3. Parse Electrum response to get UTXOs (txid, vout, value, height)
4. Query Ordinals Indexer for inscription data for each UTXO
5. Merge data and initialize IsSafeToSpend flags
6. Persist to storage

### 3. Coin Selection Engine

#### Interface
```go
// CoinSelector selects UTXOs for transaction construction
type CoinSelector interface {
    // SelectForPayment selects UTXOs for a standard Bitcoin payment
    SelectForPayment(targetAmount int64, feeRate float64, utxos []UTXO) ([]UTXO, error)
    
    // SelectForInscriptionTransfer selects UTXOs for transferring an inscription
    SelectForInscriptionTransfer(inscribedUTXO UTXO, feeRate float64, utxos []UTXO) ([]UTXO, error)
}

// SelectionStrategy defines the coin selection algorithm
type SelectionStrategy int

const (
    SmallestFirst SelectionStrategy = iota // Minimize UTXO fragmentation
    LargestFirst                            // Minimize transaction size
    BranchAndBound                          // Optimize for exact match
)
```

#### Implementation Details

**Standard Payment Selection:**
1. Filter UTXOs: `IsSafeToSpend == true && IsFrozen == false`
2. Sort UTXOs based on selected strategy
3. Accumulate UTXOs until target amount + fees is reached
4. Return error if insufficient funds

**Inscription Transfer Selection:**
1. Use the specified inscribed UTXO as primary input
2. Calculate total required: postage value + network fees
3. If inscribed UTXO value < required:
   - Select additional safe UTXOs to cover deficit
   - Filter: `IsSafeToSpend == true && IsFrozen == false`
4. Return selected UTXOs

**Fee Estimation:**
- Calculate transaction size: `(inputs * 148) + (outputs * 34) + 10` bytes
- Compute fee: `size * feeRate`
- Add fee to target amount for selection

### 4. Transaction Builder

#### Interface
```go
// TransactionBuilder constructs and signs Bitcoin transactions
type TransactionBuilder interface {
    // BuildTransaction creates an unsigned transaction from selected UTXOs
    BuildTransaction(inputs []UTXO, outputs []TxOutput) (*wire.MsgTx, error)
    
    // SignTransaction signs a transaction with provided private keys
    SignTransaction(tx *wire.MsgTx, privKeys []*btcec.PrivateKey) error
    
    // BuildPSBT creates a Partially Signed Bitcoin Transaction
    BuildPSBT(inputs []UTXO, outputs []TxOutput) (*psbt.Packet, error)
    
    // SerializeTransaction converts a signed transaction to bytes
    SerializeTransaction(tx *wire.MsgTx) ([]byte, error)
}

// TxOutput represents a transaction output
type TxOutput struct {
    Address string // Recipient address
    Value   int64  // Amount in satoshis
}
```

#### Implementation Details

**Transaction Construction:**
1. Create `wire.MsgTx` with version 2
2. For each input UTXO:
   - Create `wire.TxIn` with TxID and Vout
   - Set sequence number (0xfffffffd for RBF)
3. For each output:
   - Decode address to script pubkey
   - Create `wire.TxOut` with value and script
4. Return unsigned transaction

**Transaction Signing:**
1. For each input:
   - Retrieve corresponding UTXO script pubkey
   - Determine script type (P2PKH, P2WPKH, P2SH, etc.)
   - Create signature hash
   - Sign with private key using ECDSA
   - Build witness or script signature
2. Validate all signatures
3. Return signed transaction

**PSBT Support:**
- Create PSBT packet from unsigned transaction
- Add input metadata (previous output, script pubkey)
- Add output metadata
- Return PSBT for external signing (hardware wallets)

### 5. Storage Layer

#### Interface
```go
// Storage handles persistence of UTXO state
type Storage interface {
    // SaveUTXO persists a UTXO
    SaveUTXO(utxo *UTXO) error
    
    // SaveUTXOs persists multiple UTXOs
    SaveUTXOs(utxos []UTXO) error
    
    // LoadUTXOs retrieves all UTXOs for an address
    LoadUTXOs(address string) ([]UTXO, error)
    
    // LoadUTXO retrieves a specific UTXO
    LoadUTXO(txid string, vout uint32) (*UTXO, error)
    
    // DeleteUTXO removes a UTXO (when spent)
    DeleteUTXO(txid string, vout uint32) error
}
```

#### Implementation Options

**Option 1: JSON File Storage (Simple)**
- Store UTXOs as JSON files in a directory structure
- One file per address: `utxos/{address}.json`
- Pros: Simple, no dependencies, human-readable
- Cons: Not suitable for large datasets, no transactions

**Option 2: BoltDB (Recommended)**
- Embedded key-value database
- Bucket structure: `utxos/{address}/{txid:vout}`
- Pros: Fast, transactional, embedded
- Cons: Binary format

**Option 3: SQLite**
- Embedded relational database
- Schema: `utxos` table with indexed columns
- Pros: SQL queries, relational integrity
- Cons: Slightly heavier than BoltDB

**Recommended: BoltDB** for balance of performance, simplicity, and reliability.

## Data Models

### UTXO Lifecycle States

```
┌─────────────┐
│   Fetched   │ (From Ordinals Indexer)
└──────┬──────┘
       │
       ▼
┌─────────────┐
│  Evaluated  │ (IsSafeToSpend set based on inscriptions)
└──────┬──────┘
       │
       ▼
┌─────────────┐
│   Stored    │ (Persisted with frozen state)
└──────┬──────┘
       │
       ├──────────────┐
       │              │
       ▼              ▼
┌─────────────┐  ┌─────────────┐
│  Available  │  │   Frozen    │ (User-locked)
└──────┬──────┘  └─────────────┘
       │
       ▼
┌─────────────┐
│   Selected  │ (For transaction)
└──────┬──────┘
       │
       ▼
┌─────────────┐
│    Spent    │ (Removed from storage)
└─────────────┘
```

## Error Handling

### Error Types

```go
// Error types for UTXO management
var (
    ErrInsufficientFunds    = errors.New("insufficient funds for transaction")
    ErrNoSafeUTXOs          = errors.New("no safe UTXOs available")
    ErrUTXONotFound         = errors.New("UTXO not found")
    ErrIndexerUnavailable   = errors.New("ordinals indexer unavailable")
    ErrInvalidAddress       = errors.New("invalid Bitcoin address")
    ErrSigningFailed        = errors.New("transaction signing failed")
    ErrStorageFailed        = errors.New("storage operation failed")
)
```

### Error Handling Strategy

1. **API Failures**: Retry with exponential backoff (3 attempts), then return error
2. **Insufficient Funds**: Return descriptive error with available vs required amounts
3. **Storage Failures**: Log error, attempt recovery, return error to caller
4. **Signing Failures**: Return error with specific input that failed
5. **Invalid Input**: Validate early and return descriptive errors

### Logging

- Use structured logging (e.g., `logrus` or `zap`)
- Log levels:
  - DEBUG: API requests/responses, coin selection details
  - INFO: UTXO fetches, transaction construction
  - WARN: Retry attempts, degraded functionality
  - ERROR: API failures, storage errors, signing failures

## Testing Strategy

### Unit Tests

1. **UTXO Manager Tests**
   - Mock HTTP client for API responses
   - Test inscription detection logic
   - Test freeze/unfreeze operations
   - Test state persistence and loading

2. **Coin Selection Tests**
   - Test filtering logic (safe, frozen)
   - Test different selection strategies
   - Test edge cases (exact amount, insufficient funds)
   - Test inscription transfer selection

3. **Transaction Builder Tests**
   - Test transaction construction with various input/output combinations
   - Test signing with different script types
   - Test PSBT creation
   - Test serialization

4. **Storage Tests**
   - Test CRUD operations
   - Test concurrent access
   - Test data integrity

### Integration Tests

1. **End-to-End Flow**
   - Fetch UTXOs → Select coins → Build transaction → Sign → Serialize
   - Test with real testnet data (mocked indexer)

2. **Ordinals Indexer Integration**
   - Test with actual API responses (recorded fixtures)
   - Test error handling and retries

### Test Data

- Create fixtures with various UTXO scenarios:
  - Standard UTXOs only
  - Mix of standard and inscribed UTXOs
  - All inscribed UTXOs
  - Frozen UTXOs
  - Edge cases (dust amounts, large values)

## Dependencies

### External Libraries

```go
require (
    github.com/btcsuite/btcd v0.23.4
    github.com/btcsuite/btcd/btcec/v2 v2.3.2
    github.com/btcsuite/btcd/btcutil v1.1.3
    github.com/btcsuite/btcd/chaincfg/chainhash v1.0.2
    github.com/btcsuite/btcd/txscript v1.1.3
    github.com/btcsuite/btcd/wire v1.1.3
    github.com/checksum0/go-electrum v1.0.0  // For Electrum server queries
    go.etcd.io/bbolt v1.3.7  // For BoltDB storage
)
```

### API Dependencies

**Option 1: Ordinals Indexer API (Recommended for Inscription Data)**
- External service providing UTXO and inscription data
- Endpoint example: `https://api.ordinals.com/v1/address/{address}/utxos`
- Response format: JSON with UTXO array including inscription metadata
- Rate limiting: Implement client-side rate limiting and caching
- Pros: Includes inscription metadata, single API call
- Cons: Centralized, requires trust in indexer

**Option 2: go-electrum + Ordinals Indexer (Hybrid Approach - Recommended)**
- Use `go-electrum` to query transaction history and UTXOs from Electrum servers
- Use Ordinals Indexer API only for inscription metadata
- Pros: More decentralized for UTXO data, verifiable
- Cons: Requires two data sources, more complex

**Option 3: go-electrum Only**
- Use `go-electrum` for all UTXO queries
- No inscription awareness (standard Bitcoin wallet)
- Pros: Fully decentralized, no external API dependencies
- Cons: Cannot detect inscriptions

**Recommended Approach: Hybrid (Option 2)**
1. Query transaction history using go-electrum: `blockchain.scripthash.get_history`
2. Get UTXO details using go-electrum: `blockchain.scripthash.listunspent`
3. Enrich UTXO data with inscription metadata from Ordinals Indexer
4. Fallback to Option 1 if go-electrum unavailable

## Security Considerations

1. **Private Key Handling**
   - Never log or persist private keys
   - Use secure memory for key operations
   - Support hardware wallet integration via PSBT

2. **Inscription Protection**
   - Default to safe: Mark inscribed UTXOs as unsafe
   - Require explicit user confirmation for spending inscribed UTXOs
   - Validate inscription data from indexer

3. **Input Validation**
   - Validate all addresses before use
   - Sanitize API responses
   - Validate transaction amounts (prevent overflow)

4. **Storage Security**
   - Encrypt sensitive data at rest (optional)
   - Use file permissions to protect storage files
   - Implement atomic writes to prevent corruption

## Performance Considerations

1. **Caching**
   - Cache UTXO data in memory
   - Implement TTL for cache invalidation
   - Refresh on user request or periodic intervals

2. **Concurrent Access**
   - Use mutex for UTXO state modifications
   - Support concurrent read operations
   - Implement connection pooling for storage

3. **Optimization**
   - Index UTXOs by address for fast lookup
   - Use efficient coin selection algorithms
   - Batch API requests when possible

## Future Enhancements

1. **Advanced Coin Selection**
   - Privacy-focused selection (avoid address reuse)
   - CoinJoin support
   - Custom selection strategies

2. **Multi-Address Support**
   - Manage UTXOs across multiple addresses
   - Hierarchical deterministic (HD) wallet integration

3. **RBF Support**
   - Replace-by-fee transaction bumping
   - Track pending transactions

4. **Mempool Awareness**
   - Track unconfirmed transactions
   - Adjust available balance accordingly
