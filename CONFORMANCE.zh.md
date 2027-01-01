> 社区翻译（草稿）——NTARI 政策 P2-002《全球多语言广播》。来源：CONFORMANCE.md（英文原文，2026-12-31 快照）。本文为机器辅助的社区翻译草稿，依照 P2-002 §3.1 待区域维护者审校。根据 §2.2，核心技术规范仍以英文为准。
>
> 如发现译文有误，欢迎 fork 仓库并提交 Pull Request
> 来改进翻译：<https://github.com/NTARI-RAND/sohocloud-protocol>。翻译修正与代码贡献同样宝贵，我们诚挚欢迎。

> 英文原文具有规范效力。本译文仅供阅读，不作解释之用：凡与 `CONFORMANCE.md` 存在分歧之处，以英文为准。规范性关键词（MUST、MUST NOT、SHOULD、SHOULD NOT、MAY）、字段名、标签与标识符均保留英文，因为它们构成符合性契约。

# 符合性——双面架构（Janus-Facing Architecture）

本文档是本模块以该架构自身的术语所作的自我描述，依照架构的顺序规则，在任何产品特定或部署特定内容**之前**陈述。它遵循架构的可理解性准则：一项符合性主张绑定到执行它的机制与检查，否则即被标注为暂代。未经绑定的文字只是营销。

该架构即**双面架构（JFA）**——NTARI 的统一架构文档，是本项目 AGPL-3.0 共有物之下的自由文档。它只命名角色与机制，绝不命名产品；本模块声明自己承担哪一个角色，并展示其绑定。

## 角色声明

本模块是 JFA **基质**的**协调协议**：一种处于依赖叶子位置的线路语言，参与者所拥有的机器借助它得到识别、通告能力，并承接与报告工作。它所服务的基质保证是：**在参与者可以拥有的基础设施上进行协调——不存在无法移除的主机托管咽喉要道。**

| 本模块术语 | 架构角色 |
|---|---|
| Node（节点） | 参与者所拥有的基础设施——成员所贡献的机器 |
| Coordinator（协调者） | 协调者：节点侧的编排，一个可插拔的角色 |
| Frontend（前端） | 一个前端：面向成员的应用 |
| FeeDeclaration | 由协调者撰写的、可理解、可质疑的费用声明 |
| JobReport | 一项工作主张（经见证的锚定尚属预留——见暂代部分） |

## 不变式及其绑定

| 不变式（架构） | 此处的机制 | 检查 |
|---|---|---|
| 协调协议是一个**依赖叶子** | `go.mod` 声明零项依赖要求；仅使用标准库 | CI：`.github/workflows/dependency-leaf.yml` 在新增任何依赖时使构建失败；`TestInvariant_P_lean_code_StdlibOnlyCopyleft`（见下文） |
| **个人绝不出现在线路上** | 本模块所知的唯一身份是工作负载身份——`identity/` NodeID 及其规范的 SPIFFE 绑定；任何消息都不携带姓名、联系方式或具有个人形态的字段 | SPEC（规范性）；类型表面；黄金向量 |
| **不存在无法移除的主机托管咽喉要道** | 协调者是一个可插拔的角色：前端 MAY 运行自己的协调者，或直接与节点匹配（SPEC §1） | SPEC 规范性文本；已有两个基于已发布标签的使用方 |
| **费用可理解性** | 费用在线路上只以协调者签名的 `FeeDeclaration` 形式存在——由其撰写、可理解、可质疑 | `fees/`；黄金向量 |
| **可理解性是一项产出，而非一条注释** | `SPEC.md` 具有规范性，且是一项构建交付物：外部实现者无需阅读本源码即可据其进行构建 | `testdata/vectors.json` 包含两个套件以及密钥集升级。独立的 Python 复现器检查规范字节与 Ed25519 签名。Go 黄金测试还检查 ML-DSA-65 签名。 |
| **规范、确定性的编码** | `canon/` 对带长度前缀的签名载荷进行编码，Ed25519、ML-DSA-65 与密钥集升级各有独立的域（SPEC §§3, 4, 11, 12） | `TestVectors` 比较全部黄金字节与签名。`testdata/reproduce_spec.py` 独立检查全部 15 个 ML-DSA-65 原像以及升级原像。 |
| **可表示的时间戳**（SPEC §3） | 每一个带时间戳消息的验证器都先检查 `canon.ValidTime`，再检查签名；对不完整规范字节所作的签名无法授权一个无效的时间戳 | `TestVerifyRejectsUnrepresentableTime` 与 `TestVerifyRepresentableTimeBoundaries` 覆盖 Ed25519 与 ML-DSA-65。`FuzzMessageVerification` 覆盖 Ed25519。 |
| **已注册的签名套件**（SPEC §§11–12） | 核心的 `VerifyWith` 选择一个已配置的套件。运营者验证会拒绝混有多种算法的活跃映射。 | `TestCoreMessagesAcceptMLDSA65OnlyWithMatchingKey` 与 `TestOperatorMLDSA65SigningPaths` |

