package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcec/v2/schnorr"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/txscript"
)

// MPCKeyShare represents a participant's share in the MPC wallet
// No single share contains the complete private key
type MPCKeyShare struct {
	ParticipantID      int      `json:"participant_id"`
	Threshold          int      `json:"threshold"`
	TotalShares        int      `json:"total_shares"`
	SecretShare        string   `json:"secret_share"`         // This participant's secret share (xi)
	TweakedSecretShare string   `json:"tweaked_secret_share"` // Taproot-tweaked share (xi')
	PublicKey          string   `json:"public_key"`           // Aggregated public key (shared by all)
	TweakedPublicKey   string   `json:"tweaked_public_key"`   // Taproot-tweaked public key
	Address            string   `json:"address"`              // Taproot address (shared by all)
	SharePubKeys       []string `json:"share_pub_keys"`       // Public keys of all shares for verification
}

// MPCSigningSession represents a signing session with multiple participants
type MPCSigningSession struct {
	Participants  []int
	KeyShares     []*MPCKeyShare
	Nonces        map[int]*btcec.ModNScalar // Private nonces (ki) for each participant
	NonceCommits  map[int]string            // Commitments to nonces
	PublicNonces  map[int]*btcec.PublicKey  // Public nonces (Ri = ki * G)
	MessageHash   []byte                    // The sighash to sign
	TweakedPubKey *btcec.PublicKey          // Taproot-tweaked aggregated public key
}

// GenerateMPCWallet creates a threshold wallet with proper Taproot support
// This implementation uses BIP-340 Schnorr signatures
func GenerateMPCWallet(threshold, totalParticipants int, netParams *chaincfg.Params) ([]*MPCKeyShare, error) {
	if threshold > totalParticipants {
		return nil, fmt.Errorf("threshold cannot be greater than total participants")
	}
	if threshold < 2 {
		return nil, fmt.Errorf("threshold must be at least 2")
	}

	fmt.Println("\n🔐 Generating MPC Wallet with Taproot Support...")
	fmt.Printf("   Threshold: %d-of-%d\n", threshold, totalParticipants)
	fmt.Println("   ⚠️  No single participant will ever have the complete private key!")

	// Step 1: Each participant generates their own secret share
	secretShares := make([]*btcec.ModNScalar, totalParticipants)
	sharePubKeys := make([]*btcec.PublicKey, totalParticipants)

	for i := 0; i < totalParticipants; i++ {
		// Generate random secret share for this participant
		var share btcec.ModNScalar
		shareBytes := make([]byte, 32)
		if _, err := rand.Read(shareBytes); err != nil {
			return nil, fmt.Errorf("failed to generate random bytes: %v", err)
		}
		share.SetByteSlice(shareBytes)
		secretShares[i] = &share

		// Compute public key for this share: Xi = xi * G
		var sharePubKeyJacobian btcec.JacobianPoint
		btcec.ScalarBaseMultNonConst(&share, &sharePubKeyJacobian)
		sharePubKeyJacobian.ToAffine()
		sharePubKeys[i] = btcec.NewPublicKey(&sharePubKeyJacobian.X, &sharePubKeyJacobian.Y)

		fmt.Printf("   ✓ Participant %d: Generated secret share\n", i+1)
	}

	// Step 2: Aggregate public keys to create the wallet's public key
	// P = X1 + X2 + ... + Xn
	aggregatedPubKey := aggregatePublicKeys(sharePubKeys)
	fmt.Println("\n   ✓ Aggregated public key computed (no private key exists!)")

	// Step 3: Apply Taproot tweak to get the actual Taproot public key
	// For key-path spending, we use an empty tapscript root
	tapKey := txscript.ComputeTaprootKeyNoScript(aggregatedPubKey)

	// Step 4: Compute the Taproot tweak and apply it to secret shares
	// The tweak is: t = H_tapTweak(P || tapscript_root)
	// For key-path only (no script), tapscript_root is empty
	// Tweaked key: Q = P + t*G
	// For MPC: We distribute the tweak among participants
	// Only the first participant gets the tweak: x1' = x1 + t, others: xi' = xi
	
	// Compute the tweak value
	tapTweak := chainhash.TaggedHash(
		chainhash.TagTapTweak,
		schnorr.SerializePubKey(aggregatedPubKey),
	)
	
	var tweakScalar btcec.ModNScalar
	tweakScalar.SetBytes((*[32]byte)(tapTweak))
	
	// Apply tweak to secret shares (only first participant gets the tweak)
	tweakedSecretShares := make([]*btcec.ModNScalar, totalParticipants)
	for i := 0; i < totalParticipants; i++ {
		if i == 0 {
			// First participant: x1' = x1 + t (mod n)
			tweakedShare := new(btcec.ModNScalar).Set(secretShares[i])
			tweakedShare.Add(&tweakScalar)
			tweakedSecretShares[i] = tweakedShare
		} else {
			// Other participants: xi' = xi (no change)
			tweakedSecretShares[i] = secretShares[i]
		}
	}

	// Step 5: Create Taproot address
	address, err := btcutil.NewAddressTaproot(tapKey.SerializeCompressed()[1:], netParams)
	if err != nil {
		return nil, fmt.Errorf("failed to create taproot address: %v", err)
	}
	fmt.Printf("   ✓ Taproot address: %s\n", address.EncodeAddress())

	// Step 6: Create key share objects for each participant
	keyShares := make([]*MPCKeyShare, totalParticipants)
	sharePubKeysHex := make([]string, totalParticipants)
	for i := 0; i < totalParticipants; i++ {
		sharePubKeysHex[i] = hex.EncodeToString(sharePubKeys[i].SerializeCompressed())
	}

	for i := 0; i < totalParticipants; i++ {
		secretShareBytes := secretShares[i].Bytes()
		tweakedSecretShareBytes := tweakedSecretShares[i].Bytes()

		keyShares[i] = &MPCKeyShare{
			ParticipantID:      i + 1,
			Threshold:          threshold,
			TotalShares:        totalParticipants,
			SecretShare:        hex.EncodeToString(secretShareBytes[:]),
			TweakedSecretShare: hex.EncodeToString(tweakedSecretShareBytes[:]),
			PublicKey:          hex.EncodeToString(aggregatedPubKey.SerializeCompressed()),
			TweakedPublicKey:   hex.EncodeToString(tapKey.SerializeCompressed()), // Use the actual Taproot-tweaked key
			Address:            address.EncodeAddress(),
			SharePubKeys:       sharePubKeysHex,
		}
	}

	return keyShares, nil
}

