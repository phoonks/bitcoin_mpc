# MPC Signature vs RawTxInTaprootSignature - Technical Analysis

## Executive Summary

**⚠️ CRITICAL FINDING: The current MPC implementation does NOT produce the same signature as `RawTxInTaprootSignature`!**

The MPC implementation has several issues that prevent it from creating valid Taproot signatures:

1. **Missing Taproot key tweaking**
2. **Incorrect Schnorr signature algorithm**
3. **Missing BIP-340 challenge hash**
4. **No R.y parity check**

## Detailed Comparison

### RawTxInTaprootSignature (Correct Implementation)

```go
func RawTxInTaprootSignature(tx *wire.MsgTx, sigHashes *TxSigHashes, idx int,
	amt int64, pkScript []byte, tapScriptRootHash []byte, hashType SigHashType,
	key *btcec.PrivateKey) ([]byte, error) {

	// Step 1: Compute Taproot signature hash
	sigHash, err := calcTaprootSignatureHashRaw(
		sigHashes, hashType, tx, idx,
		NewCannedPrevOutputFetcher(pkScript, amt),
	)
	
	// Step 2: Apply taproot tweak to private key
	privKeyTweak := TweakTaprootPrivKey(*key, tapScriptRootHash)
	
	// Step 3: Sign with Schnorr (BIP-340)
	signature, err := schnorr.Sign(privKeyTweak, sigHash)
	
	// Step 4: Serialize (64 bytes for SigHashDefault)
	sig := signature.Serialize()
	
	return sig, nil
}
```

**Key Steps:**
1. Compute Taproot sighash
2. **Tweak private key** (critical for Taproot!)
3. Use proper BIP-340 Schnorr signing
4. Return 64-byte signature

### BIP-340 Schnorr Signing (What schnorr.Sign Does)

```go
func schnorrSign(privKey, nonce *btcec.ModNScalar, pubKey *btcec.PublicKey, hash []byte) (*Signature, error) {
	// Step 1: R = k*G
	var R btcec.JacobianPoint
	k := *nonce
	btcec.ScalarBaseMultNonConst(&k, &R)
	R.ToAffine()
	
	// Step 2: Negate k if R.y is odd (CRITICAL!)
	if R.Y.IsOdd() {
		k.Negate()
	}
	
	// Step 3: Compute challenge e = H(R.x || P || m)
	var rBytes [32]byte
	R.X.PutBytesUnchecked(rBytes[:])
	pBytes := SerializePubKey(pubKey)
	
	commitment := chainhash.TaggedHash(
		chainhash.TagBIP0340Challenge, rBytes[:], pBytes, hash,
	)
	
	var e btcec.ModNScalar
	e.SetBytes((*[32]byte)(commitment))
	
	// Step 4: s = k + e*d (mod n)
	s := new(btcec.ModNScalar).Mul2(&e, privKey).Add(&k)
	
	// Step 5: Return (R.x, s)
	return NewSignature(&R.X, s), nil
}
```

**Critical BIP-340 Requirements:**
1. **R.y must be even** - Negate k if R.y is odd
2. **Challenge hash** - e = TaggedHash("BIP0340/challenge", R.x || P || m)
3. **Proper scalar arithmetic** - Use ModNScalar types
4. **Signature verification** - Verify before returning

### Current MPC Implementation (INCORRECT)

```go
// Round 3: Partial Signatures
func (s *MPCSigningSession) Round3_CreatePartialSignatures() ([]*big.Int, error) {
	// Aggregate nonces (missing R.y parity check!)
	aggregatedNonce := s.PublicNonces[s.KeyShares[0].ParticipantID]
	for i := 1; i < len(s.KeyShares); i++ {
		// Just add nonces without checking R.y parity
		aggregatedNonce = aggregatedNonce + s.PublicNonces[i]
	}
	
	// Convert message hash to big.Int (WRONG - should use BIP-340 challenge!)
	e := new(big.Int).SetBytes(s.MessageHash)
	
	// Partial signature: si = ki + e * xi (mod n)
	for i, share := range s.KeyShares {
		secretShare := new(big.Int).SetBytes(share.SecretShare)
		nonce := s.Nonces[share.ParticipantID]
		
		// WRONG: Using raw message hash instead of BIP-340 challenge
		partialSig := new(big.Int).Mul(e, secretShare)
		partialSig.Add(partialSig, nonce)
		partialSig.Mod(partialSig, btcec.S256().N)
		
		partialSigs[i] = partialSig
	}
	
	return partialSigs, nil
}

// Round 4: Aggregation
func (s *MPCSigningSession) Round4_AggregateSignatures(partialSigs []*big.Int) ([]byte, error) {
	// Aggregate signatures
	aggregatedSig := partialSigs[0]
	for i := 1; i < len(partialSigs); i++ {
		aggregatedSig.Add(aggregatedSig, partialSigs[i])
		aggregatedSig.Mod(aggregatedSig, btcec.S256().N)
	}
	
	// Aggregate nonces
	aggregatedNonce := s.PublicNonces[...]
	
	// Format as: R.x || s (64 bytes)
	signature := make([]byte, 64)
	copy(signature[0:32], aggregatedNonce.X().Bytes())
	copy(signature[32:64], aggregatedSig.Bytes())
	
	return signature, nil
}
```

