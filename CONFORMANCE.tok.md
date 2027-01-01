# nasin sama — nasin JFA (Janus-Facing Architecture) (toki pona)

> **toki lili pi lipu ni:** lipu ni li lipu pi kulupu, li tan nasin NTARI "P2-002". lipu suli li lipu Inli "CONFORMANCE.md" (tenpo pi 2026-12-31). ilo sona li pali e lipu ni; kulupu li wile lukin e ona kepeken nasin "P2-002" kipisi "3.1".
>
> **Note:** This is a community rendering under NTARI policy P2-002. The authoritative document is the English original CONFORMANCE.md (snapshot 2026-12-31). Machine-assisted draft pending community review per P2-002 section 3.1.
>
> sina lukin e pakala lon toki ni la o pona e ona: o pali e "fork" lon
> <https://github.com/NTARI-RAND/sohocloud-protocol>, o pana e "pull request". pana sina
> li pona tawa mi mute.
>
> **lipu Inli li lawa.** lipu ni li tawa lukin, li tawa ala sona pi nasin lawa: lipu ni li ante tan `CONFORMANCE.md` la lipu Inli li lawa. nimi lawa (MUST, MUST NOT, SHOULD, SHOULD NOT, MAY), nimi pi poki sona, nimi sitelen en nimi ilo li awen lon toki Inli, tan ni: ona li lipu lawa pi nasin sama.

---

lipu ni la kulupu lipu (module) ni li toki e ona sama kepeken nimi pi nasin JFA. ona li toki e ni **lon open**; ijo pi ilo esun wan taso (product-specific) anu ijo pi pali lon ma wan taso (deployment-specific) li kama lon monsi. ni li tan lawa nanpa (ordering rule) pi nasin JFA. lipu ni li kepeken nasin pi ken lukin (legibility discipline) pi nasin JFA: toki pi nasin sama (conformance claim) li wan (bound) tawa ilo wawa (mechanism) en lukin (check) ni: ona tu li wawa e toki ni. ante la toki ni li jo e nimi sitelen (label) ni: ona li ijo pi tenpo lili (stand-in). toki pi wan ala li toki esun taso.

nasin ilo ni li **nasin JFA** — lipu wan (unified) pi nasin ilo pi kulupu NTARI; ona li lipu pi ken ale (free documentation), li lon lipu pi jan ale (commons) pi pali ni kepeken lipu ken AGPL-3.0. ona li toki e nimi pi nasin pali (role), e nimi pi ilo wawa, li toki ala e nimi pi ilo esun (product) lon tenpo ale; kulupu lipu ni li toki e ni: ona li pali e nasin pali seme; ona li pana e lukin pi wan ona (binding).

## toki pi nasin pali (role declaration)

kulupu lipu ni li **nasin insa pi pali wan** (coordination protocol) pi **kipisi ilo** (substrate) pi nasin JFA: ona li toki linja (wire language), li lipu kasi pi ijo wile ala (dependency leaf); kepeken toki ni la ilo pi jan pali jo (participant-owned machine) li kama sona tawa ilo ante (recognized), li toki e ken pali ona (capability), li kama jo e pali, li toki e pali pini. ona li pali tawa toki awen (guarantee) ni pi kipisi ilo: **pali wan (coordination) li lon ilo ni: jan pali jo li ken jo e ona — lupa lili pi tomo ilo (hosting chokepoint) pi ken ala weka li lon ala.**

| nimi pi kulupu lipu ni | nasin pali lon nasin JFA |
|---|---|
| Node | ilo pi jan pali jo (participant-owned infrastructure) — ilo ni: jan kulupu li pana e ona |
| Coordinator | ilo insa (coordinator): lawa pali (orchestration) lon poka pi ilo Node; ni li nasin pali ni: ilo ante li ken kama lon ma ona (pluggable) |
| Frontend | lupa lukin (front end): ilo tawa jan kulupu |
| FeeDeclaration | toki pi mani namako (fee declaration) pi ilo insa: jan sitelen ona li lon sona (authored); jan li ken lukin e ona (legible), li ken utala e ona (contestable) |
| JobReport | toki pali (work claim) (awen lon lipu kepeken jan lukin (witnessed anchoring) li awen tawa tenpo kama (reserved) — o lukin e ijo pi tenpo lili) |

