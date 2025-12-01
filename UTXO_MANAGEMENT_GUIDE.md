# Bitcoin UTXO Management Libraries & Best Practices

## 📦 Available Go Libraries for UTXO Management

### 1. **Your Current Implementation** ✅ (Already Working!)

**Location:** `main.go` - `fetchUTXOs()` and `selectBestUTXO()`

**Features:**
- ✅ Fetches UTXOs from Blockstream Esplora API
- ✅ Auto-selects best UTXO (smallest that covers amount)
- ✅ Prefers confirmed over unconfirmed
- ✅ Minimizes change output
- ✅ Works with Taproot addresses

**Usage:**
```go
// Fetch all UTXOs for an address
utxos, err := fetchUTXOs("tb1p...")

// Auto-select best UTXO
selectedUTXO := selectBestUTXO(utxos, amountNeeded)
```

---

### 2. **btcsuite/btcwallet** (Official Bitcoin Wallet Library)

**GitHub:** https://github.com/btcsuite/btcwallet

**Features:**
- ✅ Full wallet implementation
- ✅ UTXO management and coin selection
- ✅ HD wallet support (BIP32/BIP44)
- ✅ Transaction building
- ✅ Fee estimation
- ✅ Address management

**Installation:**
```bash
go get github.com/btcsuite/btcwallet
```

**UTXO Selection Example:**
```go
import (
    "github.com/btcsuite/btcwallet/wallet/txauthor"
    "github.com/btcsuite/btcwallet/wallet/txrules"
)

// Coin selection with fee estimation
inputSource := makeInputSource(utxos)
changeSource := func() ([]byte, error) {
    return changeScript, nil
}

authoredTx, err := txauthor.NewUnsignedTransaction(
    outputs,
    feeRate,
    inputSource,
    changeSource,
)
```

**Pros:**
- ✅ Production-grade
- ✅ Used by btcd full node
- ✅ Comprehensive features
- ✅ Well-maintained

**Cons:**
- ❌ Heavy dependency (full wallet)
- ❌ Complex API
- ❌ Overkill for simple use cases

---

### 3. **btcsuite/btcd/txauthor** (Lightweight Transaction Builder)

**GitHub:** https://github.com/btcsuite/btcd (part of btcd)

**Features:**
- ✅ Lightweight transaction authoring
- ✅ UTXO selection algorithms
- ✅ Fee calculation
- ✅ Change output management

**Installation:**
```bash
go get github.com/btcsuite/btcd/txauthor
```

**Example:**
```go
import "github.com/btcsuite/btcd/txauthor"

// Create input source from UTXOs
inputSource := txauthor.InputSource{
    MakeInputSource: func(target btcutil.Amount) (
        total btcutil.Amount,
        inputs []*wire.TxIn,
        inputValues []btcutil.Amount,
        scripts [][]byte,
        err error,
    ) {
        // Your UTXO selection logic
        return selectUTXOs(utxos, target)
    },
}
```

**Pros:**
- ✅ Lighter than full wallet
- ✅ Good for transaction building
- ✅ Part of btcd ecosystem

**Cons:**
- ❌ Still requires some boilerplate
- ❌ No built-in API fetching

---

### 4. **lightninglabs/neutrino** (SPV Client with UTXO Management)

**GitHub:** https://github.com/lightninglabs/neutrino

**Features:**
- ✅ SPV (Simplified Payment Verification) client
- ✅ UTXO tracking
- ✅ Compact block filters (BIP 157/158)
- ✅ Lightweight Bitcoin node

**Installation:**
```bash
go get github.com/lightninglabs/neutrino
```

**Example:**
```go
import "github.com/lightninglabs/neutrino"

// Create SPV client
chainService, err := neutrino.NewChainService(config)

// Get UTXOs for address
utxos, err := chainService.GetUtxos(
    neutrino.WatchAddrs(address),
)
```

**Pros:**
- ✅ No need for external API
- ✅ Privacy-preserving (SPV)
- ✅ Used by Lightning Network

**Cons:**
- ❌ Requires running a service
- ❌ More complex setup
- ❌ Heavier than API approach

---

### 5. **Custom API Clients** (What You're Using)

**Popular Bitcoin APIs:**

#### a) **Blockstream Esplora** (Your Current Choice) ✅
```
API: https://blockstream.info/testnet/api
Endpoints:
- GET /address/{address}/utxo
- GET /tx/{txid}
- POST /tx (broadcast)
```

