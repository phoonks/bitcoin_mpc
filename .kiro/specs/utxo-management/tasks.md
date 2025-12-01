# Implementation Plan

- [x] 1. Set up project structure and core data models
  - Create Go module with proper directory structure (internal/utxo, internal/storage, internal/electrum, internal/indexer)
  - Define Inscription and UTXO structs with JSON tags and helper methods
  - Create error types and constants for the module
  - _Requirements: 1.3, 2.1, 2.4_

- [ ] 2. Implement Electrum client integration
  - [x] 2.1 Create Electrum client wrapper using go-electrum library
    - Initialize Electrum client with server connection
    - Implement address to scripthash conversion function
    - Create method to query listunspent for a scripthash
    - Handle connection errors and implement retry logic
    - _Requirements: 1.1, 1.2_
  
  - [ ] 2.2 Implement UTXO parsing from Electrum responses
    - Parse Electrum listunspent response into UTXO structs
    - Extract txid, vout, value, and height from response
    - Handle edge cases (empty results, malformed data)
    - _Requirements: 1.2, 1.3_

- [ ] 3. Implement Ordinals Indexer API client
  - [x] 3.1 Create HTTP client for Ordinals Indexer API
    - Implement HTTP GET request with proper headers
    - Add timeout and retry logic with exponential backoff
    - Handle rate limiting and API errors
    - _Requirements: 2.1, 2.2_
  
  - [x] 3.2 Implement inscription metadata fetching
    - Query indexer API for inscription data by UTXO
    - Parse JSON response into Inscription structs
    - Handle cases where no inscriptions exist
    - _Requirements: 2.1, 2.3, 2.4_

- [ ] 4. Implement UTXO Manager core functionality
  - [x] 4.1 Create UTXOManager struct and interface implementation
    - Implement FetchUTXOs method combining Electrum and Indexer data
    - Implement GetUTXOs and GetUTXO methods for querying stored UTXOs
    - Add in-memory caching with mutex for thread safety
    - _Requirements: 1.1, 1.2, 1.3, 1.5_
  
  - [x] 4.2 Implement inscription isolation logic
    - Add logic to set IsSafeToSpend flag based on inscription presence
    - Implement HasInscriptions helper method on UTXO struct
    - Ensure all fetched UTXOs are properly evaluated
    - _Requirements: 2.2, 2.3, 2.5_
  
  - [ ] 4.3 Implement freeze/unfreeze functionality
    - Create FreezeUTXO method to set IsFrozen flag
    - Create UnfreezeUTXO method to clear IsFrozen flag
    - Persist frozen state changes to storage
    - _Requirements: 3.1, 3.2, 3.5_
  
  - [ ] 4.4 Implement UTXO refresh functionality
    - Create RefreshUTXOs method to update data from Electrum
    - Handle cache invalidation and update
    - Preserve user-set frozen states during refresh
    - _Requirements: 1.1, 3.4_

- [ ] 5. Implement storage layer with BoltDB
  - [ ] 5.1 Create Storage interface and BoltDB implementation
    - Initialize BoltDB database with proper buckets
    - Implement SaveUTXO and SaveUTXOs methods
    - Implement LoadUTXOs and LoadUTXO methods
    - Implement DeleteUTXO method for spent UTXOs
    - _Requirements: 8.1, 8.2, 8.3_
  
  - [ ] 5.2 Implement state persistence and loading
    - Serialize UTXO structs to JSON for storage
    - Deserialize JSON back to UTXO structs on load
    - Handle storage errors gracefully
    - Implement atomic writes to prevent corruption
    - _Requirements: 8.1, 8.2, 8.4, 8.5_

- [ ] 6. Implement Coin Selection Engine
  - [ ] 6.1 Create CoinSelector interface and basic implementation
    - Define SelectionStrategy enum (SmallestFirst, LargestFirst, BranchAndBound)
    - Implement UTXO filtering logic (IsSafeToSpend && !IsFrozen)
    - Create helper functions for sorting UTXOs by value
    - _Requirements: 4.1, 4.2, 4.3_
  
  - [ ] 6.2 Implement SelectForPayment method
    - Filter UTXOs to only safe and unfrozen ones
    - Calculate total required amount including fees
    - Apply selection algorithm to accumulate sufficient UTXOs
    - Return error if insufficient funds available
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5_
  
  - [ ] 6.3 Implement SelectForInscriptionTransfer method
    - Accept inscribed UTXO as primary input
    - Calculate fee requirements for the transfer
    - Select supplementary safe UTXOs if needed for fees
    - Return selected UTXOs with inscribed UTXO first
    - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5_
  
  - [ ] 6.4 Implement fee estimation logic
    - Calculate transaction size based on input/output counts
    - Compute fee using size and fee rate
    - Add fee to target amount for coin selection
    - _Requirements: 4.4, 5.2_

