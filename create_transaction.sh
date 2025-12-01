#!/bin/bash

# Helper script to create a transaction with correct amounts

echo "=== Bitcoin Taproot Transaction Helper ==="
echo ""
echo "This script helps you create a transaction with the correct UTXO amount"
echo ""

# Check if UTXO info is provided
if [ $# -lt 2 ]; then
    echo "Usage: $0 <txid> <vout>"
    echo ""
    echo "Example:"
    echo "  $0 8d0065e026682bfd35c204833349c8cb8d2f0054bdfb3d44e007be848b0febc2 0"
    echo ""
    exit 1
fi

TXID=$1
VOUT=$2

echo "Fetching UTXO information from blockchain..."
echo ""

# Fetch UTXO info from Blockstream API
UTXO_INFO=$(curl -s "https://blockstream.info/testnet/api/tx/${TXID}")

if [ -z "$UTXO_INFO" ]; then
    echo "❌ Error: Could not fetch transaction information"
    exit 1
fi

# Extract value using python
UTXO_VALUE=$(echo "$UTXO_INFO" | python3 -c "import sys, json; tx = json.load(sys.stdin); print(tx['vout'][${VOUT}]['value'])" 2>/dev/null)

if [ -z "$UTXO_VALUE" ]; then
    echo "❌ Error: Could not parse UTXO value"
    exit 1
fi

# Extract address
UTXO_ADDRESS=$(echo "$UTXO_INFO" | python3 -c "import sys, json; tx = json.load(sys.stdin); print(tx['vout'][${VOUT}]['scriptpubkey_address'])" 2>/dev/null)

echo "✅ UTXO Found!"
echo ""
echo "Transaction ID: $TXID"
echo "Output Index:   $VOUT"
echo "Address:        $UTXO_ADDRESS"
echo "Value:          $UTXO_VALUE sats"
echo ""

# Check if confirmed
CONFIRMED=$(echo "$UTXO_INFO" | python3 -c "import sys, json; tx = json.load(sys.stdin); print('status' in tx and 'confirmed' in tx['status'] and tx['status']['confirmed'])" 2>/dev/null)

if [ "$CONFIRMED" = "True" ]; then
    echo "Status:         ✅ Confirmed"
else
    echo "Status:         ⚠️  Unconfirmed (wait for confirmation before spending)"
fi

echo ""
echo "=== To Create Transaction ==="
echo ""
echo "Run: go run *.go"
echo ""
echo "Select: Option 4 (Auto-fetch UTXOs)"
echo ""
echo "The program will:"
echo "  1. Automatically fetch this UTXO"
echo "  2. Show you the correct amount ($UTXO_VALUE sats)"
echo "  3. Let you select it"
echo "  4. Ask for recipient and amounts"
echo "  5. Create correct signature"
echo ""
echo "⚠️  DO NOT use Option 3 (Manual UTXO) - it will cause signature errors!"
echo ""
