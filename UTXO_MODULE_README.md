# Bitcoin UTXO Management Module

A stateless, lightweight Golang module for fetching and managing Bitcoin UTXOs with Ordinals inscription awareness.

## Features

✅ **Stateless Design** - No data storage, just fetch and return  
✅ **Electrum Integration** - Query UTXOs from decentralized Electrum servers  
✅ **Inscription Awareness** - Automatically detect Ordinals/BRC-20 inscriptions  
✅ **Safety Flags** - Mark UTXOs as safe/unsafe to spend based on inscription presence  
✅ **Retry Logic** - Built-in exponential backoff for API failures  
✅ **Clean Architecture** - Modular, testable, and easy to integrate  

## Quick Start

### Installation

```bash
go get taproot-wallet-poc
```

### Basic Usage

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
    
    // Connect to Electrum server
    electrumClient, err := electrum.NewElectrumClient(ctx, "electrum.blockstream.info:50001")
    if err != nil {
        log.Fatal(err)
    }
    defer electrumClient.Close()
    
    // Connect to Ordinals Indexer
    indexerClient := indexer.NewHTTPClient("https://api.ordinals.com")
    
    // Create UTXO Manager
    manager := utxo.NewManager(electrumClient, indexerClient)
    
    // Fetch UTXOs
    utxos, err := manager.FetchUTXOs(ctx, "bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh")
    if err != nil {
        log.Fatal(err)
    }
    
    // Process UTXOs
    for _, u := range utxos {
        fmt.Printf("UTXO: %s:%d - %d sats\n", u.TxID, u.Vout, u.Value)
        if u.IsSafeToSpend {
            fmt.Println("  ✓ Safe to spend")
        } else {
            fmt.Printf("  ⚠️  Contains %d inscription(s)\n", len(u.Inscriptions))
        }
    }
}
```

## Architecture

```
┌─────────────────────────────────────────┐
│         Your Application                │
└──────────────┬──────────────────────────┘
               │
               ▼
┌─────────────────────────────────────────┐
│        UTXO Manager                     │
│  ┌──────────────┐  ┌──────────────┐   │
│  │  Electrum    │  │   Ordinals   │   │
│  │   Client     │  │   Indexer    │   │
│  └──────────────┘  └──────────────┘   │
└─────────────────────────────────────────┘
               │
               ▼
┌─────────────────────────────────────────┐
│      External Services                  │
│  • Electrum Servers                     │
│  • Ordinals Indexer API                 │
└─────────────────────────────────────────┘
```

## Module Structure

```
internal/
├── utxo/              # Core UTXO models and manager
│   ├── models.go      # UTXO and Inscription structs
│   ├── errors.go      # Error definitions
│   ├── manager.go     # UTXOManager interface
│   └── utxo_manager.go # Manager implementation
├── electrum/          # Electrum server client
│   ├── client.go      # Client interface
│   └── electrum_client.go # Implementation
├── indexer/           # Ordinals Indexer API client
│   ├── client.go      # Client interface
│   ├── http_client.go # HTTP implementation
│   └── enricher.go    # UTXO enrichment helpers
├── coinselection/     # Coin selection algorithms (future)
│   └── selector.go    # CoinSelector interface
└── transaction/       # Transaction building (future)
    └── builder.go     # TransactionBuilder interface
```

## Data Models

### UTXO

```go
type UTXO struct {
    TxID          string        // Transaction hash
    Vout          uint32        // Output index
    Value         int64         // Value in satoshis
    Address       string        // Receiving address
    ScriptPubkey  []byte        // Locking script
    Inscriptions  []Inscription // Ordinals inscriptions
    IsSafeToSpend bool          // False if contains inscriptions
}
```

### Inscription

```go
type Inscription struct {
    ID     string // Unique inscription identifier
    Offset uint64 // Byte offset within the UTXO
}
```

## Key Features

### 1. Inscription Detection

The module automatically identifies UTXOs containing Ordinals inscriptions:

```go
utxos, _ := manager.FetchUTXOs(ctx, address)

for _, u := range utxos {
    if u.HasInscriptions() {
        fmt.Printf("⚠️  UTXO %s:%d contains inscriptions - DO NOT SPEND\n", u.TxID, u.Vout)
    }
}
```

### 2. Safety Flags

Each UTXO has an `IsSafeToSpend` flag:
- `true`: No inscriptions, safe for standard payments
- `false`: Contains inscriptions, requires special handling

### 3. Retry Logic

Built-in exponential backoff for API failures:
- 3 retry attempts by default
- Exponential backoff: 1s, 4s, 9s
- Handles rate limiting gracefully

## Examples

See the `examples/` directory for complete examples:

- **fetch_utxos**: Fetch and display UTXOs for an address

```bash
go run examples/fetch_utxos/main.go bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh
```

## Configuration

### Electrum Servers

Public Electrum servers you can use:
- `electrum.blockstream.info:50001` (Blockstream)
- `electrum.bitaroo.net:50001`
- `bitcoin.aranguren.org:50001`

### Ordinals Indexer

You'll need to configure an Ordinals Indexer API endpoint. Options:
- Self-hosted indexer
- Third-party API service
- Custom implementation

## Error Handling

The module defines specific error types:

```go
var (
    ErrInsufficientFunds   = errors.New("insufficient funds for transaction")
    ErrNoSafeUTXOs         = errors.New("no safe UTXOs available")
    ErrIndexerUnavailable  = errors.New("ordinals indexer unavailable")
    ErrElectrumUnavailable = errors.New("electrum server unavailable")
    ErrInvalidAddress      = errors.New("invalid Bitcoin address")
    ErrSigningFailed       = errors.New("transaction signing failed")
)
```

## Dependencies

```go
require (
    github.com/btcsuite/btcd v0.24.2
    github.com/btcsuite/btcd/btcec/v2 v2.3.2
    github.com/btcsuite/btcd/btcutil v1.1.5
    github.com/btcsuite/btcd/chaincfg/chainhash v1.1.0
    github.com/checksum0/go-electrum v0.0.0-20220912200153-b862ac442cf9
    go.etcd.io/bbolt v1.3.7
)
```

## Roadmap

- [x] UTXO fetching from Electrum
- [x] Inscription detection and isolation
- [x] Basic example application
- [ ] Coin selection algorithms
- [ ] Transaction construction
- [ ] Transaction signing
- [ ] PSBT support
- [ ] Comprehensive test suite

## Contributing

Contributions are welcome! Please ensure:
- Code follows Go best practices
- All tests pass
- Documentation is updated

## License

MIT License - see LICENSE file for details

## Support

For issues and questions:
- Open an issue on GitHub
- Check the examples directory
- Review the internal package documentation

## Acknowledgments

- Built with [btcsuite](https://github.com/btcsuite/btcd)
- Uses [go-electrum](https://github.com/checksum0/go-electrum)
- Inspired by Sparrow Wallet and UniSat/Xverse inscription handling
