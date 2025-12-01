# 🏗️ UTXO Management Module Requirements and Logic (Golang Blueprint)

This document outlines the specifications for building a modern Bitcoin wallet's UTXO management module, integrating the features of Sparrow's granular control and UniSat/Xverse's Ordinals inscription awareness.

## 1. 🎯 Module Goals and Core Capabilities

| Goal | Description | Project Feature Alignment |
|------|-------------|---------------------------|
| High Transparency | Provides a detailed list of all UTXOs, including transaction ID, amount, and confirmations. | Sparrow |
| Inscription Isolation | Must be able to clearly distinguish between UTXOs carrying Ordinals/BRC-20 inscriptions and standard BTC UTXOs. | UniSat / Xverse |
| Coin Control | Allows the user to manually select, mark, or freeze UTXOs to maximize privacy and prevent accidental spending. | Sparrow |
| Transaction Construction | Must be able to use selected UTXOs to build and sign transactions (e.g., via PSBT). | All Projects |

## 2. 🛠️ Technical Requirements and Dependencies

| Type | Dependency | Purpose |
|------|------------|---------|
| Golang Libraries | github.com/btcsuite/btcd/... | Transaction construction, script handling, address encoding/decoding. |
| Networking | net/http, encoding/json | Essential for connecting to external APIs to fetch UTXO lists. |
| External Service | Ordinals Indexer API | Mandatory. Used to fetch UTXO data and the crucial Inscription metadata attached to each output. |

## 3. 💾 UTXO Data Model (Golang Struct)

The Go struct for a UTXO must be extended to include inscription metadata and internal management flags.

```go
type Inscription struct {
    ID     string `json:"inscription_id"`
    Offset uint64 `json:"offset"` // Position of the inscription within the UTXO
}

type UTXO struct {
    // Core Transaction Data (Provided by API)
    TxID          string `json:"txid"`
    Vout          uint32 `json:"vout"`
    Value         int64  `json:"value"` // In satoshis
    Address       string `json:"address"`
    ScriptPubkey  []byte // For signing

    // Inscription Data (Provided by Indexer)
    Inscriptions []Inscription `json:"inscriptions"`

    // Internal Wallet Management Fields (Mimicking Sparrow Control)
    IsSafeToSpend bool // Core Flag: true = OK for standard payments
    IsFrozen      bool // Mimics Sparrow: User-locked, prevents auto-selection
}
```

## 4. 🧠 Core Logic Flow and Implementation

### Step 1: Fetching Address UTXOs

Implement a Go function that queries the external Ordinals Indexer API and initializes the safety flags.

1. **API Request**: Use net/http to request the UTXO list from the Indexer.
2. **Data Parsing**: Parse the JSON response into the []UTXO slice.
3. **Inscription Isolation Logic**: Initialize the IsSafeToSpend flag:
   - Iterate through all fetched UTXOs.
   - If len(UTXO.Inscriptions) > 0, set UTXO.IsSafeToSpend = false. (This UTXO carries an inscription and must be protected.)
   - Otherwise, set UTXO.IsSafeToSpend = true.
4. **Load Local State**: Load the persisted user state (database/config) to set the IsFrozen flag for any manually locked coins.

### Step 2: Coin Selection Strategy

Implement a core function, such as SelectCoins(targetAmount int64, feeRate float64), based on the payment type.

#### A. Normal BTC Payment

**Goal**: Spend the target amount and fees while protecting inscribed UTXOs.

1. **Filter UTXOs**: Only use UTXOs where IsSafeToSpend = true AND IsFrozen = false as potential inputs.
2. **Apply Algorithm**: Apply the desired coin selection algorithm (e.g., smallest-first, largest-first, or an optimized strategy) on the filtered list to meet the total required amount (Value + Fee).
3. **Construct Tx**: Build the transaction using the selected inputs.

#### B. Inscription Transfer (Moving an Ordinal)

**Goal**: Spend one specific inscribed UTXO and transfer it to a new address.

1. **Select Core Input**: Force-select the specific inscribed UTXO to be moved.
2. **Supplement Fees**: Check if the value of the inscribed UTXO is sufficient for the Postage (the value required for the inscription) and the network fees. If not, select additional IsSafeToSpend = true UTXOs as supplementary inputs to cover the deficit.
3. **Construct Outputs**:
   - **Inscription Output**: Create an output that sends the inscription UTXO's full value to the new receiver's address.
   - **Change Output**: If supplementary UTXOs were used, create a change output to return the remaining standard BTC to a self-owned change address.

### Step 3: Transaction Construction and Signing

1. **Construction**: Use the selected UTXOs to create wire.TxIn objects and build the new transaction structure (wire.MsgTx).
2. **Signing**: Use btcsuite/btcd/txscript along with the user's private keys (or via a PSBT flow for hardware wallets) to sign each input.
3. **Broadcast**: Serialize the signed transaction for broadcasting to the Bitcoin network.
