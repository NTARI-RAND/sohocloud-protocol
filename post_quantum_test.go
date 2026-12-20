package sohocloud

import (
	"crypto/ed25519"
	"crypto/mldsa"
	"testing"
	"time"

	"github.com/NTARI-RAND/sohocloud-protocol/employment"
	"github.com/NTARI-RAND/sohocloud-protocol/fees"
	"github.com/NTARI-RAND/sohocloud-protocol/identity"
	"github.com/NTARI-RAND/sohocloud-protocol/lease"
	"github.com/NTARI-RAND/sohocloud-protocol/listing"
	"github.com/NTARI-RAND/sohocloud-protocol/liveness"
	"github.com/NTARI-RAND/sohocloud-protocol/signature"
)

func TestCoreMessagesAcceptMLDSA65OnlyWithMatchingKey(t *testing.T) {
	key, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		t.Fatal(err)
	}
	pub := key.PublicKey().Bytes()
	at := time.Unix(1735689600, 0)
	type signedMessage interface {
		SignMLDSA65(*mldsa.PrivateKey) error
		VerifyMLDSA65([]byte) bool
		Verify(ed25519.PublicKey) bool
		VerifyWith(string, []byte) bool
	}
	cases := []struct {
		name    string
		message any
	}{
		{"listing", &listing.CapabilityListing{IssuedAt: at}},
		{"heartbeat", &liveness.Heartbeat{SentAt: at}},
		{"assignment", &employment.Assignment{OfferedAt: at}},
		{"decline", &employment.Decline{DeclinedAt: at}},
		{"report", &employment.JobReport{StartedAt: at, FinishedAt: at}},
		{"fee", &fees.FeeDeclaration{EffectiveAt: at}},
		{"storage lease", &lease.StorageLease{IssuedAt: at, ExpiresAt: at.Add(time.Hour)}},
		{"lease decline", &lease.LeaseDecline{DeclinedAt: at}},
		{"lease release", &lease.LeaseRelease{ReleasedAt: at}},
		{"proof", &lease.ProofResponse{RespondedAt: at}},
		{"node rotation", &identity.KeyRotation{RotatedAt: at, Algo: "ml-dsa-65", NewPublicKey: pub}},
		{"node revocation", &identity.KeyRevocation{RevokedAt: at, RevokedPublicKey: pub}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg, ok := tc.message.(signedMessage)
			if !ok {
				t.Fatal("message lacks registered-suite or ML-DSA-65 verification")
			}
			if err := msg.SignMLDSA65(key); err != nil {
				t.Fatal(err)
			}
			if !msg.VerifyMLDSA65(pub) {
				t.Fatal("valid ML-DSA-65 signature rejected")
			}
			if msg.VerifyMLDSA65(pub[:32]) || msg.Verify(ed25519.PublicKey(pub)) {
				t.Fatal("verification accepted a different key format")
			}
			if !msg.VerifyWith(signature.MLDSA65, pub) {
				t.Fatal("registered ML-DSA-65 verification rejected a valid signature")
			}
			if msg.VerifyWith(signature.Ed25519, pub) || msg.VerifyWith("unknown", pub) {
				t.Fatal("registered-suite verification fell back to ML-DSA-65")
			}
		})
	}
}
