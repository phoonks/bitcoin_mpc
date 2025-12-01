# Requirements Document

## Introduction

This document specifies the requirements for a Bitcoin wallet UTXO (Unspent Transaction Output) management module implemented in Golang. The system integrates granular coin control features similar to Sparrow wallet with Ordinals inscription awareness found in UniSat and Xverse wallets. The module enables users to view, manage, and selectively spend UTXOs while protecting valuable inscriptions from accidental spending.

## Glossary

- **UTXO_Manager**: The Golang module responsible for fetching, storing, and managing unspent transaction outputs
- **Inscription**: Digital artifacts (Ordinals/BRC-20 tokens) embedded within specific satoshis in a UTXO
- **Ordinals_Indexer**: External API service that provides UTXO data with inscription metadata
- **Coin_Selection_Engine**: Component that selects appropriate UTXOs for transaction construction
- **Transaction_Builder**: Component that constructs and signs Bitcoin transactions using selected UTXOs
- **Safe_UTXO**: A UTXO that does not contain inscriptions and is available for standard payments
- **Inscribed_UTXO**: A UTXO that contains one or more inscriptions and requires special handling
- **Frozen_UTXO**: A UTXO manually locked by the user to prevent automatic selection

## Requirements

### Requirement 1: UTXO Data Retrieval and Storage

**User Story:** As a wallet user, I want the system to fetch and store all my UTXOs with complete transaction details, so that I have full visibility of my available funds.

#### Acceptance Criteria

1. WHEN the UTXO_Manager receives an address query request, THE UTXO_Manager SHALL retrieve all UTXOs for that address from the Ordinals_Indexer via HTTP API
2. WHEN the UTXO_Manager receives UTXO data from the Ordinals_Indexer, THE UTXO_Manager SHALL parse the JSON response into UTXO data structures containing transaction ID, output index, value in satoshis, address, and script pubkey
3. WHEN the UTXO_Manager stores a UTXO, THE UTXO_Manager SHALL include the transaction ID, output index, value, address, script pubkey, and inscription metadata
4. IF the Ordinals_Indexer API request fails, THEN THE UTXO_Manager SHALL return an error indicating the failure reason
5. WHEN the UTXO_Manager successfully retrieves UTXOs, THE UTXO_Manager SHALL return a list of all UTXOs with their complete metadata

### Requirement 2: Inscription Detection and Isolation

**User Story:** As a wallet user holding Ordinals inscriptions, I want the system to automatically identify which UTXOs contain inscriptions, so that I don't accidentally spend valuable digital artifacts.

#### Acceptance Criteria

1. WHEN the UTXO_Manager processes a UTXO with inscription data, THE UTXO_Manager SHALL store the inscription ID and offset for each inscription
2. WHEN the UTXO_Manager evaluates a UTXO containing one or more inscriptions, THE UTXO_Manager SHALL set the IsSafeToSpend flag to false
3. WHEN the UTXO_Manager evaluates a UTXO containing zero inscriptions, THE UTXO_Manager SHALL set the IsSafeToSpend flag to true
4. THE UTXO_Manager SHALL maintain a list of all inscriptions associated with each UTXO
5. WHEN a user queries UTXO details, THE UTXO_Manager SHALL provide clear indication of whether the UTXO contains inscriptions

### Requirement 3: Manual Coin Control

**User Story:** As a privacy-conscious wallet user, I want to manually freeze or unfreeze specific UTXOs, so that I can control which coins are used in transactions for privacy or organizational purposes.

#### Acceptance Criteria

1. WHEN a user requests to freeze a UTXO, THE UTXO_Manager SHALL set the IsFrozen flag to true for that UTXO
2. WHEN a user requests to unfreeze a UTXO, THE UTXO_Manager SHALL set the IsFrozen flag to false for that UTXO
3. THE UTXO_Manager SHALL persist the frozen state of UTXOs across application restarts
4. WHEN the UTXO_Manager loads persisted state, THE UTXO_Manager SHALL restore the IsFrozen flag for each UTXO
5. WHEN a user queries UTXO status, THE UTXO_Manager SHALL indicate whether each UTXO is frozen

### Requirement 4: Coin Selection for Standard Bitcoin Payments

**User Story:** As a wallet user making a standard Bitcoin payment, I want the system to automatically select appropriate UTXOs while protecting my inscriptions, so that I can send payments without risking valuable assets.

#### Acceptance Criteria

