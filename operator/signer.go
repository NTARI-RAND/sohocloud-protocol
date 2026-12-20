// Package operator defines the frontend-to-coordinator OPERATOR identity layer
// ("Layer C" in the operator model): a rotating multi-key credential a frontend
// (e.g. Cloudy) presents to a coordinator, orthogonal to node identity (§2,
// SPEC §11). An operator holds seven Ed25519 keypairs and signs each
// transmission with two of them (a 2-of-7 anti-substitution/rotation discipline,
// NOT threshold security); the network stores only the seven public keys and
// never holds an operator private key.
//
// This package is Layer C ONLY. The six core coordination messages
// (listing/heartbeat/assignment/decline/jobreport/fee) stay ed25519-direct and
// are NOT routed through the Signer/Verifier seam below.
package operator

import (
	"crypto/ed25519"
	"crypto/mldsa"

	"github.com/NTARI-RAND/sohocloud-protocol/signature"
)

// Signer produces a signature over canonical operator message bytes.
type Signer interface {
	// Sign returns the signature over msg. The caller supplies canonical bytes
	// (canon output); Sign never constructs message bytes itself.
	Sign(msg []byte) []byte
}

// Verifier checks an operator signature over canonical message bytes.
type Verifier interface {
	// Verify reports whether sig is a valid signature by pub over msg.
	Verify(pub, msg, sig []byte) bool
}

// Ed25519Signer is the v0 Signer: a single Ed25519 private key. An operator
// constructs one Signer per key index it holds. It keeps the private key
// in-process and never exposes it; only public keys ever leave the operator.
type Ed25519Signer struct {
	priv ed25519.PrivateKey
}

// NewEd25519Signer wraps an Ed25519 private key as a Signer.
func NewEd25519Signer(priv ed25519.PrivateKey) Ed25519Signer {
	return Ed25519Signer{priv: priv}
}

// Sign returns the Ed25519 signature over msg.
func (s Ed25519Signer) Sign(msg []byte) []byte {
	return ed25519.Sign(s.priv, msg)
}

// Ed25519Verifier is the v0 Verifier: stdlib Ed25519 verification.
type Ed25519Verifier struct{}

// Verify reports whether sig is a valid Ed25519 signature by pub over msg. It
// rejects a public key or signature of the wrong length before verifying.
func (Ed25519Verifier) Verify(pub, msg, sig []byte) bool {
	return len(pub) == ed25519.PublicKeySize &&
		len(sig) == ed25519.SignatureSize &&
		ed25519.Verify(ed25519.PublicKey(pub), msg, sig)
}

// AlgoEd25519 is the v0 operator signature algorithm.
const AlgoEd25519 = signature.Ed25519

// AlgoMLDSA65 is the v1 operator signature algorithm.
const AlgoMLDSA65 = signature.MLDSA65

func expectedSigLen(algo string) int { return signature.Size(algo) }
func expectedPubLen(algo string) int { return signature.PublicKeySize(algo) }

func signMLDSAPair(key0, key1 *mldsa.PrivateKey, payload []byte) ([]byte, []byte, error) {
	sig0, err := signature.SignMLDSA65(key0, payload)
	if err != nil {
		return nil, nil, err
	}
	sig1, err := signature.SignMLDSA65(key1, payload)
	if err != nil {
		return nil, nil, err
	}
	return sig0, sig1, nil
}