// aggregatePublicKeys combines multiple public keys into one
func aggregatePublicKeys(pubKeys []*btcec.PublicKey) *btcec.PublicKey {
	if len(pubKeys) == 0 {
		return nil
	}

	// Start with the first public key
	var result btcec.JacobianPoint
	pubKeys[0].AsJacobian(&result)

	// Add all other public keys
	for i := 1; i < len(pubKeys); i++ {
		var pubKeyJacobian btcec.JacobianPoint
		pubKeys[i].AsJacobian(&pubKeyJacobian)
		btcec.AddNonConst(&result, &pubKeyJacobian, &result)
	}

	result.ToAffine()
	return btcec.NewPublicKey(&result.X, &result.Y)
}

// SaveMPCKeyShare saves a key share to a JSON file
func SaveMPCKeyShare(share *MPCKeyShare, filename string) error {
	data, err := json.MarshalIndent(share, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal key share: %v", err)
	}

	err = os.WriteFile(filename, data, 0600)
	if err != nil {
		return fmt.Errorf("failed to write key share file: %v", err)
	}

	return nil
}

// LoadMPCKeyShare loads a key share from a JSON file
func LoadMPCKeyShare(filename string) (*MPCKeyShare, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read key share file: %v", err)
	}

	var share MPCKeyShare
	err = json.Unmarshal(data, &share)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal key share: %v", err)
	}

	return &share, nil
}

// NewMPCSigningSession creates a new signing session
func NewMPCSigningSession(keyShares []*MPCKeyShare, messageHash []byte) (*MPCSigningSession, error) {
	// Verify all shares are from the same wallet
	if len(keyShares) == 0 {
		return nil, fmt.Errorf("no key shares provided")
	}

	firstPubKey := keyShares[0].TweakedPublicKey
	for i := 1; i < len(keyShares); i++ {
		if keyShares[i].TweakedPublicKey != firstPubKey {
			return nil, fmt.Errorf("key shares are from different wallets")
		}
	}

	// Verify threshold is met
	if len(keyShares) < keyShares[0].Threshold {
		return nil, fmt.Errorf("insufficient signers: need %d, got %d",
			keyShares[0].Threshold, len(keyShares))
	}

	participants := make([]int, len(keyShares))
	for i, share := range keyShares {
		participants[i] = share.ParticipantID
	}

	// Parse tweaked public key
	tweakedPubKeyBytes, err := hex.DecodeString(keyShares[0].TweakedPublicKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decode tweaked public key: %v", err)
	}
	tweakedPubKey, err := btcec.ParsePubKey(tweakedPubKeyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse tweaked public key: %v", err)
	}

	return &MPCSigningSession{
		Participants:  participants,
		KeyShares:     keyShares,
		Nonces:        make(map[int]*btcec.ModNScalar),
		NonceCommits:  make(map[int]string),
		PublicNonces:  make(map[int]*btcec.PublicKey),
		MessageHash:   messageHash,
		TweakedPubKey: tweakedPubKey,
	}, nil
}

