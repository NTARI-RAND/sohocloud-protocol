package vectors

import (
	"bytes"
	"crypto/ed25519"
	"crypto/mldsa"
	"encoding/json"
	"strings"
	"testing"

	"github.com/NTARI-RAND/sohocloud-protocol/canon"
	"github.com/NTARI-RAND/sohocloud-protocol/identity"
	"github.com/NTARI-RAND/sohocloud-protocol/operator"
)

type mldsaVectors struct {
	Keys     []operatorKey  `json:"keys"`
	Messages []suiteMessage `json:"messages"`
	Upgrade  suiteMessage   `json:"keyset_upgrade"`
}

type suiteMessage struct {
	Name              string           `json:"name"`
	DomainTag         string           `json:"domain_tag"`
	Fields            json.RawMessage  `json:"fields"`
	CanonicalBytesHex string           `json:"canonical_bytes_hex"`
	Signatures        []suiteSignature `json:"signatures"`
}

type suiteSignature struct {
	KeyIndex     int    `json:"key_index"`
	SignatureHex string `json:"signature_hex"`
}

type mldsaVectorBuilder struct {
	vectors  mldsaVectors
	signers  [operator.KeyIndexCount]*mldsa.PrivateKey
	registry map[int]operator.KeyRecord
}

func newMLDSAVectorBuilder(t *testing.T) *mldsaVectorBuilder {
	t.Helper()
	builder := &mldsaVectorBuilder{registry: make(map[int]operator.KeyRecord)}
	for i := range builder.signers {
		seed := seedFill(0xD0 + byte(i))
		key, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), seed)
		if err != nil {
			t.Fatal(err)
		}
		pub := key.PublicKey().Bytes()
		builder.signers[i] = key
		builder.registry[i] = operator.KeyRecord{PublicKey: pub, Algo: operator.AlgoMLDSA65}
		builder.vectors.Keys = append(builder.vectors.Keys, operatorKey{
			Index: i, SeedHex: hexOf(seed), PublicKeyHex: hexOf(pub), Algo: operator.AlgoMLDSA65,
		})
	}
	return builder
}

func suiteDomain(legacy string) string {
	return strings.TrimSuffix(legacy, "/v0") + "/v1-mldsa"
}

func extendFields(t *testing.T, fields json.RawMessage, replacements map[string]any) json.RawMessage {
	t.Helper()
	var updated map[string]json.RawMessage
	mustUnmarshal(t, fields, &updated)
	for name, value := range replacements {
		updated[name] = fieldsJSON(t, value)
	}
	return fieldsJSON(t, updated)
}

// goldenSignature compares the reference signer's hedged output to the pinned
// preimage, then makes a deterministic signature for the conformance fixture.
func (b *mldsaVectorBuilder) goldenSignature(t *testing.T, name string, index int, payload, hedged []byte) []byte {
	t.Helper()
	key := b.signers[index]
	if err := mldsa.Verify(key.PublicKey(), payload, hedged, nil); err != nil {
		t.Fatalf("%s did not sign its canonical fixture bytes at index %d: %v", name, index, err)
	}
	sig, err := key.SignDeterministic(payload, nil)
	if err != nil {
		t.Fatal(err)
	}
	return sig
}

type mldsaCoreMessage interface {
	CanonicalBytes() []byte
	SignMLDSA65(*mldsa.PrivateKey) error
	VerifyMLDSA65([]byte) bool
}

func (b *mldsaVectorBuilder) addCore(t *testing.T, m mldsaCoreMessage, sig *[]byte, legacy messageCase) {
	t.Helper()
	const signer = 0
	fields := legacy.Fields
	switch msg := m.(type) {
	case *identity.KeyRotation:
		msg.NewPublicKey = b.registry[4].PublicKey
		msg.Algo = operator.AlgoMLDSA65
		fields = extendFields(t, fields, map[string]any{"NewPublicKey": hexOf(msg.NewPublicKey), "Algo": msg.Algo})
	case *identity.KeyRevocation:
		msg.RevokedPublicKey = b.registry[signer].PublicKey
		fields = extendFields(t, fields, map[string]any{"RevokedPublicKey": hexOf(msg.RevokedPublicKey)})
	}

	// SPEC §12 keeps the field encodings and replaces the domain tag.
	domain := suiteDomain(legacy.DomainTag)
	body, ok := bytes.CutPrefix(m.CanonicalBytes(), canon.New(legacy.DomainTag).Sum())
	if !ok {
		t.Fatalf("%s is missing legacy domain %q", legacy.Name, legacy.DomainTag)
	}
	payload := append(canon.New(domain).Sum(), body...)
	if err := m.SignMLDSA65(b.signers[signer]); err != nil {
		t.Fatalf("sign %s: %v", legacy.Name, err)
	}
	*sig = b.goldenSignature(t, legacy.Name, signer, payload, *sig)
	if !m.VerifyMLDSA65(b.registry[signer].PublicKey) {
		t.Fatalf("%s rejected its deterministic signature", legacy.Name)
	}
	b.vectors.Messages = append(b.vectors.Messages, suiteMessage{
		Name: legacy.Name, DomainTag: domain, Fields: fields, CanonicalBytesHex: hexOf(payload),
		Signatures: []suiteSignature{{KeyIndex: signer, SignatureHex: hexOf(*sig)}},
	})
}