- [ ] 7. Implement Transaction Builder
  - [ ] 7.1 Create TransactionBuilder interface and implementation
    - Implement BuildTransaction method to create wire.MsgTx
    - Create transaction inputs from selected UTXOs
    - Create transaction outputs from TxOutput structs
    - Set proper transaction version and locktime
    - _Requirements: 6.1, 6.2, 6.3, 6.4_
  
  - [ ] 7.2 Implement transaction signing functionality
    - Implement SignTransaction method using btcd txscript
    - Determine script type for each input (P2PKH, P2WPKH, etc.)
    - Create signature hash and sign with private key
    - Build witness or script signature for each input
    - Validate all signatures after signing
    - _Requirements: 7.1, 7.3, 7.4, 7.5_
  
  - [ ] 7.3 Implement PSBT support for hardware wallets
    - Implement BuildPSBT method to create psbt.Packet
    - Add input metadata (previous output, script pubkey)
    - Add output metadata for PSBT
    - Return PSBT ready for external signing
    - _Requirements: 7.2, 7.3_
  
  - [ ] 7.4 Implement transaction serialization
    - Implement SerializeTransaction method
    - Convert wire.MsgTx to byte array
    - Handle serialization errors
    - _Requirements: 7.4_

- [ ] 8. Implement error handling and logging
  - Create custom error types for all failure scenarios
  - Add structured logging throughout the module (using logrus or zap)
  - Implement proper error wrapping with context
  - Add debug logging for coin selection and transaction building
  - _Requirements: All requirements (cross-cutting concern)_

- [x] 9. Create example application
  - Build a simple CLI tool demonstrating UTXO management
  - Show fetching UTXOs for an address
  - Demonstrate freezing/unfreezing UTXOs
  - Show coin selection for a payment
  - Demonstrate building and signing a transaction
  - _Requirements: All requirements (integration demonstration)_

- [ ]* 10. Write comprehensive tests
  - [ ]* 10.1 Write unit tests for Electrum client
    - Mock Electrum server responses
    - Test scripthash conversion
    - Test UTXO parsing from responses
    - Test error handling and retries
    - _Requirements: 1.1, 1.2_
  
  - [ ]* 10.2 Write unit tests for Ordinals Indexer client
    - Mock HTTP responses from indexer API
    - Test inscription data parsing
    - Test retry logic and error handling
    - _Requirements: 2.1, 2.2_
  
  - [ ]* 10.3 Write unit tests for UTXO Manager
    - Test FetchUTXOs with mocked clients
    - Test inscription isolation logic
    - Test freeze/unfreeze operations
    - Test cache behavior
    - _Requirements: 1.1, 1.2, 1.3, 1.5, 2.2, 2.3, 2.5, 3.1, 3.2, 3.5_
  
  - [ ]* 10.4 Write unit tests for Storage layer
    - Test CRUD operations with BoltDB
    - Test concurrent access scenarios
    - Test data integrity and serialization
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5_
  
  - [ ]* 10.5 Write unit tests for Coin Selection Engine
    - Test filtering logic with various UTXO states
    - Test different selection strategies
    - Test edge cases (exact amount, insufficient funds)
    - Test inscription transfer selection
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 5.1, 5.2, 5.3, 5.4, 5.5_
  
  - [ ]* 10.6 Write unit tests for Transaction Builder
    - Test transaction construction with various inputs/outputs
    - Test signing with different script types
    - Test PSBT creation
    - Test serialization
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 7.1, 7.2, 7.3, 7.4, 7.5_
  
  - [ ]* 10.7 Write integration tests
    - Test end-to-end flow: fetch → select → build → sign
    - Test with recorded API fixtures
    - Test error scenarios and recovery
    - _Requirements: All requirements_