## nasin awen (invariant) en wan ona

| nasin awen (nasin JFA) | ilo wawa lon ni | lukin |
|---|---|---|
| nasin insa pi pali wan li **lipu kasi pi ijo wile ala** | `go.mod` li toki e ijo wile ala (zero requirements); poki ilo pi toki ilo (standard library) taso | CI: jan li pana e ijo wile sin (dependency) la `.github/workflows/dependency-leaf.yml` li pakala e pali ilo (build); `TestInvariant_P_lean_code_StdlibOnlyCopyleft` (o lukin e anpa) |
| **jan li lon ala linja (wire) lon tenpo ale** | kulupu lipu ni li sona e nimi wan taso: nimi pali (workload identity) — `identity/` NodeID en wan nimi SPIFFE ona pi nasin wan (canonical SPIFFE binding); toki ala li jo e nimi jan, e nasin toki tawa jan (contact), e poki pi selo jan (person-shaped field) | lipu SPEC (lawa (normative)); sinpin pi kule ijo (type surface); nanpa lawa (golden vectors) |
| **lupa lili pi tomo ilo pi ken ala weka li lon ala** | ilo insa li nasin pali ni: ilo ante li ken kama lon ma ona: lupa lukin MAY lawa e ilo insa pi ona sama anu wan e pali tawa ilo Node lon nasin pi insa ala (directly) (SPEC §1) | toki lawa (normative text) pi lipu SPEC; ilo kepeken (consumer) tu li lon, li kepeken nimi open (published tag) |
| **ken lukin pi mani namako** (fee legibility) | mani namako (fee) li lon linja sama `FeeDeclaration` taso ni: ilo insa li sitelen e nimi lon ona (coordinator-signed) — jan sitelen ona li lon sona; jan li ken lukin e ona, li ken utala e ona | `fees/`; nanpa lawa |
| **ken lukin li ijo pali (output), li toki poka (comment) ala** | `SPEC.md` li lawa, li ijo wile pi pali ilo (build deliverable): jan pali pi ma ante (foreign implementer) li pali e ilo tan ona, li lukin ala e lipu ilo (source) ni | `testdata/vectors.json` li jo e kulupu nasin (suite) tu, e ante sin (upgrade) pi kulupu pi ilo open (keyset). ilo Python pi pali sin (reproducer) pi ilo ante (independent) li lukin e nanpa lili pi nasin wan (canonical bytes), e sitelen nimi Ed25519. lukin ilo pi nanpa lawa (golden test) pi toki Go li lukin kin e sitelen nimi ML-DSA-65. |
| **nasin sitelen pi nasin wan (canonical), pi ante ala (deterministic)** | `canon/` li sitelen e ijo pi sitelen nimi (signing payload) ni: ona li jo e suli lon open (length-prefixed); ma (domain) Ed25519, ma ML-DSA-65, en ma pi ante sin pi kulupu pi ilo open li ma ante wan wan (SPEC §§3, 4, 11, 12) | `TestVectors` li lukin e sama pi nanpa lili lawa ale (golden bytes), pi sitelen nimi ale. `testdata/reproduce_spec.py` li ilo ante, li lukin e nanpa lili ale 15 pi sitelen nimi (preimage) pi nasin ML-DSA-65, e nanpa lili pi sitelen nimi pi ante sin. |
| **sitelen tenpo pi ken sitelen** (representable timestamp) (SPEC §3) | ilo lukin (verifier) ale pi toki pi jo sitelen tenpo li lukin e `canon.ValidTime` lon open; ni li pini la ona li lukin e sitelen nimi; sitelen nimi lon nanpa lili pi nasin wan pi ale ala (incomplete) li ken ala pana e ken tawa sitelen tenpo ike (invalid) | `TestVerifyRejectsUnrepresentableTime` en `TestVerifyRepresentableTimeBoundaries` li lukin e nasin Ed25519, e nasin ML-DSA-65. `FuzzMessageVerification` li lukin e nasin Ed25519. |
| **kulupu nasin pi sitelen nimi pi kama awen** (registered signature suite) (SPEC §§11–12) | `VerifyWith` pi toki insa (core) li kepeken kulupu nasin wan ni: jan li pana e ona (configured). lukin pi jan pi ilo suli (operator verification) li weka e lipu pi nimi tu pi tenpo ni (active map) pi nasin nanpa mute (mixed algorithms). | `TestCoreMessagesAcceptMLDSA65OnlyWithMatchingKey` en `TestOperatorMLDSA65SigningPaths` |