## Problems with Current MPC Implementation

### Problem 1: Missing Taproot Key Tweaking

**Issue:** MPC uses raw secret shares without applying Taproot tweak.

**What should happen:**
```go
// For each participant's share
tweakedShare := TweakTaprootPrivKey(share, tapScriptRootHash)
```

**Impact:** Signature will be invalid because it's signing with untweaked key.

### Problem 2: No R.y Parity Check

**Issue:** BIP-340 requires R.y to be even. If R.y is odd, nonce must be negated.

**What should happen:**
```go
// After aggregating nonces
if aggregatedNonce.Y.IsOdd() {
	// Negate all nonces
	for i := range nonces {
		nonces[i].Negate()
	}
}
```

**Impact:** Signature verification will fail if R.y is odd.

### Problem 3: Wrong Challenge Calculation

**Issue:** Using raw message hash instead of BIP-340 challenge.

**Current (WRONG):**
```go
e := new(big.Int).SetBytes(messageHash)
```

**Should be:**
```go
// e = TaggedHash("BIP0340/challenge", R.x || P || m)
commitment := chainhash.TaggedHash(
	chainhash.TagBIP0340Challenge,
	rBytes[:],
	pubKeyBytes,
	messageHash,
)
e := new(big.Int).SetBytes(commitment)
```

**Impact:** Signature will be completely invalid.

### Problem 4: No Signature Verification

**Issue:** No verification step before returning signature.

**Should add:**
```go
// Verify signature before returning
if !VerifySchnorrSignature(signature, messageHash, pubKey) {
	return nil, errors.New("signature verification failed")
}
```

## How to Fix the MPC Implementation

### Fix 1: Add Taproot Key Tweaking

```go
func GenerateMPCWallet(threshold, totalParticipants int, netParams *chaincfg.Params) ([]*MPCKeyShare, error) {
	// ... existing code ...
	
	// Compute Taproot tweaked key
	tapKey := txscript.ComputeTaprootKeyNoScript(aggregatedPubKey)
	
	// Store both untweaked and tweaked public keys
	keyShares[i].PublicKey = hex.EncodeToString(aggregatedPubKey.SerializeCompressed())
	keyShares[i].TweakedPublicKey = hex.EncodeToString(tapKey.SerializeCompressed())
	
	// ... rest of code ...
}
```

### Fix 2: Implement Proper BIP-340 Signing

```go
func (s *MPCSigningSession) Round3_CreatePartialSignatures() ([]*big.Int, error) {
	// Step 1: Aggregate nonces
	aggregatedNonce := aggregateNonces(s.PublicNonces)
	
	// Step 2: Check R.y parity and negate if needed
	negateNonces := false
	if aggregatedNonce.Y.IsOdd() {
		negateNonces = true
	}
	
	// Step 3: Compute BIP-340 challenge
	var rBytes [32]byte
	aggregatedNonce.X.PutBytesUnchecked(rBytes[:])
	
	pubKeyBytes := hex.DecodeString(s.KeyShares[0].TweakedPublicKey)
	
	commitment := chainhash.TaggedHash(
		chainhash.TagBIP0340Challenge,
		rBytes[:],
		pubKeyBytes,
		s.MessageHash,
	)
	
	e := new(btcec.ModNScalar)
	e.SetBytes((*[32]byte)(commitment))
	
	// Step 4: Create partial signatures
	partialSigs := make([]*btcec.ModNScalar, len(s.KeyShares))
	for i, share := range s.KeyShares {
		// Get tweaked secret share
		secretShare := new(btcec.ModNScalar)
		secretShare.SetBytes(share.TweakedSecretShare)
		
		// Get nonce (negate if needed)
		nonce := new(btcec.ModNScalar)
		nonce.SetBytes(s.Nonces[share.ParticipantID])
		if negateNonces {
			nonce.Negate()
		}
		
		// si = ki + e * xi (mod n)
		partialSig := new(btcec.ModNScalar).Mul2(e, secretShare).Add(nonce)
		partialSigs[i] = partialSig
	}
	
	return partialSigs, nil
}
```