type mldsaOperatorMessage interface {
	CanonicalBytes() []byte
	SignMLDSA65(*mldsa.PrivateKey, *mldsa.PrivateKey, int, int) error
	Verify(map[int]operator.KeyRecord) error
}

func (b *mldsaVectorBuilder) addOperator(t *testing.T, m mldsaOperatorMessage, sig0, sig1 *[]byte, legacy operatorCase) {
	t.Helper()
	changes := map[string]any{"Algo": operator.AlgoMLDSA65}
	if rotation, ok := m.(*operator.OperatorRotation); ok {
		// The rotated index is 4 and its replacement must differ from all live keys.
		next, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), seedFill(0xD7))
		if err != nil {
			t.Fatal(err)
		}
		rotation.NewPublicKey = next.PublicKey().Bytes()
		changes["NewPublicKey"] = hexOf(rotation.NewPublicKey)
	}
	if err := m.SignMLDSA65(b.signers[legacy.Idx0], b.signers[legacy.Idx1], legacy.Idx0, legacy.Idx1); err != nil {
		t.Fatalf("sign %s: %v", legacy.Name, err)
	}
	domain := suiteDomain(legacy.DomainTag)
	payload := m.CanonicalBytes()
	if !bytes.HasPrefix(payload, canon.New(domain).Sum()) {
		t.Fatalf("%s is missing ML-DSA-65 domain %q", legacy.Name, domain)
	}
	*sig0 = b.goldenSignature(t, legacy.Name, legacy.Idx0, payload, *sig0)
	*sig1 = b.goldenSignature(t, legacy.Name, legacy.Idx1, payload, *sig1)
	if err := m.Verify(b.registry); err != nil {
		t.Fatalf("%s rejected its deterministic signatures: %v", legacy.Name, err)
	}
	b.vectors.Messages = append(b.vectors.Messages, suiteMessage{
		Name: legacy.Name, DomainTag: domain, CanonicalBytesHex: hexOf(payload),
		Fields: extendFields(t, legacy.Fields, changes),
		Signatures: []suiteSignature{
			{KeyIndex: legacy.Idx0, SignatureHex: hexOf(*sig0)},
			{KeyIndex: legacy.Idx1, SignatureHex: hexOf(*sig1)},
		},
	})
}

func (b *mldsaVectorBuilder) addUpgrade(t *testing.T, tx operator.OperatorTransmission, legacy operatorCase, current map[int]operator.KeyRecord, outgoing []ed25519.PrivateKey) {
	t.Helper()
	const coordinator = "coord-soholink"
	const domain = "sohocloud/operator-keyset-upgrade/v1"
	replacements := make([][]byte, len(b.signers))
	indices := make([]int, len(replacements))
	for i := range replacements {
		indices[i] = i
		replacements[i] = b.registry[i].PublicKey
	}
	payload := tx.KeysetUpgradeBytes(coordinator, replacements)
	if !bytes.HasPrefix(payload, canon.New(domain).Sum()) {
		t.Fatalf("keyset upgrade is missing domain %q", domain)
	}
	tx.Sig0 = ed25519.Sign(outgoing[tx.Idx0], payload)
	tx.Sig1 = ed25519.Sign(outgoing[tx.Idx1], payload)
	if err := tx.VerifyKeysetUpgrade(current, coordinator, replacements); err != nil {
		t.Fatalf("keyset upgrade rejected its outgoing signatures: %v", err)
	}
	b.vectors.Upgrade = suiteMessage{
		Name: "OperatorKeysetUpgrade", DomainTag: domain, CanonicalBytesHex: hexOf(payload),
		Fields: extendFields(t, legacy.Fields, map[string]any{
			"CoordinatorID": coordinator, "ReplacementKeyIndices": indices,
		}),
		Signatures: []suiteSignature{
			{KeyIndex: tx.Idx0, SignatureHex: hexOf(tx.Sig0)},
			{KeyIndex: tx.Idx1, SignatureHex: hexOf(tx.Sig1)},
		},
	}
}
