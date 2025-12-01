#!/bin/bash

echo "=== Fix Invalid Transaction ==="
echo ""
echo "Your transaction failed because the signature was calculated with the wrong UTXO amount."
echo ""
echo "Current transaction details:"
echo "  Input UTXO: 8d0065e026682bfd35c204833349c8cb8d2f0054bdfb3d44e007be848b0febc2:0"
echo "  UTXO Value: 359,461 sats"
echo "  Send to: tb1p90gc0hk5u57l6kq89y5ygv96zgt57lcq4ezq0l6ahd0a7lhlj7xsxqwz0d"
echo "  Amount: 5,000 sats"
echo "  Fee: 2,000 sats"
echo "  Change: 352,461 sats"
echo ""
echo "To create a VALID transaction:"
echo ""
echo "1. Run: go run *.go"
echo ""
echo "2. Select: Option 4 (Auto-fetch UTXOs)"
echo ""
echo "3. Enter your private key (WIF format)"
echo "   - Must be the key for: tb1pv8jv8lg2fxc2gzxyhpqwrdnhprlvrkkeenuv8v3un85fk0tkv9hqvssvmu"
echo ""
echo "4. Program will automatically:"
echo "   ✅ Fetch UTXO with correct amount (359,461 sats)"
echo "   ✅ Select the UTXO automatically"
echo "   ✅ Calculate signature with correct amount"
echo "   ✅ Create valid transaction"
echo ""
echo "5. Enter when prompted:"
echo "   Recipient: tb1p90gc0hk5u57l6kq89y5ygv96zgt57lcq4ezq0l6ahd0a7lhlj7xsxqwz0d"
echo "   Amount: 5000"
echo "   Fee: 2000"
echo ""
echo "6. Copy the new transaction hex and broadcast at:"
echo "   https://mempool.space/testnet/tx/push"
echo ""
echo "⚠️  IMPORTANT: Do NOT use Option 3 (Manual UTXO) - it causes signature errors!"
echo ""
echo "Press Enter to start the program, or Ctrl+C to cancel..."
read

# Check if program exists
if [ -f "taproot-wallet" ]; then
    ./taproot-wallet
elif [ -f "main.go" ]; then
    go run *.go
else
    echo "Error: Cannot find program. Please run from project directory."
    exit 1
fi
