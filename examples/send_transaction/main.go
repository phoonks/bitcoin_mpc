package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"strconv"

	"taproot-wallet-poc/internal/coinselection"
	"taproot-wallet-poc/internal/electrum"
	"taproot-wallet-poc/internal/indexer"
	"taproot-wallet-poc/internal/transaction"
	"taproot-wallet-poc/internal/utxo"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/chaincfg"
)

func main() {
	if len(os.Args) < 5 {
		fmt.Println("Usage: go run main.go <from-address> <to-address> <amount-sats> <fee-rate> [private-key-hex]")
		fmt.Println()
		fmt.Println("Example:")
		fmt.Println("  go run main.go tb1p... tb1q... 10000 1.5 <private-key>")
		fmt.Println()
		fmt.Println("Parameters:")
		fmt.Println("  from-address  : Your Bitcoin address (source of funds)")
		fmt.Println("  to-address    : Recipient Bitcoin address")
		fmt.Println("  amount-sats   : Amount to send in satoshis")
		fmt.Println("  fee-rate      : Fee rate in sat/vbyte (e.g., 1.5)")
		fmt.Println("  private-key   : (Optional) Private key in hex format for signing")
		fmt.Println()
		fmt.Println("Note: Without private key, will create unsigned transaction only")
		os.Exit(1)
	}

	fromAddress := os.Args[1]
	toAddress := os.Args[2]

	amount, err := strconv.ParseInt(os.Args[3], 10, 64)
	if err != nil {
		log.Fatalf("Invalid amount: %v", err)
	}

	feeRate, err := strconv.ParseFloat(os.Args[4], 64)
	if err != nil {
		log.Fatalf("Invalid fee rate: %v", err)
	}

	var privKey *btcec.PrivateKey
	if len(os.Args) > 5 {
		privKeyBytes, err := hex.DecodeString(os.Args[5])
		if err != nil {
			log.Fatalf("Invalid private key hex: %v", err)
		}
		privKey, _ = btcec.PrivKeyFromBytes(privKeyBytes)
	}

	// Create context
	ctx := context.Background()

	// Determine network
	isTestnet := len(fromAddress) > 2 && (fromAddress[:2] == "tb" || fromAddress[:2] == "tm" || fromAddress[:2] == "tn")

	var electrumServer string
	var indexerURL string
	var network *chaincfg.Params

	if isTestnet {
		electrumServer = "testnet.aranguren.org:51001"
		indexerURL = "https://turbo.ordinalswallet.com/testnet"
		network = &chaincfg.TestNet3Params
		fmt.Println("🔧 Using TESTNET configuration")
	} else {
		electrumServer = "electrum.blockstream.info:50001"
		indexerURL = "https://turbo.ordinalswallet.com"
		network = &chaincfg.MainNetParams
		fmt.Println("🔧 Using MAINNET configuration")
	}

	fmt.Println()
	fmt.Println("═══════════════════════════════════════════")
	fmt.Println("📤 Bitcoin Transaction Builder")
	fmt.Println("═══════════════════════════════════════════")
	fmt.Printf("From:      %s\n", fromAddress)
	fmt.Printf("To:        %s\n", toAddress)
	fmt.Printf("Amount:    %d sats (%.8f BTC)\n", amount, float64(amount)/100000000)
	fmt.Printf("Fee Rate:  %.2f sat/vbyte\n", feeRate)
	fmt.Println("═══════════════════════════════════════════")
	fmt.Println()

	// Step 1: Fetch UTXOs
	fmt.Println("📡 Step 1: Fetching UTXOs...")
	electrumClient, err := electrum.NewElectrumClient(ctx, electrumServer)
	if err != nil {
		log.Fatalf("Failed to connect to Electrum: %v", err)
	}
	defer electrumClient.Close()

	indexerClient := indexer.NewHTTPClient(indexerURL)
	manager := utxo.NewManager(electrumClient, indexerClient)
	manager.SetVerbose(false)

	utxos, err := manager.FetchUTXOs(ctx, fromAddress)
	if err != nil {
		log.Fatalf("Failed to fetch UTXOs: %v", err)
	}

	fmt.Printf("✓ Found %d UTXOs\n", len(utxos))

	// Display UTXO summary
	totalValue := int64(0)
	safeCount := 0
	inscribedCount := 0
	for _, u := range utxos {
		totalValue += u.Value
		if u.IsSafeToSpend {
			safeCount++
		} else {
			inscribedCount++
		}
	}

	fmt.Printf("  Total value: %d sats (%.8f BTC)\n", totalValue, float64(totalValue)/100000000)
	fmt.Printf("  Safe UTXOs: %d\n", safeCount)
	if inscribedCount > 0 {
		fmt.Printf("  ⚠️  Inscribed UTXOs: %d (will be protected)\n", inscribedCount)
	}
	fmt.Println()

	// Step 2: Select coins
	fmt.Println("🎯 Step 2: Selecting coins...")
	selector := coinselection.NewSelector(coinselection.LargestFirst)

	selectedUTXOs, err := selector.SelectForPayment(amount, feeRate, utxos)
	if err != nil {
		log.Fatalf("Failed to select coins: %v", err)
	}

	fmt.Printf("✓ Selected %d UTXO(s)\n", len(selectedUTXOs))
	for i, u := range selectedUTXOs {
		fmt.Printf("  %d. %s:%d - %d sats\n", i+1, u.TxID[:16]+"...", u.Vout, u.Value)
	}

	// Calculate fee and change
	estimatedFee := coinselection.CalculateChange(selectedUTXOs, amount, 0)
	actualFee := int64(float64(len(selectedUTXOs)*148+2*34+10) * feeRate)
	change := coinselection.CalculateChange(selectedUTXOs, amount, actualFee)

	fmt.Printf("  Estimated fee: %d sats\n", actualFee)
	fmt.Printf("  Change: %d sats\n", change)
	fmt.Println()

	// Step 3: Build transaction
	fmt.Println("🔨 Step 3: Building transaction...")
	builder := transaction.NewBuilder(network)

	outputs := []transaction.TxOutput{
		{
			Address: toAddress,
			Value:   amount,
		},
	}

	// Add change output if needed (dust threshold: 546 sats)
	if change > 546 {
		outputs = append(outputs, transaction.TxOutput{
			Address: fromAddress,
			Value:   change,
		})
		fmt.Printf("✓ Added change output: %d sats\n", change)
	} else if change > 0 {
		fmt.Printf("⚠️  Change (%d sats) below dust threshold, adding to fee\n", change)
	}

	tx, err := builder.BuildTransaction(selectedUTXOs, outputs)
	if err != nil {
		log.Fatalf("Failed to build transaction: %v", err)
	}

	fmt.Printf("✓ Transaction built with %d input(s) and %d output(s)\n", len(tx.TxIn), len(tx.TxOut))
	fmt.Println()

	// Step 4: Sign transaction (if private key provided)
	if privKey != nil {
		fmt.Println("✍️  Step 4: Signing transaction...")

		// Create array of private keys (one per input)
		privKeys := make([]*btcec.PrivateKey, len(selectedUTXOs))
		for i := range privKeys {
			privKeys[i] = privKey
		}

		if err := builder.SignTransaction(tx, privKeys); err != nil {
			log.Fatalf("Failed to sign transaction: %v", err)
		}

		fmt.Println("✓ Transaction signed")
		fmt.Println()
	} else {
		fmt.Println("⚠️  Step 4: Skipping signing (no private key provided)")
		fmt.Println()
	}

	// Step 5: Serialize transaction
	fmt.Println("📦 Step 5: Serializing transaction...")
	txHex, err := builder.GetTransactionHex(tx)
	if err != nil {
		log.Fatalf("Failed to serialize transaction: %v", err)
	}

	fmt.Printf("✓ Transaction serialized (%d bytes)\n", len(txHex)/2)
	fmt.Println()

	// Display results
	fmt.Println("═══════════════════════════════════════════")
	fmt.Println("✅ Transaction Ready")
	fmt.Println("═══════════════════════════════════════════")
	fmt.Printf("Transaction ID: %s\n", tx.TxHash().String())
	fmt.Println()
	fmt.Println("Raw Transaction (hex):")
	fmt.Println(txHex)
	fmt.Println()

	if privKey != nil {
		fmt.Println("📡 To broadcast this transaction:")
		fmt.Println()
		if isTestnet {
			fmt.Println("Using Bitcoin Core:")
			fmt.Printf("  bitcoin-cli -testnet sendrawtransaction %s\n", txHex)
			fmt.Println()
			fmt.Println("Using Blockstream API:")
			fmt.Printf("  curl -X POST https://blockstream.info/testnet/api/tx -d '%s'\n", txHex)
		} else {
			fmt.Println("Using Bitcoin Core:")
			fmt.Printf("  bitcoin-cli sendrawtransaction %s\n", txHex)
			fmt.Println()
			fmt.Println("Using Blockstream API:")
			fmt.Printf("  curl -X POST https://blockstream.info/api/tx -d '%s'\n", txHex)
		}
	} else {
		fmt.Println("⚠️  Transaction is UNSIGNED")
		fmt.Println("To sign and broadcast, run again with your private key:")
		fmt.Printf("  go run main.go %s %s %d %.2f <your-private-key-hex>\n",
			fromAddress, toAddress, amount, feeRate)
	}
	fmt.Println()
	fmt.Println("═══════════════════════════════════════════")

	// Save to file
	filename := fmt.Sprintf("tx_%s.hex", tx.TxHash().String()[:16])
	if err := os.WriteFile(filename, []byte(txHex), 0644); err != nil {
		log.Printf("Warning: Failed to save transaction to file: %v", err)
	} else {
		fmt.Printf("💾 Transaction saved to: %s\n", filename)
	}
}
