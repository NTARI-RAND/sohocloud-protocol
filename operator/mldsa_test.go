package operator_test

import (
	"bytes"
	"crypto/ed25519"
	"crypto/mldsa"
	"testing"

	"github.com/NTARI-RAND/sohocloud-protocol/canon"
	"github.com/NTARI-RAND/sohocloud-protocol/operator"
)

func TestMLDSA65OperatorTransmissionVerifiesVersionedPayload(t *testing.T) {
	keys := make(map[int]operator.KeyRecord)
	tx := operator.OperatorTransmission{
		OperatorID: "platform", TsUnixNano: 1735689600000000000,
		Nonce: bytes.Repeat([]byte{0x42}, 16), Seq: 23,
		Algo: "ml-dsa-65", Idx0: 0, Idx1: 5,
	}

	payload := canon.New("sohocloud/operator/v1-mldsa")
	payload.String("platform")
	payload.Int64(1735689600000000000)
	payload.Bytes(bytes.Repeat([]byte{0x42}, 16))
	payload.Uint64(23)
	payload.String("ml-dsa-65")
	payload.Uint64(0)
	payload.Uint64(5)
	for idx, sig := range map[int]*[]byte{0: &tx.Sig0, 5: &tx.Sig1} {
		priv, err := mldsa.GenerateKey(mldsa.MLDSA65())
		if err != nil {
			t.Fatal(err)
		}
		keys[idx] = operator.KeyRecord{Algo: "ml-dsa-65", PublicKey: priv.PublicKey().Bytes()}
		*sig, err = priv.Sign(nil, payload.Sum(), nil)
		if err != nil {
			t.Fatal(err)
		}
	}

	if err := tx.Verify(keys); err != nil {
		t.Fatalf("valid ML-DSA-65 transmission rejected: %v", err)
	}

	tx.Seq++
	if err := tx.Verify(keys); err != operator.ErrBadSignature {
		t.Fatalf("modified sequence verification = %v, want ErrBadSignature", err)
	}
}

func TestOperatorMLDSA65SigningPaths(t *testing.T) {
	keys := make(map[int]operator.KeyRecord)
	var signers [3]*mldsa.PrivateKey
	for i := range signers {
		key, err := mldsa.GenerateKey(mldsa.MLDSA65())
		if err != nil {
			t.Fatal(err)
		}
		signers[i] = key
		keys[i] = operator.KeyRecord{Algo: "ml-dsa-65", PublicKey: key.PublicKey().Bytes()}
	}
	type message interface {
		SignMLDSA65(*mldsa.PrivateKey, *mldsa.PrivateKey, int, int) error
		Verify(map[int]operator.KeyRecord) error
	}
	for _, value := range []any{
		&operator.OperatorTransmission{Nonce: make([]byte, 16)},
		&operator.OperatorRotation{Nonce: make([]byte, 16), KeyIndex: 2, NewPublicKey: keys[2].PublicKey},
		&operator.ConformanceResponse{Challenge: []byte("protocol conformance")},
	} {
		msg, ok := value.(message)
		if !ok {
			t.Errorf("%T does not support ML-DSA-65 signing", value)
			continue
		}
		if err := msg.SignMLDSA65(signers[0], signers[1], 0, 1); err != nil {
			t.Fatal(err)
		}
		if err := msg.Verify(keys); err != nil {
			t.Errorf("%T refused valid signatures: %v", value, err)
		}
		keys[6] = operator.KeyRecord{
			Algo:      "ed25519",
			PublicKey: ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize)).Public().(ed25519.PublicKey),
		}
		if err := msg.Verify(keys); err != operator.ErrAlgoMismatch {
			t.Errorf("%T mixed keyset verification = %v, want ErrAlgoMismatch", value, err)
		}
		delete(keys, 6)
	}
}
