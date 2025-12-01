# Simple UTXO Fetcher (Without Inscription Detection)

This is a simplified version that fetches UTXOs directly from Electrum servers without checking for inscriptions.

## Usage

### Build

```bash
go build -o fetch_utxos_simple examples/fetch_utxos_simple/main.go
```

### Run

**Mainnet address:**
```bash
./fetch_utxos_simple bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh
```

**Testnet address:**
```bash
./fetch_utxos_simple tb1pv8jv8lg2fxc2gzxyhpqwrdnhprlvrkkeenuv8v3un85fk0tkv9hqvssvmu
```

**Export to JSON:**
```bash
./fetch_utxos_simple <address> --json
```

## Features

- ✅ Fetches UTXOs from Electrum servers
- ✅ Auto-detects mainnet vs testnet
- ✅ No external API dependencies
- ✅ Fast and simple
- ❌ No inscription detection

## Output

```
🔧 Using TESTNET configuration
Connecting to Electrum server: testnet.aranguren.org:51001
Fetching UTXOs for address: tb1p...

Found 4 UTXOs:

UTXO #1:
  TxID: c4b53d515e2640fa7d8131909d0303a97d2b5124c13f3f4973052dbb18a83c7c
  Vout: 4759102
  Value: 3000 satoshis (0.00003000 BTC)
  Address: tb1p...

...

═══════════════════════════════════════════
Total UTXOs: 4
Total Value: 328654 satoshis (0.00328654 BTC)
═══════════════════════════════════════════
```

## Electrum Servers

**Mainnet:** `electrum.blockstream.info:50001`  
**Testnet:** `testnet.aranguren.org:51001`

You can change these in the code if needed.
