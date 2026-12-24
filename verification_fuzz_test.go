package sohocloud_test

import (
	"bytes"
	"crypto/ed25519"
	"crypto/mldsa"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/NTARI-RAND/sohocloud-protocol/canon"
	"github.com/NTARI-RAND/sohocloud-protocol/employment"
	"github.com/NTARI-RAND/sohocloud-protocol/fees"
	"github.com/NTARI-RAND/sohocloud-protocol/identity"
	"github.com/NTARI-RAND/sohocloud-protocol/lease"
	"github.com/NTARI-RAND/sohocloud-protocol/listing"
	"github.com/NTARI-RAND/sohocloud-protocol/liveness"
	"github.com/NTARI-RAND/sohocloud-protocol/signature"
)

type nodeMessage interface {
	SignMLDSA65(*mldsa.PrivateKey) error
	VerifyMLDSA65([]byte) bool
	CanonicalBytes() []byte
	Sign(ed25519.PrivateKey)
	Verify(ed25519.PublicKey) bool
}

func nodeMessages(pub ed25519.PublicKey) []nodeMessage {
	return []nodeMessage{
		&listing.CapabilityListing{NodeID: "node", Seq: 1},
		&liveness.Heartbeat{NodeID: "node", Seq: 1},
		&employment.Assignment{NodeID: "node", JobID: "job"},
		&employment.Decline{NodeID: "node", JobID: "job"},
		&employment.JobReport{NodeID: "node", JobID: "job"},
		&fees.FeeDeclaration{CoordinatorID: "coord", Seq: 1},
		&lease.StorageLease{NodeID: "node", LeaseID: "lease", Seq: 1},
		&lease.LeaseDecline{NodeID: "node", LeaseID: "lease"},
		&lease.LeaseRelease{NodeID: "node", LeaseID: "lease"},
		&lease.ProofResponse{NodeID: "node", LeaseID: "lease"},
		&identity.KeyRotation{NodeID: "node", Algo: "ed25519", NewPublicKey: pub, Seq: 1},
		&identity.KeyRevocation{NodeID: "node", RevokedPublicKey: pub, Seq: 1},
	}
}

func setMessageTimes(m nodeMessage, stamp time.Time) int {
	count := 0
	value := reflect.ValueOf(m).Elem()
	for i := 0; i < value.NumField(); i++ {
		if value.Field(i).Type() == reflect.TypeOf(time.Time{}) {
			value.Field(i).Set(reflect.ValueOf(stamp))
			count++
		}
	}
	return count
}

func setSignature(m nodeMessage, sig []byte) {
	reflect.ValueOf(m).Elem().FieldByName("Signature").SetBytes(sig)
}

// mldsaPayload swaps the v0 domain tag at the start of the canonical bytes for
// the ML-DSA-65 one (SPEC §12). Every core tag is short enough for a one-byte length.
func mldsaPayload(m nodeMessage) []byte {
	payload := m.CanonicalBytes()
	end := 1 + int(payload[0])
	tag := signature.Domain(string(payload[1:end]), signature.MLDSA65)
	return append(append([]byte{byte(len(tag))}, tag...), payload[end:]...)
}

// timestampSuite signs the canonical bytes directly. The message signers refuse
// unrepresentable times, which would hide a missing check in the verifier.
type timestampSuite struct {
	name     string
	messages []nodeMessage
	sign     func(*testing.T, nodeMessage)
	produce  func(nodeMessage) error // the message's own signing method
	timeErr  error                   // what produce returns for a bad time
	verify   func(nodeMessage) bool
}

func timestampSuites(t *testing.T) []timestampSuite {
	t.Helper()
	ed := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{9}, ed25519.SeedSize))
	edPublic := ed.Public().(ed25519.PublicKey)
	pq, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		t.Fatal(err)
	}
	pqPublic := pq.PublicKey().Bytes()
	pqMessages := nodeMessages(pqPublic)
	for _, msg := range pqMessages {
		if rotation, ok := msg.(*identity.KeyRotation); ok {
			rotation.Algo = signature.MLDSA65
		}
	}
	return []timestampSuite{
		{
			name:     signature.Ed25519,
			messages: nodeMessages(edPublic),
			sign: func(t *testing.T, msg nodeMessage) {
				setSignature(msg, ed25519.Sign(ed, msg.CanonicalBytes()))
			},
			produce: func(msg nodeMessage) error { msg.Sign(ed); return nil },
			verify:  func(msg nodeMessage) bool { return msg.Verify(edPublic) },
		},
		{
			name:     signature.MLDSA65,
			messages: pqMessages,
			sign: func(t *testing.T, msg nodeMessage) {
				t.Helper()
				sig, err := signature.SignMLDSA65(pq, mldsaPayload(msg))
				if err != nil {
					t.Fatal(err)
				}
				setSignature(msg, sig)
			},
			produce: func(msg nodeMessage) error { return msg.SignMLDSA65(pq) },
			timeErr: canon.ErrTimeOutOfRange,
			verify: func(msg nodeMessage) bool {
				return msg.VerifyMLDSA65(pqPublic)
			},
		},
	}
}

