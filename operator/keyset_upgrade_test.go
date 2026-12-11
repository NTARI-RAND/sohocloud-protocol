package operator_test

import (
	"bytes"
	"crypto/ed25519"
	"crypto/mldsa"
	"testing"
	"time"

	"github.com/NTARI-RAND/sohocloud-protocol/canon"
	"github.com/NTARI-RAND/sohocloud-protocol/operator"
)

func TestKeysetUpgradeBindsEveryReplacementIndex(t *testing.T) {
	tx := operator.OperatorTransmission{
		OperatorID: "platform", TsUnixNano: time.Unix(1735689600, 0).UnixNano(),
		Nonce: bytes.Repeat([]byte{3}, 16), Seq: 29,
		Algo: operator.AlgoEd25519, Idx0: 0, Idx1: 5,
	}
	keys := make(map[int]operator.KeyRecord)
	var private [2]ed25519.PrivateKey
	for i, idx := range []int{0, 5} {
		pub, key, err := ed25519.GenerateKey(nil)
		if err != nil {
			t.Fatal(err)
		}
		keys[idx] = operator.KeyRecord{Algo: operator.AlgoEd25519, PublicKey: pub}
		private[i] = key
	}
	replacement := make([][]byte, 7)
	for i := range replacement {
		key, err := mldsa.GenerateKey(mldsa.MLDSA65())
		if err != nil {
			t.Fatal(err)
		}
		replacement[i] = key.PublicKey().Bytes()
	}

	payload := canon.New("sohocloud/operator-keyset-upgrade/v1")
	payload.String("platform")
	payload.Int64(tx.TsUnixNano)
	payload.Bytes(tx.Nonce)
	payload.Uint64(29)
	payload.String("ed25519")
	payload.Uint64(0)
	payload.Uint64(5)
	payload.String("coordinator-east")
	payload.String("ml-dsa-65")
	payload.Count(7)
	for _, key := range replacement {
		payload.Bytes(key)
	}
	tx.Sig0 = ed25519.Sign(private[0], payload.Sum())
	tx.Sig1 = ed25519.Sign(private[1], payload.Sum())

	verifier, ok := any(tx).(interface {
		VerifyKeysetUpgrade(map[int]operator.KeyRecord, string, [][]byte) error
	})
	if !ok {
		t.Fatal("operator transmission has no domain-separated keyset upgrade verification")
	}
	if err := verifier.VerifyKeysetUpgrade(keys, "coordinator-east", replacement); err != nil {
		t.Fatalf("valid upgrade rejected: %v", err)
	}
	if err := tx.Verify(keys); err == nil {
		t.Fatal("upgrade signatures authenticated a live transmission")
	}
	if err := verifier.VerifyKeysetUpgrade(keys, "coordinator-west", replacement); err == nil {
		t.Fatal("signatures accepted by a different coordinator")
	}
	replacement[0], replacement[1] = replacement[1], replacement[0]
	if err := verifier.VerifyKeysetUpgrade(keys, "coordinator-east", replacement); err == nil {
		t.Fatal("signatures accepted reordered replacement indices")
	}
}
