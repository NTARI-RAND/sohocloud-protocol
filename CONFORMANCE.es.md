> Traducción comunitaria (borrador) — Política P2-002 de NTARI, Difusión Multilingüe Global. Fuente: CONFORMANCE.md (original en inglés, instantánea del 2026-12-31). Borrador comunitario asistido por máquina, pendiente de revisión por mantenedores regionales conforme a P2-002 §3.1. Las especificaciones técnicas centrales permanecen en inglés conforme a §2.2.
>
> ¿Encontraste un error en esta traducción? Tu corrección es una contribución
> bienvenida y valorada: haz un fork del repositorio y abre un pull request en
> <https://github.com/NTARI-RAND/sohocloud-protocol>.

> **El original en inglés es normativo.** Esta traducción se ofrece para lectura, no para interpretación: donde difiera de `CONFORMANCE.md`, rige el inglés. Las palabras clave normativas (MUST, MUST NOT, SHOULD, SHOULD NOT, MAY), los nombres de campos, las etiquetas y los identificadores se mantienen en inglés porque constituyen el contrato de conformidad.

# Conformidad — Arquitectura de Doble Faz (Janus-Facing Architecture)

Este documento es la autodescripción del módulo en los propios términos de la arquitectura, expuesta **antes** de cualquier cosa específica del producto o del despliegue, según la regla de orden de la arquitectura. Sigue la disciplina de legibilidad de la arquitectura: una afirmación de conformidad está vinculada al mecanismo y a la verificación que la hacen cumplir, o se etiqueta como suplencia. La prosa no vinculada es marketing.

La arquitectura es la **Arquitectura de Doble Faz (JFA)** — el documento unificado de arquitectura de NTARI, documentación libre bajo el común AGPL-3.0 del proyecto. Nombra roles y mecanismos, nunca productos; este módulo declara qué rol ocupa y muestra sus vínculos.

## Declaración de rol

Este módulo es el **protocolo de coordinación** de un **sustrato** de JFA: el lenguaje del canal, hoja de dependencias, mediante el cual las máquinas propiedad de los participantes son reconocidas, anuncian su capacidad, y toman e informan trabajo. La garantía del sustrato a la que sirve: **coordinación sobre infraestructura que los participantes pueden poseer — sin un punto de estrangulamiento de alojamiento imposible de eliminar.**

| Término de este módulo | Rol en la arquitectura |
|---|---|
| Node | infraestructura propiedad de los participantes — las máquinas con las que contribuyen los miembros |
| Coordinator | el coordinador: orquestación del lado de los nodos, un rol intercambiable |
| Frontend | un frontend: la aplicación de cara a los miembros |
| FeeDeclaration | la declaración de tarifas del coordinador, de su autoría, legible e impugnable |
| JobReport | una afirmación de trabajo (anclaje atestiguado reservado — véanse las suplencias) |

## Invariantes y sus vínculos

| Invariante (arquitectura) | Mecanismo aquí | Verificación |
|---|---|---|
| El protocolo de coordinación es una **hoja de dependencias** | `go.mod` declara cero requisitos; solo biblioteca estándar | CI: `.github/workflows/dependency-leaf.yml` hace fallar la compilación ante cualquier dependencia añadida; `TestInvariant_P_lean_code_StdlibOnlyCopyleft` (véase más abajo) |
| **Las personas nunca aparecen en el canal** | La única identidad que este módulo conoce es la identidad de carga de trabajo — el NodeID de `identity/` con su vínculo SPIFFE canónico; ningún mensaje lleva un nombre, un contacto ni un campo con forma de persona | SPEC (normativo); la superficie de tipos; vectores de referencia |
| **Sin punto de estrangulamiento de alojamiento imposible de eliminar** | El coordinador es un rol intercambiable: un frontend MAY ejecutar su propio coordinador o emparejar directamente con los nodos (SPEC §1) | Texto normativo de SPEC; existen dos consumidores contra la etiqueta publicada |
| **Legibilidad de las tarifas** | Las tarifas existen en el canal solo como una `FeeDeclaration` firmada por el coordinador — de su autoría, legible, impugnable | `fees/`; vectores de referencia |
| **La legibilidad es un resultado, no un comentario** | `SPEC.md` es normativo y un entregable de la compilación: un implementador externo construye a partir de él sin leer este código fuente | `testdata/vectors.json` contiene ambas suites y la actualización del conjunto de claves. El reproductor independiente en Python verifica los bytes canónicos y las firmas Ed25519. Las pruebas de referencia de Go verifican también las firmas ML-DSA-65. |
| **Codificación canónica y determinista** | `canon/` codifica cargas útiles de firma con prefijo de longitud, con dominios separados para Ed25519, ML-DSA-65 y la actualización del conjunto de claves (SPEC §§3, 4, 11, 12) | `TestVectors` compara todos los bytes y firmas de referencia. `testdata/reproduce_spec.py` verifica de forma independiente las 15 preimágenes ML-DSA-65 y la preimagen de la actualización. |
| **Marcas de tiempo representables** (SPEC §3) | Cada verificador de mensajes que llevan marca de tiempo verifica `canon.ValidTime` antes de verificar la firma; una firma sobre bytes canónicos incompletos no puede autorizar una marca de tiempo inválida | `TestVerifyRejectsUnrepresentableTime` y `TestVerifyRepresentableTimeBoundaries` cubren Ed25519 y ML-DSA-65. `FuzzMessageVerification` cubre Ed25519. |
| **Suite de firma registrada** (SPEC §§11–12) | El `VerifyWith` del núcleo selecciona una única suite configurada. La verificación de operadores rechaza los mapas activos con algoritmos mezclados. | `TestCoreMessagesAcceptMLDSA65OnlyWithMatchingKey` y `TestOperatorMLDSA65SigningPaths` |