// A valid signature does not make an unrepresentable timestamp valid (§3).
func TestVerifyRejectsUnrepresentableTime(t *testing.T) {
	good := time.Unix(1700000000, 0).UTC()
	invalid := []time.Time{
		{},
		time.Unix(0, -1<<63).Add(-time.Nanosecond),
		time.Unix(0, 1<<63-1).Add(time.Nanosecond),
		time.Date(2500, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	for _, suite := range timestampSuites(t) {
		t.Run(suite.name, func(t *testing.T) {
			for _, msg := range suite.messages {
				value := reflect.ValueOf(msg).Elem()
				for field := 0; field < value.NumField(); field++ {
					if value.Field(field).Type() != reflect.TypeOf(time.Time{}) {
						continue
					}
					for _, stamp := range invalid {
						name := value.Type().Name() + "/" + value.Type().Field(field).Name + "/" + stamp.Format(time.RFC3339Nano)
						t.Run(name, func(t *testing.T) {
							setMessageTimes(msg, good)
							value.Field(field).Set(reflect.ValueOf(stamp))
							suite.sign(t, msg)
							if suite.verify(msg) {
								t.Fatal("accepted signed message with unrepresentable timestamp")
							}
						})
					}
				}
			}
		})
	}
}

// Check both ends of the canonical interval and ordinary nanosecond precision.
func TestVerifyRepresentableTimeBoundaries(t *testing.T) {
	valid := []time.Time{time.Unix(0, -1<<63), time.Unix(0, 1<<63-1), time.Unix(1700000000, 123456789)}
	for _, suite := range timestampSuites(t) {
		t.Run(suite.name, func(t *testing.T) {
			for _, msg := range suite.messages {
				for _, stamp := range valid {
					setMessageTimes(msg, stamp)
					suite.sign(t, msg)
					if !suite.verify(msg) {
						t.Errorf("%T rejected valid time %v", msg, stamp)
					}
				}
			}
		})
	}
}

// The producer methods must refuse to sign an unrepresentable time (§3).
func TestSignRejectsUnrepresentableTime(t *testing.T) {
	badTimes := []time.Time{
		{},
		time.Unix(0, -1<<63).Add(-time.Nanosecond),
		time.Unix(0, 1<<63-1).Add(time.Nanosecond),
	}
	for _, suite := range timestampSuites(t) {
		for _, m := range suite.messages {
			value := reflect.ValueOf(m).Elem()
			for field := 0; field < value.NumField(); field++ {
				if value.Field(field).Type() != reflect.TypeOf(time.Time{}) {
					continue
				}
				t.Run(suite.name+"/"+value.Type().Name()+"/"+value.Type().Field(field).Name, func(t *testing.T) {
					for _, bad := range badTimes {
						setMessageTimes(m, time.Unix(0, 0))
						if err := suite.produce(m); err != nil || !suite.verify(m) {
							t.Fatalf("could not sign message with Unix epoch timestamp: %v", err)
						}
						value.Field(field).Set(reflect.ValueOf(bad))
						if err := suite.produce(m); !errors.Is(err, suite.timeErr) {
							t.Fatalf("signing with %v returned %v, want %v", bad, err, suite.timeErr)
						}
						if value.FieldByName("Signature").Len() != 0 {
							t.Fatalf("signing with %v left a signature", bad)
						}
					}
				})
			}
		}
	}
}

func FuzzMessageVerification(f *testing.F) {
	priv := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{9}, 32))
	pub := priv.Public().(ed25519.PublicKey)
	types := make(map[reflect.Type]bool)
	fields := 0
	for _, m := range nodeMessages(pub) {
		types[reflect.TypeOf(m)] = true
		fields += setMessageTimes(m, time.Unix(0, 0))
	}
	if len(types) != 12 {
		f.Fatalf("timestamp corpus covers %d distinct message types, want 12", len(types))
	}
	if fields != 14 {
		f.Fatalf("timestamp corpus covers %d time fields, want 14", fields)
	}

	f.Add(uint8(0), int64(1700000000), int32(123456789), []byte{}, []byte{})
	f.Add(uint8(11), int64(16725225600), int32(0), []byte{0}, []byte{0})      // year 2500
	f.Add(uint8(6), int64(-9223372037), int32(145224192), []byte{}, []byte{}) // minimum
	f.Fuzz(func(t *testing.T, kind uint8, seconds int64, nanos int32, key, sig []byte) {
		messages := nodeMessages(pub)
		m := messages[int(kind)%len(messages)]
		stamp := time.Unix(seconds, int64(nanos)).UTC()
		setMessageTimes(m, stamp)
		// Derive validity independently of canon.ValidTime, including normalized
		// fractional seconds at both interval endpoints.
		sec, ns := stamp.Unix(), stamp.Nanosecond()
		valid := (sec > -9223372037 || sec == -9223372037 && ns >= 145224192) && (sec < 9223372036 || sec == 9223372036 && ns <= 854775807)
		signature := ed25519.Sign(priv, m.CanonicalBytes())
		value := reflect.ValueOf(m).Elem()
		value.FieldByName("Signature").SetBytes(signature)
		if got := m.Verify(pub); got != valid {
			t.Fatalf("%T time %v: verified %v, want %v", m, stamp, got, valid)
		}
		// Arbitrary untrusted key/signature lengths must never panic. Matching keys
		// may pass, so do not equate random input with invalid cryptography.
		value.FieldByName("Signature").SetBytes(sig)
		_ = m.Verify(ed25519.PublicKey(key))
		// The last byte is a signed field in every family (never the domain prefix).
		payload := m.CanonicalBytes()
		payload[len(payload)-1] ^= 1
		value.FieldByName("Signature").SetBytes(ed25519.Sign(priv, payload))
		if m.Verify(pub) {
			t.Fatalf("%T accepted signature over altered canonical bytes", m)
		}
	})
}
