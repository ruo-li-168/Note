# es_message_outrange_2491036_cr_1

# 机器人搜索消息压缩（Kafka outrange）CR 审查报告

## CR 审查报告

**审查范围**

- admin（`D:\WorkCode\admin`，分支 `bugfix_es_message_outrange`）`git diff master...HEAD`：
    - `internal/service/robot_search/robot_search.go`（+33/-5）：`_sendToMQ` 在 `Produce` 前对消息体 gzip，并写入 Header `Content-Encoding: gzip`
    - `.gitignore`（+1）：末尾新增 `/output`
- searchsys（`D:\WorkCode\searchsys`，分支 `bugfix_es_message_outrange`）`git diff master...HEAD`：
    - `index/notify_robot.go`（+32/-1）：新增 `decodeRobotMsgBody`，按 Header 或 gzip 魔数解压后再 `json.Unmarshal`
- 仅审查变更行及其直接上下文；`vendor/` 已排除。

**审查模式**：增量审查（跨 2 个仓库、2 个文件）；主 agent 串行审查（改动面小，未启用 subagent 并行分片）。

**涉及规则**：`references/go.md`（GO1-11 风格、GS1-26 安全编码、GC1-12 并发、S1-S4 场景、R1-R4 复用）、`references/log.md`（L1-6、E1-2、G1-6、LOG1-14）、`references/middleware.md` § Kafka、`references/shared.md`。

**变更背景**：大 ISV 机器人的可见范围是「全租户并集」，`RobotData`（robot_search.go:30-52）中 `VisibleCorpIDs/VisibleDepartmentIDs/VisibleUserIDs` 序列化后可达 1MB 以上，超过 Kafka producer 的 `MaxMessageBytes`（1,000,000）被丢弃。本次改为生产端统一压缩、消费端兼容两种消息体，方向正确，两仓库 `go build ./internal/service/robot_search/`、`go build ./index/` 均通过。

### 问题列表

#### [建议]

1. [建议] R3 robot_search.go:666、notify_robot.go:24 **同一份线格式约定（Header 名 **`Content-Encoding`**、取值 **`gzip`**）在两个仓库各写一份未导出常量，且借用了 HTTP 语义的头名，任何一侧单独改名都不会编译报错，只能靠对端魔数兜底静默兼容。** 两个服务都依赖 `ksogit.kingsoft.net/chat/lib/async`，建议把「压缩/解压 + Header 约定」收敛到 lib 的 async 包（如 `async.Message.Compress()` / `Decode()`），至少也应在一侧留交叉引用注释，并在 MR 里注明这是跨服务协议而非模块内部常量。

规则：复用与设计模式 > R3 可用共享能力却各自实现（Non-blocking）

忽略：否

```go
robotMsgContentEncodingHeader  = "Content-Encoding"
robotMsgContentEncodingGzipVal = "gzip"
```

1. [建议] 通用代码质量 robot_search.go:677 **每条消息都新建 **`bytes.Buffer`** + **`gzip.NewWriter`**，并使用默认压缩级别（level 6）：1MB 级 JSON 单条约 20~30ms CPU，而 **`_sendToMQ`** 在多语言场景下会被循环调用（robot_search.go:324、454、475 等）。** 这里的目标只是把体积压到 `MaxMessageBytes` 以下，建议改用 `gzip.NewWriterLevel(&buf, gzip.BestSpeed)`（文本型 JSON 压缩率损失很小、耗时约减半），并用 `sync.Pool` 复用 writer 与 buffer，避免每条消息的反复分配。

规则：通用代码质量 > 性能（压缩级别与对象复用）

忽略：否

```go
zw := gzip.NewWriter(&buf) // 默认 level 6，逐条新建
if _, err = zw.Write(b); err != nil {
```

1. [建议] 通用代码质量 .gitignore:77 **本次只在 .gitignore 末尾补了 **`/output`**，但工作区里仍有一批未被忽略的本地数据文件（**`data/chat_message.txt`** 2.3MB、**`data/wps_id.txt`** 997KB、**`data/csv/协作研发压测环境/*`** 等，**`git check-ignore data`** 返回未忽略），一旦 **`git add .`** 就会被带进仓库。** 建议把这些压测/导出数据目录一并加入 .gitignore（或确认其用途后放到仓库外），交付前用 `git status` 复核工作区干净。