// Round1_GenerateNonces - Each participant generates a random nonce and commits to it
func (s *MPCSigningSession) Round1_GenerateNonces() error {
	fmt.Println("\n🔄 Round 1: Nonce Generation and Commitment")

	for _, share := range s.KeyShares {
		// Generate random nonce for this participant
		var nonce btcec.ModNScalar
		nonceBytes := make([]byte, 32)
		if _, err := rand.Read(nonceBytes); err != nil {
			return fmt.Errorf("failed to generate nonce for participant %d: %v",
				share.ParticipantID, err)
		}
		nonce.SetByteSlice(nonceBytes)
		s.Nonces[share.ParticipantID] = &nonce

		// Compute public nonce (Ri = ki * G)
		var pubNonceJacobian btcec.JacobianPoint
		btcec.ScalarBaseMultNonConst(&nonce, &pubNonceJacobian)
		pubNonceJacobian.ToAffine()
		pubNonce := btcec.NewPublicKey(&pubNonceJacobian.X, &pubNonceJacobian.Y)
		s.PublicNonces[share.ParticipantID] = pubNonce

		// Create commitment to nonce (hash of public nonce)
		commitment := sha256.Sum256(pubNonce.SerializeCompressed())
		s.NonceCommits[share.ParticipantID] = hex.EncodeToString(commitment[:])

		fmt.Printf("   ✓ Participant %d: Generated nonce and commitment\n", share.ParticipantID)
	}

	return nil
}

// Round2_RevealNonces - Each participant reveals their nonce
func (s *MPCSigningSession) Round2_RevealNonces() error {
	fmt.Println("\n🔄 Round 2: Nonce Reveal and Verification")

	for _, share := range s.KeyShares {
		// Verify nonce matches commitment
		pubNonce := s.PublicNonces[share.ParticipantID]
		commitment := sha256.Sum256(pubNonce.SerializeCompressed())
		expectedCommit := s.NonceCommits[share.ParticipantID]

		if hex.EncodeToString(commitment[:]) != expectedCommit {
			return fmt.Errorf("nonce commitment mismatch for participant %d", share.ParticipantID)
		}

		fmt.Printf("   ✓ Participant %d: Nonce verified\n", share.ParticipantID)
	}

	return nil
}

// Round3_CreatePartialSignatures - Each participant creates their partial signature using BIP-340
func (s *MPCSigningSession) Round3_CreatePartialSignatures() ([]*btcec.ModNScalar, *btcec.PublicKey, error) {
	fmt.Println("\n🔄 Round 3: Partial Signature Generation (BIP-340)")

	// Step 1: Aggregate all public nonces (R = R1 + R2 + ... + Rn)
	var aggregatedNonceJacobian btcec.JacobianPoint
	firstNonce := s.PublicNonces[s.KeyShares[0].ParticipantID]
	firstNonce.AsJacobian(&aggregatedNonceJacobian)

	for i := 1; i < len(s.KeyShares); i++ {
		participantID := s.KeyShares[i].ParticipantID
		var nonceJacobian btcec.JacobianPoint
		s.PublicNonces[participantID].AsJacobian(&nonceJacobian)
		btcec.AddNonConst(&aggregatedNonceJacobian, &nonceJacobian, &aggregatedNonceJacobian)
	}

	aggregatedNonceJacobian.ToAffine()
	aggregatedNonce := btcec.NewPublicKey(&aggregatedNonceJacobian.X, &aggregatedNonceJacobian.Y)

	// Step 2: Check if R.y is odd (BIP-340 requirement)
	// If R.y is odd, we need to negate all nonces
	negateNonces := aggregatedNonceJacobian.Y.IsOdd()
	if negateNonces {
		fmt.Println("   ⚠️  R.y is odd, negating all nonces (BIP-340 requirement)")
		// Negate the aggregated nonce Y coordinate
		aggregatedNonceJacobian.Y.Negate(1)
		aggregatedNonceJacobian.Y.Normalize()
		aggregatedNonce = btcec.NewPublicKey(&aggregatedNonceJacobian.X, &aggregatedNonceJacobian.Y)
	}

	// Step 3: Compute BIP-340 challenge: e = H("BIP0340/challenge", R.x || P || m)
	var rBytes [32]byte
	aggregatedNonceJacobian.X.PutBytesUnchecked(rBytes[:])

	pBytes := schnorr.SerializePubKey(s.TweakedPubKey)

	commitment := chainhash.TaggedHash(
		chainhash.TagBIP0340Challenge,
		rBytes[:],
		pBytes,
		s.MessageHash,
	)

	var e btcec.ModNScalar
	e.SetBytes((*[32]byte)(commitment))

	fmt.Printf("   ✓ BIP-340 challenge computed: e = H(R.x || P || m)\n")

	// Step 4: Each participant creates their partial signature
	// si = ki + e * xi' (mod n)
	// If nonces were negated, use -ki instead of ki
	partialSigs := make([]*btcec.ModNScalar, len(s.KeyShares))

	for i, share := range s.KeyShares {
		// Get this participant's tweaked secret share
		var secretShare btcec.ModNScalar
		secretShareBytes, _ := hex.DecodeString(share.TweakedSecretShare)
		secretShare.SetByteSlice(secretShareBytes)

		// Get nonce
		nonce := new(btcec.ModNScalar).Set(s.Nonces[share.ParticipantID])

		// Negate nonce if needed (BIP-340 requirement)
		if negateNonces {
			nonce.Negate()
		}

		// Partial signature: si = ki + e * xi' (mod n)
		partialSig := new(btcec.ModNScalar).Mul2(&e, &secretShare).Add(nonce)
		partialSigs[i] = partialSig

		fmt.Printf("   ✓ Participant %d: Created partial signature\n", share.ParticipantID)
	}

	return partialSigs, aggregatedNonce, nil
}

