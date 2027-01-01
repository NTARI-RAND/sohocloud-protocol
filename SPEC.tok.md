# sohocloud-protocol — lipu lawa pi nasin sama (toki pona)

> **toki lili pi lipu ni:** lipu ni li lipu pi kulupu, li tan nasin NTARI "P2-002". lipu suli li lipu Inli "SPEC.md" (tenpo pi 2026-12-31). ilo sona li pali e lipu ni; kulupu li wile lukin e ona kepeken nasin "P2-002" kipisi "3.1".
>
> **Note:** This is a community rendering under NTARI policy P2-002. The authoritative document is the English original SPEC.md (snapshot 2026-12-31). Machine-assisted draft pending community review per P2-002 section 3.1.
>
> sina lukin e pakala lon toki ni la o pona e ona: o pali e "fork" lon
> <https://github.com/NTARI-RAND/sohocloud-protocol>, o pana e "pull request". pana sina
> li pona tawa mi mute.
>
> **lipu Inli li lawa.** lipu ni li tawa lukin, li tawa ala sona pi nasin lawa: lipu ni li ante tan `SPEC.md` la lipu Inli li lawa. nimi lawa (MUST, MUST NOT, SHOULD, SHOULD NOT, MAY), nimi pi poki sona, nimi sitelen en nimi ilo li awen lon toki Inli, tan ni: ona li lipu lawa pi nasin sama.

---

nanpa nasin: **v0 (UNSTABLE)** — selo toki en nasin wan pi nanpa lili (canonical byte
format) li ken ante tawa tenpo pi v1; toki awen li lon ala tawa ni: ilo pi tenpo pini li
awen pali kepeken ona (compatibility).

lipu ni li lawa (normative), li ijo wile pi pali ilo (build deliverable); ona li kama ala
lon pini pali sama ijo lili. jan li ken ala pali e ilo tan lipu lawa pi ken lukin taso, li
wile lukin e lipu ilo (source) pi kulupu lipu ni (module), la ken AGPL pi tu pi kulupu
linja (fork) li jo e ala. ijo ale lon anpa li jo e sitelen MUST / MUST NOT la ona li wile
pi nasin sama (conformance requirement); ante li pakala e wile wan la ijo sin li nanpa
nasin lili ala pi nasin insa ni (protocol); ona li nasin insa ante.

---

## 1. ma pi lipu ni

nasin insa ni li lawa e **kipisi pi pali wan lon kipisi ilo** (substrate coordination
layer): nasin seme la ilo ante li sona e ilo Node (node), nasin seme la ilo Node li toki e
ni: ona li wile pali e pali seme, nasin seme la pali li kama tawa ona, nasin seme la toki pi
pali pini li kama tan ona. ijo tu wan li toki kepeken nasin insa ni:

- **ilo Node** — ilo ni: jan pi kulupu linja li jo e ona. ona li pana e pali nanpa (compute)
  anu e sitelen ijo (physical print), anu e ona tu. ilo Node li jo e nimi ona (identity), li
  sitelen e nimi ona lon ijo ale ni: ona li pana e ona. ona li lawa e ona sama (sovereign):
  ona li wile pali tawa ilo insa seme la ona li pali tawa ilo insa ni, li ken weka tan ilo
  insa ale.
- **ilo insa** (Coordinator) — ona li wan e lipu pi ken pali (listing) tawa pali, li awen e
  sona pi pini pali. ni li nasin pali (role); ilo ante li ken kama lon ona (pluggable). ilo
  SoHoLINK li ilo insa pi lipu sama (reference); lupa lukin MAY lawa e ilo insa pi ona sama
  anu wan e pali tawa ilo Node lon nasin pi ona sama (directly).
- **lupa lukin** (Frontend) — ma ni la jan kulupu li esun. ona li kama jo e pali wan kepeken
  lupa sama (interface).

**ijo ni li lon ala ma pi lipu ni; ni li tan wile.** nasin insa ni li ijo ALA ni: esun pi
jan kulupu pi nasin JFA (Janus-Facing Architecture). ona li toki ala e mani awen (escrow), e
mani tan jan kulupu (member-issued credit), e toki awen pi sona jan (reputation covenant), e
lipu awen tan toki pi jan tu (dialog-sealed record), e pini utala lawa (dispute
adjudication). ijo ni li ijo pi lupa lukin wan wan. ilo insa li pana e mani pi ma suli
(fiat) tawa ilo Node ona (sama pana mani Stripe pi ilo SoHoLINK) la ni li esun pi *kipisi
ilo*; ona kin li lon ala ma pi lipu lawa ni.

---

## 2. nimi en wan nimi (binding)

ilo Node li jo e nimi `NodeID` — ni li linja sitelen awen (string); ilo Node li pana e ona
tawa ona sama.

nimi pali (workload identity) pi ilo Node li lipu SVID pi nasin SPIFFE; ona li kama lon
nasin (path) ni taso:

```
/node/<NodeID>
```

ilo insa li pana e ken tawa toki wile (request) sama toki tan ilo Node kepeken nasin ni: ilo
pi toki wile li jo e nasin SPIFFE pi lon sona (authenticated); ilo insa li lukin sama e
nasin ni tawa `/node/<NodeID>`; `NodeID` ni li nimi lon toki wile.

- nimi SPIFFE li lon ala la ilo insa MUST weka e toki wile kepeken **401**.
- nimi li lon, taso nasin ona li sama ala `/node/<NodeID>` lon sitelen ale la ilo insa MUST
  weka e toki wile kepeken **403**.
- ilo insa MUST NOT kama jo e "lipu SVID pona ale" sama ken tawa toki wile ni: ona li toki
  e nimi pi ilo Node ante. ni li nasin pi kepeken nimi ante (impersonation vector).
- wan nimi MUST kama tan pali pi linja sitelen kepeken nasin pi ante ala (deterministic);
  ona li kama ala lon tenpo ale tan alasa pi ilo Node wan wan lon ma awen pi ken ante
  (mutable storage). lukin li kama tan poki (field) ni taso: ona li jo ala e ijo lon tenpo
  ale, la lukin ni li pali ala (inert); jan MUST NOT pilin e ni: ona li selo awen (security
  boundary).

nasin insa li pana ala e ilo open pi jan ale (public key). ilo insa li kama jo e ilo open
lukin (verification key) pi ilo Node lon nasin ante pi lon ala linja (out of band): kama
awen (registration), ijo SVID, anu lipu nimi (registry).

---

## 3. nasin wan pi sitelen nanpa lili (tawa sitelen nimi)

toki ale pi sitelen nimi (signature) la sitelen nimi li kama lon **nanpa lili pi nasin wan**
ona (canonical bytes); poki `Signature` li WEKA tan pali pi nanpa lili ni. lon ma v0 pi
nanpa wan (domain) la sitelen nimi li kepeken nasin **Ed25519**. kulupu nasin ML-DSA-65
(suite) li kepeken nasin sama pi sitelen poki, li kepeken ma pi nanpa nasin ni: §12 li toki
e ona.

sitelen nimi li kama ALA lon nasin JSON anu lon nasin sitelen ante pi nasin tawa (transport
encoding). ona li kama lon nasin ni lon anpa: ona li ante ala (deterministic), li jo e suli
lon open (length-prefixed); tan ni la sitelen nimi li awen sama lon ilo ale (platform), lon
nanpa nasin ale pi toki Go, lon toki ilo ale.

kule anpa (primitive), lon nasin sama ale pi poki pi toki ale lon §4:

- **nanpa LEB128 pi suli ante (unsigned LEB128 varint)** — kule anpa pi suli en mute;
  `string`, `bytes`, en `repeated` li kepeken ona. ona MUST kama sitelen kepeken nasin ni
  lon toki ilo ale: o kama jo e nanpa ni: ona li lili ala tan ala (unsigned); o pana e
  kipisi lili (bit) 7 lon nanpa lili wan, kulupu pi suli lili li nanpa wan (kulupu pi lili
  open, little-endian); o open e kipisi lili sewi (`0x80`) pi nanpa lili ale pi pini ALA,
  tawa sitelen pi kama pi nanpa lili ante (continuation); kipisi lili sewi pi nanpa lili
  pini li open ala. nanpa `0` li kama nanpa lili wan `0x00`. ni li sama ale sitelen ni:
  `encoding/binary.PutUvarint` pi toki Go li pali e ona; nimi Go ni li ilo pi lukin sin taso
  (cross-check), li toki lawa ala. (pali lukin: `300` = `0b100101100` → kipisi lili anpa 7
  `0101100` kepeken sitelen pi kama ante → `0xAC`, kipisi lili sewi `0000010` lon pini →
  `0x02`; ni li pana e `AC 02`.)
- **nimi ma (domain tag)** — nanpa lili pi nasin wan pi toki ale li open kepeken linja
  sitelen pi nimi ma; nimi ma ale li ante tan ante (o lukin e §4). nimi ma MUST kama sitelen
  kepeken nasin **linja sitelen** lon anpa — ni li ni: nanpa LEB128 pi suli ante li toki e
  mute pi nanpa lili UTF-8 ona; lon monsi la nanpa lili UTF-8 ona li kama — sama ale poki
  ante pi linja sitelen; nanpa lili ala pi pini linja (null terminator) li lon ala, nasin
  ante (special casing) li lon ala. nimi ma li ante la sitelen nimi lon kule toki wan
  (message type) li ken ala tawa kule toki ante.