## wan tawa lipu nimi (registry) pi nasin JFA

lukin ilo (test) li wan e nimi (ID) tan lipu nimi Janus pi nasin awen (`jfa-conformance-suite.py` lon NTARI-RAND/Janus) la nimi ona li `TestInvariant_<ID>_<Name>`; sitelen `-` ale lon nimi ni li kama `_`. `go test -run TestInvariant_ -v ./...` li toki e ona ale; `jfa-conformance-suite.py --bindings ../sohocloud-protocol` li nanpa e ona.

| nimi lon lipu nimi (Registry ID) | lukin ilo | ona li lukin e seme |
|---|---|---|
| **P-lean-code** — ilo pi nasin insa (protocol software) li wile e poki ilo pi toki ilo ona taso; jan li ken lukin e ona ale (auditable whole); ona li ilo pi jan ale (copyleft) | `TestInvariant_P_lean_code_StdlibOnlyCopyleft` (`conformance_test.go`) | `go.mod` li jo ala e nimi require/replace/exclude/retract; `go.sum` en `vendor/` li lon ala; lipu Go ale, lukin ilo kin, li kama jo (import) e poki ilo pi toki ilo anu e kulupu lipu ni taso; lipu ala li kepeken ilo cgo; ilo Python pi pali sin li kama jo e poki ilo pi toki Python taso; `LICENSE` li lipu ken GNU AGPL v3; lipu ala li toki e lipu ken SPDX ante; ilo CI li awen pali e `go test ./...`, e ilo pi pali sin, e linja pali (workflow) pi lipu kasi pi ijo wile ala |
| **SUB-no-inbound-requirement** — ilo Node li pana e pali; ona li wile ala e lupa open pi toki kama (open inbound port), e nanpa tomo awen (static address) | `TestInvariant_SUB_no_inbound_requirement_NodeDialsOut` (`no_inbound_test.go`) | lipu SPEC §6 li awen toki e nasin pi kama jo (pull model), li awen toki e pali ale (operation) sama ilo Node → ilo insa; lupa sama (interface) pi ilo insa li awen sama (pinned); lupa sama sin li kama ala; poki ilo linja ala (wire package) li kama jo e poki ilo pi kulupu linja (networking package); ona ala li jo e nimi poki (field name) anu e nimi JSON (json tag) ni: ona li toki e nanpa tomo (address), e ilo nanpa (host), e lupa (port), e pini linja (endpoint), e nimi URL, e nanpa IP, e toki monsi (callback), e ilo kute pi lipu linja (webhook) (nimi pi ijo mute (plural) kin); ijo ala lon kulupu lipu li open e lupa kute (listening socket), li pana lon lupa kute pi kama jo tan ilo mama (inherited); lipu ala li kama jo e poki ilo pi kulupu linja kepeken nasin pi sitelen lili (dot-import); lon nasin tawa pi lipu sama (reference transport) la ilo Node pi lupa kute ala li pini e lipu pi ken pali (listing), e toki pi awen lon (heartbeat), e mani namako, e alasa pali (poll), e kama jo ala (decline), e toki pi pali pini (report); toki wan wan (call) li kepeken linja sin pi tawa weka (fresh outbound connection); ni li awen lon ante pi nanpa tomo. ijo pi pini ala (residual) pi jo nimi: ilo Agent pi ilo Node (node agent) pi ilo Cloudy li pali ala e sike pali (loop) ni lon tenpo ni; nasin NAT/CGNAT lon (real) li lukin ilo pi ilo Node mute (kipisi pali (Phase) 2); nimi ante pi nanpa tomo (address synonym) li awen tawa lukin jan (review); pali pi ma awen (storage) en pali pi sike pi ilo open (key lifecycle) li jo e awen pi lupa sama (interface pin) taso |

