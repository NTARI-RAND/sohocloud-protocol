> Traduction communautaire (brouillon) — politique NTARI P2-002, Diffusion multilingue mondiale. Source : CONFORMANCE.md (original anglais, instantané du 2026-12-31). Brouillon communautaire assisté par machine, en attente de relecture par le mainteneur régional conformément à P2-002 §3.1. Les spécifications techniques essentielles restent en anglais conformément au §2.2.
>
> Vous avez remarqué une erreur de traduction ? N'hésitez pas à la corriger
> vous-même : forkez le dépôt <https://github.com/NTARI-RAND/sohocloud-protocol> et
> ouvrez une pull request. Les corrections de traduction sont des
> contributions précieuses, tout autant que le code.

> L'original anglais est normatif. Cette traduction est proposée pour la lecture, non pour l'interprétation : là où elle diverge de `CONFORMANCE.md`, l'anglais prévaut. Les mots-clés normatifs (MUST, MUST NOT, SHOULD, SHOULD NOT, MAY), les noms de champs, les libellés et les identifiants sont conservés en anglais, car ils constituent le contrat de conformité.

# Conformité — architecture bifrons (Janus-Facing Architecture)

Ce document est l'autodescription du module dans les termes propres à l'architecture, énoncée **avant** tout élément propre au produit ou au déploiement, conformément à la règle d'ordonnancement de l'architecture. Il suit la discipline de lisibilité de l'architecture : une affirmation de conformité est rattachée au mécanisme et à la vérification qui la font respecter, ou bien elle est étiquetée comme substitution. Une prose non rattachée relève du marketing.

L'architecture est l'**architecture bifrons (JFA)** — le document d'architecture unifié de NTARI, documentation libre placée sous les communs AGPL-3.0 du projet. Elle nomme des rôles et des mécanismes, jamais des produits ; ce module déclare le rôle qu'il remplit et montre ses rattachements.

## Déclaration de rôle

Ce module est le **protocole de coordination** d'un **substrat** JFA : le langage filaire, feuille de dépendances, par lequel des machines détenues par les participants sont reconnues, annoncent leurs capacités, puis prennent en charge du travail et en rendent compte. La garantie du substrat qu'il sert : **une coordination sur une infrastructure que les participants peuvent détenir — aucun point d'étranglement d'hébergement inamovible.**

