# Quick Start Guide - UTXO Fetcher

## ✅ Your Address Results

**Address:** `tb1pv8jv8lg2fxc2gzxyhpqwrdnhprlvrkkeenuv8v3un85fk0tkv9hqvssvmu`

**Found 4 UTXOs:**
1. `c4b53d515e2640fa7d8131909d0303a97d2b5124c13f3f4973052dbb18a83c7c:4759102` - 3,000 sats
2. `4ea464f3017342748713889263fd7340e716ca91a94da77ebfe9b3b13433ae38:4776535` - 243,461 sats
3. `77671cd28b5a27e413db5121da1b113fe4e16802dad8faf99bc7061b9ea994f2:4777995` - 79,193 sats
4. `9b4764e9013780e7880905868888580d719a97a635669213f83fb59326c20dae:4777999` - 3,000 sats

**Total:** 328,654 satoshis (0.00328654 BTC)

---

## How to Run

### Option 1: Simple Version (No Inscription Detection)

**Build:**
```bash
go build -o fetch_utxos_simple examples/fetch_utxos_simple/main.go
```

**Run:**
```bash
# Testnet address
./fetch_utxos_simple tb1pv8jv8lg2fxc2gzxyhpqwrdnhprlvrkkeenuv8v3un85fk0tkv9hqvssvmu

# Mainnet address
./fetch_utxos_simple bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh

# Export to JSON
./fetch_utxos_simple <address> --json
```

### Option 2: Full Version (With Inscription Detection)

**Note:** Requires a working Ordinals Indexer API endpoint.

**Build:**
```bash
go build -o fetch_utxos examples/fetch_utxos/main.go
```

**Run:**
```bash
./fetch_utxos <address>
```

---

## Using the Module in Your Code

### Simple UTXO Fetching

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "taproot-wallet-poc/internal/electrum"
)

func main() {
    ctx := context.Background()
    
    // Connect to Electrum (testnet)
    client, err := electrum.NewElectrumClient(ctx, "testnet.aranguren.org:51001")
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()
    
    // Fetch UTXOs
    utxos, err := client.ListUnspent(ctx, "tb1p...")
    if err != nil {
        log.Fatal(err)
    }
    
    // Process UTXOs
    for _, u := range utxos {
        fmt.Printf("%s:%d - %d sats\n", u.TxID, u.Vout, u.Value)
    }
}
```

### With Inscription Detection

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "taproot-wallet-poc/internal/electrum"
    "taproot-wallet-poc/internal/indexer"
    "taproot-wallet-poc/internal/utxo"
)

func main() {
    ctx := context.Background()
    
    // Setup clients
    electrumClient, _ := electrum.NewElectrumClient(ctx, "electrum.blockstream.info:50001")
    indexerClient := indexer.NewHTTPClient("https://api.ordinals.com")
    
    // Create manager
    manager := utxo.NewManager(electrumClient, indexerClient)
    
    // Fetch UTXOs with inscription data
    utxos, err := manager.FetchUTXOs(ctx, "bc1q...")
    if err != nil {
        log.Fatal(err)
    }
    
    // Check for inscriptions
    for _, u := range utxos {
        if u.IsSafeToSpend {
            fmt.Printf("✓ %s:%d - Safe to spend\n", u.TxID, u.Vout)
        } else {
            fmt.Printf("⚠️  %s:%d - Contains %d inscriptions\n", 
                u.TxID, u.Vout, len(u.Inscriptions))
        }
    }
}
```

---

## Electrum Servers

### Mainnet
- `electrum.blockstream.info:50001`
- `electrum.bitaroo.net:50001`
- `bitcoin.aranguren.org:50001`

### Testnet
- `testnet.aranguren.org:51001`
- `testnet.qtornado.com:51001`

---

## File Structure

```
taproot-wallet-poc/
├── examples/
│   ├── fetch_utxos_simple/    # Simple version (working)
│   │   ├── main.go
│   │   └── README.md
│   └── fetch_utxos/           # Full version (needs indexer)
│       ├── main.go
│       └── README.md
├── internal/
│   ├── utxo/                  # Core UTXO models
│   ├── electrum/              # Electrum client
│   ├── indexer/               # Ordinals Indexer client
│   ├── coinselection/         # Coin selection (future)
│   └── transaction/           # Transaction builder (future)
└── QUICK_START_GUIDE.md       # This file
```

---

## Next Steps

1. **Use the simple version** for basic UTXO fetching
2. **Set up an Ordinals Indexer** if you need inscription detection
3. **Implement coin selection** for transaction building
4. **Add transaction construction** for sending payments

---

## Troubleshooting

### Connection Issues

If you get connection errors, try a different Electrum server:

```go
// Try different servers
client, err := electrum.NewElectrumClient(ctx, "bitcoin.aranguren.org:50001")
```

### Testnet vs Mainnet

The tool auto-detects based on address prefix:
- `bc1...` = Mainnet
- `tb1...` = Testnet
- `1...` or `3...` = Mainnet (legacy)

### JSON Export

Add `--json` flag to export results:

```bash
./fetch_utxos_simple <address> --json
# Creates: utxos_<address>.json
```

---

## Success! 🎉

Your UTXO fetcher is working! You successfully retrieved 4 UTXOs from your testnet address.