## JFA 注册表绑定

绑定 Janus 不变式注册表（NTARI-RAND/Janus 中的 `jfa-conformance-suite.py`）中某个 ID 的测试，命名为 `TestInvariant_<ID>_<Name>`，ID 中的任何 `-` 都写作 `_`。`go test -run TestInvariant_ -v ./...` 会列出它们；`jfa-conformance-suite.py --bindings ../sohocloud-protocol` 会对它们计数。

| 注册表 ID | 测试 | 它检查什么 |
|---|---|---|
| **P-lean-code**——协议软件除其语言的标准库外不依赖任何其他事物，可被整体审计，并且是 copyleft | `TestInvariant_P_lean_code_StdlibOnlyCopyleft`（`conformance_test.go`） | `go.mod` 中没有 require/replace/exclude/retract，也不存在 `go.sum` 或 `vendor/`；每一个 Go 文件（包括测试）都只导入标准库或本模块，且没有任何文件使用 cgo；Python 复现器只导入 Python 标准库；`LICENSE` 是 GNU AGPL v3，且没有任何文件声明其他 SPDX 许可证；CI 仍然运行 `go test ./...`、复现器以及依赖叶子工作流 |
| **SUB-no-inbound-requirement**——节点无需开放入向端口或静态地址即可贡献 | `TestInvariant_SUB_no_inbound_requirement_NodeDialsOut`（`no_inbound_test.go`） | SPEC §6 仍然陈述拉取模型，并把每一项操作都列为 node → coord；协调者接口已被固定，且没有出现新的接口；没有任何线路包导入网络包，也没有任何线路包带有指名地址、主机、端口、端点、URL、IP、回调或 webhook 的字段名或 json 标签（包括复数形式）；模块中没有任何内容打开监听套接字或在继承而来的套接字上提供服务，也没有任何文件以点导入方式导入网络包；在参考传输之上，一个没有监听器的节点在每次调用使用一个全新出向连接的情况下，跨越一次地址变更，完成挂牌、心跳、费用、轮询、谢绝与报告。残余问题，已命名：Cloudy 的节点代理尚未运行这一循环；真实的 NAT/CGNAT 路径是一项多节点（第 2 阶段）测试；地址的同义词留待审查；存储与密钥生命周期操作仅由接口固定加以覆盖 |

## 刻意排除在范围之外

本模块**不是**成员经济，而这种缺席是一项不变式，而非缺口：没有托管（escrow），没有成员发行的信用，没有声誉约定，没有经对话密封的记录，也没有争议裁断。这些属于更上方的各层（记录、约定、经济），存在于前端之中，并且 MUST NOT 迁移到这一叶子中。单一参与者身份同样是前端的义务——这一层完全不知晓任何个人。

## 暂代与未决残余问题

依照架构的诚实规则予以命名：一个掩盖自身不足之处的范例，只会教人掩盖。