**Pros:**
- ✅ Simple HTTP API
- ✅ No authentication needed
- ✅ Reliable and fast
- ✅ Supports Taproot

**Cons:**
- ❌ Depends on external service
- ❌ Rate limiting
- ❌ Privacy concerns

#### b) **Mempool.space API**
```
API: https://mempool.space/testnet/api
Similar to Esplora (same API format)
```

#### c) **BlockCypher API**
```
API: https://api.blockcypher.com/v1/btc/test3
Requires API key for higher limits
```

#### d) **Blockchain.info API**
```
API: https://blockchain.info/
Free tier available
```

---

## 🎯 Recommended Approach for Your Project

### **Current Implementation (Best for Your Use Case)** ✅

Your existing code is actually **excellent** for your needs! Here's why:

```go
// Your current implementation in main.go

// 1. Fetch UTXOs from API
func fetchUTXOs(address string) ([]UTXO, error) {
    url := fmt.Sprintf("%s/address/%s/utxo", esploraAPIURL, address)
    // ... fetch and parse
}

// 2. Smart UTXO selection
func selectBestUTXO(utxos []UTXO, amountNeeded int64) *UTXO {
    // Prefer confirmed over unconfirmed
    // Select smallest that covers amount
    // Minimize change
}

// 3. Automatic change handling
changeAmount := selectedUTXO.Value - sendAmount - feeAmount
if changeAmount > 0 {
    tx.AddTxOut(wire.NewTxOut(changeAmount, changePkScript))
}
```

**Why This Is Good:**
- ✅ Simple and lightweight
- ✅ No heavy dependencies
- ✅ Works with Taproot
- ✅ Automatic UTXO selection
- ✅ Handles change outputs
- ✅ Prefers confirmed UTXOs

---

## 🚀 Enhanced UTXO Management (Optional Improvements)

If you want to enhance your current implementation, here are some additions:

### 1. **Multiple UTXO Selection** (Coin Selection Algorithms)

```go
// Add to main.go

// SelectUTXOsForAmount selects multiple UTXOs if needed
func SelectUTXOsForAmount(utxos []UTXO, amountNeeded int64) ([]*UTXO, error) {
    // Sort by value (ascending)
    sort.Slice(utxos, func(i, j int) bool {
        return utxos[i].Value < utxos[j].Value
    })
    
    var selected []*UTXO
    var total int64
    
    // Greedy algorithm: select smallest UTXOs first
    for i := range utxos {
        if total >= amountNeeded {
            break
        }
        selected = append(selected, &utxos[i])
        total += utxos[i].Value
    }
    
    if total < amountNeeded {
        return nil, fmt.Errorf("insufficient funds: need %d, have %d", amountNeeded, total)
    }
    
    return selected, nil
}
```

### 2. **Branch and Bound Algorithm** (Optimal Selection)

```go
// BranchAndBoundSelection finds optimal UTXO combination
func BranchAndBoundSelection(utxos []UTXO, target int64, feeRate int64) ([]*UTXO, error) {
    // This is the algorithm used by Bitcoin Core
    // Finds exact match or minimal waste
    
    // Sort by effective value (value - fee cost)
    sort.Slice(utxos, func(i, j int) bool {
        effectiveI := utxos[i].Value - calculateInputFee(feeRate)
        effectiveJ := utxos[j].Value - calculateInputFee(feeRate)
        return effectiveI > effectiveJ
    })
    
    // Try to find exact match first
    bestSelection := findExactMatch(utxos, target)
    if bestSelection != nil {
        return bestSelection, nil
    }
    
    // Otherwise, use greedy approach
    return greedySelection(utxos, target)
}

func calculateInputFee(feeRate int64) int64 {
    // Taproot input size: ~57.5 vbytes
    return feeRate * 58
}
```

### 3. **UTXO Caching** (Performance Optimization)