规则：通用代码质量 > 仓库卫生（本地数据误提交风险）

忽略：否

```
+ /output
# data/ 未被忽略：data/chat_message.txt、data/wps_id.txt 等仍在工作区
```

1. [建议] 通用代码质量 notify_robot.go:36 `decodeRobotMsgBody`** 是本次新增的关键分支逻辑（Header 命中 / 魔数命中 / 明文三条路径，外加超限行为），但没有对应单测；searchsys 的 **`index/`** 包已有 **`robot_search_i18n_test.go`** 等测试习惯。** 建议补 table-driven 测试：明文 JSON、Header=gzip 的压缩体、仅带魔数无 Header 的压缩体、非 gzip 前缀但 Header 声称 gzip 的异常体、以及超过 `robotMsgMaxDecompressedSize` 的压缩体，确保兼容旧消息这条承诺有测试兜底。

规则：通用代码质量 > 关键逻辑无单测（Non-blocking）

忽略：否

```go
gzipByHeader := msg.Header[robotMsgContentEncodingHeader] == robotMsgContentEncodingGzip
gzipByMagic := len(msg.Body) >= 2 && msg.Body[0] == 0x1f && msg.Body[1] == 0x8b
```

1. [建议] 通用代码质量 notify_robot.go:38 **gzip 魔数 **`0x1f`**/**`0x8b`** 以字面量直写在判断里，属于有明确业务含义的魔数（不属于 0/1/"" 之类豁免零值）。** 建议提取为 `gzipMagic0 = 0x1f`、`gzipMagic1 = 0x8b`，与上面的常量块放在一起，便于后续复用与解释。

规则：通用代码质量 > 魔法数字/字符串

忽略：否

```go
gzipByMagic := len(msg.Body) >= 2 && msg.Body[0] == 0x1f && msg.Body[1] == 0x8b
```

1. [建议] GS13 notify_robot.go:45 `io.LimitReader`** 命中 16MB 上限时是静默截断：**`io.ReadAll`** 不会报错，只会返回恰好 16MB 数据，随后在 **`json.Unmarshal`** 处报 **`unexpected end of JSON input`**，真实原因（解压后超限）被掩盖；若将来合法载荷因可见范围继续膨胀而超过该上限，消息会被当成"坏 JSON"丢掉。** 建议改成可判定的写法：`io.ReadAll(io.LimitReader(zr, robotMsgMaxDecompressedSize+1))` 后判断 `len(body) > robotMsgMaxDecompressedSize` 则返回 `errors.ErrUnexpectedData` 之类的显式错误（日志里带 compressed_len 与解压后长度），并视需要打点，便于区分"消息损坏"和"超出上限"。

规则：Go 安全编码 > GS13 上限未校验/超限无显式判定（Non-blocking）

忽略：否

```go
return io.ReadAll(io.LimitReader(zr, robotMsgMaxDecompressedSize))
```

### 总结

| **类别**  | **数量**   |
| ------- | -------- |
| 必须修复    | 0        |
| 建议优化    | 6        |
| 已忽略（前次） | 0（首次 CR） |

**结论**：压缩/解压方案与"兼容未压缩旧消息"的方向成立，两仓库均可编译；无必须修复项，6 项建议集中在协议常量收敛、压缩开销、仓库卫生、单测与超限可观测性。

**处理记录**：第 1 项（协议常量）按作者意见只补交叉引用注释、不下沉到 lib——admin `robot_search.go:667-672` 与 searchsys `notify_robot.go:24-29` 已互相标注为跨服务协议、需两侧同步修改同步上线，并写明单边改名不会编译报错、只会静默走魔数兜底；两仓库 `gofmt -l` 与 `go build` 均通过。

**处理记录**：第 2 项（压缩开销）按作者意见改为「加压缩边界」而非换压缩级别/复用 writer——admin `robot_search.go:688-703` 仅在 `len(b) > robotMsgCompressThreshold`（`robotMsgCompressThreshold = 512 << 10`，定义于 :675-678）时 gzip 并写 `Content-Encoding: gzip`，512KB 及以下的普通消息直接发明文 JSON、`Header` 为 nil（lib `kafka_producer.go:138-141` 会自行初始化，tracing 注入安全）。消费端无需改动：明文首字节是 `{`，`gzipByMagic` 为 false，原样返回。`gofmt -l`、`go vet`、`go build ./internal/service/robot_search/` 均通过。

**处理记录**：第 4 项（单测）已补 searchsys `index/notify_robot_test.go`（`package index`，goconvey 风格，与同目录 `notify_msg_test.go` 一致），8 个用例：明文无 Header、Header= gzip、仅 gzip 魔数命中、Header 声称 gzip 但体为明文、截断 gzip、空 body、解压后恰好等于上限通过、超过上限返回显式错误。`gofmt -l`、`go vet ./index/`、`go test ./index/ -run TestDecodeRobotMsgBody` 均通过（17 assertions）。

**处理记录**：第 5 项（gzip 魔数）已在 searchsys `index/notify_robot.go:33-35` 提取为 `gzipMagicFirstByte = 0x1f` / `gzipMagicSecondByte = 0x8b`（注释引 RFC 1952 §2.3.1），`:46` 的 `gzipByMagic` 改用常量；顺带把 `:22-24` 的协议注释与新阈值对齐（原文写「对所有 robot 消息做了 gzip」，已改为「超过 `robotMsgCompressThreshold` 的才压缩，其余及旧消息为明文」）。`gofmt -l`、`go vet ./index/`、`go build ./index/`、`go test ./index/ -run TestDecodeRobotMsgBody` 均通过。

**处理记录**：第 3 项（`data/` 未忽略）已在 admin `.gitignore:79-80` 追加 `# 本地调试/压测数据（含数 MB 样例），不入库` + `/data`，用**根锚定**的 `/data` 而不是裸 `data/`：`vendor/golang.org/x/net/publicsuffix/data/` 等已跟踪路径不受影响（`git ls-files` 复核仍在册），`git check-ignore -v data/chat_message.txt` 指向 `.gitignore:80`，`git status` 已不再出现 `?? data/`（该目录 9 个文件、约 8.9MB）。

**处理记录**：第 6 项（超限静默截断）已改为显式报错——searchsys `index/notify_robot.go:53-66`：`io.ReadAll(io.LimitReader(zr, robotMsgMaxDecompressedSize+1))` 多读 1 字节判定，`len(body) > robotMsgMaxDecompressedSize` 时 `return nil, fmt.Errorf("decompressed robot msg body exceeds limit, limit=%d, compressed_len=%d", ...)`，不再把半截数据交给 `json.Unmarshal`（后者会误报 unexpected end of JSON input）；`HandleNotifyRobotByKafka` 原有错误日志已带 `compressed_len`，超限消息现在能一眼看出原因。单测同步翻转：恰好等于上限通过、上限 +1 字节返回含 `exceeds limit` 的错误且 body 为 nil。`gofmt -l`、`go vet ./index/`、`go test ./index/ -run TestDecodeRobotMsgBody` 均通过（17 assertions）。

**已撤回项**：原第 1 项「跨服务发版顺序未固化」（原 [必须]，含 `MsgCommon.Version` 提升建议）——经作者确认 admin 与 searchsys 为同批次同时部署、同时上线，不存在单端先上线的窗口，该项前提不成立，整条撤回，不计入问题数。

### 已核实、不作为问题

- 不能改用 producer 侧批量压缩解决：sarama v1.60.2 `async_producer.go:653-657` 是在批次压缩**之前**按 `msg.ByteSize(version)`（未压缩编码体积）与 `Producer.MaxMessageBytes` 比较，lib 的 `WithProducerCompression(GZIP)` 无法绕过单条超大消息，代码注释中"按未压缩体积校验"的描述是准确的。
- gzip 解码失败不会卡分区或无限重试：lib 只对 `errors.Is(err, async.ErrRetry)` 重试，其余错误记日志后跳过当前消息。
- `b, err := json.Marshal(n)` 与命名返回值 `err` 不构成 shadow（`b` 为新变量，`err` 仍是具名返回值）。
