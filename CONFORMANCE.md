# Conformance — Janus-Facing Architecture

This document is the module's self-description in the architecture's own terms, stated **before** anything product- or deployment-specific, per the architecture's ordering rule. It follows the architecture's legibility discipline: a conformance claim is bound to the mechanism and the check that enforces it, or it is labeled a stand-in. Unbound prose is marketing.

The architecture is **Janus-Facing Architecture (JFA)** — NTARI's unified architecture document, free documentation under the project's AGPL-3.0 commons. It names roles and mechanisms, never products; this module declares which role it fills and shows its bindings.

## Role declaration

This module is the **coordination protocol** of a JFA **substrate**: the dependency-leaf wire language by which participant-owned machines are recognized, advertise capability, and take and report work. The substrate guarantee it serves: **coordination on infrastructure participants can own — no unremovable hosting chokepoint.**

| This module's term | Architecture role |
|---|---|
| Node | participant-owned infrastructure — the machines members contribute |
| Coordinator | the coordinator: node-side orchestration, a pluggable role |
| Frontend | a front end: the member-facing application |
| FeeDeclaration | the coordinator's authored, legible, contestable fee declaration |
| JobReport | a work claim (witnessed anchoring reserved — see stand-ins) |

## Invariants and their bindings

| Invariant (architecture) | Mechanism here | Check |
|---|---|---|
| The coordination protocol is a **dependency leaf** | `go.mod` declares zero requirements; standard library only | CI: `.github/workflows/dependency-leaf.yml` fails the build on any added dependency; `TestInvariant_P_lean_code_StdlibOnlyCopyleft` (see below) |
| **Persons never appear on the wire** | The only identity this module knows is workload identity — `identity/` NodeID with its canonical SPIFFE binding; no message carries a name, contact, or person-shaped field | SPEC (normative); the type surface; golden vectors |
| **No unremovable hosting chokepoint** | The coordinator is a pluggable role: a frontend MAY run its own coordinator or match directly against nodes (SPEC §1) | SPEC normative text; two consumers exist against the published tag |
| **Fee legibility** | Fees exist on the wire only as a coordinator-signed `FeeDeclaration` — authored, legible, contestable | `fees/`; golden vectors |
| **Legibility is an output, not a comment** | `SPEC.md` is normative and a build deliverable: a foreign implementer builds from it without reading this source | `testdata/vectors.json` has both suites and the keyset upgrade. The independent Python reproducer checks canonical bytes and Ed25519 signatures. The Go golden tests also check ML-DSA-65 signatures. |
| **Canonical, deterministic encoding** | `canon/` encodes length-prefixed signing payloads with separate Ed25519, ML-DSA-65, and keyset-upgrade domains (SPEC §§3, 4, 11, 12) | `TestVectors` compares all golden bytes and signatures. `testdata/reproduce_spec.py` independently checks all 15 ML-DSA-65 preimages and the upgrade preimage. |
| **Representable timestamps** (SPEC §3) | Every timestamp-bearing message verifier checks `canon.ValidTime` before checking the signature; a signature over incomplete canonical bytes cannot authorize an invalid timestamp | `TestVerifyRejectsUnrepresentableTime` and `TestVerifyRepresentableTimeBoundaries` cover Ed25519 and ML-DSA-65. `FuzzMessageVerification` covers Ed25519. |
| **Registered signature suite** (SPEC §§11–12) | Core `VerifyWith` selects one configured suite. Operator verification rejects active maps with mixed algorithms. | `TestCoreMessagesAcceptMLDSA65OnlyWithMatchingKey` and `TestOperatorMLDSA65SigningPaths` |

## JFA registry bindings

Tests that bind an ID from the Janus invariant registry (`jfa-conformance-suite.py` in NTARI-RAND/Janus) are named `TestInvariant_<ID>_<Name>`, with any `-` in the ID written `_`. `go test -run TestInvariant_ -v ./...` lists them; `jfa-conformance-suite.py --bindings ../sohocloud-protocol` counts them.

| Registry ID | Test | What it checks |
|---|---|---|
| **P-lean-code** — protocol software depends on nothing but its language's standard library, is auditable whole, and is copyleft | `TestInvariant_P_lean_code_StdlibOnlyCopyleft` (`conformance_test.go`) | `go.mod` has no require/replace/exclude/retract, and there is no `go.sum` or `vendor/`; every Go file, tests included, imports only the standard library or this module, and none uses cgo; the Python reproducer imports only the Python standard library; `LICENSE` is the GNU AGPL v3 and no file declares another SPDX license; CI still runs `go test ./...`, the reproducer, and the dependency-leaf workflow |
| **SUB-no-inbound-requirement** — a node contributes without open inbound ports or a static address | `TestInvariant_SUB_no_inbound_requirement_NodeDialsOut` (`no_inbound_test.go`) | SPEC §6 still states the pull model and lists every operation as node → coord; the coordinator interfaces are pinned and no new interface appears; no wire package imports a networking package or has a field name or json tag naming an address, host, port, endpoint, URL, IP, callback or webhook (plurals included); nothing in the module opens a listening socket or serves on an inherited one, and no file dot-imports a networking package; over the reference transport a node with no listener completes listing, heartbeat, fees, poll, decline and report on a fresh outbound connection per call, across an address change. Residual, named: Cloudy's node agent does not yet run this loop; a real NAT/CGNAT path is a multi-node (Phase 2) test; address synonyms are left to review; storage and key-lifecycle operations are covered by the interface pin only |