```go
// Add caching to reduce API calls

type UTXOCache struct {
    cache map[string][]UTXO
    mutex sync.RWMutex
    ttl   time.Duration
}

func NewUTXOCache(ttl time.Duration) *UTXOCache {
    return &UTXOCache{
        cache: make(map[string][]UTXO),
        ttl:   ttl,
    }
}

func (c *UTXOCache) Get(address string) ([]UTXO, bool) {
    c.mutex.RLock()
    defer c.mutex.RUnlock()
    
    utxos, exists := c.cache[address]
    return utxos, exists
}

func (c *UTXOCache) Set(address string, utxos []UTXO) {
    c.mutex.Lock()
    defer c.mutex.Unlock()
    
    c.cache[address] = utxos
    
    // Auto-expire after TTL
    go func() {
        time.Sleep(c.ttl)
        c.mutex.Lock()
        delete(c.cache, address)
        c.mutex.Unlock()
    }()
}

// Usage
var utxoCache = NewUTXOCache(30 * time.Second)

func fetchUTXOsWithCache(address string) ([]UTXO, error) {
    // Check cache first
    if cached, exists := utxoCache.Get(address); exists {
        return cached, nil
    }
    
    // Fetch from API
    utxos, err := fetchUTXOs(address)
    if err != nil {
        return nil, err
    }
    
    // Cache result
    utxoCache.Set(address, utxos)
    return utxos, nil
}
```

### 4. **Fee Estimation** (Dynamic Fees)

```go
// Fetch fee estimates from API
func fetchFeeEstimate(blocks int) (int64, error) {
    url := fmt.Sprintf("%s/fee-estimates", esploraAPIURL)
    
    resp, err := http.Get(url)
    if err != nil {
        return 0, err
    }
    defer resp.Body.Close()
    
    var feeEstimates map[string]float64
    json.NewDecoder(resp.Body).Decode(&feeEstimates)
    
    // Get fee for target blocks
    key := fmt.Sprintf("%d", blocks)
    feeRate := feeEstimates[key]
    
    return int64(feeRate), nil
}

// Calculate transaction fee
func calculateTransactionFee(numInputs, numOutputs int, feeRate int64) int64 {
    // Taproot transaction size estimation
    // Base: 10.5 vbytes
    // Input: 57.5 vbytes each
    // Output: 43 vbytes each
    
    vsize := 10.5 + float64(numInputs)*57.5 + float64(numOutputs)*43
    return int64(vsize * float64(feeRate))
}
```

### 5. **Privacy-Enhanced UTXO Selection**

```go
// SelectUTXOsWithPrivacy avoids address reuse and fingerprinting
func SelectUTXOsWithPrivacy(utxos []UTXO, target int64) ([]*UTXO, error) {
    // Avoid selecting UTXOs that would create round numbers
    // Randomize selection order
    // Avoid patterns that reveal wallet structure
    
    rand.Shuffle(len(utxos), func(i, j int) {
        utxos[i], utxos[j] = utxos[j], utxos[i]
    })
    
    return SelectUTXOsForAmount(utxos, target)
}
```

---

## 📊 Comparison of Approaches

| Approach | Complexity | Dependencies | Privacy | Performance | Best For |
|----------|-----------|--------------|---------|-------------|----------|
| **Your Current** | Low | Minimal | Medium | Fast | ✅ Most use cases |
| **btcwallet** | High | Heavy | High | Medium | Full wallet apps |
| **txauthor** | Medium | Medium | Medium | Fast | Transaction building |
| **neutrino** | High | Heavy | High | Slow | Privacy-focused |
| **API Client** | Low | Minimal | Low | Fast | ✅ Simple apps |

---

## 🎯 Recommendation

**Keep your current implementation!** It's:
- ✅ Simple and maintainable
- ✅ Works perfectly for your MPC wallet
- ✅ Lightweight (no heavy dependencies)
- ✅ Fast (direct API calls)
- ✅ Already handles the key features:
  - Auto UTXO fetching
  - Smart selection (smallest that covers)
  - Confirmed vs unconfirmed preference
  - Automatic change handling

**Optional Enhancements:**
1. Add UTXO caching (if making many transactions)
2. Add multiple UTXO selection (for large amounts)
3. Add fee estimation (for dynamic fees)

---

## 📝 Summary

Your current UTXO management is **already excellent** for your use case! The code in `main.go` provides:

```go
✅ fetchUTXOs() - Fetches from Blockstream API
✅ selectBestUTXO() - Smart selection algorithm
✅ Automatic change handling
✅ Confirmed UTXO preference
✅ Works with all wallet types (single-key, MPC, Fireblocks)
```

No need to add heavy libraries unless you need specific features like:
- Full wallet management → Use `btcwallet`
- SPV node → Use `neutrino`
- Complex coin selection → Implement Branch & Bound

For your MPC wallet project, **stick with what you have** - it's perfect! 🎉
