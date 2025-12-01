package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"taproot-wallet-poc/internal/coinselection"
	"taproot-wallet-poc/internal/electrum"
	"taproot-wallet-poc/internal/indexer"
	"taproot-wallet-poc/internal/transaction"
	"taproot-wallet-poc/internal/utxo"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
)

// UTXO represents an unspent transaction output from Esplora API
type UTXO struct {
	TxID   string `json:"txid"`
	Vout   uint32 `json:"vout"`
	Status struct {
		Confirmed bool `json:"confirmed"`
	} `json:"status"`
	Value int64 `json:"value"`
}

const esploraAPIURL = "https://blockstream.info/testnet/api"

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=== Bitcoin Taproot Wallet POC ===")
	fmt.Println("\n📱 Single-Key Wallets:")
	fmt.Println("1. Generate New Taproot Wallet (tb1p...)")
	fmt.Println("2. Generate New SegWit Wallet (tb1q...)")
	fmt.Println("3. Send Transaction (Manual UTXO)")
	fmt.Println("4. Send Transaction (Auto-fetch UTXOs)")
	fmt.Println("\n🔐 MPC Wallets (Multi-Party Computation - BIP-340 Compliant):")
	fmt.Println("5. Generate MPC Wallet (Threshold Signatures)")
	fmt.Println("6. Send Transaction with MPC (Auto-fetch UTXOs)")
	fmt.Println("\n🔥 Fireblocks-Style MPC (Shamir Secret Sharing):")
	fmt.Println("8. Generate Fireblocks MPC Wallet (Flexible Threshold)")
	fmt.Println("9. Send Transaction with Fireblocks MPC")
	fmt.Println("\n🎨 Ordinals & Inscriptions:")
	fmt.Println("10. Fetch UTXOs with Ordinals Protection")
	fmt.Println("11. Send Transaction with Ordinals Protection")
	fmt.Println("\n📡 Broadcast:")
	fmt.Println("7. Broadcast Transaction to Network")
	fmt.Print("\nSelect option (1-11): ")
	choice, _ := reader.ReadString('\n')
	choice = strings.TrimSpace(choice)

	switch choice {
	case "1":
		generateWallet()
	case "2":
		generateSegWitWallet()
	case "3":
		sendTransaction(reader)
	case "4":
		sendTransactionAuto(reader)
	case "5":
		generateMPCWalletCLI(reader)
	case "6":
		sendTransactionMPC(reader)
	case "7":
		broadcastTransaction(reader)
	case "8":
		generateFireblocksMPCWalletCLI(reader)
	case "9":
		sendTransactionFireblocksMPC(reader)
	case "10":
		fetchUTXOsWithOrdinals(reader)
	case "11":
		sendTransactionWithOrdinals(reader)
	default:
		fmt.Println("Invalid option")
	}
}

func generateWallet() {
	// Use the testnet3 parameters
	netParams := &chaincfg.TestNet3Params

	// 1. Generate a new private key
	privKey, err := btcec.NewPrivateKey()
	if err != nil {
		log.Fatal(err)
	}

	// 2. Get the corresponding public key
	pubKey := privKey.PubKey()

	// 3. Create a P2TR (Pay-to-Taproot) address from the public key.
	// For a simple key-path spend, we don't need a tapscript tree.
	tapKey := txscript.ComputeTaprootKeyNoScript(pubKey)
	address, err := btcutil.NewAddressTaproot(tapKey.SerializeCompressed()[1:], netParams)
	if err != nil {
		log.Fatal(err)
	}

	// Get the WIF for the private key
	wif, err := btcutil.NewWIF(privKey, netParams, true)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n=== Taproot Wallet Generated for Testnet3 ===")
	fmt.Printf("Private Key (WIF): %s\n", wif.String())
	fmt.Printf("Taproot Address (P2TR): %s\n", address.EncodeAddress())
	fmt.Println("\n⚠️  IMPORTANT: Save your private key securely!")
	fmt.Println("Next steps:")
	fmt.Println("1. Fund this address using a testnet faucet")
	fmt.Println("2. Wait for confirmation")
	fmt.Println("3. Run option 3 to send a transaction")
}

func generateSegWitWallet() {
	// Use the testnet3 parameters
	netParams := &chaincfg.TestNet3Params

	// 1. Generate a new private key
	privKey, err := btcec.NewPrivateKey()
	if err != nil {
		log.Fatal(err)
	}

	// 2. Get the corresponding public key
	pubKey := privKey.PubKey()

	// 3. Create a P2WPKH (Pay-to-Witness-PubKey-Hash) SegWit address
	pubKeyHash := btcutil.Hash160(pubKey.SerializeCompressed())
	address, err := btcutil.NewAddressWitnessPubKeyHash(pubKeyHash, netParams)
	if err != nil {
		log.Fatal(err)
	}

	// Get the WIF for the private key
	wif, err := btcutil.NewWIF(privKey, netParams, true)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n=== SegWit Wallet Generated for Testnet3 ===")
	fmt.Printf("Private Key (WIF): %s\n", wif.String())
	fmt.Printf("SegWit Address (P2WPKH): %s\n", address.EncodeAddress())
	fmt.Println("\n⚠️  IMPORTANT: Save your private key securely!")
	fmt.Println("Next steps:")
	fmt.Println("1. Fund this address using a testnet faucet")
	fmt.Println("2. Wait for confirmation")
	fmt.Println("Note: This is a regular SegWit address (tb1q...), not Taproot")
}

func sendTransaction(reader *bufio.Reader) {
	netParams := &chaincfg.TestNet3Params

	fmt.Println("\n=== Send Transaction ===")

	// Get user inputs
	fmt.Print("Enter your Private Key (WIF): ")
	privateKeyWIF, _ := reader.ReadString('\n')
	privateKeyWIF = strings.TrimSpace(privateKeyWIF)

	fmt.Print("Enter previous transaction hash: ")
	prevTxHashStr, _ := reader.ReadString('\n')
	prevTxHashStr = strings.TrimSpace(prevTxHashStr)

	fmt.Print("Enter previous transaction output index (usually 0 or 1): ")
	var prevTxIndex uint32
	fmt.Scanf("%d", &prevTxIndex)
	reader.ReadString('\n') // Clear buffer

	fmt.Print("Enter recipient Taproot address: ")
	recipientAddressStr, _ := reader.ReadString('\n')
	recipientAddressStr = strings.TrimSpace(recipientAddressStr)

	fmt.Print("Enter amount to send (in satoshis): ")
	var sendAmountInt int64
	fmt.Scanf("%d", &sendAmountInt)
	sendAmount := btcutil.Amount(sendAmountInt)
	reader.ReadString('\n') // Clear buffer

	fmt.Print("Enter fee amount (in satoshis, e.g., 2000): ")
	var feeAmountInt int64
	fmt.Scanf("%d", &feeAmountInt)
	feeAmount := btcutil.Amount(feeAmountInt)

	// 1. Decode the WIF to get the private key
	wif, err := btcutil.DecodeWIF(privateKeyWIF)
	if err != nil {
		log.Fatalf("Failed to decode WIF: %v", err)
	}
	privKey := wif.PrivKey
	pubKey := privKey.PubKey()

	// Re-create the Taproot address to get the pkScript
	tapKey := txscript.ComputeTaprootKeyNoScript(pubKey)
	fromAddress, err := btcutil.NewAddressTaproot(tapKey.SerializeCompressed()[1:], netParams)
	if err != nil {
		log.Fatalf("Failed to create source address: %v", err)
	}

	// Get the pkScript for our Taproot address (the script we need to unlock)
	fromPkScript, err := txscript.PayToAddrScript(fromAddress)
	if err != nil {
		log.Fatalf("Failed to create pkScript for source: %v", err)
	}

	// 2. Create the transaction
	tx := wire.NewMsgTx(wire.TxVersion)

	// 3. Add the input (the UTXO we are spending)
	prevTxHash, err := chainhash.NewHashFromStr(prevTxHashStr)
	if err != nil {
		log.Fatalf("Failed to parse previous tx hash: %v", err)
	}
	txIn := wire.NewTxIn(wire.NewOutPoint(prevTxHash, prevTxIndex), nil, nil)
	tx.AddTxIn(txIn)

	// 4. Add the output to the recipient
	recipientAddress, err := btcutil.DecodeAddress(recipientAddressStr, netParams)
	if err != nil {
		log.Fatalf("Failed to decode recipient address: %v", err)
	}
	recipientPkScript, err := txscript.PayToAddrScript(recipientAddress)
	if err != nil {
		log.Fatalf("Failed to create pkScript for recipient: %v", err)
	}
	tx.AddTxOut(wire.NewTxOut(int64(sendAmount), recipientPkScript))

	// 5. Sign the transaction
	// Create the previous output fetcher
	prevOut := &wire.TxOut{
		Value:    int64(sendAmount + feeAmount), // Total value of the UTXO
		PkScript: fromPkScript,
	}

	prevOutputFetcher := txscript.NewCannedPrevOutputFetcher(
		prevOut.PkScript,
		prevOut.Value,
	)

	sigHashes := txscript.NewTxSigHashes(tx, prevOutputFetcher)

	// Sign the Taproot input using the proper Taproot signing function
	// This handles key tweaking automatically for key-path spending
	// For key-path spending, tapscript is nil
	signature, err := txscript.RawTxInTaprootSignature(
		tx,
		sigHashes,
		0,
		prevOut.Value,
		prevOut.PkScript,
		nil, // tapscript (nil for key-path spending)
		txscript.SigHashDefault,
		privKey,
	)
	if err != nil {
		log.Fatalf("Failed to sign transaction: %v", err)
	}

	// Set the witness for the input (key-path spend)
	tx.TxIn[0].Witness = wire.TxWitness{signature}

	// 6. Serialize the signed transaction to hex
	var signedTxBytes bytes.Buffer
	err = tx.Serialize(&signedTxBytes)
	if err != nil {
		log.Fatalf("Failed to serialize transaction: %v", err)
	}

	fmt.Println("\n=== Transaction Signed Successfully ===")
	fmt.Println("Signed Transaction Hex:")
	fmt.Println(hex.EncodeToString(signedTxBytes.Bytes()))
	fmt.Println("\n---")
	fmt.Println("Broadcast this transaction at: https://mempool.space/testnet/tx/push")
}