## ijo ni li lon ala ma pi kulupu lipu ni tan wile

kulupu lipu ni li esun **ala** pi jan kulupu (member economy); weka ni li nasin awen, li lupa (gap) ala: mani awen (escrow) li lon ala, mani tan jan kulupu (member-issued credit) li lon ala, toki awen pi sona jan (reputation covenant) li lon ala, lipu awen pi sitelen pini tan toki pi jan tu (dialog-sealed record) li lon ala, pini lawa utala (dispute adjudication) li lon ala. ijo ni li ijo pi kipisi sewi (kipisi sona, kipisi pi toki awen, kipisi esun), li lon lupa lukin, li MUST NOT tawa insa pi lipu kasi ni. nimi wan pi jan pali jo (single-participant-identity) kin li wile pi lupa lukin — kipisi ni li sona ala e jan a.

## ijo pi tenpo lili en ijo pi pini ala

ona li jo e nimi tan lawa pi toki lon (honesty rule) pi nasin JFA: pali lukin (worked example) li len e ma pi pakala ona la ona li pana e sona pi len taso.

- **`anchor/` li ijo open (stub); lipu sona pi poki ilo ona (package doc) li toki e ni kepeken nimi sitelen.** awen lon lipu (anchoring) pi toki pali (employment claim) (pali li kama, ijo pini li tawa, nanpa kepeken (meter)) — jan lukin li lukin e ona (witnessed), ona li kama suli taso (append-only) — li awen tawa tenpo kama, li pali pini ala. ona li lon ala la toki pi ilo insa pi pali pini li jo e wawa tan ona sama taso (self-attested) — ni li wile sona nanpa 6 pi pini ala (open problem) pi nasin JFA; ona li wan tawa wile sona nanpa 2 pi pini ala.
- **v0 li UNSTABLE.** selo toki (wire shape) li ken ante tawa tenpo v1; toki awen li lon ala tawa ni: ilo pi tenpo pini li awen pali kepeken ona (compatibility); ilo kepeken li awen e nimi open.
- **pali nanpa pi lawa sama (sovereign compute) li pana e ken weka ilo (mechanical exit), li pana ala e ken weka mani (economic exit)** (wile sona nanpa 7 pi pini ala). nasin insa ni li pana e selo tawa ni: tomo ilo (hosting) li ken kama lon ma wan mute seme (concentrated); ona li ken ala pana e mani tawa weka pi jan wan. ona li jo e nimi; ona li kama pona ala.
- **lukin pi ilo ante (independent verification) pi nasin ML-DSA-65.** lukin Python
  pi nasin sama (conformance check) li lukin e nanpa lili pi nasin wan
  pi nasin ML-DSA-65, e sitelen nimi Ed25519 pi tawa weka (outgoing) pi ante sin.
  lukin pi sitelen nimi ML-DSA-65 li kepeken `crypto/mldsa` pi toki Go. lukin pi ilo ante
  lon toki ilo ante (cross-language) pi sitelen nimi ni li awen pini ala.

## toki pi ijo wile (dependency declaration)

kulupu ilo pi lipu sama (reference library) li wile e toki Go 1.27.0 anu sin tawa
`crypto/mldsa`, li kepeken poki ilo pi toki Go taso. ilo CI li lukin e ni: kulupu lipu li
awen lipu kasi pi ijo wile ala.

## toki wile pi pana v0.5.0 (proposed release)

o pana e v0.4.0 lon open; ona li jo e ante pi selo pi toki pana (response framing).
v0.5.0 pi toki wile li pana e ma pi sitelen nimi (signing domain) pi nasin ML-DSA-65,
e ante sin pi kulupu pi ilo open pi jan pi ilo suli (operator) ni: sitelen nimi Ed25519
li pana e ken tawa ona (authorized). ona li awen e nanpa lili pi sitelen nimi Ed25519
pi tenpo ni, li wile e toki Go 1.27. o pali wan e ante sin pi ilo Cloudy,
e ante sin pi ilo SoHoLINK; ni li pini la o open e kulupu nasin sin.