| Terme de ce module | Rôle dans l'architecture |
|---|---|
| Node | l'infrastructure détenue par les participants — les machines que les membres apportent |
| Coordinator | le coordinateur : l'orchestration côté nœud, un rôle interchangeable |
| Frontend | un frontend : l'application destinée aux membres |
| FeeDeclaration | la déclaration de frais du coordinateur, rédigée par lui, lisible et contestable |
| JobReport | une déclaration de travail (l'ancrage attesté par témoins est réservé — voir les substitutions) |

## Invariants et leurs rattachements

| Invariant (architecture) | Mécanisme ici | Vérification |
|---|---|---|
| Le protocole de coordination est une **feuille de dépendances** | `go.mod` ne déclare aucune dépendance requise ; bibliothèque standard uniquement | CI : `.github/workflows/dependency-leaf.yml` fait échouer la compilation à tout ajout de dépendance ; `TestInvariant_P_lean_code_StdlibOnlyCopyleft` (voir ci-dessous) |
| **Les personnes n'apparaissent jamais sur le fil** | La seule identité que ce module connaît est l'identité de charge de travail — le NodeID de `identity/` avec son rattachement SPIFFE canonique ; aucun message ne porte de nom, de coordonnées ni de champ ayant la forme d'une personne | SPEC (normative) ; la surface des types ; vecteurs de référence |
| **Aucun point d'étranglement d'hébergement inamovible** | Le coordinateur est un rôle interchangeable : un frontend MAY exécuter son propre coordinateur ou s'apparier directement avec des nœuds (SPEC §1) | Texte normatif de la SPEC ; deux consommateurs s'appuient sur l'étiquette publiée |
| **Lisibilité des frais** | Les frais n'existent sur le fil que sous la forme d'une `FeeDeclaration` signée par le coordinateur — rédigée par lui, lisible, contestable | `fees/` ; vecteurs de référence |
| **La lisibilité est un livrable, pas un commentaire** | `SPEC.md` est normatif et constitue un livrable de compilation : un implémenteur extérieur construit à partir de lui sans lire ce code source | `testdata/vectors.json` contient les deux suites et la mise à niveau du jeu de clés. Le reproducteur Python indépendant vérifie les octets canoniques et les signatures Ed25519. Les tests de référence Go vérifient aussi les signatures ML-DSA-65. |
| **Encodage canonique et déterministe** | `canon/` encode des charges utiles de signature à préfixe de longueur, avec des domaines distincts pour Ed25519, ML-DSA-65 et la mise à niveau du jeu de clés (SPEC §§3, 4, 11, 12) | `TestVectors` compare tous les octets et toutes les signatures de référence. `testdata/reproduce_spec.py` vérifie indépendamment les 15 préimages ML-DSA-65 et la préimage de mise à niveau. |
| **Horodatages représentables** (SPEC §3) | Le vérificateur de chaque message portant un horodatage vérifie `canon.ValidTime` avant de vérifier la signature ; une signature portant sur des octets canoniques incomplets ne peut pas autoriser un horodatage invalide | `TestVerifyRejectsUnrepresentableTime` et `TestVerifyRepresentableTimeBoundaries` couvrent Ed25519 et ML-DSA-65. `FuzzMessageVerification` couvre Ed25519. |
| **Suite de signature enregistrée** (SPEC §§11–12) | Le `VerifyWith` du noyau sélectionne une seule suite configurée. La vérification des opérateurs rejette les maps actives qui mêlent des algorithmes. | `TestCoreMessagesAcceptMLDSA65OnlyWithMatchingKey` et `TestOperatorMLDSA65SigningPaths` |

## Rattachements au registre JFA

Les tests qui rattachent un ID du registre des invariants de Janus (`jfa-conformance-suite.py` dans NTARI-RAND/Janus) sont nommés `TestInvariant_<ID>_<Name>`, tout `-` de l'ID étant écrit `_`. `go test -run TestInvariant_ -v ./...` les liste ; `jfa-conformance-suite.py --bindings ../sohocloud-protocol` les compte.

| ID du registre | Test | Ce qu'il vérifie |
|---|---|---|
| **P-lean-code** — le logiciel de protocole ne dépend de rien d'autre que de la bibliothèque standard de son langage, est auditable dans son intégralité et est sous copyleft | `TestInvariant_P_lean_code_StdlibOnlyCopyleft` (`conformance_test.go`) | `go.mod` n'a aucun require/replace/exclude/retract, et il n'y a ni `go.sum` ni `vendor/` ; chaque fichier Go, tests compris, n'importe que la bibliothèque standard ou ce module, et aucun n'utilise cgo ; le reproducteur Python n'importe que la bibliothèque standard de Python ; `LICENSE` est la GNU AGPL v3 et aucun fichier ne déclare une autre licence SPDX ; la CI exécute encore `go test ./...`, le reproducteur et le workflow dependency-leaf |
| **SUB-no-inbound-requirement** — un nœud contribue sans ports entrants ouverts ni adresse statique | `TestInvariant_SUB_no_inbound_requirement_NodeDialsOut` (`no_inbound_test.go`) | SPEC §6 énonce encore le modèle pull et liste chaque opération comme node → coord ; les interfaces du coordinateur sont épinglées et aucune nouvelle interface n'apparaît ; aucun paquet du fil n'importe un paquet réseau ni n'a de nom de champ ou de balise json nommant une adresse, un hôte, un port, un point de terminaison, une URL, une IP, un callback ou un webhook (pluriels compris) ; rien dans le module n'ouvre de socket d'écoute ni ne sert sur une socket héritée, et aucun fichier n'importe un paquet réseau par import pointé ; sur le transport de référence, un nœud sans écouteur mène à bien le référencement, le battement de cœur, les frais, l'interrogation, le refus et le rapport sur une nouvelle connexion sortante à chaque appel, à travers un changement d'adresse. Résidu, nommé : l'agent de nœud de Cloudy n'exécute pas encore cette boucle ; un chemin NAT/CGNAT réel est un test multi-nœuds (Phase 2) ; les synonymes d'adresse sont laissés à la revue ; les opérations de stockage et de cycle de vie des clés ne sont couvertes que par l'épinglage des interfaces |

## Délibérément hors périmètre

Ce module n'est **pas** l'économie des membres, et cette absence est un invariant, non une lacune : aucun séquestre, aucun crédit émis par les membres, aucun pacte de réputation, aucun registre scellé par dialogue, aucun arbitrage des litiges. Ces éléments relèvent des couches supérieures (registre, pacte, économie), résident dans les frontends et MUST NOT migrer dans cette feuille. L'identité unique du participant est de même une obligation du frontend — cette couche ne connaît absolument aucune personne.

## Substitutions et résidus ouverts

Nommés conformément à la règle d'honnêteté de l'architecture : un exemple concret qui dissimulerait ses insuffisances n'enseignerait que la dissimulation.

- **`anchor/` est une ébauche, étiquetée comme telle dans la documentation de son paquet.** L'ancrage en ajout seul, attesté par témoins, des déclarations d'emploi (tâche en entrée, résultat en sortie, compteur) est réservé, non construit. Tant qu'il n'existe pas, le compte rendu qu'un coordinateur fait du travail accompli est auto-attesté — le problème ouvert 6 de l'architecture, couplé au problème ouvert 2.
- **v0 est UNSTABLE.** Les formes sur le fil peuvent changer sans garantie de compatibilité jusqu'à v1 ; les consommateurs épinglent des étiquettes publiées.
- **Le calcul souverain procure un départ mécanique, non économique** (problème ouvert 7). Ce protocole plafonne le degré de concentration que peut atteindre l'hébergement ; il ne peut financer le départ de personne. Nommé, non résolu.
- **Vérification indépendante de ML-DSA-65.** La vérification de conformité Python couvre
  les octets canoniques ML-DSA-65 et les signatures Ed25519 sortantes de la mise à niveau.
  La vérification des signatures ML-DSA-65 utilise `crypto/mldsa` de Go. La vérification
  indépendante de ces signatures entre langages reste ouverte.

## Déclaration de dépendances

La bibliothèque de référence exige Go 1.27.0 ou ultérieur pour `crypto/mldsa` et n'utilise
que la bibliothèque standard de Go. La CI vérifie que le module reste une feuille de
dépendances.

## Version v0.5.0 proposée

Publiez d'abord v0.4.0 avec les changements de délimitation des réponses. La v0.5.0
proposée ajoute les domaines de signature ML-DSA-65 et la mise à niveau du jeu de clés
d'opérateur autorisée par Ed25519. Elle préserve les octets de signature Ed25519 existants
et exige Go 1.27. Coordonnez les mises à niveau de Cloudy et de SoHoLINK avant d'activer la
nouvelle suite.

## Rattachement du transport de référence pour les réponses

SPEC §7.1 lie les réponses JSON réussies à exactement un document complet.
`TestHandlerEncodesOneSuccessfulDocument` vérifie les réponses de tâche et de frais du
coordinateur.
`transport/httpjson/client.go` impose l'EOF et écarte les résultats partiels ;
`TestClientCompleteResponse`, `TestClientDoesNotReturnPartialResponse` et
`TestClientResponseVectors` le vérifient. `MaxResponseBytes` est un budget local, à
adhésion volontaire, pour le corps des réponses réussies, et non une règle d'admission ou
de nombre de tâches à l'échelle du réseau.
`TestClientSuccessBudget`, `TestClientOverflowBeforeDecoding`,
`TestClientResponseReadFailure`, `TestClientResponseErrorWithFinalJSONBytes`,
`TestClientChunkedSignedResponse` et
`TestClientCancellationWhileReadingResponse` couvrent les lectures bornées, le nettoyage,
la préservation des signatures et l'annulation. La CI exécute
`testdata/reproduce_responses.py` pour vérifier indépendamment la délimitation, les formes
des opérations et les budgets par rapport aux jeux d'essai partagés. La CI exécute
séparément `testdata/reproduce_spec.py` pour reproduire les vecteurs de signature
canoniques.

La version **v0.4.0** du module inclut cette délimitation et une vérification plus stricte
des instants signés. Le `time.Time` zéro de Go (an 1) est rejeté. L'époque Unix est valide.
Les changements postérieurs à v0.4.0 font que les signataires de référence vident la
signature pour les instants situés hors de la plage des nanosecondes Unix en entier signé
de 64 bits, pour Ed25519 comme pour ML-DSA-65. Les domaines de message existants ainsi que
les champs canoniques et les signatures des messages valides sont inchangés.

## Vérifications de fiabilité

[RELIABILITY.md](RELIABILITY.md) fait correspondre la couverture du transport et des
entrées mal formées à des commandes locales et à `.github/workflows/reliability.yml` : des
tests avec détection des situations de compétition, cinq cibles de fuzzing bornées et des
entrées d'échec conservées. Le décodage JSON seul n'authentifie ni ne valide un message ;
le rattachement à l'identité du nœud, l'état de rejeu et la résolution de la clé courante
restent des obligations du coordinateur/middleware.

## Notes propres au produit (en dernier, conformément à la règle d'ordonnancement)

SoHoLINK est le coordinateur de référence ; Cloudy est un frontend de référence. Tous deux consomment ce module par étiquette de version publiée. Aucun des deux n'est privilégié par le protocole : toute implémentation conforme peut remplacer l'un ou l'autre.