- **linja sitelen (string)** — nanpa LEB128 pi suli ante li toki e mute pi nanpa lili; lon
  monsi la nanpa lili UTF-8 taso li kama. linja sitelen pi ijo ala (empty string) MUST kama
  nanpa lili wan `0x00` (suli li ala, ijo insa li lon ala).
- **kulupu pi nanpa lili (bytes)** — nanpa LEB128 pi suli ante li toki e mute pi nanpa lili;
  lon monsi la nanpa lili taso li kama. (poki `Signature` li kama ala sitelen lon tenpo ale;
  ona li weka.)
- **nanpa lon (bool)** — nanpa lili wan: `0x00` (lon ala) anu `0x01` (lon) taso; nanpa ante
  ala pi nanpa lili li pona.
- **int64 / uint64** — nanpa lili 8 lon tenpo ale, kepeken nasin pi suli open (big-endian:
  nanpa lili pi suli nanpa wan li lon open). `int64` MUST kama sitelen sama nanpa `uint64`
  pi nasin ni (two's complement): nanpa li lili tan ala la o pana e 2⁶⁴ tawa ona; lon monsi
  la o pana e nanpa lili 8 kepeken nasin pi suli open. tan ni la `-1` →
  `ff ff ff ff ff ff ff ff`, `-2` → `ff ff ff ff ff ff ff fe`, en `int64` pi lili nanpa wan
  (`-9223372036854775808`) → `80 00 00 00 00 00 00 00`. nasin pi sitelen anpa en suli
  (sign-magnitude) li lon ala, nasin pi tawa poka tu (zigzag) li lon ala, suli ante
  (variable length) li lon ala.
- **tenpo (time)** — tenpo wan sama `int64` pi **kipisi tenpo lili (nanoseconds)** pi tenpo
  Unix UTC (kepeken nasin int64 lon sewi, kepeken nasin pi suli open, nanpa lili 8). sona ma
  (location) en sona pi ilo tenpo pi kama suli taso (monotonic clock) li weka. suli lili pi
  kipisi tenpo lili li awen sama ale; nanpa MUST NOT kama kipisi tawa kipisi tenpo pi suli
  mute (micro- anu milliseconds). ni li awen pona lon tawa en kama pi nasin tawa JSON
  (round-trip), li ante ala tan ma tenpo (time zone). tenpo li lon ala insa pi ken sitelen
  pi `int64` pi kipisi tenpo lili pi tenpo Unix UTC (ni li poka pi sike suno 1678–2262) la
  ona li lon ala ma pi v0, li MUST kama pakala sitelen (encoding error); ona li kama ala
  nanpa sike (wrapped), li kama ala nanpa selo (clamped). ilo sitelen pi lipu sama
  (reference encoder) li wawa e ni: `canon.Buffer.Time` li pana ala e ijo, li awen e
  `canon.ErrTimeOutOfRange` (sina ken kama jo e ona kepeken `Buffer.Err()`), li pana ala e
  nanpa sike; tan ni la tenpo tu pi weka pi sike suno ~584 li ken ala kama nanpa lili sama
  lon tenpo ale. ilo pana (producer) MUST weka e tenpo ale pi insa ni ala; ni li pini la
  ona li ken sitelen e nimi. ilo lukin (verifier) MUST weka e tenpo ale pi insa ni ala; ni
  li pini la ona li ken lukin e sitelen nimi. ilo pi lipu sama (reference implementation)
  li kepeken `canon.ValidTime` tawa lukin tu ni. `time.Time` pi nanpa ala pi toki Go (sike
  suno 1) li lon ala insa ni. open pi tenpo Unix (epoch: nanpa ala pi kipisi tenpo lili pi
  tenpo Unix) li lon insa ni.
- **poki mute (repeated field)** — nanpa LEB128 pi suli ante li toki e *mute* (nanpa pi ijo
  kulupu ale), li kama sitelen NANPA WAN; lon monsi la poki pi ijo kulupu ale (element) li
  kama sitelen lon nasin ona, lon insa ale (inline), kepeken nasin pi kule anpa lon sewi.
  tan ni la ijo kulupu pi poki mute li linja sitelen la ona li jo e suli lon open sama linja
  sitelen ante ale; poki pi kulupu insa (nested struct) li kama lon nasin ni: §4 li pana e
  ona tawa ijo kulupu ni. ijo kipisi (separator) li lon ala insa pi ijo kulupu tu, ijo
  pini (terminator) li lon ala monsi pi ijo kulupu pini. mute `0` li nanpa lili wan `0x00`;
  ijo kulupu ala li lon monsi ona.

ilo lukin li pali sin e nanpa lili pi nasin wan tan poki pi toki kama, li lukin e sitelen
nimi ed25519 kepeken ilo open pi jan ale ni: ona li kama jo e ona. sitelen nimi li jo ala e
suli `ed25519.SignatureSize` (64) la ilo lukin MUST weka e ona; ni li pini la lukin li ken
open.

nanpa lili pi nasin wan pi toki wan li ni **taso**: nimi ma li lon open; lon monsi ona la
poki ale pi toki `Order:` pi toki ni lon §4 li kama lon nasin ona; nasin pi kule anpa ona
lon sewi li sitelen e poki ale. selo ala li lon (outer framing): nanpa lili pi nanpa nasin
li lon ala open, nanpa pi suli ale li lon ala sinpin toki, nanpa lili ala li lon monsi pi
poki pini. kulupu `Order:` lon §4 li jo e ale, li lawa — **poki pi sitelen nimi** pi toki
ni TASO li poki weka; poki ale lon nanpa lili pi nasin wan li jo e nimi lon kulupu ni. tawa
toki lawa luka luka tu pi §4 (core message) la poki weka wan ni li `Signature`. toki pi jan
pi ilo suli (operator) pi kipisi C (Layer C) lon §11 li jo e sitelen nimi **tu** (`Sig0` en
`Sig1`) lon nanpa lili sama pi nasin wan; ona tu li weka sama ale `Signature` lon ni; sama
`Signature` la ona tu li lon ala toki `Order:`. tan ni la ilo lukin li pali sin e nanpa
lili la ona li sitelen ala e poki pi sitelen nimi lon ona lon tenpo ale; toki li jo e
sitelen nimi wan anu tu la ni li sama.

---

## 4. toki

tawa toki ale: nimi ma ona, poki ona lon nasin poki pi nasin wan (canonical order), en ni:
ilo seme li sitelen e nimi lon ona. nanpa tenpo ale (timestamp) li kepeken nasin `time` lon
§3.

toki `Order:` lon anpa li lawa WAN TASO pi nasin poki pi nasin wan; ona li lawa kin e nasin
pi poki pi kulupu insa (sama ni: `Capacity.VCPUs` li lon sinpin pi `Capacity.MemMB`, ilo ale
pi sitelen ijo (printer) li `Kind`, lon monsi la `Model`). jan pali (implementer) MUST
sitelen e poki lon nasin pi toki `Order:`, li MUST NOT kama sona e nasin poki tan ijo ante.
o sona e ni: lipu lukin `testdata/vectors.json` (§10) li pana e `fields` pi toki ale lon
**nasin pi sitelen open pi nimi poki (alphabetical key order) tawa lukin pona; ni li nasin
sitelen pi nasin wan ALA** — sina kepeken nasin pi nimi poki JSON la nanpa lili li kama
ike, sitelen nimi li kama pakala.

### 4.1 CapabilityListing — ilo NODE li sitelen e nimi
nimi ma: `sohocloud/listing/v0`

Order: `NodeID` (string), `Class` (string), `Printers` (repeated: `Kind` string,
`Model` string), `GPUs` (repeated: `API` string, `Model` string, `VRAMMB`
int64), `Capacity.VCPUs` (int64), `Capacity.MemMB` (int64),
`Capacity.DiskMB` (int64), `Capacity.StorageCommitMB` (int64),
`Capacity.PrintQPS` (int64), `OptIn.Compute` (bool), `OptIn.Print` (bool),
`OptIn.Storage` (bool), `IssuedAt` (time), `Seq` (uint64).

`Class` ∈ {`micro`, `standard`, `server`}. `Kind` ∈ {`traditional`, `threed`}.
`API` ∈ {`vulkan`, `nnapi`, `cuda`, `metal`}.

`Capacity.DiskMB` li ma pi tenpo lili (scratch space); pali li ken kepeken ona lon tenpo
pali ona; `Capacity.StorageCommitMB` li ma awen pi tenpo suli; ilo Node li toki awen e ni:
ona li awen e ma ni tawa kulupu linja (awen pi kipisi pi sona awen, shard hosting). ona tu
li ante tan wile; tan ni la ilo Node li ken pana e wan, li wile ala pana e ante. nasin seme
la jan li len e sona awen (encrypted), li kipisi e ona (sharded), li lukin e pona ona
(audited)? ni li pali pi lupa lukin anu ilo pali (agent), li lon ala nasin insa ni — pali
wan taso; linja li tawa ala e sona awen lon tenpo ale.

ilo Node li toki e ilo GPU la ni li kama wile (opt-in) ona tawa pali GPU: lipu pi ken pali
li jo ala e `GPUs` la ona li kama jo ala e pali GPU; ilo Node li wile weka e ilo GPU la ona
li pana ala e ona lon lipu kama pi ken pali.

`Seq` li kama suli taso (strictly monotonic) lon ilo Node wan. lipu pi ken pali li jo e
`Seq` ni: ona li suli ala tan nanpa pini pi ilo Node ni lon lukin pi ilo insa, la ilo insa
MUST weka e lipu ni (awen tan pana sin en tan tawa monsi; replay/rollback protection).

`OptIn` li **toki taso** (advisory) (o lukin e §5.1).

### 4.2 Heartbeat — ilo NODE li sitelen e nimi
nimi ma: `sohocloud/heartbeat/v0`

Order: `NodeID` (string), `SentAt` (time), `Seq` (uint64).

nasin `Seq` sama pi kama suli taso, sama §4.1.

### 4.3 Assignment — ilo INSA li sitelen e nimi
nimi ma: `sohocloud/assignment/v0`

Order: `JobID` (string), `NodeID` (string), `Spec.Workload` (string),
`Spec.Image` (string), `Spec.Args` (repeated string), `Spec.PrinterKind`
(string), `Spec.GPUAPI` (string), `Spec.GPUMinVRAMMB` (int64),
`Fee.ContributorShareBps` (int64), `Fee.PlatformFeeBps` (int64),
`OfferedAt` (time).

`Spec.GPUAPI` ∈ {``, `vulkan`, `nnapi`, `cuda`, `metal`} — ni li toki lili pi nasin tawa
(routing hint), li toki taso, sama `PrinterKind`; ona li jo e ala la pali li wile ala e ilo
GPU; tenpo ni la `GPUMinVRAMMB` MUST kama `0`.

nasin mani (fee terms) li lon insa toki (inline); tan ni la ilo Node li lukin e kipisi mani
(split); ni li pini la ona li pana e toki awen (commit). lon nasin pi kama jo (pull model)
la toki ante pi kama jo pali (accept message) li lon ala.

### 4.4 Decline — ilo NODE li sitelen e nimi
nimi ma: `sohocloud/decline/v0`

Order: `JobID` (string), `NodeID` (string), `Reason` (string), `DeclinedAt`
(time).

`Reason` ∈ {`local_policy`, `capacity`, `unavailable`}. `local_policy` li nasin pi weka wile
(opt-out) (o lukin e §5.1).

### 4.5 JobReport — ilo NODE li sitelen e nimi
nimi ma: `sohocloud/jobreport/v0`

Order: `JobID` (string), `NodeID` (string), `ExitCode` (int64), `FailureCause`
(string), `TmpfsExhausted` (bool), `StartedAt` (time), `FinishedAt` (time).

toki ni pi pali pini (report) li jo e sitelen nimi, li ijo lon (fact); nanpa kepeken
(metering) en pana mani (payout) li kama tan ona. poki ona li sama lukin pi pini pali
(completion parse) pi ilo pi tawa pali (executor); lukin ni li pali lon ilo SoHoLINK lon
tenpo ni.

### 4.6 FeeDeclaration — ilo INSA li sitelen e nimi
nimi ma: `sohocloud/fee/v0`

Order: `CoordinatorID` (string), `Terms.ContributorShareBps` (int64),
`Terms.PlatformFeeBps` (int64), `EffectiveAt` (time), `Seq` (uint64).

`ContributorShareBps + PlatformFeeBps` SHOULD sama `10000`.

### 4.7 StorageLease — ilo INSA li sitelen e nimi
nimi ma: `sohocloud/lease/v0`

Order: `LeaseID` (string), `NodeID` (string), `ShardRef` (bytes),
`SizeClass` (int64), `Fee.ContributorShareBps` (int64),
`Fee.PlatformFeeBps` (int64), `IssuedAt` (time), `ExpiresAt` (time),
`Seq` (uint64).

awen sona (storage) li ESUN PI TENPO AWEN (lease), li pali ala: ona li wile awen (ongoing
obligation) ni: o awen e kipisi len wan pi sona awen (sealed shard) lon tenpo pi pini sona
(bounded term). `ShardRef` li nimi pi ijo insa (content address) pi nanpa lili 32; insa ona
li ken ala lukin (opaque). `SizeClass` li suli pi ijo insa (payload) lon kulupu pi suli
sama (quantized) — nasin insa MUST NOT tawa e suli lon pi ijo awen, e sona awen; len
(encryption), ijo namako tawa suli (padding), en kipisi (sharding) li pali pi lupa lukin
lon sewi pi insa lili ni (waist). awen sin (renewal) li `StorageLease` sin tawa `LeaseID`
sama; `Seq` ona li suli tan nanpa pini (nasin sama pi tawa monsi lon §4.1). nasin mani li
lon insa toki, sama §4.3.

### 4.8 LeaseDecline — ilo NODE li sitelen e nimi
nimi ma: `sohocloud/lease-decline/v0`

Order: `LeaseID` (string), `NodeID` (string), `Reason` (string),
`DeclinedAt` (time).

`Reason` ∈ {`local_policy`, `capacity`, `unavailable`}; `local_policy` li nasin pi weka wile
(§5.1) tawa awen sona, sama ale ni: §4.4 li nasin ni tawa pali.

### 4.9 LeaseRelease — ilo NODE li sitelen e nimi
nimi ma: `sohocloud/lease-release/v0`

Order: `LeaseID` (string), `NodeID` (string), `ReleasedAt` (time).

ilo Node li ken pini e awen lon tenpo ale (lawa pi ona sama li jo kin e ken weka). toki pi
pini awen (release) li jo e sitelen nimi, li pini e nanpa kepeken ona; pana sin pi kipisi
ni lon ma ante li pali pi lupa lukin.

### 4.10 ProofChallenge / ProofResponse — ilo NODE li sitelen e nimi lon toki pana
nimi ma (toki pana): `sohocloud/proof/v0`

`ProofChallenge{LeaseID, Offset, Length, Nonce (16 bytes), IssuedAt}` li jo ALA e sitelen
nimi: ilo Node li kama jo e toki lukin (challenge) kepeken alasa pi tenpo mute (polling)
lon linja pi lon sona (nasin pi kama jo); toki lukin la jan ala li toki awen e ijo. ijo pi
sitelen nimi li toki pana (response).

toki pana la Order: `LeaseID` (string), `NodeID` (string), `Offset` (int64),
`Length` (int64), `Nonce` (bytes), `Digest` (bytes), `RespondedAt` (time).

`Digest` MUST kama tan pali nanpa ni taso:
`SHA-256(Nonce || uint64be(Offset) || uint64be(Length) || sealed[Offset : Offset+Length])`
lon nanpa lili pi kipisi len pi sona awen. toki pana li toki sin e insa lukin (challenged
range) e nanpa pi kepeken wan (nonce); tan ni la ona li wile ala e ijo ante, li ijo lon pi
nanpa kepeken; jan li ken ala weka e lon ona (non-repudiable) — ona li sama §4.5 tawa awen
sona. ilo lukin MUST weka e toki pana ni: ilo lukin li kama jo e `(LeaseID, Nonce)` ona lon
tenpo pini: ilo li ken kepeken nanpa pi kepeken wan lon tenpo wan taso; ni li pakala e
nasin pi pana sin pi toki pana awen (replay).

### 4.11 KeyRotation — ilo open pi TENPO NI pi ilo Node li sitelen e nimi
nimi ma: `sohocloud/node-rotate/v0`

Order: `NodeID` (string), `NewPublicKey` (bytes), `Algo` (string),
`RotatedAt` (time), `Seq` (uint64).

jo pi ilo open pi kama weka (outgoing key) li pana e ken tawa toki pi ilo open kama
(successor). ilo lukin MUST lukin e sitelen nimi kepeken ilo open ni: ona li jo e ona tawa
ilo Node lon tenpo ni (ante ilo (rotation) li jo e sitelen nimi tan ilo open kama la ilo
open kama li pana e ona sama; ante ilo ni MUST pakala), MUST wawa e `Seq` pi kama suli taso
lon ilo Node wan, MUST weka e ante ilo ni: `NewPublicKey` ona li ilo open pi selo pona ala
(well-formed) tawa `Algo` (tawa `ed25519`: nanpa lili 32 taso ala), anu ilo lukin li sona
ala e `Algo` ona — ni ala la ilo lukin li open lukin e toki kama kepeken `NewPublicKey` pi
selo ike, li pakala. lukin ale ni li pona la, lon tenpo ni taso la, ilo lukin li open lukin
e toki kama pi ilo Node kepeken `NewPublicKey`. nimi ma `/v0` li ken e `ed25519`; nimi ma
`/v1-mldsa` li ken e `ml-dsa-65` (§12). ona tu ale li toki e ilo open kama pi kulupu nasin
ona.

### 4.12 KeyRevocation — ilo open ni li sitelen e nimi: ona li kama PINI
nimi ma: `sohocloud/node-revoke/v0`

Order: `NodeID` (string), `RevokedPublicKey` (bytes), `RevokedAt` (time),
`Seq` (uint64).

ni li moli e ilo open; ilo open kama li lon ala. ilo lukin MUST lukin e sitelen nimi
kepeken ilo open pi `NodeID` ni: ilo lukin li **pilin pona tawa ona lon tenpo ni**; ilo
lukin MUST wile e ni: `RevokedPublicKey` li sama ilo open ni pi pilin pona. ilo lukin li
kute e pini ilo (revocation) tawa ilo open ni taso: pini ilo li toki e nimi ona, li moli e
ona. ni li wan pi awen tan kepeken ike (anti-abuse binding): jan ante (stranger) li ken
sitelen e nimi ona sama lon pini ilo, li ken pana e `NodeID` pi ilo Node ante (victim) e
ilo open pi ona sama lon `RevokedPublicKey`; taso ilo open ni li ilo open ala ni: ilo insa
li pilin pona tawa ona tawa ilo Node ante ni; tan ni la lukin sama (equality check) li
pakala, pini ilo li kama weka — jan li jo ala e ilo open pi tenpo ni pi ilo Node la ona li
ken ala weka e ilo Node tan linja. (lipu pi tenpo pini li toki e ni: "o kute lon ken ale";
toki ni li pini — wan tawa ilo open pi pilin pona li ijo wile.) ilo open pi tenpo ni li lon
la nasin sona pona pi pini ilo li ni: "o pini e pilin pona tawa ilo open ni". pini ilo li
pini la kama sin (re-enrollment) li lon nasin ante pi lon ala linja; ona li kepeken nasin
sama pi kama nanpa wan; ona li toki linja ala lon tenpo ale: jan pi lanpan ilo open li ken
pali e toki linja kepeken nimi ante (forge).

---

## 5. nasin awen (invariant)

### 5.1 weka wile li wawa lon ilo Node ona, li wawa ala lon linja lon tenpo ale
`CapabilityListing.OptIn` en toki lili pi nasin tawa lon `JobSpec` li **toki taso**. ilo
insa li selo awen ALA tawa weka wile. ilo Node MUST wawa e weka wile kepeken lipu ken
(allowlist) pi ona sama; ona li pilin pona tawa lipu ni lon ma ona. ilo Node MUST weka e
pali ni: nasin pi ma ona (local policy) li ken ala e ona — kepeken
`Decline{Reason: local_policy}` — toki pini ona en pana pi ilo insa li ante ala e ni.

### 5.2 nasin pi wan pali (matching) li lon ala nasin insa
lupa `Coordinator` li pana ala e sona ni: ilo seme li nanpa wan (ranking), ilo seme li jo e
nanpa pona seme (scoring). nasin seme la ilo insa li pana e pali seme tawa ilo Node seme?
ni li ijo len pi ilo insa ni (private). nasin insa MUST NOT kama jo e poki sin ni: ona li
lawa e wan pali. tan ni: poki ni li wan wawa e ilo kepeken (consumer) tawa nasin pi ilo
insa wan, li pakala e ken weka (leaveability); lupa li lon tawa awen e ken weka ni.

### 5.3 nasin mani li ken lukin, li ante ala e tenpo pini
nasin mani pi ilo insa li kama lon lukin pi jan ale sama `FeeDeclaration`; ona li jo e
sitelen nimi, e nanpa tenpo. nasin mani MUST NOT ante tawa tenpo pini (retroactive) lon pali
ni: ilo insa li pana pini e ona; ante li toki sin pi sitelen nimi; `EffectiveAt` ona li lon
tenpo kama. tan ni la jan li ken utala e nasin mani; ona li len ala (ijo pi pini ala #7).

### 5.4 ilo insa li nasin pali; ona li ma insa wan (hub) ala
ilo Node anu lupa lukin li wile e ijo la ijo ni li ken ala tawa lon ilo insa wan *taso*.
ilo Node MAY pali tawa ilo insa mute; lupa lukin MAY lawa e ilo insa pi ona sama anu wan e
pali lon nasin pi ona sama. lon ma ilo (deployment) la ilo insa wan li ken ala weka lon
pali lon la ni li kama sin pi lawa wan (recentralization); ma ilo ni MUST jo e sitelen pi
nimi ni, e nasin tawa ijo ante.

### 5.5 nanpa linja pi kama suli taso
nanpa `Seq` pi ilo Node (lon lipu pi ken pali, lon toki lon (heartbeat)) li kama suli taso
lon ilo Node wan. ilo insa MUST weka e `Seq` pi kama suli ala.

---

## 6. pali pi ilo insa (nasin pi kama jo)

nasin li **kama jo** (pull): ilo insa li open ala e toki tawa ilo Node lon tenpo ale. pali:

| pali            | nasin tawa          | insa toki / pini pali                |
|-----------------|---------------------|--------------------------------------|
| `SubmitListing` | ilo Node → ilo insa | `CapabilityListing`                  |
| `Heartbeat`     | ilo Node → ilo insa | `Heartbeat`                          |
| `PollJobs`      | ilo Node → ilo insa | `NodeID` → `[]Assignment`            |
| `Decline`       | ilo Node → ilo insa | `Decline`                            |
| `ReportJob`     | ilo Node → ilo insa | `JobReport`                          |
| `Fees`          | jan ale → ilo insa  | → `FeeDeclaration`                   |

ilo insa MUST kepeken wan nimi pi §2 tawa `PollJobs` (tawa pali ale kin ni: ona li toki e
nimi pi ilo Node); ni li pini la ona li ken pali. ilo insa li open ala e toki tawa ilo Node
lon tenpo ale; tan ni la lipu ni li wile ala toki e ilo pali lon poka pi ilo Node
(node-side service).

---

## 7. nasin tawa

nasin HTTP+JSON li nasin tawa **pi lipu sama** (`transport/httpjson`); ona li linja sama
ALA. kulupu lawa ala pi lipu ilo (core package) li kepeken ona. ilo pi nasin sama MAY
kepeken nasin tawa ale: ona li pali e pali pi ilo insa lon nanpa lili pi nasin wan pi §3.
nasin JSON li nasin sitelen pi nasin tawa taso; sitelen nimi li kama ala lon nasin JSON lon
tenpo ale; tan ni la nasin tawa ante li ken pali lon poka pi ilo ante; sitelen nimi li wile
ala kama sin.

lupa HTTP+JSON pi lipu sama (endpoint):

```
POST /v0/listing     body: CapabilityListing   -> 204
POST /v0/heartbeat   body: Heartbeat           -> 204
GET  /v0/jobs?node_id=<id>                      -> 200 []Assignment
POST /v0/decline     body: Decline             -> 204
POST /v0/report      body: JobReport           -> 204
GET  /v0/fees                                   -> 200 FeeDeclaration
```

wan nimi SPIFFE (§2) li kama tan ilo lon insa (middleware) lon sinpin pi ilo pi kama jo
(handler); ilo pi kama jo pi lipu sama li alasa e nasin pi toki wile (route), li kama sona
e sitelen JSON (decode). ona li pana e pali ni tawa pali ilo pi ilo insa (implementation):
lukin pi toki pi sitelen nimi, en lukin pi nanpa tenpo lon nasin pi §3. kama sona taso pi
sitelen JSON li lukin ala e pona pi sitelen nimi, e pona pi nanpa tenpo ona pi sitelen
nimi.

ilo pi kama jo pi lipu sama li pana e selo suli 1 MiB (nanpa lili 1,048,576) tawa insa toki
(body) pi toki POST. toki wile li suli tan selo ni la ona li kama jo e nanpa HTTP 413; pana
tawa ilo insa (dispatch) li kama ala. ni li lon kin tawa insa toki pi nanpa suli ala (no
declared length), tawa nanpa lili lon monsi pi ijo JSON nanpa wan (value). ni li selo pi
ilo ni taso (local limit): ilo pi kama jo HTTP+JSON pi lipu sama.

### 7.1 selo pi toki pana pona (framing) en mute ken pi nanpa lili lon ilo wan (byte budget)

ilo insa HTTP+JSON MUST pana e ijo JSON wan taso pi pini ale lon toki pana pona ale pi
`PollJobs` anu `Fees`. sitelen walo JSON taso (whitespace: sitelen pi ma ala (space),
sitelen pi ma suli (tab), sitelen pi open linja (carriage return), sitelen pi linja sin
(line feed)) li ken lon monsi pi ijo ni, lon sinpin pi pini pi insa toki (EOF).

tawa toki pana ni: ilo li kama sona e ona sama sitelen JSON (`PollJobs` en `Fees`), la ilo
pi toki wile pi lipu sama (reference client) MUST kama jo e ijo JSON wan taso pi pini ale;
lon monsi ona la sitelen walo JSON taso (sitelen pi ma ala, sitelen pi ma suli, sitelen pi
open linja, sitelen pi linja sin) en pini pi insa toki li ken lon. ona MUST weka e ijo
nanpa tu, e ijo ike lon monsi (trailing junk), e insa toki pi ijo ala, e pakala pi kama jo
(read failure); ona li pana ala e kipisi pi pini pali (partial result). poki pi sona ala
lon ijo JSON (unknown object field) li awen pona. selo JSON lon sewi en nanpa lili pi nasin
wan tawa sitelen nimi li ante ala. pali pona pi insa ala (no-content operation) li awen
lukin ala e insa pi toki pana. taso mute ken pi nanpa lili li lon la ni li ante.

`httpjson.Client.MaxResponseBytes` li mute ken pi nanpa lili tawa insa pi toki pana pona;
ona li lon ilo wan taso (local), li ijo wile ala (optional): ona li ala la suli pi toki pana
li jo ala e selo; ona li suli tan ala la ona li selo e toki pana pona ale, e insa pi lukin
ala pi pali pi insa ala kin. ona li lili tan ala la pali MUST pakala; toki wile li tawa
ala. ni li selo suli ala pi kulupu linja ale (consensus-wide), li selo ala pi mute pali. ma
ilo ale li wile e mute ken pona tawa pali ona.

mute ken li suli tan ala la ilo pi toki wile MUST kama sona e suli ike (overflow); ni li
pini la kama sona pi sitelen JSON li ken open. ni li lon kin tawa nanpa lili namako lon
monsi pi ijo JSON pona, tawa insa toki pi suli sona ala anu pi kipisi mute (chunked). ona
MUST kama jo e nanpa lili ni taso: mute ken en nanpa lili wan pi kama sona (detection byte),
lon selo pi insa toki pi ilo kepeken (application body boundary); ona MUST weka e toki pana
ni: nanpa Content-Length ona li suli tan mute ken; ona li kama jo ala e insa toki. pakala
pi kama jo MUST pakala e pali. insa toki MUST kama pini (close) lon nasin ale pi toki pana;
pini pi toki wile tan poki ona (request-context cancellation) li awen pali. pakala pi suli
ike (size failure) li toki ala e ni: ilo insa li pali ala pali e toki wile pini; tan ni la
ilo pi toki wile li pali sin ala (retry). selo pi nanpa lili 4096 tawa sona pakala
(diagnostic limit) pi toki pana pi pona ala li ante ala.

selo wawa (strict framing) li ante e kama jo pi toki pana tawa ilo kepeken ale (caller); ni
li lon kin tawa ilo kepeken pi mute ken ala. pana tawa ale (rollout) li wile e nimi nanpa
sin pi kulupu lipu (module tag) lon lukin pi jan ale, e sin pi ilo kepeken pi ilo Cloudy en
ilo SoHoLINK kepeken pali wan; nimi nanpa pi tenpo ni li awen ante ala (immutable).

---

## 8. ijo pi pini ala (open problem) lon poka pi nasin insa ni

toki lon pi lupa pi pona ala (unsolved gap) li nasin; ona li ijo pi pilin ike ala.

- **#7 pali nanpa pi lawa sama li pana e ken weka ilo, li pana ala e ken weka esun.**
  #7 li toki e kipisi ni. §5.4 (ilo insa li nasin pali) en §5.3 (nasin mani pi ken lukin) li
  utala e kama sin pi lawa wan pi ilo insa; open lete (cold-start) li awen lon; tawa pi sona
  jan (reputation portability) li ken pona e ona, taso ona li pali pi lupa lukin anu kipisi
  lawa (governance), li pali ala pi nasin insa ni.
- **#6 lon pi pali nanpa (computation honesty) li lon ala ma pi lipu ni.** wan pali anu mani
  esun pi ilo insa li pona ala pona? lipu ni li pana ala e sona lon pi ijo ni; ona li pana
  e ken lukin taso (§5.2, §5.3). `anchor/` li awen e ma tawa awen wawa (anchoring) pi
  *toki* pi pali pini (ijo lon pi `JobReport`) lon lipu awen pi jan lukin (witnessed log);
  tan ni la jan li ken lukin e pona ona (auditable); ni li lili, taso ni li lon. ona li ijo
  open pi jo nimi (labeled stub); jan li pali ala e ona.
- **#4 lon kulupu (membership) / kama kulupu (onboarding).** ilo Node li pana e nimi tawa
  ona sama, li sitelen e nimi ona sama (§2); tan ni la ilo pi wawa lili (sama ilo toki) li
  ken pana e lipu pi ken pali sama ilo Node. kama kulupu pi ilo Node li open anu li jo e
  lupa awen (gated)? ni li wile pi kipisi lawa en nasin pona (values); wile ni li awen open.

## 9. nasin pi nanpa nasin (versioning)

nasin insa `v0` li awen ala (unstable). ante pakala (breaking change) lon poki pi nasin wan
pi toki wan li suli e nanpa lon nimi ma ona. ma `/v0` pi sitelen nimi li toki e nasin
Ed25519; ma `/v1-mldsa` li toki e nasin ML-DSA-65 lon insa pi nasin insa v0 (§12). nimi
pini pi kulupu nasin (suite suffix) li ante ala e nanpa nasin pi nasin insa. ilo kepeken
MUST lukin e toki pi nimi ma sona ala sama toki ni: lukin li ken ala pona e ona
(unverifiable).

---

## 10. nanpa lukin (test vector)

`testdata/vectors.json` li **lipu lukin lawa pi nasin sama** (normative conformance fixture)
tawa lipu lawa ni. ilo pi tan ante (independent implementation) li pali sin e nanpa ale pi
lipu ni tan ijo open sama (input), lon nanpa lili ale (byte-for-byte), la, ni taso la, ona
li lon nasin sama tawa nasin sitelen pi nasin wan, tawa sitelen nimi. ilo sitelen Go pi
lipu sama li pali e lipu lukin; pali sin pi tan ante li lukin sin e ona; pali sin ni li
kepeken kulupu ilo pi toki ilo ona taso (stdlib-only). ilo ante pi nasin sama (foreign
implementation) MUST sama lipu lukin lon ale. toki pi §3/§4 en lipu lukin li toki ante la
ni li pakala pi lipu lawa; ona o kama pona; ni li lipu ken ala tawa ante (license to
diverge) — taso lipu lukin li toki pi ken pali (executable statement) pi §3/§4.

sitelen ale pi nanpa lili (hex) lon lipu lukin li kepeken sitelen lili (lowercase). lipu li
toki e ona sama (self-describing): `note` lon sewi lipu en kulupu `encoding` li toki sin e
nasin pi kule anpa pi §3 tawa jan ni: ona li open e lipu JSON lon nanpa wan.

### 10.1 selo lipu

- **`primitives`** — sitelen pi kule anpa ale pi §3, wan wan (isolated); tan ni la jan pali
  li ken lukin e pona pi ilo sitelen ona tan anpa tawa sewi (bottom-up); ni li pini la ona
  li ken wan e toki. ijo ale li jo e `kind` (`uvarint`, `int64`, `uint64`, `bool`,
  `string`, `time`), e `input` (jan li ken lukin e ona), e `bytes_hex` wile. ona li jo e
  ijo selo (boundary case); ijo ni li awen e nasin sitelen: nanpa pi suli ante lon selo ale
  pi kama pi nanpa lili sin (`0, 1, 127, 128, 255, 256, 300, 16384, 1073741824`); `int64`
  kepeken `-1`, `-2`, `MaxInt64`, en `MinInt64`; `uint64` kepeken `MaxUint64`; nanpa lon
  tu; linja sitelen pi ijo ala en linja sitelen UTF-8 pi nanpa lili mute (multibyte); `time`
  lon open pi tenpo Unix, lon tenpo awen wan pi kipisi tenpo lili.

- **`messages`** — ijo wan tawa kule toki ale pi sitelen nimi (toki ale pi sitelen nimi pi
  §4). ijo ale li awen e ni: `name`, `domain_tag`, `signer` (`node` anu `coordinator`),
  `seed_hex` ed25519 pi nanpa lili 32 en `public_key_hex` tan ona, `fields` pi toki ni,
  `canonical_bytes_hex` (ijo pana pi `CanonicalBytes()`; `Signature` li weka), en
  `signature_hex` (nasin ed25519 lon nanpa lili ni taso pi nasin wan).

- **`operator_messages`** — ijo wan tawa kule toki ale pi jan pi ilo suli pi kipisi C (ale
  tu wan pi §11). toki pi jan pi ilo suli li kepeken nasin 2 tan 7; tan ni la ijo ale li
  ante tan ijo `messages` lawa: `signer` li `operator` lon tenpo ale; kulupu `keys` li pana
  e ilo open awen ale luka tu pi jan ale (`index`, `seed_hex`, `public_key_hex`, `algo` —
  nanpa open (seed) li lon tan ni TASO: lipu lukin li wile ala e ijo ante (self-contained),
  li ken kama pali sin; ona li lon tan ni ala lon tenpo ale: kulupu linja li jo e ilo open
  len (private key)); `idx0`/`idx1` li nanpa ma tu pi sitelen nimi (signing index);
  `signature_hex` wan li lon ala; `sig0_hex` en `sig1_hex` li lon; ona TU li kama lon
  `canonical_bytes_hex` SAMA. ilo pi nasin sama li pali sin e `canonical_bytes_hex` tan
  nasin poki pi §11, li lukin e sitelen nimi tu lon nanpa ma ona.
- **`mldsa65`** — `keys` li pana e ilo open luka tu pi lipu lukin; sona poka ona (metadata)
  li sama lipu nimi pi jan pi ilo suli lon sewi. `messages` li jo e pali lukin luka luka
  luka pi §12 (case); ale li jo e nimi ma ona, e poki open, e nanpa lili pi nasin wan, e
  sitelen nimi wan pi toki lawa anu sitelen nimi tu pi jan pi ilo suli. `key_index` pi
  sitelen nimi ale li nanpa ma lon `mldsa65.keys`. tawa toki pi jan pi ilo suli la sitelen
  nimi li kepeken `Idx0` en `Idx1` lon nasin ni. `keyset_upgrade` li jo e ijo open pi
  sitelen nimi pi §12.1 (preimage), e sitelen nimi Ed25519 tu pi kama weka.
  `ReplacementKeyIndices` ona li pana e ilo open sin pi jan ale lon nasin pi ilo sin
  (replacement order) tan `mldsa65.keys`. nanpa ma pi sitelen nimi pi kama weka li nanpa ma
  lon lipu nimi `operator_messages` pi jan pi ilo suli pi nasin Ed25519.

  > **lupa pakala pi nasin poki (trap).** ijo `fields` pi toki ale li pana e nimi poki lon
  > **nasin pi sitelen open tawa lukin pona; ni li nasin wan ALA.** nasin wan li kama tan
  > nasin poki pi toki ni lon §§4, 11 en 12. sina sitelen lon nasin pi nimi poki JSON la
  > nanpa lili li ken kama ike; lukin li weka e ona.

### 10.2 nasin kepeken pi lipu lukin

1. o pali sin e `primitives[].bytes_hex` ale tan `input` ona kepeken §3.
2. tawa toki ale la o kama jo e ilo open pi poka tu (keypair) tan `seed_hex` (nasin ed25519
   tan nanpa open pi nanpa lili 32 li ante ala), o lukin e ni: ona li pana e
   `public_key_hex`; o sitelen e poki lon nasin `Order:` pi §4, o lukin e ni: sina kama jo e
   `canonical_bytes_hex`; ni li pini la o lukin e `signature_hex` kepeken `public_key_hex`
   lon nanpa lili ni: sina pali e ona kepeken ilo sina taso. lukin pi sitelen nimi lon nanpa
   lili pi SINA SAMA li lukin sin pi wawa nanpa wan: ona li ken pona lon ni taso: nanpa lili
   sina li sama ale nanpa lili pi ilo pali pi lipu sama (reference generator).
3. tawa toki ale pi jan pi ilo suli pi §11 la o pali sin e nanpa lili pi nasin wan, o
   lukin e sitelen nimi tu kepeken ilo open awen ona.
4. o pali sama tawa toki pi §12 kepeken nimi ma en ilo open pi nasin ML-DSA-65; ni li pini
   la o pali sin e ijo insa pi ante kulupu pi §12.1 (upgrade payload), o lukin e sitelen
   nimi Ed25519 tu pi kama weka.

lukin ilo Go pi lipu awen (golden test) li pali sin e nanpa lukin, li lukin sama e ona
tawa lipu JSON awen (committed) lon nanpa lili ale, li lukin e sitelen nimi. lipu lukin
ML-DSA-65 li kepeken sitelen nimi pi lukin ilo; ona li ante ala (deterministic), li kama
tan nanpa open awen. lukin ilo Go li lukin kin e ni: sitelen nimi pi ante ken (hedged
signature) pi ilo pi sitelen nimi pi lipu sama (reference signer) li lon nanpa lili sama ni
pi nasin wan. ante li tan wile (intentional) la o pali sin e nanpa lukin kepeken
`go test ./vectors -update` anu kepeken nimi `SOHOCLOUD_UPDATE_VECTORS` lon ma pali ilo
(environment variable).

ilo Python pi tan ante (independent reproducer) li pali sin e nanpa lili pi nasin wan pi
kulupu nasin tu, e ijo open pi sitelen nimi pi ante kulupu. ona li lukin e sitelen nimi
Ed25519, e ken pi ante kulupu (upgrade authorization) kin. lukin pi tan ante pi sitelen
nimi ML-DSA-65 li ijo pi pini ala pi nasin sama (open conformance item).

### 10.3 pali lukin: `Heartbeat` wan, lon nanpa lili ale

ni li nanpa lukin `Heartbeat` (`§4.2`); sona pi poki ale li kama, poki wan lon tenpo wan;
tan ni la jan pi pali sin (reimplementer) li ken lukin e nasin sitelen ale tan open tawa
pini. ijo open: `NodeID = "node-alpha"`, `SentAt = ` kipisi tenpo lili pi tenpo Unix
`1700000050500000000`, `Seq = 43`.

nanpa lili pi nasin wan (`canonical_bytes_hex`):

```
16 736f686f636c6f75642f6865617274626561742f7630 0a 6e6f64652d616c706861 17979d09f832d900 000000000000002b
```

sona ona, tan open tawa pini:

| nanpa lili | kule anpa | sona |
|-------|-----------|---------|
| `16` | suli lon nanpa pi suli ante | suli pi nimi ma = `0x16` = nanpa lili **22**. |
| `73 6f 68 6f 63 6c 6f 75 64 2f 68 65 61 72 74 62 65 61 74 2f 76 30` | nanpa lili UTF-8 | nimi ma `sohocloud/heartbeat/v0` (nanpa lili 22). linja tu ni (nanpa pi suli lon open en nanpa lili ni) li sitelen `string` pi nimi ma (§3). |
| `0a` | suli lon nanpa pi suli ante | suli pi `NodeID` = `0x0a` = nanpa lili **10**. |
| `6e 6f 64 65 2d 61 6c 70 68 61` | nanpa lili UTF-8 | `NodeID` = `node-alpha` (nanpa lili 10). |
| `17 97 9d 09 f8 32 d9 00` | int64, nasin pi suli open | `SentAt` sama kipisi tenpo lili pi tenpo Unix UTC. `0x17979d09f832d900` = `1700000050500000000`. ni li nasin `time` (§3): tenpo li kama `int64`, li kama nanpa lili 8 kepeken nasin pi suli open. |
| `00 00 00 00 00 00 00 2b` | uint64, nasin pi suli open | `Seq` = `0x2b` = **43**. nanpa lili 8 lon tenpo ale; nanpa pi suli ante ala. |

kulupu luka wan ni taso — nimi ma (suli + nanpa lili), `NodeID` (suli + nanpa lili),
`SentAt`, `Seq` — li kama wan la ni li linja ale pi nanpa lili pi nasin wan. selo ala li lon
sinpin pi nimi ma, nanpa lili ala li lon monsi pi `Seq`. sitelen nimi ed25519
(`signature_hex`) li kama lon linja ni taso; poki `Signature` li lon ala ona lon tenpo ale.

o lukin: nasin poki lon ni (`NodeID`, `SentAt`, `Seq`) li kepeken `Order:` pi §4.2; nasin
ni li sama kin — tan ken taso, tan ni: toki ni li lili — nasin ni: jan lukin li pana e poki
lon ona. tawa toki suli sama `CapabilityListing` la `Order:` pi §4 li ante tan nimi poki
`fields` pi nasin sitelen open lon `vectors.json`; nasin pi §4 taso li nasin wan.

---

## 11. nimi pi jan pi ilo suli (kipisi C)

§1–§10 li lawa e toki pi **ilo Node** en **ilo insa**. kipisi ni li pana e nimi nanpa tu
wan; ona li ante ale tan nimi tu ante (orthogonal): **jan pi ilo suli** — ni li lupa lukin
(sama ilo Cloudy); nimi pi jan kulupu en nimi pi ilo Node li pini lon insa ona; ona li pana
e sitelen ken wan taso (credential) tawa ilo insa; sitelen ken ni li ante lon tenpo
(rotating). ona li weka tan nimi pali pi ilo Node (§2) tan wile: toki lawa pi pali wan (§4)
li ANTE ALA, li jo ALA e sitelen nimi pi sitelen ken pi jan pi ilo suli.

jan pi ilo suli li jo e ilo open pi poka tu (keypair); mute ona li **luka tu**; ona ale li
tan kulupu nasin ken wan (nanpa ma `0..6`). jan pi ilo suli li sitelen e nimi lon toki ale
kepeken nanpa ma **tu pi sama ala** (nasin **2 tan 7**). kulupu linja li awen e ilo open
luka tu **pi jan ale** taso lon lipu nimi tawa jan wan pi ilo suli; **kulupu linja li jo
ala e ilo open len pi jan pi ilo suli lon tenpo ale**; nasin lukin ale lon anpa li kama jo
e ilo open pi jan ale taso.

- **nasin 2 tan 7 li awen tan kama pi ilo open ante (anti-substitution), li nasin pona pi
  ante ilo (rotation hygiene); ona li awen pi mute wile (threshold security) ALA.** ilo open
  len ale luka tu li lon ilo tawa wan (process) la pakala wan pi ilo nanpa (host
  compromise) li pana e ale luka tu tawa jan ike. awen pi ilo open li kipisi ala lon ma mute
  pi pilin pona (trust domain) la jan o pilin ala e ni: nasin 2 tan 7 li awen lon pakala pi
  ilo open wan. toki ni li lon tan ni: jan lukin ala o pilin pona pi mute ike tawa ona.
- **wan pi nasin nanpa (algorithm binding).** toki ale pi jan pi ilo suli li wan e linja
  sitelen `Algo` pi nasin nanpa tawa nanpa lili pi nasin wan ona. ma `/v0` li ken e
  `ed25519`; ma `/v1-mldsa` li ken e `ml-dsa-65`. ilo lukin MUST weka e `Algo` pi sona ala,
  e `Algo` ni kin: ona li ante tan nasin nanpa awen lon wan pi nanpa ma tu pi sitelen nimi.
  jan pi ilo suli la kulupu pi ilo open (keyset) pi tenpo ni MUST kepeken nasin nanpa wan
  taso. kulupu nasin ale li jo e suli pi sitelen nimi ona, e ma ona pi sitelen nimi.
- **tawa pi kulupu nasin (suite migration).** o lukin e §12 tawa ma pi nasin ML-DSA-65, e
  §12.1 tawa ante kulupu (upgrade) pi kulupu ale pi ilo open. nasin poki lon anpa li lon
  tawa kulupu nasin tu.

**nasin sitelen pi poki pi jan pi ilo suli (nasin ante ala).** poki ale lon toki `Order:`
pi §11 li kama sitelen kepeken nasin pi kule anpa ona pi §3 taso; §11 li pana ala e kule
sin, e kule pi suli awen (fixed-width). o sona e ni:

- `OperatorID` en `Algo` li **linja sitelen** taso pi §3 — nanpa LEB128 pi suli ante li
  toki e mute pi nanpa lili UTF-8; lon monsi la nanpa lili UTF-8 li kama. `Algo` li ijo ni
  ALA: nimi taso (bare token) anu nimi kule pi suli awen (fixed-width enum tag). ona MUST jo
  e nanpa pi suli lon open (length prefix) sama linja sitelen ante ale (sama ni: `ed25519`
  li kama `07 65 64 32 35 35 31 39`). `Nonce`, `NewPublicKey`, en `Challenge` li **kulupu pi
  nanpa lili** taso pi §3 (nanpa LEB128 pi suli lon open; lon monsi la nanpa lili taso).
- `Idx0`, `Idx1`, en `KeyIndex` ale li kama sitelen sama **`uint64` pi nanpa lili 8 awen,
  kepeken nasin pi suli open** lon nasin `uint64` pi §3, sama ale `Seq` — sama nanpa pi suli
  ante ALA, sama nanpa lili wan ALA — nanpa ona li lon insa lili `0..6`, taso ni li ante
  ala. jan pali li sitelen e nanpa ma sama nanpa pi suli ante anu sama nanpa lili wan la
  nanpa lili li kama ike, sitelen nimi li kama pakala. (pali lukin: nanpa ma `2` li kama
  `00 00 00 00 00 00 00 02`.)
- sitelen nimi tu `Sig0` en `Sig1` li **weka** tan nanpa lili pi nasin wan pi toki ale pi
  §11, sama ale `Signature` tawa toki pi §4 (§3). ona tu taso li poki weka; sama `Signature`
  la ona li lon ala toki `Order:` lon anpa. poki nanpa tu wan pi sitelen nimi li lon ala.
  `Idx0`/`Idx1` (ona li toki e ilo open pi sitelen nimi) LI LON insa pi nanpa lili ni:
  sitelen nimi li kama lon ona; *nanpa lili* pi sitelen nimi li lon ala insa ni.

### 11.0 wile lukin (toki ale pi jan pi ilo suli)

ilo lukin li wile kute e toki pi jan pi ilo suli la ona MUST pali e ni lon open:

1. nanpa pi kepeken wan pi toki ni li lon ala, anu li lili tan **nanpa lili 16**, la o weka
   (ni li lon tawa toki ni taso: ona li jo e nanpa pi kepeken wan). nanpa pi kepeken wan pi
   ijo ala MUST NEVER kama sama toki ni: "o weka e lukin pi poki sona pi pana sin (replay
   cache)."
2. `Algo` li nasin nanpa ken ala tawa nanpa nasin ni la o weka.
3. nanpa ma tu `Idx0` en `Idx1` pi sitelen nimi li sama la o weka.
4. nanpa ma wan li lon ala insa `0..6` la o weka.
5. ilo open awen pi tenpo ni (active registered key) li lon ala lon nanpa ma wan, anu
   `algo` pi ilo open awen wan li sama ala `Algo` pi toki ni, la o weka.
5a. ilo open awen pi jan ale lon `Idx0` en lon `Idx1` li sama lon nanpa lili ale
   (byte-identical) la o weka; nanpa ma li ante la ni li ante ala. jan wan pi ilo suli la
   ilo open awen luka tu pi jan ale MUST ante tan ante ale (pairwise distinct); kama awen
   anu ante ilo MUST NOT pana e ilo open pi jan ale ni: ona li lon pini lon nanpa ma ante
   (o lukin e §11.2). ni li kama wawa tan ni: awen pi nasin 2 tan 7 tan kama pi ilo open
   ante li ken ala kama anpa tawa 1 tan 1 lon len (silently): nanpa ma tu li jo e ilo open
   sama la ilo open len wan li ken pali e sitelen nimi tu. lukin ni li lon *ilo open*, li
   lon ala nanpa ma taso (nasin 3); ona li wile kin lon poka pi nasin ni.
6. suli pi sitelen nimi wan li suli wile ala tawa `Algo` la o weka.
7. o pali sin e nanpa lili pi nasin wan. sitelen nimi TU li pona lon lukin lon nanpa ma
   ona, lon nanpa lili ni taso, la o weka ala; ante la o weka.

awen tan pana sin (anti-replay: kulupu pi `Seq` + nanpa pi kepeken wan; ona li awen
(durable), li kama pini lon pakala (fail-closed), li lupa tawa (sliding-window), li lon
`(operator, coordinator)` wan wan) li pali wile pi poka pi ilo insa; ona li kama lon SEWI pi
wile ni; ona li kipisi ala pi nanpa lili pi nasin wan, li lon ala ma pi lipu lawa ni pi
nasin sitelen.

### 11.1 OperatorTransmission — jan pi ILO SULI li sitelen e nimi (2 tan 7)
nimi ma: `sohocloud/operator/v0`

Order: `OperatorID` (string), `Ts` (int64, kipisi tenpo lili pi tenpo Unix UTC — ni li
`int64` taso; ona li kama sin ALA tan `time.Time`; tan ni la nanpa pi lukin insa li sama
ale nanpa ni: sitelen nimi li kama lon ona), `Nonce` (bytes, `len >= 16`), `Seq` (uint64),
`Algo` (string), `Idx0` (uint64), `Idx1` (uint64).

sitelen nimi tu `Sig0` (tan ilo open lon `Idx0`) en `Sig1` (tan ilo open lon `Idx1`) li
kama lon nanpa lili ni pi nasin wan, li WEKA tan ona, sama ale `Signature` lon ma ante.
`Ts`, `Nonce`, `Seq`, nanpa ma tu, en `Algo` ale li lon insa pi nanpa lili ni: sitelen nimi
li kama lon ona.

### 11.2 OperatorRotation — jan pi ILO SULI li sitelen e nimi (2 tan 7)
nimi ma: `sohocloud/operator-rotate/v0`

Order: `OperatorID` (string), `KeyIndex` (uint64 — nanpa ma ni: ilo open ona li kama ante),
`NewPublicKey` (bytes — ilo open sin pi jan ale; jan pi ilo suli li pali e ona), `Algo`
(string), `Ts` (int64, kipisi tenpo lili pi tenpo Unix UTC), `Nonce` (bytes, `len >= 16`),
`Seq` (uint64), `Idx0` (uint64), `Idx1` (uint64).

ni li pana e ken tawa kama pi ilo open sin pi jan ale. jan pi ilo suli (kulupu linja li
pali ala e ona lon tenpo ale) li pali e ilo open sin pi poka tu. ilo open sin pi jan ale li
lon INSA pi nanpa lili ni: sitelen nimi li kama lon ona; tan ni la jan ike lon insa
(man-in-the-middle) pi kama awen lon nasin ante pi lon ala linja li ken ala pana e ijo pi
ilo open (key material); linja lawa pakala (compromised admin channel) kin li ken ala: ilo
insa MUST lukin e toki ni (kepeken ilo open tu pi TENPO NI, `Idx0`/`Idx1`); ni li pini la
ona li ken awen e ilo open sin lon `KeyIndex`. ilo lukin MUST weka kin e `NewPublicKey` ni:
suli ona li ike tawa `Algo`. ilo lukin MUST weka kin e `NewPublicKey` ni: ona en ilo open
awen lon nanpa ma ANTE li sama lon nanpa lili ale (ni li pakala e wile pi ilo open ante tan
ante ale lon nasin 5a pi §11.0, li open e anpa 2 tan 7 → 1 tan 1); kama awen sin pi ilo
open sama lon `KeyIndex` pi ONA SAMA (sin pi ante ala, no-op refresh) li ken. tawa awen pi
nasin awen ni: nasin nanpa mute li lon ala (no-mixed-algorithms invariant), la ilo lukin
SHOULD weka kin e ante ilo ni: `Algo` ona li ante tan nasin nanpa pi ilo open awen ante.

### 11.3 ConformanceResponse — jan pi ILO SULI li sitelen e nimi (2 tan 7)
nimi ma: `sohocloud/operator-conformance/v0`

Order: `OperatorID` (string), `Challenge` (bytes — toki lukin; ilo lukin li pana e ona),
`Algo` (string), `Idx0` (uint64), `Idx1` (uint64).

ni li toki pana pi jan pi ilo suli tawa toki lukin pi nasin sama; ona li jo e sitelen nimi.
nimi ma ante ona li tu e ona tan §11.1 kepeken ma (domain separation): nimi ma li kipisi pi
nanpa lili pi nasin wan; tan ni la sitelen nimi tawa toki lukin pi nasin sama li ken pona
lon lukin sama `OperatorTransmission` lon tenpo ALA; nasin ante kin li sama. ona li jo ala
e nanpa pi kepeken wan anu `Seq` pi ona sama — sin (freshness) li kama tan `Challenge` pi
ilo lukin — tan ni la nasin pi nanpa pi kepeken wan pi §11.0 li lon ala tawa ona; lukin
ante ale pi §11.0 li lon tawa ona.

## 12. kulupu nasin ML-DSA-65 pi sitelen nimi

kulupu nasin ni li kepeken nasin ML-DSA-65 taso (pure) pi lipu FIPS 204, kepeken linja poka
pi ijo ala (empty context). ilo open pi jan ale li nanpa lili 1,952 taso; sitelen nimi li
nanpa lili 3,309 taso. nimi pi nasin nanpa (algorithm identifier) tawa lipu nimi pi ilo
open, tawa toki pi jan pi ilo suli, li `ml-dsa-65`.

tawa toki ale pi sitelen nimi lon §4 en §11 la o ante e `/v0` pini lon nimi ma pi nasin wan
tawa `/v1-mldsa`. nasin poki, nasin pi sitelen nanpa, lukin pi nanpa tenpo, en weka pi
sitelen nimi li awen sama ale. nasin tawa HTTP+JSON pi lipu sama li pana e sitelen nimi lon
poki sama pi sitelen nimi v0. tawa toki lawa la ilo lukin li kama jo e kulupu nasin tan ilo
open pi pilin pona pi ilo pana (trusted sender key); ilo open ni li kama lon nasin ante pi
lon ala linja. ona MUST NOT kama sona e kulupu nasin tan suli pi sitelen nimi kama anu
lukin sin kepeken kulupu nasin ante. kulupu ilo pi lipu sama (reference library) li pana e
`VerifyWith(algorithm, publicKey)` lon toki lawa tawa ilo kepeken ni: ona li kama jo e
nasin nanpa e ilo open lon tenpo sama.

nasin Base64 lon nasin JSON li kepeken sitelen 4,412 tawa sitelen nimi ML-DSA-65 wan, li
kepeken sitelen 88 tawa sitelen nimi Ed25519. mute ken `MaxResponseBytes` li lon la o suli
e ona tawa toki pana ale pi pana pali (assignment) pi nasin ML-DSA-65; o nanpa kin e mute
pi pana pali, e suli namako pi nasin JSON (overhead). nasin pi sitelen nimi pi ante ken
(hedged signing) li ken pali e sitelen nimi ante tawa toki sama lon tenpo kepeken ale. o
kepeken nanpa lili pi nasin wan tawa sona pi ijo insa lon lipu awen (log); o kepeken nimi
pi lon sona, nanpa linja, en nanpa pi kepeken wan (ona li lon la o kepeken) tawa sona pi
pana sin (replay state). nanpa lili pi sitelen nimi li pona ala sama nimi pi pana sin
(replay identifier).

kipisi 11 kin li wan e `Algo` tawa poki ni: sitelen nimi li kama lon ona. jan pi ilo suli
la nanpa ma ale pi kulupu pi ilo open pi tenpo ni MUST kepeken nasin nanpa sama. ante ilo
pi ilo open wan pi jan pi ilo suli li kepeken kulupu nasin sama tawa ilo open pi pana ken
(authorizing key), tawa ilo open sin. ante ilo pi ilo Node li jo e nanpa nasin pi awen tan
ilo nanpa wawa sin (quantum-resistant); ona kin li kepeken ilo open kama ML-DSA-65; pini
ilo li awen wan tawa ilo open ni taso pi pilin pona.

ma v0 en selo Ed25519 li awen lon tawa ilo pi tenpo pini (legacy reader). o pana e ijo sin
pi pilin pona (trust material), o kama sona e lon ona; ni li pini la ante pi kulupu nasin
lon pali wan (coordinated) li ken kama. ma ilo li kepeken nasin ML-DSA-65 la ona MUST awen
wawa (pin) e ilo open sin, e kulupu nasin sin, tawa lukin pi tenpo ni (live verification).
o awen e lipu pi tenpo pini (legacy record) lon poka pi sona pi pilin pona pi tenpo ona
(trust context); tenpo ante (cutover) li pini la ilo open pi tenpo pini o ken ala pana e
ken tawa toki pi tenpo ni.

nasin ML-DSA-65 li kulupu nanpa (parameter set) ni: jan li wile e ona lon tenpo pini tawa
sona lon pi jan pi ilo suli (authentication). lipu FIPS 204 li pana e kulupu wawa 2
(category) tawa nasin ML-DSA-44 pi sitelen nimi pi nanpa lili 2,420, e kulupu wawa 3 tawa
nasin ML-DSA-65 pi sitelen nimi pi nanpa lili 3,309, e kulupu wawa 5 tawa nasin ML-DSA-87
pi sitelen nimi pi nanpa lili 4,627. kulupu wawa 3 li nasin meso; jan li wile e ona tawa
lawa pi jan pi ilo suli, tawa lawa pi ilo insa; suli namako ona lon linja li lili tan
kulupu wawa 5. nasin SLH-DSA li pana e nasin ante; ona li kepeken nanpa pi suli lili tan
ijo suli (hash-based); sitelen nimi ona li suli lon kulupu wawa 3. toki Go 1.27 li pali e
nasin ML-DSA-65 lon kulupu ilo pi ona sama (standard library); ni li awen e selo pi nasin
insa tawa ilo ante (dependency boundary). nasin ML-KEM li nasin anpa ante (primitive) tawa
wan pi ilo open (key agreement); ona li sitelen ala e nimi lon toki pi nasin insa.

- [lipu FIPS 204](https://doi.org/10.6028/NIST.FIPS.204)
- [lipu FIPS 205](https://doi.org/10.6028/NIST.FIPS.205)

### 12.1 ante kulupu (upgrade) pi ilo open ale pi jan pi ilo suli

jan pi ilo suli pi nasin Ed25519 pi tenpo ni (active) li pana e ken tawa ante kulupu pi
tawa wan taso (one-way) kepeken ilo open tu pi sama ala pi TENPO NI pi sitelen nimi. o
sitelen e nimi lon ijo insa ni pi ma ante (domain-separated payload) kepeken nasin sitelen
poki pi v0, kepeken nasin Ed25519. ma li `sohocloud/operator-keyset-upgrade/v1`.

Order: poki pi §11.1 lon nasin open ona tawa `Idx1`; lon monsi la nimi pi ilo insa ni: ken
li tawa ona (string), linja sitelen `ml-dsa-65` pi nasin nanpa sin, mute pi ilo open sin
(count, luka tu taso), en nanpa lili taso pi ilo open ML-DSA-65 wan pi jan ale (bytes) lon
nanpa ma ale tan 0 tawa 6. ken ni li ken ala kama toki pi tenpo ni pi jan pi ilo suli (live
operator transmission); ilo insa ante li ken ala kepeken ona.

ilo insa pi lipu sama (ilo SoHoLINK) li lukin e sin (freshness), li kepeken ken ni lon
tenpo wan taso (consume) lon lupa awen ona pi pana sin pi jan pi ilo suli (durable operator
replay window). ona li pana e toki lukin sin pi nasin sama tawa ilo open luka tu pi kama
ken (proposed); tenpo ni la kulupu pi ilo open pi tenpo pini li awen pali. ona li lukin e
lukin wile ale pi nasin sama, li ante e kulupu ale pi ilo open pi tenpo ni lon pali pi
kipisi ala (transaction) lon ni taso: kulupu pi ilo open pi kama weka pi ken ni li awen
pali, li ante ala. ona li awen e nimi pi jan pi ilo suli, e sona pini pi pana sin (replay
history), e ilo open pini (retired key), li open e ilo open sin lon pini pona pi pali ni
(commit).
`TestActiveOperatorUpgradeRequiresFreshConformance` pi ilo SoHoLINK li lukin e lukin pi
pana sin, e nasin sama, e open pi ilo open sin (activation) lon
[ante pi ilo pi lipu sama](https://github.com/NTARI-RAND/SoHoLINK/pull/38).
