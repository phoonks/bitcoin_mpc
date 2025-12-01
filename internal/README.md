# UTXO Management Module

This module provides comprehensive Bitcoin UTXO management with Ordinals inscription awareness.

## Directory Structure

```
internal/
├── utxo/              # Core UTXO data models and manager interface
│   ├── models.go      # UTXO and Inscription structs
│   ├── errors.go      # Error definitions
│   └── manager.go     # UTXOManager interface
├── electrum/          # Electrum server client
│   └── client.go      # Electrum client interface
├── indexer/           # Ordinals Indexer API client
│   └── client.go      # Indexer client interface
├── storage/           # Persistence layer
│   └── storage.go     # Storage interface
├── coinselection/     # Coin selection algorithms
│   └── selector.go    # CoinSelector interface
└── transaction/       # Transaction construction and signing
    └── builder.go     # TransactionBuilder interface
```

## Core Components

### UTXO Models
- `UTXO`: Represents an unspent transaction output with inscription metadata
- `Inscription`: Represents an Ordinals inscription embedded in a UTXO

### Interfaces
- `UTXOManager`: Manages UTXO fetching, storage, and state
- `CoinSelector`: Selects appropriate UTXOs for transactions
- `TransactionBuilder`: Constructs and signs Bitcoin transactions
- `Storage`: Persists UTXO state
- `electrum.Client`: Queries Electrum servers for UTXO data
- `indexer.Client`: Fetches inscription metadata from Ordinals Indexer

## Key Features

1. **Inscription Isolation**: Automatically identifies and protects UTXOs containing Ordinals inscriptions
2. **Coin Control**: Manual freeze/unfreeze functionality for privacy and control
3. **Smart Selection**: Intelligent coin selection algorithms for standard payments and inscription transfers
4. **State Persistence**: Maintains UTXO state and user preferences across sessions

## Dependencies

- `github.com/btcsuite/btcd`: Bitcoin transaction construction and signing
- `go.etcd.io/bbolt`: Embedded key-value database for storage
- Electrum client library (to be integrated)

## Usage

See the example application in the root directory for usage demonstrations.