- **`anchor/` 是一个桩，其包文档中已如此标注。** 对雇佣主张（作业进入、结果输出、计量）进行经见证的、仅可追加的锚定，目前尚属预留，尚未构建。在它存在之前，协调者对已完成工作的陈述属于自我证明——即该架构的开放问题 6，与开放问题 2 相耦合。
- **v0 为 UNSTABLE。** 在 v1 之前，线路形态可能发生变化而不提供兼容性保证；使用方固定到已发布的标签。
- **主权算力换来的是机械意义上的退出，而非经济意义上的退出**（开放问题 7）。本协议限制了主机托管能够集中到何种程度；它无法为任何人的退出提供资金。已命名，尚未解决。
- **独立的 ML-DSA-65 验证。** Python 符合性检查覆盖 ML-DSA-65 规范字节以及该升级中卸任方的
  Ed25519 签名。ML-DSA-65 签名的验证使用 Go 的 `crypto/mldsa`。
  对这些签名的独立跨语言验证仍属未决。

## 依赖声明

参考库因 `crypto/mldsa` 而要求 Go 1.27.0 或更高版本，并且只使用 Go 标准库。
CI 检查本模块始终是一个依赖叶子。

## 拟议的 v0.5.0 发布

先发布带有响应分帧变更的 v0.4.0。拟议的 v0.5.0 增加 ML-DSA-65 签名域，
以及由 Ed25519 授权的运营者密钥集升级。它保留现有的 Ed25519 签名字节，并要求 Go 1.27。
在激活新套件之前，请先协调 Cloudy 与 SoHoLINK 的升级。

## 参考响应传输绑定

SPEC §7.1 把成功的 JSON 响应绑定为恰好一份完整的文档。
`TestHandlerEncodesOneSuccessfulDocument` 检查协调者的作业响应与费用响应。
`transport/httpjson/client.go` 强制要求 EOF 并丢弃不完整的结果；
`TestClientCompleteResponse`、`TestClientDoesNotReturnPartialResponse` 与
`TestClientResponseVectors` 对此进行检查。`MaxResponseBytes` 是一项本地的、
选择加入的成功响应体预算，而不是全网范围的准入规则或作业计数规则。
`TestClientSuccessBudget`、`TestClientOverflowBeforeDecoding`、
`TestClientResponseReadFailure`、`TestClientResponseErrorWithFinalJSONBytes`、
`TestClientChunkedSignedResponse` 与
`TestClientCancellationWhileReadingResponse` 覆盖有界读取、清理、签名保留与取消。
CI 运行 `testdata/reproduce_responses.py`，对照共享的夹具独立检查分帧、
操作形态与预算。CI 另行运行 `testdata/reproduce_spec.py` 以复现规范签名向量。

模块发布版本 **v0.4.0** 包含这一分帧以及对已签名时间更严格的验证。
Go 的零值 `time.Time`（公元 1 年）会被拒绝。Unix 纪元是有效的。
v0.4.0 之后的变更使参考签名器对超出有符号 64 位 Unix 纳秒范围的时间清除签名，
对 Ed25519 与 ML-DSA-65 均是如此。
现有的消息域以及有效消息的规范字段与签名保持不变。

## 可靠性检查

[RELIABILITY.md](RELIABILITY.md) 把传输覆盖与畸形输入覆盖对应到本地命令和
`.github/workflows/reliability.yml`：启用竞态检测的测试、五个有界模糊测试目标，
以及保留下来的失败输入。仅凭 JSON 解码并不能认证或校验一条消息；
节点身份绑定、重放状态与当前密钥解析仍然是协调者/中间件的义务。

## 产品特定说明（依照顺序规则，置于最后）

SoHoLINK 是参考协调者；Cloudy 是一个参考前端。二者都以已发布的版本标签使用本模块。协议不赋予其中任何一方特权：任何符合规范的实现都可以取代其中任一方。
