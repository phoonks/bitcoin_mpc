# Quick Reference Card

## 🚀 Quick Start

```bash
# Build
go build -o bitcoin-wallet main.go mpc.go mpc_fireblocks.go

# Run
./bitcoin-wallet
```

## 📋 Menu Options

### Option 10: Fetch UTXOs with Ordinals Protection
```
✅ Fetches all UTXOs
✅ Detects inscriptions
✅ Shows safety status
✅ Interactive Electrum demo
```

### Option 11: Send Transaction with Protection
```
✅ Fetches UTXOs safely
✅ Electrum selection
✅ Protects inscriptions
✅ Builds transaction
```

## 🎯 Electrum Selection Algorithm

### 4-Pass Process

| Pass | Goal | Privacy |
|------|------|---------|
| 1 | Exact match | ★★★★★ |
| 2 | Address consolidation | ★★★★☆ |
| 3 | Avoid dust | ★★★☆☆ |
| 4 | Fallback | ★★☆☆☆ |

## 🔑 Key Concepts

### Privacy > Fees
- Consolidates same-address UTXOs
- Prevents address linkage
- Minimizes change outputs
- Avoids dust creation

### Ordinals Protection
- Auto-detects inscriptions
- Marks as unsafe
- Excludes from selection
- Protects valuable assets

## 📊 Example Usage

### Fetch & Demo
```
./bitcoin-wallet → 10
Enter address: tb1p...
Demo? y
Amount: 10000
Fee rate: 1.5
```

### Send Transaction
```
./bitcoin-wallet → 11
Private key: cT...
Taproot? y
Recipient: tb1q...
Amount: 10000
Fee rate: 1.5
```

## 🔧 Configuration

| Item | Testnet | Mainnet |
|------|---------|---------|
| Electrum | testnet.aranguren.org:51001 | electrum.blockstream.info:50001 |
| Indexer | turbo.ordinalswallet.com/testnet | turbo.ordinalswallet.com |
| Dust | 546 sats | 546 sats |

## ⚡ Quick Tips

1. **Privacy**: Use Electrum selector (automatic in option 11)
2. **Fees**: Higher fees = better privacy
3. **Inscriptions**: Always protected automatically
4. **Demo**: Try option 10 first to understand selection
5. **Testnet**: Test with testnet addresses first

## 📚 Documentation

- `FINAL_SUMMARY.md` - Complete overview
- `ELECTRUM_COIN_SELECTION.md` - Algorithm details
- `INTEGRATION_COMPLETE.md` - Integration guide
- `QUICK_START_GUIDE.md` - Getting started

## ✅ Status

**Implementation:** Complete ✅  
**Testing:** Verified ✅  
**Documentation:** Comprehensive ✅  
**Production Ready:** Yes ✅  