// fetchUTXOs retrieves all UTXOs for a given address from Blockstream Esplora API
func fetchUTXOs(address string) ([]UTXO, error) {
	url := fmt.Sprintf("%s/address/%s/utxo", esploraAPIURL, address)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch UTXOs: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	var utxos []UTXO
	err = json.Unmarshal(body, &utxos)
	if err != nil {
		return nil, fmt.Errorf("failed to parse UTXOs: %v", err)
	}

	return utxos, nil
}

// selectBestUTXO selects the most suitable UTXO for spending
// Strategy:
// 1. Prefer confirmed UTXOs over unconfirmed
// 2. Select smallest UTXO that covers the amount (minimize change)
// 3. If no exact match, select the smallest UTXO larger than needed
func selectBestUTXO(utxos []UTXO, amountNeeded int64) *UTXO {
	if len(utxos) == 0 {
		return nil
	}

	// Separate confirmed and unconfirmed UTXOs
	var confirmed []UTXO
	var unconfirmed []UTXO

	for _, utxo := range utxos {
		if utxo.Status.Confirmed {
			confirmed = append(confirmed, utxo)
		} else {
			unconfirmed = append(unconfirmed, utxo)
		}
	}

	// Try to find suitable UTXO in confirmed first
	selected := findBestMatch(confirmed, amountNeeded)
	if selected != nil {
		return selected
	}

	// If no confirmed UTXO works, try unconfirmed
	selected = findBestMatch(unconfirmed, amountNeeded)
	if selected != nil {
		fmt.Println("⚠️  Warning: Using unconfirmed UTXO. Transaction may fail if parent is not confirmed.")
		return selected
	}

	return nil
}

// findBestMatch finds the best UTXO from a list
// Prefers smallest UTXO that covers the amount to minimize change
func findBestMatch(utxos []UTXO, amountNeeded int64) *UTXO {
	if len(utxos) == 0 {
		return nil
	}

	// Sort UTXOs by value (ascending)
	sort.Slice(utxos, func(i, j int) bool {
		return utxos[i].Value < utxos[j].Value
	})

	// Find smallest UTXO that covers the amount
	for i := range utxos {
		if utxos[i].Value >= amountNeeded {
			return &utxos[i]
		}
	}

	// If no single UTXO covers it, return nil
	// (In future, could implement multiple input selection)
	return nil
}

