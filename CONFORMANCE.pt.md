> Tradução comunitária (rascunho) — Política NTARI P2-002, Transmissão Multilíngue Global (Global Multilingual Broadcast). Fonte: CONFORMANCE.md (original em inglês, snapshot de 2026-12-31). Rascunho comunitário assistido por máquina, pendente de revisão por mantenedor regional conforme P2-002 §3.1. As especificações técnicas centrais permanecem em inglês conforme §2.2.
>
> Notou algum erro nesta tradução? Correções de tradução são contribuições
> valiosas e muito bem-vindas: faça um fork do repositório e abra um pull
> request em <https://github.com/NTARI-RAND/sohocloud-protocol>.

> O original em inglês é normativo. Esta tradução é oferecida para leitura, não para interpretação: onde ela divergir de `CONFORMANCE.md`, prevalece o inglês. As palavras-chave normativas (MUST, MUST NOT, SHOULD, SHOULD NOT, MAY), os nomes de campos, os rótulos e os identificadores são mantidos em inglês porque constituem o contrato de conformidade.

# Conformidade — Arquitetura de Dupla Face (Janus-Facing Architecture)

Este documento é a autodescrição do módulo nos próprios termos da arquitetura, apresentada **antes** de qualquer coisa específica de produto ou de implantação, conforme a regra de ordenação da arquitetura. Ele segue a disciplina de legibilidade da arquitetura: uma alegação de conformidade está vinculada ao mecanismo e à verificação que a fazem cumprir, ou é rotulada como solução provisória (stand-in). Prosa sem vínculo é marketing.

A arquitetura é a **Arquitetura de Dupla Face (JFA)** — o documento unificado de arquitetura da NTARI, documentação livre sob o comum (commons) AGPL-3.0 do projeto. Ela nomeia papéis e mecanismos, nunca produtos; este módulo declara qual papel preenche e mostra seus vínculos.

## Declaração de papel

Este módulo é o **protocolo de coordenação** de um **substrato** JFA: a linguagem de canal (wire), folha de dependências, pela qual máquinas de propriedade dos participantes são reconhecidas, anunciam capacidade, e assumem e relatam trabalho. A garantia de substrato a que ele serve: **coordenação sobre infraestrutura que os participantes podem possuir — nenhum ponto de estrangulamento de hospedagem irremovível.**

| Termo deste módulo | Papel na arquitetura |
|---|---|
| Node | infraestrutura de propriedade dos participantes — as máquinas com que os membros contribuem |
| Coordinator | o coordenador: orquestração do lado dos nós, um papel plugável |
| Frontend | um frontend: o aplicativo voltado aos membros |
| FeeDeclaration | a declaração de taxas de autoria do coordenador, legível e contestável |
| JobReport | uma alegação de trabalho (ancoragem testemunhada reservada — ver soluções provisórias) |

## Invariantes e seus vínculos

| Invariante (arquitetura) | Mecanismo aqui | Verificação |
|---|---|---|
| O protocolo de coordenação é uma **folha de dependências** | `go.mod` declara zero requisitos; somente a biblioteca padrão | CI: `.github/workflows/dependency-leaf.yml` faz o build falhar diante de qualquer dependência adicionada; `TestInvariant_P_lean_code_StdlibOnlyCopyleft` (ver abaixo) |
| **Pessoas nunca aparecem no canal** | A única identidade que este módulo conhece é a identidade de carga de trabalho — o NodeID de `identity/` com seu vínculo SPIFFE canônico; nenhuma mensagem carrega nome, contato ou campo com formato de pessoa | SPEC (normativa); a superfície de tipos; vetores golden |
| **Nenhum ponto de estrangulamento de hospedagem irremovível** | O coordenador é um papel plugável: um frontend MAY executar seu próprio coordenador ou fazer o pareamento diretamente com os nós (SPEC §1) | Texto normativo da SPEC; existem dois consumidores que usam a tag publicada |
| **Legibilidade das taxas** | As taxas existem no canal apenas como uma `FeeDeclaration` assinada pelo coordenador — com autoria, legível, contestável | `fees/`; vetores golden |
| **A legibilidade é uma saída, não um comentário** | `SPEC.md` é normativo e um entregável do build: um implementador externo constrói a partir dele sem ler este código-fonte | `testdata/vectors.json` tem as duas suítes e a atualização do conjunto de chaves. O reprodutor independente em Python verifica os bytes canônicos e as assinaturas Ed25519. Os testes golden em Go também verificam as assinaturas ML-DSA-65. |
| **Codificação canônica e determinística** | `canon/` codifica payloads de assinatura com prefixo de comprimento, com domínios separados para Ed25519, ML-DSA-65 e atualização do conjunto de chaves (SPEC §§3, 4, 11, 12) | `TestVectors` compara todos os bytes e assinaturas golden. `testdata/reproduce_spec.py` verifica de forma independente todas as 15 pré-imagens ML-DSA-65 e a pré-imagem da atualização. |
| **Marcas de tempo representáveis** (SPEC §3) | Todo verificador de mensagem que carrega marca de tempo verifica `canon.ValidTime` antes de verificar a assinatura; uma assinatura sobre bytes canônicos incompletos não pode autorizar uma marca de tempo inválida | `TestVerifyRejectsUnrepresentableTime` e `TestVerifyRepresentableTimeBoundaries` cobrem Ed25519 e ML-DSA-65. `FuzzMessageVerification` cobre Ed25519. |
| **Suíte de assinatura registrada** (SPEC §§11–12) | O `VerifyWith` do núcleo seleciona uma única suíte configurada. A verificação de operador rejeita mapas ativos com algoritmos mistos. | `TestCoreMessagesAcceptMLDSA65OnlyWithMatchingKey` e `TestOperatorMLDSA65SigningPaths` |

