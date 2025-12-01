package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"taproot-wallet-poc/internal/electrum"
	"taproot-wallet-poc/internal/indexer"
	"taproot-wallet-poc/internal/utxo"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <bitcoin-address>")
		fmt.Println("Example: go run main.go bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh")
		os.Exit(1)
	}

	address := os.Args[1]

	// Create context
	ctx := context.Background()

	// Determine if testnet or mainnet based on address prefix
	isTestnet := len(address) > 2 && (address[:2] == "tb" || address[:2] == "tm" || address[:2] == "tn")

	var electrumServer string
	var indexerURL string

	if isTestnet {
		electrumServer = "testnet.aranguren.org:51001"
		// Using ordinals.com API for testnet
		indexerURL = "https://turbo.ordinalswallet.com/testnet"
		fmt.Println("🔧 Using TESTNET configuration")
	} else {
		electrumServer = "electrum.blockstream.info:50001"
		// Using ordinals.com API for mainnet
		indexerURL = "https://turbo.ordinalswallet.com"
		fmt.Println("🔧 Using MAINNET configuration")
	}

	// Initialize Electrum client
	fmt.Printf("Connecting to Electrum server: %s\n", electrumServer)
	electrumClient, err := electrum.NewElectrumClient(ctx, electrumServer)
	if err != nil {
		log.Fatalf("Failed to connect to Electrum server: %v", err)
	}
	defer electrumClient.Close()

	// Initialize Ordinals Indexer client
	indexerClient := indexer.NewHTTPClient(indexerURL)

	// Create UTXO Manager
	manager := utxo.NewManager(electrumClient, indexerClient)
	manager.SetVerbose(true) // Enable verbose logging

	// Fetch UTXOs for the address
	fmt.Printf("Fetching UTXOs for address: %s\n", address)
	fmt.Println("Note: Inscription detection requires a working Ordinals Indexer API")
	fmt.Println()
	utxos, err := manager.FetchUTXOs(ctx, address)
	if err != nil {
		log.Fatalf("Failed to fetch UTXOs: %v", err)
	}

	// Display results
	fmt.Printf("Found %d UTXOs:\n\n", len(utxos))

	var totalValue int64
	var safeValue int64
	var inscribedCount int

	for i, u := range utxos {
		fmt.Printf("UTXO #%d:\n", i+1)
		fmt.Printf("  TxID: %s\n", u.TxID)
		fmt.Printf("  Vout: %d\n", u.Vout)
		fmt.Printf("  Value: %d satoshis (%.8f BTC)\n", u.Value, float64(u.Value)/100000000)
		fmt.Printf("  Safe to Spend: %v\n", u.IsSafeToSpend)

		if len(u.Inscriptions) > 0 {
			fmt.Printf("  ⚠️  Contains %d inscription(s):\n", len(u.Inscriptions))
			for j, insc := range u.Inscriptions {
				fmt.Printf("    %d. ID: %s, Offset: %d\n", j+1, insc.ID, insc.Offset)
			}
			inscribedCount++
		} else {
			fmt.Printf("  ✓ No inscriptions\n")
		}
		fmt.Println()

		totalValue += u.Value
		if u.IsSafeToSpend {
			safeValue += u.Value
		}
	}

	// Summary
	fmt.Println("═══════════════════════════════════════════")
	fmt.Printf("Total UTXOs: %d\n", len(utxos))
	fmt.Printf("Inscribed UTXOs: %d\n", inscribedCount)
	fmt.Printf("Safe UTXOs: %d\n", len(utxos)-inscribedCount)
	fmt.Printf("Total Value: %d satoshis (%.8f BTC)\n", totalValue, float64(totalValue)/100000000)
	fmt.Printf("Safe Value: %d satoshis (%.8f BTC)\n", safeValue, float64(safeValue)/100000000)
	fmt.Println("═══════════════════════════════════════════")

	// Optional: Export to JSON
	if len(os.Args) > 2 && os.Args[2] == "--json" {
		jsonData, err := json.MarshalIndent(utxos, "", "  ")
		if err != nil {
			log.Fatalf("Failed to marshal JSON: %v", err)
		}

		filename := fmt.Sprintf("utxos_%s.json", address[:10])
		if err := os.WriteFile(filename, jsonData, 0644); err != nil {
			log.Fatalf("Failed to write JSON file: %v", err)
		}
		fmt.Printf("\n✓ UTXOs exported to %s\n", filename)
	}
}