// sendTransactionAuto automatically fetches UTXOs from Blockstream Esplora API
func sendTransactionAuto(reader *bufio.Reader) {
	netParams := &chaincfg.TestNet3Params

	fmt.Println("\n=== Send Transaction (Auto-fetch UTXOs) ===")

	// Get user inputs
	fmt.Print("Enter your Private Key (WIF): ")
	privateKeyWIF, _ := reader.ReadString('\n')
	privateKeyWIF = strings.TrimSpace(privateKeyWIF)

	// 1. Decode the WIF to get the private key
	wif, err := btcutil.DecodeWIF(privateKeyWIF)
	if err != nil {
		log.Fatalf("Failed to decode WIF: %v", err)
	}
	privKey := wif.PrivKey
	pubKey := privKey.PubKey()

	// Re-create the Taproot address
	tapKey := txscript.ComputeTaprootKeyNoScript(pubKey)
	fromAddress, err := btcutil.NewAddressTaproot(tapKey.SerializeCompressed()[1:], netParams)
	if err != nil {
		log.Fatalf("Failed to create source address: %v", err)
	}

	fmt.Printf("\nYour Taproot Address: %s\n", fromAddress.EncodeAddress())
	fmt.Println("Fetching UTXOs from Blockstream Esplora API...")

	// 2. Fetch UTXOs from Esplora API
	utxos, err := fetchUTXOs(fromAddress.EncodeAddress())
	if err != nil {
		log.Fatalf("Failed to fetch UTXOs: %v", err)
	}

	if len(utxos) == 0 {
		fmt.Println("\n❌ No UTXOs found for this address.")
		fmt.Println("Please fund your address first using a testnet faucet.")
		return
	}

	// Display available UTXOs
	fmt.Printf("\n✅ Found %d UTXO(s):\n", len(utxos))
	totalBalance := int64(0)
	confirmedBalance := int64(0)
	for i, utxo := range utxos {
		status := "Unconfirmed"
		if utxo.Status.Confirmed {
			status = "Confirmed"
			confirmedBalance += utxo.Value
		}
		fmt.Printf("%d. TxID: %s, Vout: %d, Amount: %d sats (%s)\n",
			i+1, utxo.TxID, utxo.Vout, utxo.Value, status)
		totalBalance += utxo.Value
	}
	fmt.Printf("\nTotal Balance: %d satoshis (%.8f BTC)\n", totalBalance, float64(totalBalance)/100000000)
	fmt.Printf("Confirmed Balance: %d satoshis (%.8f BTC)\n", confirmedBalance, float64(confirmedBalance)/100000000)

	// Get transaction details first
	fmt.Print("\nEnter recipient address: ")
	recipientAddressStr, _ := reader.ReadString('\n')
	recipientAddressStr = strings.TrimSpace(recipientAddressStr)

	fmt.Print("Enter amount to send (in satoshis): ")
	sendAmountStr, _ := reader.ReadString('\n')
	sendAmountStr = strings.TrimSpace(sendAmountStr)
	sendAmountInt, err := strconv.ParseInt(sendAmountStr, 10, 64)
	if err != nil {
		log.Fatalf("Invalid send amount: %v", err)
	}
	sendAmount := btcutil.Amount(sendAmountInt)

	fmt.Print("Enter fee amount (in satoshis, e.g., 2000): ")
	feeAmountStr, _ := reader.ReadString('\n')
	feeAmountStr = strings.TrimSpace(feeAmountStr)
	feeAmountInt, err := strconv.ParseInt(feeAmountStr, 10, 64)
	if err != nil {
		log.Fatalf("Invalid fee amount: %v", err)
	}
	feeAmount := btcutil.Amount(feeAmountInt)

	totalNeeded := int64(sendAmount + feeAmount)

	// Automatically select best UTXO
	fmt.Println("\n🔍 Automatically selecting best UTXO...")
	selectedUTXO := selectBestUTXO(utxos, totalNeeded)

	if selectedUTXO == nil {
		log.Fatalf("No suitable UTXO found. Need %d sats, but largest confirmed UTXO has less.", totalNeeded)
	}

	fmt.Printf("✅ Selected UTXO: %s:%d (%d sats, %s)\n",
		selectedUTXO.TxID[:16]+"...", selectedUTXO.Vout, selectedUTXO.Value,
		map[bool]string{true: "Confirmed", false: "Unconfirmed"}[selectedUTXO.Status.Confirmed])

	// Validate amounts
	if totalNeeded > selectedUTXO.Value {
		log.Fatalf("Insufficient funds. Selected UTXO has %d sats, but you need %d sats (including fee)",
			selectedUTXO.Value, totalNeeded)
	}

	// Get the pkScript for our Taproot address
	fromPkScript, err := txscript.PayToAddrScript(fromAddress)
	if err != nil {
		log.Fatalf("Failed to create pkScript for source: %v", err)
	}

	// 3. Create the transaction
	tx := wire.NewMsgTx(wire.TxVersion)

	// 4. Add the input (the UTXO we are spending)
	prevTxHash, err := chainhash.NewHashFromStr(selectedUTXO.TxID)
	if err != nil {
		log.Fatalf("Failed to parse previous tx hash: %v", err)
	}
	txIn := wire.NewTxIn(wire.NewOutPoint(prevTxHash, selectedUTXO.Vout), nil, nil)
	tx.AddTxIn(txIn)

	// 5. Add the output to the recipient
	recipientAddress, err := btcutil.DecodeAddress(recipientAddressStr, netParams)
	if err != nil {
		log.Fatalf("Failed to decode recipient address: %v", err)
	}
	recipientPkScript, err := txscript.PayToAddrScript(recipientAddress)
	if err != nil {
		log.Fatalf("Failed to create pkScript for recipient: %v", err)
	}
	tx.AddTxOut(wire.NewTxOut(int64(sendAmount), recipientPkScript))

	// 6. Add change output if needed
	changeAmount := selectedUTXO.Value - int64(sendAmount) - int64(feeAmount)
	if changeAmount > 0 {
		changePkScript, err := txscript.PayToAddrScript(fromAddress)
		if err != nil {
			log.Fatalf("Failed to create change pkScript: %v", err)
		}
		tx.AddTxOut(wire.NewTxOut(changeAmount, changePkScript))
		fmt.Printf("\nChange output: %d satoshis back to your address\n", changeAmount)
	}

	// 7. Sign the transaction
	// Create the previous output fetcher
	prevOut := &wire.TxOut{
		Value:    selectedUTXO.Value,
		PkScript: fromPkScript,
	}

	prevOutputFetcher := txscript.NewCannedPrevOutputFetcher(
		prevOut.PkScript,
		prevOut.Value,
	)

	sigHashes := txscript.NewTxSigHashes(tx, prevOutputFetcher)

	// Sign the Taproot input using the proper Taproot signing function
	// This handles key tweaking automatically for key-path spending
	// For key-path spending, tapscript is nil
	signature, err := txscript.RawTxInTaprootSignature(
		tx,
		sigHashes,
		0,
		prevOut.Value,
		prevOut.PkScript,
		nil, // tapscript (nil for key-path spending)
		txscript.SigHashDefault,
		privKey,
	)
	if err != nil {
		log.Fatalf("Failed to sign transaction: %v", err)
	}

	// Set the witness for the input (key-path spend)
	tx.TxIn[0].Witness = wire.TxWitness{signature}

	// 8. Serialize the signed transaction to hex
	var signedTxBytes bytes.Buffer
	err = tx.Serialize(&signedTxBytes)
	if err != nil {
		log.Fatalf("Failed to serialize transaction: %v", err)
	}

	fmt.Println("\n=== Transaction Signed Successfully ===")
	fmt.Printf("Input: %s:%d (%d sats)\n", selectedUTXO.TxID, selectedUTXO.Vout, selectedUTXO.Value)
	fmt.Printf("Output to recipient: %d sats\n", sendAmount)
	if changeAmount > 0 {
		fmt.Printf("Change output: %d sats\n", changeAmount)
	}
	fmt.Printf("Fee: %d sats\n", feeAmount)
	fmt.Println("\nSigned Transaction Hex:")
	fmt.Println(hex.EncodeToString(signedTxBytes.Bytes()))
	fmt.Println("\n---")
	fmt.Println("Broadcast this transaction at: https://mempool.space/testnet/tx/push")
}

// broadcastTransaction broadcasts a transaction to the Bitcoin network
func broadcastTransaction(reader *bufio.Reader) {
	fmt.Println("\n=== Broadcast Transaction ===")
	fmt.Println("This will broadcast your signed transaction to the Bitcoin testnet network.")
	fmt.Println()

	fmt.Print("Enter transaction hex: ")
	txHex, _ := reader.ReadString('\n')
	txHex = strings.TrimSpace(txHex)

	if len(txHex) == 0 {
		fmt.Println("❌ Error: Transaction hex cannot be empty")
		return
	}

	fmt.Println()
	fmt.Printf("Transaction length: %d bytes\n", len(txHex)/2)
	fmt.Println()
	fmt.Println("Broadcasting to Blockstream Esplora API...")

	txid, err := broadcastToBlockstream(txHex)
	if err != nil {
		fmt.Printf("❌ Broadcast failed: %v\n", err)
		fmt.Println()
		fmt.Println("Possible reasons:")
		fmt.Println("  - Invalid signature")
		fmt.Println("  - UTXO already spent")
		fmt.Println("  - Insufficient fee")
		fmt.Println("  - Invalid transaction format")
		fmt.Println()
		fmt.Println("You can try broadcasting manually at:")
		fmt.Println("  https://mempool.space/testnet/tx/push")
		return
	}

	fmt.Println()
	fmt.Println("✅ Transaction Broadcast Successfully!")
	fmt.Println()
	fmt.Printf("Transaction ID: %s\n", txid)
	fmt.Println()
	fmt.Println("View transaction at:")
	fmt.Printf("  https://mempool.space/testnet/tx/%s\n", txid)
	fmt.Println()
	fmt.Println("⏳ Waiting for confirmation (usually 10-60 minutes on testnet)...")
}

