# sohocloud-protocol

The shared Go module defining the **substrate coordination protocol** for the
SoHoLINK / Cloudy network: node recognition, capability listing, and job
employment, spoken by every coordinator and every frontend.

## Scope

This module governs **coordination only**. It is **not** the JFA member
economy — no escrow, no member-issued credit, no reputation covenant, no
dialog-sealed record, no dispute adjudication. Those live in each frontend and
are deliberately absent here.

It is a **dependency leaf**: it imports no other NTARI module and nothing but
the Go standard library. Both SoHoLINK (the reference coordinator) and Cloudy
(a frontend) import *this*; nothing is imported back through it. That property
— enforced by the import graph, not by prose — is what keeps any one
coordinator from becoming a hub the whole network must route through
(open problem #7).

The reference library requires Go 1.27.0 or later for ML-DSA-65 support in
the standard library.

## Roles

Frontends speak the node-side surface — `SubmitListing`, `Heartbeat`,
`PollJobs`, `Decline`, `ReportJob`, `Fees` — on behalf of the machines their
members contribute; coordinators implement the `Coordinator` interface and
coordinate (and federate) frontends. Persons never appear on the wire:
member identity is a frontend concern, and the only identity this module
knows is workload identity — the NodeID with its canonical SPIFFE binding in
`identity/`.

## Layout

```
version.go            protocol version (v0, unstable)
canon/                deterministic length-prefixed signing encoder
signature/            Ed25519 and ML-DSA-65 signature suites
identity/             NodeID + the canonical SPIFFE binding predicate
listing/              CapabilityListing (node-signed)
liveness/             Heartbeat (node-signed)
employment/           Assignment (coordinator-signed); Decline, JobReport (node-signed)
fees/                 FeeDeclaration (coordinator-signed)
coordinator/          the Coordinator interface — the pluggable role, no algorithm
anchor/               STUB, not built — witnessed employment-claim layer (#6)
transport/httpjson/   reference transport; imported by no core package
vectors/              conformance test: regenerates and checks testdata/vectors.json
testdata/vectors.json cross-language conformance vectors (normative fixture; see SPEC.md §10)
```

## Status (honest)

- **Built.** Core and operator messages support Ed25519 and ML-DSA-65, with a
  separate Ed25519 authorization for an operator keyset upgrade. The reference
  HTTP+JSON transport and the `Coordinator` interface are available to consumers.
- **Conformance vectors.** `testdata/vectors.json` records the canonical bytes
  and signatures for twelve core messages, three operator messages and the
  keyset upgrade (SPEC §10). Go regenerates and checks the fixture. The Python
  reproducer independently checks the canonical bytes and Ed25519 signatures.
- **Reference transport, not the wire:** `transport/httpjson` is optional and is
  imported by no core package. A conformant implementation MAY speak these
  messages over any transport by implementing `coordinator.Coordinator` against
  the canonical bytes documented in `SPEC.md`.
- **Stub, not built:** `anchor/` — the witnessed employment-claim layer
  (open problem #6). Labeled as a stand-in; see its package doc.

## Verification

Run the complete suite, the reference transport's race checks, and both Python
reproducers:

```sh
go test ./...
go test -race ./transport/httpjson
python3 testdata/reproduce_spec.py
python3 testdata/reproduce_responses.py
```

The concurrent transport test checks every worker's operation, node ID and job
ID, regardless of completion order, as well as the total fee requests.

To check the canonical bytes and signatures for one named message, run:

```sh
python3 testdata/reproduce_spec.py --message FeeDeclaration
```

Use `--help` to list selectable names, including operator messages. The selected
run covers that message's Ed25519 bytes and signatures and its ML-DSA-65 bytes.
It reports its own check count and exits nonzero on a mismatch. Omit `--message`
to run the full fixture, including the operator keyset upgrade.

## Successful response limits and migration

The reference client rejects trailing JSON values or junk in `PollJobs` and
`Fees` responses, including with its zero-value configuration. JSON whitespace
and unknown object fields remain accepted. Failed decoding returns no partial
result. Module release v0.4.0 introduced this stricter framing. It preserves
canonical message bytes and the `/v0` endpoints. That release also
rejects out-of-range timestamps during signature verification, including Go's
zero `time.Time` (year 1). The Unix epoch is valid. Use times
representable as signed 64-bit Unix nanoseconds in signed fixtures.

These changes come after v0.4.0. The reference `Sign` and `SignMLDSA65` methods
clear `Signature` if any timestamp is out of range, and `SignMLDSA65` returns
`canon.ErrTimeOutOfRange`.
The reference handler applies a 1 MiB limit to POST bodies. Requests exceeding
that limit receive HTTP 413 before reaching the coordinator.

To opt into a local success-body byte budget, set `MaxResponseBytes` on
`httpjson.Client`. Zero keeps response size unbounded; negative values fail
before sending. The budget counts whitespace and ignored POST response content.
The client reads at most one extra byte to detect overflow and returns
`httpjson.ErrResponseTooLarge` without exposing the payload. Limits count the
bytes exposed by the HTTP response body, including automatically decompressed
content, and are not exact process-memory ceilings: buffering and decoded Go
objects have overhead. Combine a budget with an HTTP timeout or request deadline.

Before rollout, merge and publish the reviewed protocol as a new immutable
v0.4.0 tag, then finish the Cloudy and SoHoLINK dependency drafts against that
published tag. Fetch real module checksums and run each consumer's required
checks without a local workspace override. Do not move existing tags or commit
a local `replace`. Deployment owners choose whether to set a success-response
budget for their workloads. Framing failures and body-limit errors
add no retry and do not establish whether an earlier request was applied.

The consumer drafts upgrade from v0.1.0, whose listing and assignment canonical
encodings differ from current main because of prior GPU/storage additions under
existing `v0` domains. Mixed old/new agents, frontends/relays, and coordinators
reject those signatures even when added fields are empty. Fees alone do not
exercise that boundary. `testdata/legacy_v0_1_signatures.json` was signed and
verified with the actual v0.1.0 module using a public all-zero test seed;
`TestLegacySignaturesRequireCoordinatedMigration` verifies both signatures
against the v0.1.0 encodings and checks that current verifiers reject them.
Agree and verify the coordinated rollout before
consumer deployment; do not reinterpret persisted signatures in this patch.

## License

AGPL-3.0-or-later. `SPEC.md` is part of the commons: it exists to be read,
reimplemented, and contested. A commons no one can read is a freedom no one can
use.

*Network Theory Applied Research Institute, Inc. — 501(c)(3) — EIN 92-3047136 — info@ntari.org*
