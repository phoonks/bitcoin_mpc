# UTXO Fetcher Example

This example demonstrates how to use the UTXO Management Module to fetch and display UTXOs for a Bitcoin address with Ordinals inscription awareness.

## Features

- Fetches UTXOs from Electrum servers
- Enriches UTXO data with inscription metadata from Ordinals Indexer
- Identifies which UTXOs are safe to spend (no inscriptions)
- Displays detailed information about each UTXO
- Provides summary statistics
- Optional JSON export

## Usage

### Basic Usage

```bash
go run examples/fetch_utxos/main.go <bitcoin-address>
```

Example:
```bash
go run examples/fetch_utxos/main.go bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh
```

### Export to JSON

```bash
go run examples/fetch_utxos/main.go <bitcoin-address> --json
```

This will create a JSON file named `utxos_<address>.json` with all UTXO data.

## Output

The program displays:

1. **Individual UTXO Details:**
   - Transaction ID (TxID)
   - Output index (Vout)
   - Value in satoshis and BTC
   - Safe to spend status
   - Inscription details (if any)

2. **Summary Statistics:**
   - Total number of UTXOs
   - Number of inscribed UTXOs
   - Number of safe UTXOs
   - Total value
   - Safe value (excluding inscribed UTXOs)

## Configuration

### Electrum Server

The example uses `electrum.blockstream.info:50001` by default. You can modify this in the code:

```go
electrumClient, err := electrum.NewElectrumClient(ctx, "your-electrum-server:port")
```

### Ordinals Indexer

The example uses a placeholder Ordinals Indexer API. Replace with your actual indexer endpoint:

```go
indexerClient := indexer.NewHTTPClient("https://your-indexer-api.com")
```

## Example Output

```
Fetching UTXOs for address: bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh

Found 3 UTXOs:

UTXO #1:
  TxID: abc123...
  Vout: 0
  Value: 10000 satoshis (0.00010000 BTC)
  Safe to Spend: true
  ✓ No inscriptions

UTXO #2:
  TxID: def456...
  Vout: 1
  Value: 546 satoshis (0.00000546 BTC)
  Safe to Spend: false
  ⚠️  Contains 1 inscription(s):
    1. ID: abc123i0, Offset: 0

UTXO #3:
  TxID: ghi789...
  Vout: 0
  Value: 50000 satoshis (0.00050000 BTC)
  Safe to Spend: true
  ✓ No inscriptions

═══════════════════════════════════════════
Total UTXOs: 3
Inscribed UTXOs: 1
Safe UTXOs: 2
Total Value: 60546 satoshis (0.00060546 BTC)
Safe Value: 60000 satoshis (0.00060000 BTC)
═══════════════════════════════════════════
```

## Notes

- The program requires an active internet connection to query Electrum servers and the Ordinals Indexer
- Inscription detection depends on the Ordinals Indexer API being available and up-to-date
- UTXOs marked as "not safe to spend" contain inscriptions and should be handled carefully to avoid accidentally destroying valuable digital artifacts