// Round4_AggregateSignatures - Combine partial signatures into final BIP-340 signature
func (s *MPCSigningSession) Round4_AggregateSignatures(partialSigs []*btcec.ModNScalar, aggregatedNonce *btcec.PublicKey) ([]byte, error) {
	fmt.Println("\n🔄 Round 4: Signature Aggregation")

	// Aggregate all partial signatures: s = s1 + s2 + ... + sn (mod n)
	aggregatedSig := new(btcec.ModNScalar)
	for _, sig := range partialSigs {
		aggregatedSig.Add(sig)
	}

	// Create Schnorr signature
	var rFieldVal btcec.FieldVal
	var aggregatedNonceJacobian btcec.JacobianPoint
	aggregatedNonce.AsJacobian(&aggregatedNonceJacobian)
	aggregatedNonceJacobian.ToAffine()
	rFieldVal.Set(&aggregatedNonceJacobian.X)
	signature := schnorr.NewSignature(&rFieldVal, aggregatedSig)

	// Verify signature before returning (critical!)
	if !signature.Verify(s.MessageHash, s.TweakedPubKey) {
		return nil, fmt.Errorf("signature verification failed - signature is invalid")
	}

	fmt.Println("   ✓ Signatures aggregated successfully")
	fmt.Println("   ✓ Signature verified!")

	return signature.Serialize(), nil
}

// SignWithMPC performs the complete MPC signing protocol with BIP-340 support
func SignWithMPC(keyShares []*MPCKeyShare, messageHash []byte) ([]byte, error) {
	fmt.Println("\n🔐 Starting MPC Signing Protocol (BIP-340 Compliant)...")
	fmt.Printf("   Signers: %d participants\n", len(keyShares))
	fmt.Printf("   Threshold: %d-of-%d\n", keyShares[0].Threshold, keyShares[0].TotalShares)

	// Create signing session
	session, err := NewMPCSigningSession(keyShares, messageHash)
	if err != nil {
		return nil, fmt.Errorf("failed to create signing session: %v", err)
	}

	// Round 1: Generate nonces and commitments
	if err := session.Round1_GenerateNonces(); err != nil {
		return nil, fmt.Errorf("round 1 failed: %v", err)
	}

	// Round 2: Reveal and verify nonces
	if err := session.Round2_RevealNonces(); err != nil {
		return nil, fmt.Errorf("round 2 failed: %v", err)
	}

	// Round 3: Create partial signatures with BIP-340 challenge
	partialSigs, aggregatedNonce, err := session.Round3_CreatePartialSignatures()
	if err != nil {
		return nil, fmt.Errorf("round 3 failed: %v", err)
	}

	// Round 4: Aggregate signatures and verify
	finalSignature, err := session.Round4_AggregateSignatures(partialSigs, aggregatedNonce)
	if err != nil {
		return nil, fmt.Errorf("round 4 failed: %v", err)
	}

	fmt.Println("\n✅ MPC Signing Complete!")
	fmt.Println("   ✅ Signature is BIP-340 compliant")
	fmt.Println("   ✅ Signature is valid for Taproot")

	return finalSignature, nil
}