## Vínculos ao cadastro da JFA

Os testes que vinculam um ID do cadastro de invariantes do Janus (`jfa-conformance-suite.py` em NTARI-RAND/Janus) são nomeados `TestInvariant_<ID>_<Name>`, com qualquer `-` do ID escrito como `_`. `go test -run TestInvariant_ -v ./...` os lista; `jfa-conformance-suite.py --bindings ../sohocloud-protocol` os conta.

| ID no cadastro | Teste | O que verifica |
|---|---|---|
| **P-lean-code** — o software de protocolo não depende de nada além da biblioteca padrão de sua linguagem, é auditável por inteiro e é copyleft | `TestInvariant_P_lean_code_StdlibOnlyCopyleft` (`conformance_test.go`) | `go.mod` não tem require/replace/exclude/retract, e não há `go.sum` nem `vendor/`; todo arquivo Go, testes inclusive, importa apenas a biblioteca padrão ou este módulo, e nenhum usa cgo; o reprodutor em Python importa apenas a biblioteca padrão do Python; `LICENSE` é a GNU AGPL v3 e nenhum arquivo declara outra licença SPDX; a CI ainda executa `go test ./...`, o reprodutor e o workflow de folha de dependências |
| **SUB-no-inbound-requirement** — um nó contribui sem portas de entrada abertas nem endereço estático | `TestInvariant_SUB_no_inbound_requirement_NodeDialsOut` (`no_inbound_test.go`) | A SPEC §6 ainda enuncia o modelo pull e lista toda operação como node → coord; as interfaces do coordenador estão fixadas e nenhuma interface nova aparece; nenhum pacote do canal importa um pacote de rede nem tem nome de campo ou tag json que nomeie um endereço, host, porta, endpoint, URL, IP, callback ou webhook (plurais incluídos); nada no módulo abre um socket de escuta nem serve em um socket herdado, e nenhum arquivo faz dot-import de um pacote de rede; pelo transporte de referência, um nó sem listener conclui listagem, heartbeat, taxas, sondagem, recusa e relatório em uma conexão de saída nova a cada chamada, mesmo com uma mudança de endereço. Resíduo, nomeado: o agente de nó do Cloudy ainda não executa esse laço; um caminho real de NAT/CGNAT é um teste multinó (Fase 2); os sinônimos de endereço ficam para a revisão; as operações de armazenamento e de ciclo de vida de chaves são cobertas apenas pela fixação das interfaces |

## Deliberadamente fora do escopo

Este módulo **não** é a economia dos membros, e a ausência é uma invariante, não uma lacuna: sem custódia (escrow), sem crédito emitido pelos membros, sem pacto de reputação, sem registro selado por diálogo, sem julgamento de disputas. Isso pertence às camadas acima (registro, pacto, economia), vive nos frontends e MUST NOT migrar para esta folha. A identidade única de participante é igualmente uma obrigação do frontend — esta camada não conhece pessoa alguma.

## Soluções provisórias e resíduos em aberto

Nomeados conforme a regra de honestidade da arquitetura: um exemplo prático que ocultasse onde fica aquém só ensinaria a ocultar.

