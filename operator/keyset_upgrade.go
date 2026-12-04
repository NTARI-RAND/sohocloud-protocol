package operator

import (
	"errors"

	"github.com/NTARI-RAND/sohocloud-protocol/canon"
	"github.com/NTARI-RAND/sohocloud-protocol/signature"
)

// ErrInvalidReplacementKeyset identifies an invalid whole-set upgrade.
var ErrInvalidReplacementKeyset = errors.New("operator: invalid replacement keyset")

// KeysetUpgradeBytes binds an Ed25519 authorization to one coordinator and
// all seven new ML-DSA-65 keys in their replacement index order. An upgrade
// signature is valid only on this domain.
func (t OperatorTransmission) KeysetUpgradeBytes(coordinatorID string, replacement [][]byte) []byte {
	b := canon.New("sohocloud/operator-keyset-upgrade/v1")
	b.String(t.OperatorID)
	b.Int64(t.TsUnixNano)
	b.Bytes(t.Nonce)
	b.Uint64(t.Seq)
	b.String(t.Algo)
	b.Uint64(uint64(t.Idx0))
	b.Uint64(uint64(t.Idx1))
	b.String(coordinatorID)
	b.String(AlgoMLDSA65)
	b.Count(len(replacement))
	for _, key := range replacement {
		b.Bytes(key)
	}
	return b.Sum()
}

// VerifyKeysetUpgrade checks the outgoing signatures and the candidate keys.
// Coordinators must apply freshness and replay rules and complete conformance
// against the authorized replacements before switching live authentication.
func (t OperatorTransmission) VerifyKeysetUpgrade(current map[int]KeyRecord, coordinatorID string, replacement [][]byte) error {
	if len(t.Nonce) < MinNonceLen {
		return ErrNonceTooShort
	}
	if t.Algo != AlgoEd25519 {
		return ErrUnknownAlgo
	}
	if t.OperatorID == "" || coordinatorID == "" || len(replacement) != KeyIndexCount {
		return ErrInvalidReplacementKeyset
	}
	seen := make(map[string]struct{}, KeyIndexCount)
	for _, key := range replacement {
		if !signature.ValidPublicKey(AlgoMLDSA65, key) {
			return ErrInvalidReplacementKeyset
		}
		if _, duplicate := seen[string(key)]; duplicate {
			return ErrDuplicateSigningKey
		}
		seen[string(key)] = struct{}{}
	}
	for _, key := range current {
		if key.Algo != AlgoEd25519 {
			return ErrAlgoMismatch
		}
	}
	return verifyPair(current, t.Idx0, t.Idx1, t.Algo, t.KeysetUpgradeBytes(coordinatorID, replacement), t.Sig0, t.Sig1)
}