## Vínculos con el registro de JFA

Las pruebas que vinculan un ID del registro de invariantes de Janus (`jfa-conformance-suite.py` en NTARI-RAND/Janus) se nombran `TestInvariant_<ID>_<Name>`, escribiendo como `_` cualquier `-` del ID. `go test -run TestInvariant_ -v ./...` las lista; `jfa-conformance-suite.py --bindings ../sohocloud-protocol` las cuenta.

| ID del registro | Prueba | Lo que verifica |
|---|---|---|
| **P-lean-code** — el software de protocolo no depende de nada más que de la biblioteca estándar de su lenguaje, es auditable en su totalidad y es copyleft | `TestInvariant_P_lean_code_StdlibOnlyCopyleft` (`conformance_test.go`) | `go.mod` no tiene require/replace/exclude/retract, y no hay `go.sum` ni `vendor/`; cada archivo Go, incluidas las pruebas, importa solo la biblioteca estándar o este módulo, y ninguno usa cgo; el reproductor en Python importa solo la biblioteca estándar de Python; `LICENSE` es la GNU AGPL v3 y ningún archivo declara otra licencia SPDX; CI sigue ejecutando `go test ./...`, el reproductor y el flujo de trabajo de hoja de dependencias |
| **SUB-no-inbound-requirement** — un nodo contribuye sin puertos de entrada abiertos ni una dirección estática | `TestInvariant_SUB_no_inbound_requirement_NodeDialsOut` (`no_inbound_test.go`) | SPEC §6 sigue enunciando el modelo pull y lista cada operación como node → coord; las interfaces del coordinador están fijadas y no aparece ninguna interfaz nueva; ningún paquete del canal importa un paquete de red ni tiene un nombre de campo o una etiqueta json que nombre una dirección, host, puerto, endpoint, URL, IP, callback o webhook (plurales incluidos); nada en el módulo abre un socket de escucha ni sirve en uno heredado, y ningún archivo importa con punto un paquete de red; sobre el transporte de referencia, un nodo sin punto de escucha completa listado, latido, tarifas, sondeo, declinación e informe en una conexión saliente nueva por llamada, a través de un cambio de dirección. Residuo, nombrado: el agente de nodo de Cloudy aún no ejecuta este bucle; una ruta NAT/CGNAT real es una prueba multinodo (Fase 2); los sinónimos de dirección se dejan a la revisión; las operaciones de almacenamiento y del ciclo de vida de las claves están cubiertas solo por la fijación de interfaces |

## Deliberadamente fuera de alcance

Este módulo **no** es la economía de miembros, y esa ausencia es un invariante, no una brecha: sin depósito de garantía, sin crédito emitido por los miembros, sin pacto de reputación, sin registro sellado por diálogo, sin adjudicación de disputas. Estos pertenecen a las capas superiores (registro, pacto, economía), viven en los frontends y MUST NOT migrar a esta hoja. La identidad única de participante es igualmente una obligación de los frontends — esta capa no conoce personas en absoluto.

## Suplencias y residuos abiertos

Nombrados según la regla de honestidad de la arquitectura: un ejemplo práctico que ocultara dónde se queda corto solo enseñaría a ocultar.