- **`anchor/` é um stub, rotulado como tal na documentação de seu pacote.** A ancoragem testemunhada e somente de adição das alegações de emprego (job que entra, resultado que sai, medição) está reservada, não construída. Até que exista, o relato de um coordenador sobre o trabalho concluído é autoatestado — o problema em aberto 6 da arquitetura, acoplado ao problema em aberto 2.
- **A v0 é UNSTABLE (instável).** Os formatos do canal podem mudar sem garantias de compatibilidade até a v1; os consumidores fixam tags publicadas.
- **A computação soberana compra uma saída mecânica, não econômica** (problema em aberto 7). Este protocolo limita o quanto a hospedagem pode se concentrar; ele não pode financiar a saída de ninguém. Nomeado, não resolvido.
- **Verificação independente de ML-DSA-65.** A verificação de conformidade em Python cobre
  os bytes canônicos de ML-DSA-65 e as assinaturas Ed25519 de saída da atualização.
  A verificação das assinaturas ML-DSA-65 usa o `crypto/mldsa` do Go. A verificação
  independente, entre linguagens, dessas assinaturas continua em aberto.

## Declaração de dependências

A biblioteca de referência requer Go 1.27.0 ou posterior para `crypto/mldsa` e usa
apenas a biblioteca padrão do Go. A CI verifica que o módulo continua sendo uma folha de
dependências.

## Lançamento v0.5.0 proposto

Lance primeiro a v0.4.0, com as mudanças de enquadramento das respostas. A v0.5.0
proposta acrescenta domínios de assinatura ML-DSA-65 e a atualização do conjunto de chaves
de operador autorizada por Ed25519. Ela preserva os bytes de assinatura Ed25519 existentes
e requer Go 1.27. Coordene as atualizações do Cloudy e do SoHoLINK antes de ativar a nova
suíte.

## Vínculo das respostas do transporte de referência

A SPEC §7.1 vincula as respostas JSON bem-sucedidas a exatamente um documento completo.
`TestHandlerEncodesOneSuccessfulDocument` verifica as respostas de job e de taxas do
coordenador.
`transport/httpjson/client.go` impõe o EOF e descarta resultados parciais;
`TestClientCompleteResponse`, `TestClientDoesNotReturnPartialResponse` e
`TestClientResponseVectors` verificam isso. `MaxResponseBytes` é um orçamento local, de
opt-in, para o corpo de respostas bem-sucedidas, não uma regra de admissão ou de contagem
de jobs para toda a rede.
`TestClientSuccessBudget`, `TestClientOverflowBeforeDecoding`,
`TestClientResponseReadFailure`, `TestClientResponseErrorWithFinalJSONBytes`,
`TestClientChunkedSignedResponse` e
`TestClientCancellationWhileReadingResponse` cobrem leituras limitadas, limpeza,
preservação de assinatura e cancelamento. A CI executa
`testdata/reproduce_responses.py` para verificar de forma independente o enquadramento,
os formatos das operações e os orçamentos contra as fixtures compartilhadas. A CI executa
separadamente `testdata/reproduce_spec.py` para reproduzir os vetores canônicos de
assinatura.

O lançamento **v0.4.0** do módulo inclui esse enquadramento e uma verificação mais
rigorosa dos tempos assinados. O `time.Time` zero do Go (ano 1) é rejeitado. A época Unix
é válida.
Mudanças posteriores à v0.4.0 fazem com que os assinadores de referência limpem a
assinatura para tempos fora do intervalo de nanossegundos Unix de 64 bits com sinal, tanto
para Ed25519 quanto para ML-DSA-65.
Os domínios de mensagem existentes e os campos canônicos e as assinaturas das mensagens
válidas permanecem inalterados.

## Verificações de confiabilidade

[RELIABILITY.md](RELIABILITY.md) mapeia a cobertura de transporte e de entradas
malformadas para comandos locais e `.github/workflows/reliability.yml`: testes com o
detector de corrida ativado, cinco alvos de fuzz limitados e entradas de falha
conservadas. A decodificação JSON, sozinha, não autentica nem valida uma mensagem; o
vínculo de identidade do nó, o estado de repetição (replay) e a resolução da chave atual
continuam sendo obrigações do coordenador/middleware.

## Notas específicas do produto (por último, conforme a regra de ordenação)

O SoHoLINK é o coordenador de referência; o Cloudy é um frontend de referência. Ambos consomem este módulo por tag de versão publicada. Nenhum dos dois é privilegiado pelo protocolo: qualquer implementação conforme pode substituir qualquer um deles.