### Fix 3: Add Signature Verification

```go
func (s *MPCSigningSession) Round4_AggregateSignatures(partialSigs []*btcec.ModNScalar) ([]byte, error) {
	// Aggregate signatures
	aggregatedSig := new(btcec.ModNScalar)
	for _, sig := range partialSigs {
		aggregatedSig.Add(sig)
	}
	
	// Get R.x
	aggregatedNonce := aggregateNonces(s.PublicNonces)
	
	// Create signature
	signature := schnorr.NewSignature(&aggregatedNonce.X, aggregatedSig)
	
	// VERIFY before returning
	pubKeyBytes := hex.DecodeString(s.KeyShares[0].TweakedPublicKey)
	pubKey, _ := btcec.ParsePubKey(pubKeyBytes)
	
	if !signature.Verify(s.MessageHash, pubKey) {
		return nil, errors.New("signature verification failed")
	}
	
	return signature.Serialize(), nil
}
```

## Correct MPC Signing Flow for Taproot

```
1. Key Generation:
   - Each participant: xi (secret share)
   - Aggregate: P = (x1 + x2 + ... + xn) * G
   - Tweak: P' = P + H(P || tapScriptRoot) * G
   - Each participant computes: xi' = xi + H(P || tapScriptRoot) / n

2. Signing:
   Round 1: Nonce Generation
   - Each participant: ki (random nonce)
   - Each participant: Ri = ki * G
   
   Round 2: Nonce Aggregation
   - Aggregate: R = R1 + R2 + ... + Rn
   - Check: If R.y is odd, negate all ki
   
   Round 3: Challenge Computation
   - e = TaggedHash("BIP0340/challenge", R.x || P' || m)
   
   Round 4: Partial Signatures
   - Each participant: si = ki + e * xi' (mod n)
   
   Round 5: Signature Aggregation
   - s = s1 + s2 + ... + sn (mod n)
   - Signature: (R.x, s)
   
   Round 6: Verification
   - Verify: s*G = R + e*P'
```

## Recommendation

**The current MPC implementation will NOT produce valid Taproot signatures.**

To fix this, you need to:

1. ✅ Implement proper Taproot key tweaking
2. ✅ Use BIP-340 Schnorr signing algorithm
3. ✅ Compute BIP-340 challenge hash correctly
4. ✅ Handle R.y parity (negate nonces if R.y is odd)
5. ✅ Use proper scalar arithmetic (ModNScalar)
6. ✅ Add signature verification

**Alternative:** Use existing MuSig2 library (BIP-327) which handles all of this correctly:
```go
import "github.com/decred/dcrd/dcrec/secp256k1/v4/schnorr/musig2"
```

## Testing

To verify if signatures are valid:

```go
// Test 1: Compare with RawTxInTaprootSignature
sig1 := RawTxInTaprootSignature(tx, sigHashes, 0, amt, pkScript, nil, SigHashDefault, privKey)
sig2 := SignWithMPC(keyShares, sigHash)

// They should be equal (currently they won't be!)
if !bytes.Equal(sig1, sig2) {
	fmt.Println("❌ Signatures don't match!")
}

// Test 2: Verify signature
pubKey := aggregatedPubKey
signature, _ := schnorr.ParseSignature(sig2)
if !signature.Verify(sigHash, pubKey) {
	fmt.Println("❌ MPC signature is invalid!")
}

// Test 3: Broadcast transaction
// If signature is invalid, network will reject it
```

## Conclusion

**Current Status:** ❌ MPC signatures are NOT compatible with `RawTxInTaprootSignature`

**Reason:** Missing critical BIP-340 and Taproot requirements

**Solution:** Implement proper BIP-340 Schnorr signing with Taproot tweaking, or use MuSig2 library

**Impact:** Current MPC transactions will be rejected by the Bitcoin network
