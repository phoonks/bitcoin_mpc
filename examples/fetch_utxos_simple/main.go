package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"taproot-wallet-poc/internal/electrum"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <bitcoin-address>")
		fmt.Println("Example (mainnet): go run main.go bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh")
		fmt.Println("Example (testnet): go run main.go tb1pv8jv8lg2fxc2gzxyhpqwrdnhprlvrkkeenuv8v3un85fk0tkv9hqvssvmu")
		os.Exit(1)
	}

	address := os.Args[1]

	// Create context
	ctx := context.Background()

	// Determine if testnet or mainnet based on address prefix
	isTestnet := len(address) > 2 && (address[:2] == "tb" || address[:2] == "tm" || address[:2] == "tn")

	var electrumServer string

	if isTestnet {
		electrumServer = "testnet.aranguren.org:51001"
		fmt.Println("🔧 Using TESTNET configuration")
	} else {
		electrumServer = "electrum.blockstream.info:50001"
		fmt.Println("🔧 Using MAINNET configuration")
	}

	// Initialize Electrum client
	fmt.Printf("Connecting to Electrum server: %s\n", electrumServer)
	electrumClient, err := electrum.NewElectrumClient(ctx, electrumServer)
	if err != nil {
		log.Fatalf("Failed to connect to Electrum server: %v", err)
	}
	defer electrumClient.Close()

	// Fetch UTXOs for the address
	fmt.Printf("Fetching UTXOs for address: %s\n\n", address)
	utxos, err := electrumClient.ListUnspent(ctx, address)
	if err != nil {
		log.Fatalf("Failed to fetch UTXOs: %v", err)
	}

	// Display results
	fmt.Printf("Found %d UTXOs:\n\n", len(utxos))

	var totalValue int64

	for i, u := range utxos {
		fmt.Printf("UTXO #%d:\n", i+1)
		fmt.Printf("  TxID: %s\n", u.TxID)
		fmt.Printf("  Vout: %d\n", u.Vout)
		fmt.Printf("  Value: %d satoshis (%.8f BTC)\n", u.Value, float64(u.Value)/100000000)
		fmt.Printf("  Address: %s\n", u.Address)
		fmt.Println()

		totalValue += u.Value
	}

	// Summary
	fmt.Println("═══════════════════════════════════════════")
	fmt.Printf("Total UTXOs: %d\n", len(utxos))
	fmt.Printf("Total Value: %d satoshis (%.8f BTC)\n", totalValue, float64(totalValue)/100000000)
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