## Deliberately out of scope

This module is **not** the member economy, and the absence is an invariant, not a gap: no escrow, no member-issued credit, no reputation covenant, no dialog-sealed record, no dispute adjudication. Those belong to the layers above (record, covenant, economy), live in front ends, and MUST NOT migrate into this leaf. Single-participant-identity is likewise a front-end obligation — this layer knows no persons at all.

## Stand-ins and open residuals

Named per the architecture's honesty rule: a worked example that concealed where it falls short would only teach concealment.

- **`anchor/` is a stub, labeled as such in its package doc.** Witnessed, append-only anchoring of employment claims (job in, result out, meter) is reserved, not built. Until it exists, a coordinator's account of completed work is self-attested — the architecture's open problem 6, coupling to open problem 2.
- **v0 is UNSTABLE.** Wire shapes may change without compatibility guarantees until v1; consumers pin published tags.
- **Sovereign compute buys mechanical, not economic, exit** (open problem 7). This protocol caps how concentrated hosting can become; it cannot fund anyone's exit. Named, not solved.
- **Independent ML-DSA-65 verification.** The Python conformance check covers
  ML-DSA-65 canonical bytes and the upgrade's outgoing Ed25519 signatures.
  Verification of the ML-DSA-65 signatures uses Go's `crypto/mldsa`. Independent
  cross-language verification of those signatures remains open.

## Dependency declaration

The reference library requires Go 1.27.0 or later for `crypto/mldsa` and uses
only the Go standard library. CI checks that the module remains a dependency
leaf.

## Proposed v0.5.0 release

Release v0.4.0 first with the response-framing changes. The proposed v0.5.0
adds ML-DSA-65 signing domains and the Ed25519-authorized operator keyset
upgrade. It preserves existing Ed25519 signing bytes and requires Go 1.27.
Coordinate the Cloudy and SoHoLINK upgrades before activating the new suite.

## Reference response transport binding

SPEC §7.1 binds successful JSON responses to exactly one complete document.
`TestHandlerEncodesOneSuccessfulDocument` checks the coordinator's job and fee
responses.
`transport/httpjson/client.go` enforces EOF and discards partial results;
`TestClientCompleteResponse`, `TestClientDoesNotReturnPartialResponse`, and
`TestClientResponseVectors` check it. `MaxResponseBytes` is a local opt-in
success-body budget, not a network-wide admission or job-count rule.
`TestClientSuccessBudget`, `TestClientOverflowBeforeDecoding`,
`TestClientResponseReadFailure`, `TestClientResponseErrorWithFinalJSONBytes`,
`TestClientChunkedSignedResponse`, and
`TestClientCancellationWhileReadingResponse` cover bounded reads, cleanup,
signature preservation, and cancellation. CI runs
`testdata/reproduce_responses.py` to independently check framing, operation
shapes, and budgets against the shared fixtures. CI separately runs
`testdata/reproduce_spec.py` to reproduce the canonical signing vectors.

Module release **v0.4.0** includes this framing and stricter verification of
signed times. Go's zero `time.Time` (year 1) is rejected. The Unix epoch is valid.
Changes after v0.4.0 make the reference signers clear the signature for times
outside the signed 64-bit Unix nanosecond range, for both Ed25519 and ML-DSA-65.
Existing message domains and the canonical fields and signatures of valid
messages are unchanged.

The `Assignment` resource limits (`Spec.VCPUs`, `Spec.MemMB`; SPEC §4.3) change
the `Assignment` signing bytes in both suites (`/v0` and `/v1-mldsa`), so they
ship in a release after v0.4.0. If that release is the proposed v0.5.0, it does
not preserve the Ed25519 `Assignment` bytes. Coordinators and nodes must move to that release together: a node on an earlier
release cannot verify the new assignments. `TestJobSpecCheckLimits` and
`TestAssignmentSignsResourceLimits` check the §4.3 rules, and the golden vectors
pin the bytes. The rule that a node holds a running job to its limits is
enforced on the node and is checked by each node implementation, not here.

## Reliability checks

[RELIABILITY.md](RELIABILITY.md) maps transport and malformed-input coverage to
local commands and `.github/workflows/reliability.yml`: race-enabled tests,
five bounded fuzz targets, and retained failure inputs. JSON decoding alone does
not authenticate or validate a message; node identity binding, replay state,
and current-key resolution remain coordinator/middleware obligations.

## Product-specific notes (last, per the ordering rule)

SoHoLINK is the reference coordinator; Cloudy is a reference frontend. Both consume this module by published version tag. Neither is privileged by the protocol: any conformant implementation may replace either.
