// Package signature implements the shared signature formats for protocol keys.
package signature

import (
	"crypto/ed25519"
	"crypto/mldsa"
	"errors"
	"strings"
)

const (
	Ed25519 = "ed25519"
	MLDSA65 = "ml-dsa-65"
)

// Domain selects the signing domain for a key algorithm. The key's algorithm
// must come from the trusted key registry when verifying a message.
func Domain(classical, algorithm string) string {
	if algorithm == MLDSA65 {
		return strings.TrimSuffix(classical, "/v0") + "/v1-mldsa"
	}
	return classical
}

// PublicKeySize returns the encoded key size, or zero for an unknown algorithm.
func PublicKeySize(algorithm string) int {
	switch algorithm {
	case Ed25519:
		return ed25519.PublicKeySize
	case MLDSA65:
		return mldsa.MLDSA65PublicKeySize
	default:
		return 0
	}
}

// Size returns the encoded signature size, or zero for an unknown algorithm.
func Size(algorithm string) int {
	switch algorithm {
	case Ed25519:
		return ed25519.SignatureSize
	case MLDSA65:
		return mldsa.MLDSA65SignatureSize
	default:
		return 0
	}
}

// ValidPublicKey reports whether the encoded key is valid for algorithm.
func ValidPublicKey(algorithm string, key []byte) bool {
	switch algorithm {
	case Ed25519:
		return len(key) == ed25519.PublicKeySize
	case MLDSA65:
		_, err := mldsa.NewPublicKey(mldsa.MLDSA65(), key)
		return err == nil
	default:
		return false
	}
}

// Verify reports whether sig covers payload under the trusted public key.
func Verify(algorithm string, key, payload, sig []byte) bool {
	switch algorithm {
	case Ed25519:
		return len(key) == ed25519.PublicKeySize && len(sig) == ed25519.SignatureSize &&
			ed25519.Verify(ed25519.PublicKey(key), payload, sig)
	case MLDSA65:
		pub, err := mldsa.NewPublicKey(mldsa.MLDSA65(), key)
		return err == nil && mldsa.Verify(pub, payload, sig, nil) == nil
	default:
		return false
	}
}

// SignMLDSA65 signs payload with a private key for the protocol's v1 suite.
func SignMLDSA65(key *mldsa.PrivateKey, payload []byte) ([]byte, error) {
	if key == nil || key.PublicKey().Parameters() != mldsa.MLDSA65() {
		return nil, errors.New("signature: expected an ML-DSA-65 private key")
	}
	return key.Sign(nil, payload, nil)
}
