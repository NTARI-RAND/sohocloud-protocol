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

Run the complete suite and the reference transport's concurrent request checks:

```sh
go test ./...
go test -race ./transport/httpjson
python3 testdata/reproduce_spec.py
```

The concurrent transport test checks every worker's operation, node ID and job
ID, regardless of completion order, as well as the total fee requests.

## License

AGPL-3.0-or-later. `SPEC.md` is part of the commons: it exists to be read,
reimplemented, and contested. A commons no one can read is a freedom no one can
use.

*Network Theory Applied Research Institute, Inc. — 501(c)(3) — EIN 92-3047136 — info@ntari.org*