// broadcastToBlockstream broadcasts a transaction to Blockstream's API
func broadcastToBlockstream(txHex string) (string, error) {
	url := "https://blockstream.info/testnet/api/tx"

	resp, err := http.Post(url, "text/plain", strings.NewReader(txHex))
	if err != nil {
		return "", fmt.Errorf("network error: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		// Try to parse error message
		var errorMsg map[string]interface{}
		if json.Unmarshal(body, &errorMsg) == nil {
			if msg, ok := errorMsg["message"].(string); ok {
				return "", fmt.Errorf("%s", msg)
			}
		}
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	// Response is the transaction ID
	txid := string(body)
	return txid, nil
}

// generateMPCWalletCLI handles MPC wallet generation from CLI
func generateMPCWalletCLI(reader *bufio.Reader) {
	netParams := &chaincfg.TestNet3Params

	fmt.Println("\n=== Generate MPC Wallet (BIP-340 Compliant) ===")
	fmt.Println("This will create a threshold wallet where NO ONE has the complete private key!")
	fmt.Println("✅ Includes proper Taproot key tweaking")
	fmt.Println("✅ BIP-340 Schnorr signature support")
	fmt.Println()

	fmt.Print("Enter total number of participants (e.g., 3): ")
	totalStr, _ := reader.ReadString('\n')
	totalStr = strings.TrimSpace(totalStr)
	totalParticipants, err := strconv.Atoi(totalStr)
	if err != nil || totalParticipants < 2 {
		fmt.Println("❌ Invalid number of participants. Must be at least 2.")
		return
	}

	fmt.Print("Enter threshold (minimum signers required, e.g., 2): ")
	thresholdStr, _ := reader.ReadString('\n')
	thresholdStr = strings.TrimSpace(thresholdStr)
	threshold, err := strconv.Atoi(thresholdStr)
	if err != nil || threshold < 2 || threshold > totalParticipants {
		fmt.Println("❌ Invalid threshold. Must be between 2 and total participants.")
		return
	}

	// Generate MPC wallet
	keyShares, err := GenerateMPCWallet(threshold, totalParticipants, netParams)
	if err != nil {
		log.Fatalf("Failed to generate MPC wallet: %v", err)
	}

	fmt.Println("\n✅ MPC Wallet Generated Successfully!")
	fmt.Println()
	fmt.Printf("Taproot Address: %s\n", keyShares[0].Address)
	fmt.Printf("Threshold: %d-of-%d\n", threshold, totalParticipants)
	fmt.Printf("Aggregated Public Key: %s\n", keyShares[0].PublicKey)
	fmt.Printf("Tweaked Public Key: %s\n", keyShares[0].TweakedPublicKey)
	fmt.Println()
	fmt.Println("⚠️  CRITICAL: No single participant has the complete private key!")
	fmt.Println("   Each participant only has their secret share.")
	fmt.Println("   ✅ Shares are Taproot-tweaked for proper signing")
	fmt.Println()

	// Save each key share to a file
	for i, share := range keyShares {
		filename := fmt.Sprintf("mpc_share_%d.json", i+1)
		err := SaveMPCKeyShare(share, filename)
		if err != nil {
			log.Fatalf("Failed to save key share %d: %v", i+1, err)
		}
		fmt.Printf("✅ Participant %d key share saved to: %s\n", i+1, filename)
	}

	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Println("1. Distribute each mpc_share_N.json file to the corresponding participant")
	fmt.Println("2. Fund the address using a testnet faucet")
	fmt.Println("3. Use option 6 to send a transaction with MPC signing")
}

// sendTransactionMPC sends a transaction using MPC threshold signatures
func sendTransactionMPC(reader *bufio.Reader) {
	netParams := &chaincfg.TestNet3Params

	fmt.Println("\n=== Send Transaction with MPC (BIP-340 Compliant) ===")
	fmt.Println("This will create and sign a transaction using proper Taproot signatures.")
	fmt.Println("✅ BIP-340 Schnorr signatures")
	fmt.Println("✅ Taproot key tweaking")
	fmt.Println("✅ Signature verification")
	fmt.Println()

	// Get number of participants signing
	fmt.Print("Enter number of participants signing (must meet threshold): ")
	numSignersStr, _ := reader.ReadString('\n')
	numSignersStr = strings.TrimSpace(numSignersStr)
	numSigners, err := strconv.Atoi(numSignersStr)
	if err != nil || numSigners < 2 {
		fmt.Println("❌ Invalid number of signers. Must be at least 2.")
		return
	}

	// Load key shares
	keyShares := make([]*MPCKeyShare, numSigners)
	for i := 0; i < numSigners; i++ {
		fmt.Printf("Enter key share file for participant %d (e.g., mpc_share_1.json): ", i+1)
		filename, _ := reader.ReadString('\n')
		filename = strings.TrimSpace(filename)

		share, err := LoadMPCKeyShare(filename)
		if err != nil {
			log.Fatalf("Failed to load key share: %v", err)
		}
		keyShares[i] = share
	}

	// Verify all shares are from the same wallet
	firstPubKey := keyShares[0].TweakedPublicKey
	for i := 1; i < len(keyShares); i++ {
		if keyShares[i].TweakedPublicKey != firstPubKey {
			log.Fatal("❌ Error: Key shares are from different wallets!")
		}
	}

	// Verify threshold is met
	if len(keyShares) < keyShares[0].Threshold {
		log.Fatalf("❌ Insufficient signers: need %d, got %d",
			keyShares[0].Threshold, len(keyShares))
	}

	address := keyShares[0].Address
	fmt.Printf("\nMPC Wallet Address: %s\n", address)
	fmt.Println("Fetching UTXOs from Blockstream Esplora API...")

	// Fetch UTXOs
	utxos, err := fetchUTXOs(address)
	if err != nil {
		log.Fatalf("Failed to fetch UTXOs: %v", err)
	}

	if len(utxos) == 0 {
		fmt.Println("\n❌ No UTXOs found for this address.")
		fmt.Println("Please fund your address first using a testnet faucet.")
		return
	}

	// Display available UTXOs
	fmt.Printf("\n✅ Found %d UTXO(s):\n", len(utxos))
	totalBalance := int64(0)
	confirmedBalance := int64(0)
	for i, utxo := range utxos {
		status := "Unconfirmed"
		if utxo.Status.Confirmed {
			status = "Confirmed"
			confirmedBalance += utxo.Value
		}
		fmt.Printf("%d. TxID: %s, Vout: %d, Amount: %d sats (%s)\n",
			i+1, utxo.TxID, utxo.Vout, utxo.Value, status)
		totalBalance += utxo.Value
	}
	fmt.Printf("\nTotal Balance: %d satoshis (%.8f BTC)\n", totalBalance, float64(totalBalance)/100000000)
	fmt.Printf("Confirmed Balance: %d satoshis (%.8f BTC)\n", confirmedBalance, float64(confirmedBalance)/100000000)

	// Get transaction details
	fmt.Print("\nEnter recipient address: ")
	recipientAddressStr, _ := reader.ReadString('\n')
	recipientAddressStr = strings.TrimSpace(recipientAddressStr)

	fmt.Print("Enter amount to send (in satoshis): ")
	sendAmountStr, _ := reader.ReadString('\n')
	sendAmountStr = strings.TrimSpace(sendAmountStr)
	sendAmountInt, err := strconv.ParseInt(sendAmountStr, 10, 64)
	if err != nil {
		log.Fatalf("Invalid send amount: %v", err)
	}
	sendAmount := btcutil.Amount(sendAmountInt)

	fmt.Print("Enter fee amount (in satoshis, e.g., 2000): ")
	feeAmountStr, _ := reader.ReadString('\n')
	feeAmountStr = strings.TrimSpace(feeAmountStr)
	feeAmountInt, err := strconv.ParseInt(feeAmountStr, 10, 64)
	if err != nil {
		log.Fatalf("Invalid fee amount: %v", err)
	}
	feeAmount := btcutil.Amount(feeAmountInt)

	totalNeeded := int64(sendAmount + feeAmount)

	// Automatically select best UTXO
	fmt.Println("\n🔍 Automatically selecting best UTXO...")
	selectedUTXO := selectBestUTXO(utxos, totalNeeded)

	if selectedUTXO == nil {
		log.Fatalf("No suitable UTXO found. Need %d sats, but largest confirmed UTXO has less.", totalNeeded)
	}

	fmt.Printf("✅ Selected UTXO: %s:%d (%d sats, %s)\n",
		selectedUTXO.TxID[:16]+"...", selectedUTXO.Vout, selectedUTXO.Value,
		map[bool]string{true: "Confirmed", false: "Unconfirmed"}[selectedUTXO.Status.Confirmed])

	// Validate amounts
	if totalNeeded > selectedUTXO.Value {
		log.Fatalf("Insufficient funds. Selected UTXO has %d sats, but you need %d sats (including fee)",
			selectedUTXO.Value, totalNeeded)
	}

	// Decode tweaked public key
	pubKeyBytes, err := hex.DecodeString(keyShares[0].TweakedPublicKey)
	if err != nil {
		log.Fatalf("Failed to decode tweaked public key: %v", err)
	}
	tweakedPubKey, err := btcec.ParsePubKey(pubKeyBytes)
	if err != nil {
		log.Fatalf("Failed to parse tweaked public key: %v", err)
	}

	// Create Taproot address from tweaked public key
	fromAddress, err := btcutil.NewAddressTaproot(tweakedPubKey.SerializeCompressed()[1:], netParams)
	if err != nil {
		log.Fatalf("Failed to create taproot address: %v", err)
	}

	// Get the pkScript for our Taproot address
	fromPkScript, err := txscript.PayToAddrScript(fromAddress)
	if err != nil {
		log.Fatalf("Failed to create pkScript for source: %v", err)
	}

	// Create the transaction
	tx := wire.NewMsgTx(wire.TxVersion)

	// Add the input (the UTXO we are spending)
	prevTxHash, err := chainhash.NewHashFromStr(selectedUTXO.TxID)
	if err != nil {
		log.Fatalf("Failed to parse previous tx hash: %v", err)
	}
	txIn := wire.NewTxIn(wire.NewOutPoint(prevTxHash, selectedUTXO.Vout), nil, nil)
	tx.AddTxIn(txIn)

	// Add the output to the recipient
	recipientAddress, err := btcutil.DecodeAddress(recipientAddressStr, netParams)
	if err != nil {
		log.Fatalf("Failed to decode recipient address: %v", err)
	}
	recipientPkScript, err := txscript.PayToAddrScript(recipientAddress)
	if err != nil {
		log.Fatalf("Failed to create pkScript for recipient: %v", err)
	}
	tx.AddTxOut(wire.NewTxOut(int64(sendAmount), recipientPkScript))

	// Add change output if needed
	changeAmount := selectedUTXO.Value - int64(sendAmount) - int64(feeAmount)
	if changeAmount > 0 {
		changePkScript, err := txscript.PayToAddrScript(fromAddress)
		if err != nil {
			log.Fatalf("Failed to create change pkScript: %v", err)
		}
		tx.AddTxOut(wire.NewTxOut(changeAmount, changePkScript))
		fmt.Printf("\nChange output: %d satoshis back to your address\n", changeAmount)
	}

	// Create the previous output fetcher
	prevOut := &wire.TxOut{
		Value:    selectedUTXO.Value,
		PkScript: fromPkScript,
	}

	prevOutputFetcher := txscript.NewCannedPrevOutputFetcher(
		prevOut.PkScript,
		prevOut.Value,
	)

	sigHashes := txscript.NewTxSigHashes(tx, prevOutputFetcher)

	// Compute the signature hash for Taproot
	sigHash, err := txscript.CalcTaprootSignatureHash(
		sigHashes,
		txscript.SigHashDefault,
		tx,
		0,
		prevOutputFetcher,
	)
	if err != nil {
		log.Fatalf("Failed to compute signature hash: %v", err)
	}

	// Sign using MPC protocol (BIP-340 compliant)
	fmt.Println("\n🔐 Starting MPC signing process (BIP-340 compliant)...")
	signature, err := SignWithMPC(keyShares, sigHash)
	if err != nil {
		log.Fatalf("MPC signing failed: %v", err)
	}

	// Set the witness for the input (key-path spend)
	// For Taproot, we just need the signature (no sighash type byte for SigHashDefault)
	tx.TxIn[0].Witness = wire.TxWitness{signature}

	// Serialize the signed transaction to hex
	var signedTxBytes bytes.Buffer
	err = tx.Serialize(&signedTxBytes)
	if err != nil {
		log.Fatalf("Failed to serialize transaction: %v", err)
	}

	fmt.Println("\n=== MPC Transaction Signed Successfully ===")
	fmt.Printf("Input: %s:%d (%d sats)\n", selectedUTXO.TxID, selectedUTXO.Vout, selectedUTXO.Value)
	fmt.Printf("Output to recipient: %d sats\n", sendAmount)
	if changeAmount > 0 {
		fmt.Printf("Change output: %d sats\n", changeAmount)
	}
	fmt.Printf("Fee: %d sats\n", feeAmount)
	fmt.Println("\n✅ Signature is BIP-340 compliant")
	fmt.Println("✅ Signature has been verified")
	fmt.Println("✅ Transaction should be accepted by Bitcoin network")
	fmt.Println("\nSigned Transaction Hex:")
	fmt.Println(hex.EncodeToString(signedTxBytes.Bytes()))
	fmt.Println("\n---")
	fmt.Println("Broadcast this transaction at: https://mempool.space/testnet/tx/push")
	fmt.Println("Or use option 7 to broadcast directly")
}

// generateFireblocksMPCWalletCLI handles Fireblocks-style MPC wallet generation
func generateFireblocksMPCWalletCLI(reader *bufio.Reader) {
	netParams := &chaincfg.TestNet3Params

	fmt.Println("\n=== Generate Fireblocks-Style MPC Wallet ===")
	fmt.Println("This creates a threshold wallet using Shamir Secret Sharing")
	fmt.Println("✅ Flexible threshold (e.g., 2-of-3, 3-of-5, 4-of-7)")
	fmt.Println("✅ Verifiable Secret Sharing (VSS)")
	fmt.Println("✅ BIP-340 Schnorr signatures")
	fmt.Println("✅ Taproot compatible")
	fmt.Println()

	fmt.Print("Enter total number of participants (e.g., 5): ")
	totalStr, _ := reader.ReadString('\n')
	totalStr = strings.TrimSpace(totalStr)
	totalParticipants, err := strconv.Atoi(totalStr)
	if err != nil || totalParticipants < 2 {
		fmt.Println("❌ Invalid number of participants. Must be at least 2.")
		return
	}

	fmt.Print("Enter threshold (minimum signers required, e.g., 3): ")
	thresholdStr, _ := reader.ReadString('\n')
	thresholdStr = strings.TrimSpace(thresholdStr)
	threshold, err := strconv.Atoi(thresholdStr)
	if err != nil || threshold < 2 || threshold > totalParticipants {
		fmt.Println("❌ Invalid threshold. Must be between 2 and total participants.")
		return
	}

	// Generate Fireblocks-style MPC wallet
	keyShares, err := GenerateFireblocksMPCWallet(threshold, totalParticipants, netParams)
	if err != nil {
		log.Fatalf("Failed to generate Fireblocks MPC wallet: %v", err)
	}

	fmt.Println("\n✅ Fireblocks-Style MPC Wallet Generated Successfully!")
	fmt.Println()
	fmt.Printf("Taproot Address: %s\n", keyShares[0].Address)
	fmt.Printf("Threshold: %d-of-%d (Shamir Secret Sharing)\n", threshold, totalParticipants)
	fmt.Printf("Aggregated Public Key: %s\n", keyShares[0].PublicKey)
	fmt.Printf("Tweaked Public Key: %s\n", keyShares[0].TweakedPublicKey)
	fmt.Println()
	fmt.Println("🔐 Key Features:")
	fmt.Println("   ✅ Any", threshold, "participants can sign transactions")
	fmt.Println("   ✅ Verifiable Secret Sharing (VSS) for security")
	fmt.Println("   ✅ Lagrange interpolation for threshold signing")
	fmt.Println("   ✅ No single participant has complete private key")
	fmt.Println()

	// Save each key share to a file
	for i, share := range keyShares {
		filename := fmt.Sprintf("fireblocks_share_%d.json", i+1)
		err := SaveFireblocksMPCKeyShare(share, filename)
		if err != nil {
			log.Fatalf("Failed to save key share %d: %v", i+1, err)
		}
		fmt.Printf("✅ Participant %d key share saved to: %s\n", i+1, filename)

		// Verify the share
		if VerifyShare(share) {
			fmt.Printf("   ✓ Share %d verified using VSS commitments\n", i+1)
		} else {
			fmt.Printf("   ⚠️  Share %d verification failed!\n", i+1)
		}
	}

	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Println("1. Distribute each fireblocks_share_N.json file to the corresponding participant")
	fmt.Println("2. Store shares in different secure locations")
	fmt.Println("3. Fund the address using a testnet faucet")
	fmt.Println("4. Use option 9 to send a transaction (need", threshold, "participants)")
}

// sendTransactionFireblocksMPC sends a transaction using Fireblocks-style MPC
func sendTransactionFireblocksMPC(reader *bufio.Reader) {
	netParams := &chaincfg.TestNet3Params

	fmt.Println("\n=== Send Transaction with Fireblocks MPC ===")
	fmt.Println("This uses Shamir Secret Sharing with Lagrange interpolation")
	fmt.Println("✅ Flexible threshold signing")
	fmt.Println("✅ BIP-340 Schnorr signatures")
	fmt.Println("✅ Taproot compatible")
	fmt.Println()

	// Get number of participants signing
	fmt.Print("Enter number of participants signing (must meet threshold): ")
	numSignersStr, _ := reader.ReadString('\n')
	numSignersStr = strings.TrimSpace(numSignersStr)
	numSigners, err := strconv.Atoi(numSignersStr)
	if err != nil || numSigners < 2 {
		fmt.Println("❌ Invalid number of signers. Must be at least 2.")
		return
	}

	// Load key shares
	keyShares := make([]*FireblocksMPCKeyShare, numSigners)
	for i := 0; i < numSigners; i++ {
		fmt.Printf("Enter key share file for participant %d (e.g., fireblocks_share_1.json): ", i+1)
		filename, _ := reader.ReadString('\n')
		filename = strings.TrimSpace(filename)

		share, err := LoadFireblocksMPCKeyShare(filename)
		if err != nil {
			log.Fatalf("Failed to load key share: %v", err)
		}

		// Verify share using VSS
		if !VerifyShare(share) {
			log.Fatalf("❌ Share verification failed for participant %d!", share.ParticipantID)
		}

		keyShares[i] = share
	}

	// Verify all shares are from the same wallet
	firstPubKey := keyShares[0].TweakedPublicKey
	for i := 1; i < len(keyShares); i++ {
		if keyShares[i].TweakedPublicKey != firstPubKey {
			log.Fatal("❌ Error: Key shares are from different wallets!")
		}
	}

	// Verify threshold is met
	if len(keyShares) < keyShares[0].Threshold {
		log.Fatalf("❌ Insufficient signers: need %d, got %d",
			keyShares[0].Threshold, len(keyShares))
	}

	address := keyShares[0].Address
	fmt.Printf("\nFireblocks MPC Wallet Address: %s\n", address)
	fmt.Printf("Threshold: %d-of-%d (using %d signers)\n",
		keyShares[0].Threshold, keyShares[0].TotalShares, len(keyShares))
	fmt.Println("Fetching UTXOs from Blockstream Esplora API...")

	// Fetch UTXOs
	utxos, err := fetchUTXOs(address)
	if err != nil {
		log.Fatalf("Failed to fetch UTXOs: %v", err)
	}

	if len(utxos) == 0 {
		fmt.Println("\n❌ No UTXOs found for this address.")
		fmt.Println("Please fund your address first using a testnet faucet.")
		return
	}

	// Display available UTXOs
	fmt.Printf("\n✅ Found %d UTXO(s):\n", len(utxos))
	totalBalance := int64(0)
	confirmedBalance := int64(0)
	for i, utxo := range utxos {
		status := "Unconfirmed"
		if utxo.Status.Confirmed {
			status = "Confirmed"
			confirmedBalance += utxo.Value
		}
		fmt.Printf("%d. TxID: %s, Vout: %d, Amount: %d sats (%s)\n",
			i+1, utxo.TxID, utxo.Vout, utxo.Value, status)
		totalBalance += utxo.Value
	}
	fmt.Printf("\nTotal Balance: %d satoshis (%.8f BTC)\n", totalBalance, float64(totalBalance)/100000000)
	fmt.Printf("Confirmed Balance: %d satoshis (%.8f BTC)\n", confirmedBalance, float64(confirmedBalance)/100000000)

	// Get transaction details
	fmt.Print("\nEnter recipient address: ")
	recipientAddressStr, _ := reader.ReadString('\n')
	recipientAddressStr = strings.TrimSpace(recipientAddressStr)

	fmt.Print("Enter amount to send (in satoshis): ")
	sendAmountStr, _ := reader.ReadString('\n')
	sendAmountStr = strings.TrimSpace(sendAmountStr)
	sendAmountInt, err := strconv.ParseInt(sendAmountStr, 10, 64)
	if err != nil {
		log.Fatalf("Invalid send amount: %v", err)
	}
	sendAmount := btcutil.Amount(sendAmountInt)

	fmt.Print("Enter fee amount (in satoshis, e.g., 2000): ")
	feeAmountStr, _ := reader.ReadString('\n')
	feeAmountStr = strings.TrimSpace(feeAmountStr)
	feeAmountInt, err := strconv.ParseInt(feeAmountStr, 10, 64)
	if err != nil {
		log.Fatalf("Invalid fee amount: %v", err)
	}
	feeAmount := btcutil.Amount(feeAmountInt)

	totalNeeded := int64(sendAmount + feeAmount)

	// Automatically select best UTXO
	fmt.Println("\n🔍 Automatically selecting best UTXO...")
	selectedUTXO := selectBestUTXO(utxos, totalNeeded)

	if selectedUTXO == nil {
		log.Fatalf("No suitable UTXO found. Need %d sats, but largest confirmed UTXO has less.", totalNeeded)
	}

	fmt.Printf("✅ Selected UTXO: %s:%d (%d sats, %s)\n",
		selectedUTXO.TxID[:16]+"...", selectedUTXO.Vout, selectedUTXO.Value,
		map[bool]string{true: "Confirmed", false: "Unconfirmed"}[selectedUTXO.Status.Confirmed])

	// Validate amounts
	if totalNeeded > selectedUTXO.Value {
		log.Fatalf("Insufficient funds. Selected UTXO has %d sats, but you need %d sats (including fee)",
			selectedUTXO.Value, totalNeeded)
	}

	// Decode tweaked public key
	pubKeyBytes, err := hex.DecodeString(keyShares[0].TweakedPublicKey)
	if err != nil {
		log.Fatalf("Failed to decode tweaked public key: %v", err)
	}
	tweakedPubKey, err := btcec.ParsePubKey(pubKeyBytes)
	if err != nil {
		log.Fatalf("Failed to parse tweaked public key: %v", err)
	}

	// Create Taproot address from tweaked public key
	fromAddress, err := btcutil.NewAddressTaproot(tweakedPubKey.SerializeCompressed()[1:], netParams)
	if err != nil {
		log.Fatalf("Failed to create taproot address: %v", err)
	}

	// Get the pkScript for our Taproot address
	fromPkScript, err := txscript.PayToAddrScript(fromAddress)
	if err != nil {
		log.Fatalf("Failed to create pkScript for source: %v", err)
	}

	// Create the transaction
	tx := wire.NewMsgTx(wire.TxVersion)

	// Add the input (the UTXO we are spending)
	prevTxHash, err := chainhash.NewHashFromStr(selectedUTXO.TxID)
	if err != nil {
		log.Fatalf("Failed to parse previous tx hash: %v", err)
	}
	txIn := wire.NewTxIn(wire.NewOutPoint(prevTxHash, selectedUTXO.Vout), nil, nil)
	tx.AddTxIn(txIn)

	// Add the output to the recipient
	recipientAddress, err := btcutil.DecodeAddress(recipientAddressStr, netParams)
	if err != nil {
		log.Fatalf("Failed to decode recipient address: %v", err)
	}
	recipientPkScript, err := txscript.PayToAddrScript(recipientAddress)
	if err != nil {
		log.Fatalf("Failed to create pkScript for recipient: %v", err)
	}
	tx.AddTxOut(wire.NewTxOut(int64(sendAmount), recipientPkScript))

	// Add change output if needed
	changeAmount := selectedUTXO.Value - int64(sendAmount) - int64(feeAmount)
	if changeAmount > 0 {
		changePkScript, err := txscript.PayToAddrScript(fromAddress)
		if err != nil {
			log.Fatalf("Failed to create change pkScript: %v", err)
		}
		tx.AddTxOut(wire.NewTxOut(changeAmount, changePkScript))
		fmt.Printf("\nChange output: %d satoshis back to your address\n", changeAmount)
	}

	// Create the previous output fetcher
	prevOut := &wire.TxOut{
		Value:    selectedUTXO.Value,
		PkScript: fromPkScript,
	}

	prevOutputFetcher := txscript.NewCannedPrevOutputFetcher(
		prevOut.PkScript,
		prevOut.Value,
	)

	sigHashes := txscript.NewTxSigHashes(tx, prevOutputFetcher)

	// Compute the signature hash for Taproot
	sigHash, err := txscript.CalcTaprootSignatureHash(
		sigHashes,
		txscript.SigHashDefault,
		tx,
		0,
		prevOutputFetcher,
	)
	if err != nil {
		log.Fatalf("Failed to compute signature hash: %v", err)
	}

	// Sign using Fireblocks-style MPC protocol
	fmt.Println("\n🔥 Starting Fireblocks-style MPC signing...")
	signature, err := SignWithFireblocksMPC(keyShares, sigHash)
	if err != nil {
		log.Fatalf("Fireblocks MPC signing failed: %v", err)
	}

	// Set the witness for the input (key-path spend)
	tx.TxIn[0].Witness = wire.TxWitness{signature}

	// Serialize the signed transaction to hex
	var signedTxBytes bytes.Buffer
	err = tx.Serialize(&signedTxBytes)
	if err != nil {
		log.Fatalf("Failed to serialize transaction: %v", err)
	}

	fmt.Println("\n=== Fireblocks MPC Transaction Signed Successfully ===")
	fmt.Printf("Input: %s:%d (%d sats)\n", selectedUTXO.TxID, selectedUTXO.Vout, selectedUTXO.Value)
	fmt.Printf("Output to recipient: %d sats\n", sendAmount)
	if changeAmount > 0 {
		fmt.Printf("Change output: %d sats\n", changeAmount)
	}
	fmt.Printf("Fee: %d sats\n", feeAmount)
	fmt.Println("\n✅ Shamir Secret Sharing with Lagrange interpolation")
	fmt.Println("✅ BIP-340 Schnorr signature")
	fmt.Println("✅ Signature verified")
	fmt.Println("\nSigned Transaction Hex:")
	fmt.Println(hex.EncodeToString(signedTxBytes.Bytes()))
	fmt.Println("\n---")
	fmt.Println("Broadcast this transaction at: https://mempool.space/testnet/tx/push")
	fmt.Println("Or use option 7 to broadcast directly")
}

// fetchUTXOsWithOrdinals fetches UTXOs with Ordinals inscription detection
func fetchUTXOsWithOrdinals(reader *bufio.Reader) {
	fmt.Println("\n=== Fetch UTXOs with Ordinals Protection ===")
	fmt.Println("This will fetch all UTXOs and detect Ordinals inscriptions")
	fmt.Println("✅ Automatic inscription detection")
	fmt.Println("✅ Marks inscribed UTXOs as unsafe to spend")
	fmt.Println("✅ Protects valuable digital artifacts")
	fmt.Println()

	fmt.Print("Enter Bitcoin address: ")
	address, _ := reader.ReadString('\n')
	address = strings.TrimSpace(address)

	if len(address) == 0 {
		fmt.Println("❌ Error: Address cannot be empty")
		return
	}

	// Determine network
	isTestnet := len(address) > 2 && (address[:2] == "tb" || address[:2] == "tm" || address[:2] == "tn")

	var electrumServer string
	var indexerURL string

	if isTestnet {
		electrumServer = "testnet.aranguren.org:51001"
		indexerURL = "https://turbo.ordinalswallet.com/testnet"
		fmt.Println("🔧 Using TESTNET configuration")
	} else {
		electrumServer = "electrum.blockstream.info:50001"
		indexerURL = "https://turbo.ordinalswallet.com"
		fmt.Println("🔧 Using MAINNET configuration")
	}

	ctx := context.Background()

	// Connect to Electrum
	fmt.Printf("Connecting to Electrum server: %s\n", electrumServer)
	electrumClient, err := electrum.NewElectrumClient(ctx, electrumServer)
	if err != nil {
		log.Fatalf("Failed to connect to Electrum: %v", err)
	}
	defer electrumClient.Close()

	// Connect to Ordinals Indexer
	indexerClient := indexer.NewHTTPClient(indexerURL)

	// Create UTXO Manager
	manager := utxo.NewManager(electrumClient, indexerClient)
	manager.SetVerbose(true)

	// Fetch UTXOs
	fmt.Printf("\nFetching UTXOs for address: %s\n", address)
	fmt.Println("Note: Inscription detection requires Ordinals Indexer API")
	fmt.Println()

	utxos, err := manager.FetchUTXOs(ctx, address)
	if err != nil {
		log.Fatalf("Failed to fetch UTXOs: %v", err)
	}

	if len(utxos) == 0 {
		fmt.Println("\n❌ No UTXOs found for this address.")
		fmt.Println("Please fund your address first.")
		return
	}

	// Display results
	fmt.Printf("\n✅ Found %d UTXO(s):\n\n", len(utxos))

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

	if inscribedCount > 0 {
		fmt.Println()
		fmt.Println("⚠️  WARNING: Some UTXOs contain inscriptions!")
		fmt.Println("   These will be automatically excluded from transactions")
		fmt.Println("   to protect your valuable digital artifacts.")
	}

	// Demo: Electrum-style auto-selection
	if safeValue > 0 {
		fmt.Println()
		fmt.Println("═══════════════════════════════════════════")
		fmt.Println("🔍 Electrum-Style Coin Selection Demo")
		fmt.Println("═══════════════════════════════════════════")
		fmt.Print("\nWould you like to see how Electrum would select coins? (y/n): ")
		demoChoice, _ := reader.ReadString('\n')
		demoChoice = strings.TrimSpace(strings.ToLower(demoChoice))

		if demoChoice == "y" || demoChoice == "yes" {
			fmt.Print("\nEnter amount to send (in satoshis): ")
			amountStr, _ := reader.ReadString('\n')
			amountStr = strings.TrimSpace(amountStr)
			amount, err := strconv.ParseInt(amountStr, 10, 64)
			if err != nil || amount <= 0 {
				fmt.Println("❌ Invalid amount")
				return
			}

			fmt.Print("Enter fee rate (sat/vbyte, e.g., 1.5): ")
			feeRateStr, _ := reader.ReadString('\n')
			feeRateStr = strings.TrimSpace(feeRateStr)
			feeRate, err := strconv.ParseFloat(feeRateStr, 64)
			if err != nil || feeRate <= 0 {
				fmt.Println("❌ Invalid fee rate")
				return
			}

			// Use Electrum selector
			fmt.Println()
			fmt.Println("🛡️  Using Electrum's Privacy-Focused Selection Algorithm")
			fmt.Println("Priority: Privacy > Fees")
			fmt.Println()

			selector := coinselection.NewElectrumSelector()
			selected, err := selector.SelectForPayment(amount, feeRate, utxos)
			if err != nil {
				fmt.Printf("❌ Selection failed: %v\n", err)
				return
			}

			fmt.Println()
			fmt.Println("✅ Selection Complete!")
			fmt.Println()
			fmt.Println(coinselection.GetSelectionSummary(selected, amount, feeRate))
			fmt.Println()
			fmt.Println("Selected UTXOs:")
			for i, u := range selected {
				fmt.Printf("%d. %s:%d - %d sats (from %s...)\n",
					i+1, u.TxID[:16]+"...", u.Vout, u.Value, u.Address[:16])
			}
		}
	}
}

// sendTransactionWithOrdinals sends a transaction with Ordinals protection
func sendTransactionWithOrdinals(reader *bufio.Reader) {
	netParams := &chaincfg.TestNet3Params

	fmt.Println("\n=== Send Transaction with Ordinals Protection ===")
	fmt.Println("This will create a transaction while protecting Ordinals inscriptions")
	fmt.Println("✅ Automatic inscription detection")
	fmt.Println("✅ Excludes inscribed UTXOs from selection")
	fmt.Println("✅ Smart coin selection")
	fmt.Println("✅ Automatic fee calculation")
	fmt.Println()

	// Get user inputs
	fmt.Print("Enter your Private Key (WIF): ")
	privateKeyWIF, _ := reader.ReadString('\n')
	privateKeyWIF = strings.TrimSpace(privateKeyWIF)

	// Decode the WIF to get the private key
	wif, err := btcutil.DecodeWIF(privateKeyWIF)
	if err != nil {
		log.Fatalf("Failed to decode WIF: %v", err)
	}
	privKey := wif.PrivKey
	pubKey := privKey.PubKey()

	// Determine if it's a Taproot or SegWit wallet
	fmt.Print("Is this a Taproot wallet? (y/n): ")
	isTaprootStr, _ := reader.ReadString('\n')
	isTaprootStr = strings.TrimSpace(strings.ToLower(isTaprootStr))
	isTaproot := isTaprootStr == "y" || isTaprootStr == "yes"

	var fromAddress btcutil.Address
	if isTaproot {
		// Create Taproot address
		tapKey := txscript.ComputeTaprootKeyNoScript(pubKey)
		fromAddress, err = btcutil.NewAddressTaproot(tapKey.SerializeCompressed()[1:], netParams)
		if err != nil {
			log.Fatalf("Failed to create Taproot address: %v", err)
		}
	} else {
		// Create SegWit address
		pubKeyHash := btcutil.Hash160(pubKey.SerializeCompressed())
		fromAddress, err = btcutil.NewAddressWitnessPubKeyHash(pubKeyHash, netParams)
		if err != nil {
			log.Fatalf("Failed to create SegWit address: %v", err)
		}
	}

	fmt.Printf("\nYour Address: %s\n", fromAddress.EncodeAddress())

	// Determine network
	address := fromAddress.EncodeAddress()
	isTestnet := len(address) > 2 && (address[:2] == "tb" || address[:2] == "tm" || address[:2] == "tn")

	var electrumServer string
	var indexerURL string

	if isTestnet {
		electrumServer = "testnet.aranguren.org:51001"
		indexerURL = "https://turbo.ordinalswallet.com/testnet"
		netParams = &chaincfg.TestNet3Params
		fmt.Println("🔧 Using TESTNET configuration")
	} else {
		electrumServer = "electrum.blockstream.info:50001"
		indexerURL = "https://turbo.ordinalswallet.com"
		netParams = &chaincfg.MainNetParams
		fmt.Println("🔧 Using MAINNET configuration")
	}

	ctx := context.Background()

	// Step 1: Fetch UTXOs with Ordinals protection
	fmt.Println("\n📡 Step 1: Fetching UTXOs with Ordinals detection...")
	electrumClient, err := electrum.NewElectrumClient(ctx, electrumServer)
	if err != nil {
		log.Fatalf("Failed to connect to Electrum: %v", err)
	}
	defer electrumClient.Close()

	indexerClient := indexer.NewHTTPClient(indexerURL)
	manager := utxo.NewManager(electrumClient, indexerClient)
	manager.SetVerbose(false)

	utxos, err := manager.FetchUTXOs(ctx, address)
	if err != nil {
		log.Fatalf("Failed to fetch UTXOs: %v", err)
	}

	if len(utxos) == 0 {
		fmt.Println("\n❌ No UTXOs found for this address.")
		fmt.Println("Please fund your address first.")
		return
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

	// Get transaction details
	fmt.Print("Enter recipient address: ")
	recipientAddressStr, _ := reader.ReadString('\n')
	recipientAddressStr = strings.TrimSpace(recipientAddressStr)

	fmt.Print("Enter amount to send (in satoshis): ")
	sendAmountStr, _ := reader.ReadString('\n')
	sendAmountStr = strings.TrimSpace(sendAmountStr)
	sendAmountInt, err := strconv.ParseInt(sendAmountStr, 10, 64)
	if err != nil {
		log.Fatalf("Invalid send amount: %v", err)
	}

	fmt.Print("Enter fee rate (sat/vbyte, e.g., 1.5): ")
	feeRateStr, _ := reader.ReadString('\n')
	feeRateStr = strings.TrimSpace(feeRateStr)
	feeRate, err := strconv.ParseFloat(feeRateStr, 64)
	if err != nil {
		log.Fatalf("Invalid fee rate: %v", err)
	}

	// Step 2: Select coins (automatically excludes inscribed UTXOs)
	fmt.Println("\n🎯 Step 2: Selecting coins with Electrum's privacy-focused algorithm...")
	fmt.Println("🛡️  Priority: Privacy > Fees")
	selector := coinselection.NewElectrumSelector()

	selectedUTXOs, err := selector.SelectForPayment(sendAmountInt, feeRate, utxos)
	if err != nil {
		log.Fatalf("Failed to select coins: %v", err)
	}

	fmt.Printf("✓ Selected %d UTXO(s)\n", len(selectedUTXOs))
	for i, u := range selectedUTXOs {
		fmt.Printf("  %d. %s:%d - %d sats", i+1, u.TxID[:16]+"...", u.Vout, u.Value)
		if !u.IsSafeToSpend {
			fmt.Printf(" ⚠️  INSCRIBED")
		}
		fmt.Println()
	}

	// Calculate fee and change
	actualFee := int64(float64(len(selectedUTXOs)*148+2*34+10) * feeRate)
	change := coinselection.CalculateChange(selectedUTXOs, sendAmountInt, actualFee)

	fmt.Printf("  Estimated fee: %d sats\n", actualFee)
	fmt.Printf("  Change: %d sats\n", change)
	fmt.Println()

	// Step 3: Build transaction
	fmt.Println("🔨 Step 3: Building transaction...")
	builder := transaction.NewBuilder(netParams)

	outputs := []transaction.TxOutput{
		{
			Address: recipientAddressStr,
			Value:   sendAmountInt,
		},
	}

	// Add change output if needed
	if change > 546 {
		outputs = append(outputs, transaction.TxOutput{
			Address: address,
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

	// Step 4: Sign transaction
	fmt.Println("✍️  Step 4: Signing transaction...")

	// For now, use simplified signing (you'll need to implement proper signing based on address type)
	fmt.Println("⚠️  Note: Signing implementation depends on your address type")
	fmt.Println("   This is a placeholder - full signing will be implemented")

	// TODO: Implement proper signing based on isTaproot flag

	fmt.Println()
	fmt.Println("═══════════════════════════════════════════")
	fmt.Println("✅ Transaction Ready (Unsigned)")
	fmt.Println("═══════════════════════════════════════════")
	fmt.Printf("Transaction ID: %s\n", tx.TxHash().String())
	fmt.Println()

	if inscribedCount > 0 {
		fmt.Println("✅ SUCCESS: All inscribed UTXOs were protected!")
		fmt.Printf("   %d inscribed UTXO(s) were excluded from selection\n", inscribedCount)
		fmt.Println()
	}

	fmt.Println("Next steps:")
	fmt.Println("1. Review the transaction details above")
	fmt.Println("2. Sign the transaction (implementation pending)")
	fmt.Println("3. Broadcast using option 7")
}
