// Package liveness defines a node's signed liveness signal.
package liveness

import (
	"crypto/ed25519"
	"crypto/mldsa"
	"time"

	"github.com/NTARI-RAND/sohocloud-protocol/canon"
	"github.com/NTARI-RAND/sohocloud-protocol/identity"
	"github.com/NTARI-RAND/sohocloud-protocol/signature"
)

// Heartbeat is a node's signed liveness signal. Seq is strictly monotonic per
// node, so a coordinator (or any future witness) detects replay and rollback.
type Heartbeat struct {
	NodeID    identity.NodeID
	SentAt    time.Time
	Seq       uint64
	Signature []byte // ed25519 by the node
}

const domainHeartbeat = "sohocloud/heartbeat/v0"

// CanonicalBytes returns the deterministic signing payload with Signature
// excluded.
func (h Heartbeat) CanonicalBytes() []byte {
	return h.canonicalBytes(signature.Ed25519)
}

func (h Heartbeat) canonicalBytes(algorithm string) []byte {
	b := canon.New(signature.Domain(domainHeartbeat, algorithm))
	b.String(string(h.NodeID))
	b.Time(h.SentAt)
	b.Uint64(h.Seq)
	return b.Sum()
}

// Sign sets Signature using the node's private key.
// If a timestamp is out of range, Sign clears Signature instead.
func (h *Heartbeat) Sign(priv ed25519.PrivateKey) {
	if !canon.ValidTime(h.SentAt) {
		h.Signature = nil
		return
	}
	h.Signature = ed25519.Sign(priv, h.CanonicalBytes())
}

// Verify reports whether Signature is a valid node signature over the
// heartbeat. pub is the node's public key, resolved out-of-band.
func (h Heartbeat) Verify(pub ed25519.PublicKey) bool {
	return h.VerifyWith(signature.Ed25519, pub)
}

// SignMLDSA65 signs the v1 payload with the supplied ML-DSA-65 private key.
// If a timestamp is out of range, it clears Signature and returns
// canon.ErrTimeOutOfRange.
func (h *Heartbeat) SignMLDSA65(key *mldsa.PrivateKey) error {
	if !canon.ValidTime(h.SentAt) {
		h.Signature = nil
		return canon.ErrTimeOutOfRange
	}
	sig, err := signature.SignMLDSA65(key, h.canonicalBytes(signature.MLDSA65))
	if err != nil {
		return err
	}
	h.Signature = sig
	return nil
}

// VerifyMLDSA65 checks the v1 signature using the caller's trusted v1 key.
func (h Heartbeat) VerifyMLDSA65(pub []byte) bool {
	return h.VerifyWith(signature.MLDSA65, pub)
}

// VerifyWith verifies using the algorithm and public key from the trusted registry.
func (h Heartbeat) VerifyWith(algorithm string, pub []byte) bool {
	return canon.ValidTime(h.SentAt) &&
		signature.Verify(algorithm, pub, h.canonicalBytes(algorithm), h.Signature)
}