## wan pi nasin tawa (transport binding) pi toki pana pi lipu sama (reference response)

lipu SPEC §7.1 li wan e toki pana JSON pona (successful response) tawa lipu ale wan taso
(complete document). `TestHandlerEncodesOneSuccessfulDocument` li lukin e toki pana pali
pi ilo insa, e toki pana ona pi mani namako.
`transport/httpjson/client.go` li wawa e pini EOF, li weka e ijo pini pi kipisi taso
(partial result); `TestClientCompleteResponse`, `TestClientDoesNotReturnPartialResponse`,
en `TestClientResponseVectors` li lukin e ni. `MaxResponseBytes` li selo suli (budget)
pi sijelo pi toki pana pona (success body); ona li lon ilo wan taso (local), li lon tan
wile taso (opt-in); ona li lawa ala pi kulupu linja ale (network-wide rule) tawa ken kama
(admission) anu nanpa pali (job count). `TestClientSuccessBudget`,
`TestClientOverflowBeforeDecoding`, `TestClientResponseReadFailure`,
`TestClientResponseErrorWithFinalJSONBytes`, `TestClientChunkedSignedResponse`, en
`TestClientCancellationWhileReadingResponse` li lukin e lukin lipu pi selo suli (bounded
read), e weka pi ijo awen (cleanup), e awen pi sitelen nimi (signature preservation),
e pini weka (cancellation). ilo CI li pali e `testdata/reproduce_responses.py` tawa ni:
ilo ante li lukin e selo (framing), e selo pali (operation shape), e selo suli kepeken
ijo pi lukin ilo (fixture) pi kulupu ale (shared). ilo CI li pali kin e
`testdata/reproduce_spec.py` lon pali ante (separately) tawa pali sin pi nanpa lawa
pi sitelen nimi pi nasin wan (canonical signing vector).

pana (release) **v0.4.0** pi kulupu lipu li jo e selo ni, e lukin pi wawa mute (stricter
verification) pi tenpo pi sitelen nimi (signed time). `time.Time` pi nanpa ala pi toki Go
(sike suno 1) li weka. open pi tenpo Unix (epoch) li pona. ante lon monsi pi pana v0.4.0
la ilo pi sitelen nimi pi lipu sama (reference signer) li weka e sitelen nimi (clear)
tawa tenpo ni: ona li lon ala insa pi kipisi tenpo lili (nanosecond) pi tenpo Unix lon
nanpa pi kipisi lili 64 (bit) ni: ona li ken lili tan ala (signed); ni li lon tawa nasin
Ed25519, tawa nasin ML-DSA-65. ma toki (message domain) pi tenpo ni, en poki pi nasin wan
(canonical field) pi toki pona (valid message), en sitelen nimi pi toki pona li ante ala.

## lukin pi pali awen (reliability check)

[RELIABILITY.md](RELIABILITY.md) li wan e lukin pi nasin tawa (transport), e lukin
pi ijo kama pi selo ike (malformed input) tawa toki lawa pi ilo wan taso (local command),
tawa `.github/workflows/reliability.yml`: lukin ilo pi alasa pakala pi tenpo sama
(race-enabled test), ijo luka pi lukin nasa (fuzz target) pi selo suli (bounded), en ijo
kama pakala awen (retained failure input). lukin JSON (decoding) taso li pana ala e sona
pi lon toki (authenticate), li pana ala e sona pi pona toki (validate); wan nimi pi ilo
Node (node identity binding), sona pi pana sin (replay state), en alasa pi ilo open pi
tenpo ni (current-key resolution) li awen wile pi ilo insa anu ilo poka insa
(coordinator/middleware obligation).

## toki pi ilo esun ni taso (lon pini, tan lawa nanpa)

ilo SoHoLINK li ilo insa pi lipu sama (reference coordinator); ilo Cloudy li lupa lukin pi lipu sama (reference frontend). ona tu li kepeken kulupu lipu ni lon nimi open pi nanpa nasin (published version tag). nasin insa li pana ala e ken sewi (privileged) tawa ona tu: ilo ale pi nasin sama (conformant implementation) li ken kama lon ma pi wan ona.