1. WHEN the Coin_Selection_Engine receives a payment request with target amount and fee rate, THE Coin_Selection_Engine SHALL filter UTXOs where IsSafeToSpend equals true and IsFrozen equals false
2. WHEN the Coin_Selection_Engine selects UTXOs for a standard payment, THE Coin_Selection_Engine SHALL exclude all UTXOs where IsSafeToSpend equals false
3. WHEN the Coin_Selection_Engine selects UTXOs for a standard payment, THE Coin_Selection_Engine SHALL exclude all UTXOs where IsFrozen equals true
4. WHEN the Coin_Selection_Engine applies a coin selection algorithm, THE Coin_Selection_Engine SHALL select UTXOs from the filtered list that meet or exceed the total required amount including fees
5. IF insufficient safe and unfrozen UTXOs exist to cover the payment amount and fees, THEN THE Coin_Selection_Engine SHALL return an error indicating insufficient funds

### Requirement 5: Coin Selection for Inscription Transfers

**User Story:** As a wallet user transferring an Ordinals inscription, I want the system to safely move the specific inscribed UTXO to a new address while supplementing fees if needed, so that I can transfer digital artifacts without losing them.

#### Acceptance Criteria

1. WHEN the Coin_Selection_Engine receives an inscription transfer request, THE Coin_Selection_Engine SHALL select the specific inscribed UTXO as the primary input
2. WHEN the inscribed UTXO value is insufficient to cover network fees, THE Coin_Selection_Engine SHALL select additional UTXOs where IsSafeToSpend equals true and IsFrozen equals false to supplement the fee deficit
3. WHEN the Coin_Selection_Engine constructs outputs for an inscription transfer, THE Coin_Selection_Engine SHALL create an output sending the inscribed UTXO value to the recipient address
4. WHEN supplementary UTXOs are used for fees, THE Coin_Selection_Engine SHALL create a change output returning excess value to a wallet-controlled address
5. WHEN the inscribed UTXO value is sufficient for both postage and fees, THE Coin_Selection_Engine SHALL use only the inscribed UTXO as input

### Requirement 6: Transaction Construction

**User Story:** As a wallet user, I want the system to construct valid Bitcoin transactions using my selected UTXOs, so that I can broadcast payments to the network.

#### Acceptance Criteria

1. WHEN the Transaction_Builder receives selected UTXOs, THE Transaction_Builder SHALL create transaction inputs using the UTXO transaction ID and output index
2. WHEN the Transaction_Builder constructs a transaction, THE Transaction_Builder SHALL create a wire.MsgTx structure with all inputs and outputs
3. WHEN the Transaction_Builder adds an input, THE Transaction_Builder SHALL include the script pubkey from the corresponding UTXO
4. THE Transaction_Builder SHALL support construction of transactions with multiple inputs and multiple outputs
5. WHEN the Transaction_Builder completes construction, THE Transaction_Builder SHALL return a valid unsigned transaction structure

### Requirement 7: Transaction Signing

**User Story:** As a wallet user, I want the system to sign transactions using my private keys or hardware wallet, so that I can authorize and broadcast payments.

#### Acceptance Criteria

1. WHEN the Transaction_Builder receives an unsigned transaction and private keys, THE Transaction_Builder SHALL sign each input using the btcd txscript library
2. WHERE a hardware wallet is used, THE Transaction_Builder SHALL support PSBT (Partially Signed Bitcoin Transaction) flow for signing
3. WHEN the Transaction_Builder signs all inputs, THE Transaction_Builder SHALL produce a fully signed transaction
4. WHEN the Transaction_Builder completes signing, THE Transaction_Builder SHALL serialize the signed transaction for network broadcast
5. IF signing fails for any input, THEN THE Transaction_Builder SHALL return an error indicating which input failed to sign

### Requirement 8: State Persistence

**User Story:** As a wallet user, I want my UTXO management preferences to persist across sessions, so that my frozen coins and settings are maintained.

#### Acceptance Criteria

1. WHEN a user modifies the IsFrozen flag for any UTXO, THE UTXO_Manager SHALL persist the change to local storage
2. WHEN the UTXO_Manager initializes, THE UTXO_Manager SHALL load all persisted UTXO states from local storage
3. THE UTXO_Manager SHALL maintain consistency between in-memory UTXO state and persisted state
4. WHEN the UTXO_Manager updates UTXO state, THE UTXO_Manager SHALL complete the persistence operation within 1 second
5. IF persistence fails, THEN THE UTXO_Manager SHALL return an error and maintain the previous state