- **`anchor/` es un stub, etiquetado como tal en la documentación de su paquete.** El anclaje atestiguado y de solo adición de las afirmaciones de empleo (trabajo que entra, resultado que sale, medición) está reservado, no construido. Hasta que exista, el relato de un coordinador sobre el trabajo completado es autoatestiguado — el problema abierto 6 de la arquitectura, acoplado al problema abierto 2.
- **v0 es UNSTABLE.** Las formas del canal pueden cambiar sin garantías de compatibilidad hasta v1; los consumidores fijan etiquetas publicadas.
- **El cómputo soberano compra una salida mecánica, no económica** (problema abierto 7). Este protocolo limita cuán concentrado puede llegar a estar el alojamiento; no puede financiar la salida de nadie. Nombrado, no resuelto.
- **Verificación independiente de ML-DSA-65.** La verificación de conformidad en Python
  cubre los bytes canónicos de ML-DSA-65 y las firmas Ed25519 salientes de la
  actualización. La verificación de las firmas ML-DSA-65 usa `crypto/mldsa` de Go. La
  verificación independiente entre lenguajes de esas firmas sigue abierta.

## Declaración de dependencias

La biblioteca de referencia requiere Go 1.27.0 o posterior para `crypto/mldsa` y usa solo
la biblioteca estándar de Go. CI verifica que el módulo siga siendo una hoja de
dependencias.

## Versión v0.5.0 propuesta

Publique primero la v0.4.0 con los cambios en el enmarcado de las respuestas. La v0.5.0
propuesta añade dominios de firma ML-DSA-65 y la actualización del conjunto de claves de
operador autorizada con Ed25519. Conserva los bytes de firma Ed25519 existentes y
requiere Go 1.27. Coordine las actualizaciones de Cloudy y SoHoLINK antes de activar la
nueva suite.

## Vínculo del transporte de respuestas de referencia

SPEC §7.1 vincula las respuestas JSON exitosas a exactamente un documento completo.
`TestHandlerEncodesOneSuccessfulDocument` verifica las respuestas de trabajos y de tarifas
del coordinador.
`transport/httpjson/client.go` hace cumplir el EOF y descarta los resultados parciales;
`TestClientCompleteResponse`, `TestClientDoesNotReturnPartialResponse` y
`TestClientResponseVectors` lo verifican. `MaxResponseBytes` es un presupuesto local y de
inclusión voluntaria para el cuerpo de las respuestas exitosas, no una regla de admisión
ni de conteo de trabajos para toda la red.
`TestClientSuccessBudget`, `TestClientOverflowBeforeDecoding`,
`TestClientResponseReadFailure`, `TestClientResponseErrorWithFinalJSONBytes`,
`TestClientChunkedSignedResponse` y
`TestClientCancellationWhileReadingResponse` cubren las lecturas acotadas, la limpieza,
la preservación de la firma y la cancelación. CI ejecuta
`testdata/reproduce_responses.py` para verificar de forma independiente el enmarcado, las
formas de las operaciones y los presupuestos frente a los fixtures compartidos. CI
ejecuta por separado `testdata/reproduce_spec.py` para reproducir los vectores canónicos
de firma.

La versión **v0.4.0** del módulo incluye este enmarcado y una verificación más estricta
de los tiempos firmados. Se rechaza el `time.Time` cero de Go (año 1). La época Unix es
válida. Los cambios posteriores a la v0.4.0 hacen que los firmantes de referencia borren
la firma para los tiempos fuera del rango de nanosegundos Unix de 64 bits con signo,
tanto para Ed25519 como para ML-DSA-65. Los dominios de mensajes existentes y los campos
canónicos y las firmas de los mensajes válidos no cambian.

## Verificaciones de fiabilidad

[RELIABILITY.md](RELIABILITY.md) relaciona la cobertura de transporte y de entradas mal
formadas con comandos locales y `.github/workflows/reliability.yml`: pruebas con detección
de carreras activada, cinco objetivos de fuzzing acotados y entradas de fallo conservadas.
La decodificación de JSON por sí sola no autentica ni valida un mensaje; el vínculo de
identidad del nodo, el estado de repetición y la resolución de la clave vigente siguen
siendo obligaciones del coordinador/middleware.

## Notas específicas del producto (al final, según la regla de orden)

SoHoLINK es el coordinador de referencia; Cloudy es un frontend de referencia. Ambos consumen este módulo mediante una etiqueta de versión publicada. Ninguno de los dos es privilegiado por el protocolo: cualquier implementación conforme puede reemplazar a cualquiera de ellos.
