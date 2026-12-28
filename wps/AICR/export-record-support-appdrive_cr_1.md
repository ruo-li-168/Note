# export-record-support-appdrive_cr_1

## CR 审查报告

**审查范围**：分支 `feat_export_record_support_appdrive` → `master` 增量（20 个非 vendor 文件，+651 / -188）

**审查模式**：增量审查（`git diff master...HEAD`，三点 diff，仅审查变更行及直接上下文；主 agent 串行审查）

**涉及规则**：Go 代码风格与命名、Go 安全编码、安全规范、复用与设计模式、错误处理与日志规范、HTTP 与服务间调用（对象存储 / HttpClient）、配置与部署

**补充核验**：`go build -mod=vendor ./internal/... ./cmd/...` 通过（exit 0，无编译错误）；变更文件 `gofmt -l` 全部合规

**处理状态**：21 项问题中 **18 项已修复**、**3 项经核实为误报已撤回**；另有 1 项首轮已确认忽略

### 问题列表

#### [必须]

1. [必须] HC3 storage_service.go:27 **上传 HTTP Client 手写裸 **`http.Transport`**，未使用 lib 的 **`httpclient.NewTransprot`**，也未指定 owner**。lib 工厂已预设连接参数（`DialTimeout` 3s、`DiaKeepAlive` 30s、`TLSHandshakeTimeout` 3s、`MaxIdleConnsPerHost`、`MaxConnsPerHost`、`IdleConnTimeout`、`Proxy`，见 `client.go:2018-2064`），并在 owner 为空时显式告警（`client.go:2052`）；手写版本这些参数全为 Go 零值，且缺少 owner 维度的连接策略与监控。

规则：HTTP 与服务间调用 > HC3 transport 未用 lib `NewTransport` / 未指定 owner

忽略：否

修复：已修复 — `init()` 改为 `httpclient.NewTransprot(120*time.Second, httpclient.WithOwner(httpclient.GetLogicWoa365StorageTrOwnerKey()))`，并补注释说明用途。

**注**：owner 取 `woa365-storage`（`internal/` 下无 woa-data 专属 key，该 key 用于连接策略注册与 `HostLimitedCounter` 指标 label）。若团队希望用独立 label，改这一个实参即可。

**仓库现状**：`internal/` 下另有 2 处同样手写 transport——`internal/pkg/ks3/service.go:26`、`internal/pkg/httputils/file.go:176`（均为历史代码，本次未动，是否连带整改请团队决定）。

```go
uploadClient = &http.Client{
	Timeout: 120 * time.Second,
	Transport: httpclient.NewTransprot(120*time.Second,
		httpclient.WithOwner(httpclient.GetLogicWoa365StorageTrOwnerKey())),
}
```

1. [必须] SEC12 storage_service.go:194 **Info 级日志完整打印带签名的下载 URL 与 x-origin**。签名下载 URL 本身即访问凭据，落盘后可被任何具备日志读取权限者直接用于下载导出文件；`x_origin` 又是客户端可控输入，存在日志注入面。

规则：安全规范 > SEC12 日志输出敏感信息 / 日志规范 > LOG7 仅输出资源 id

忽略：否

修复：已修复 — 删除该行 `klog.InfoCtx`。

```go
klog.InfoCtx(ctx, "[Storage.DownloadFile] response raw_url=%s url=%s x_origin=%s",
	resp.GetUrl(), url, contexts.RequestXOrigin(ctx))
```

1. [必须] R1 xz_store.go:259 `PutObjectData`** 与 **`storage_service.go`** 的 **`putObjectData`** 实现逐行相同（CV）**，属同一 MR 内复制；经全仓检索，本函数**无任何调用点**，为死代码。

规则：复用与设计模式 > R1 大段与仓库内其它文件高度相似

忽略：否

修复：已修复 — 删除 `internal/pkg/ks3/xz_store.go` 中该函数。

```go
func PutObjectData(ctx context.Context, upload *storagev3.UploadEntry, buf []byte) error {
```

1. [必须] R1 xz_store.go:286 `PutObjectMultipart`** 与 **`storage_service.go`** 的 **`putObjectMultipart`** 实现逐行相同（CV）**，同样无调用点。

规则：复用与设计模式 > R1 大段与仓库内其它文件高度相似

忽略：否

修复：已修复 — 一并删除；同时清理因此失效的 `strings`、`storagev3` 两个 import。

```go
func PutObjectMultipart(ctx context.Context, upload *storagev3.UploadEntry, buf []byte) error {
```

1. [必须] GS22 storage_service.go:201 **使用 **`fmt.Errorf`** 新建错误，未走 lib errors 且不带堆栈**。

规则：Go 安全编码 > GS22 使用 `fmt.Errorf` 创建/包装错误

忽略：否

修复：已修复 — 改为 `libErr.Errorf`，并移除已无用的 `fmt` import。

```go
return libErr.Errorf("upload entry is nil")
```

1. [必须] GS22 storage_service.go:220 **使用 **`fmt.Errorf`** 新建上传失败错误，未走 lib errors 且不带堆栈**。

规则：Go 安全编码 > GS22 使用 `fmt.Errorf` 创建/包装错误

忽略：否

修复：已修复 — 改为 `libErr.Errorf`。

```go
return libErr.Errorf("upload http status=%d", resp.StatusCode)
```

1. [必须] GS22 storage_service.go:262 **使用 **`fmt.Errorf`** 新建上传失败错误，未走 lib errors 且不带堆栈**。

规则：Go 安全编码 > GS22 使用 `fmt.Errorf` 创建/包装错误

忽略：否

修复：已修复 — 改为 `libErr.Errorf`。

```go
return libErr.Errorf("upload http status=%d", resp.StatusCode)
```

1. [必须] GS22 xz_store.go:261 **使用 **`fmt.Errorf`** 新建错误，未走 lib errors 且不带堆栈**。

规则：Go 安全编码 > GS22 使用 `fmt.Errorf` 创建/包装错误

忽略：否

修复：已修复 — 随第 3 项删除该函数而消除。

```go
return fmt.Errorf("upload entry is nil")
```

1. [必须] GS22 xz_store.go:280 **使用 **`fmt.Errorf`** 新建上传失败错误，未走 lib errors 且不带堆栈**。

规则：Go 安全编码 > GS22 使用 `fmt.Errorf` 创建/包装错误

忽略：否

修复：已修复 — 随第 3 项删除该函数而消除。

```go
return fmt.Errorf("upload http status=%d", resp.StatusCode)
```

1. [必须] GS22 xz_store.go:322 **使用 **`fmt.Errorf`** 新建上传失败错误，未走 lib errors 且不带堆栈**。

规则：Go 安全编码 > GS22 使用 `fmt.Errorf` 创建/包装错误

忽略：否

修复：已修复 — 随第 4 项删除该函数而消除。

```go
return fmt.Errorf("upload http status=%d", resp.StatusCode)
```

#### [建议]

1. [建议] storage_service.go:31 **手工设置 **`TLSClientConfig`** 覆盖了 lib 的 TLS 默认值**。经核对 lib 实现：`httpclient.NewTransprot` 在 `TLSClientConfig` 为 nil 时**本身就默认 **`&tls.Config{InsecureSkipVerify: true}`（`client.go:2031-2033`），即"关闭证书校验"是本平台既有约定，**不作为安全阻断项**。

规则：HTTP 与服务间调用 > Transport 安全配置应交由 lib 统一管理

忽略：否

修复：已修复 — 采用第 1 项的 lib 工厂后，该手工配置已删除，TLS 交由 lib 统一决定。

```go
TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
```

1. [建议] LOG10 output_data_service.go:384 **正常分支走向使用 **`log.WarnCtx`，日志级别与语义不符，且内容无排障价值。

规则：日志规范 > LOG10 无效日志

忽略：否

修复：已修复 — 降为 `log.DebugCtx`。

```go
log.DebugCtx(ctx, "upload path is ks3")
```

1. [建议] LOG10 output_data_service.go:387 **正常分支走向使用 **`log.WarnCtx`，级别与语义不符。

规则：日志规范 > LOG10 无效日志

忽略：否

修复：已修复 — 降为 `log.DebugCtx`。

```go
log.DebugCtx(ctx, "upload path is appdrive")
```

1. [建议] output_data_service.go:418 **注释掉的旧调用 **`// record.StoreKey, bizErr = service.uploadFile(...)`** 留在代码中**。

规则：通用代码质量 > 死代码 / 注释代码

忽略：否

修复：已修复 — 删除注释行。

```go
record.StoreKey, bizErr = service.uploadFileAppDrive(ctx, record, buf)
```

1. [建议] output_data_service.go:471 `exportDetailData`** 中同样残留注释掉的旧调用**。

规则：通用代码质量 > 死代码 / 注释代码

忽略：否

修复：已修复 — 删除注释行。

```go
record.StoreKey, bizErr = service.uploadFileAppDrive(ctx, record, buf)
```

1. [建议] output_data_service.go:797 `return`** 语句之后残留 18 行注释掉的 OSS 下载旧实现（797-814）**，位于 `return` 之后永不可达，且其中 `record.StoreType` 判断已与当前逻辑矛盾。

规则：通用代码质量 > 死代码 / 注释代码

忽略：否

修复：已修复 — 整块删除。

```go
	}, nil
}
```

1. [建议] GS17 auth.go:91 `x-origin`** 请求头未经校验即写入 ctx**，后续在 `DownloadFile` 中被 `ReplaceDomainWithStore` 用作域名参与拼接返回给前端的下载地址；已核实 `hostbuilder.PrivateHostBuilder.BuildWithOriginalHost` 对入参**无任何白名单/格式校验**，直接 `fmt.Sprintf("%s/%s", originalHost, serviceFlag)`。

规则：Go 安全编码 > GS17 未采用白名单

忽略：否

修复：已修复 — 新增 `sanitizeXOrigin()`，仅接受裸主机名（可带端口），拒绝含 scheme/path/查询/`@`/空白/CRLF 及任何非 `[A-Za-z0-9.-:]` 字符的输入，超长（>128）亦丢弃；写入 ctx 前统一过滤。

**未做**：未引入域名白名单配置（需产品与配置侧提供可信域列表），当前为格式收敛，作为纵深防御。

```go
ctx = contexts.WithXOrigin(ctx, sanitizeXOrigin(c.GetHeader("x-origin")))
```

1. [建议] model.go:19 `UploadAuthParams.Hash`** 字段无任何赋值或读取点**（实际使用的是 `Hashs`），属死字段。

规则：通用代码质量 > 死字段

忽略：否

修复：已修复 — 删除该字段。

```go
Hashs          []*xmodel.V7Hash
```

#### 经确认忽略

- [已忽略] values.yaml:169 `KAE_GRPC_SERVER_STORAGE: woa-collection`** 经确认正确，原判撤回**。storage 服务已并入 `woa-collection`，配置指向 collection 符合当前服务拓扑，非复制遗留。

规则：配置与部署 > 服务发现地址与仓库命名规律不一致

忽略：是

- [已忽略] GS16 output_data_app.go:93 **原判「客户端 **`corp_id`** 越权」为误报，撤回**。经核实路由定义 `cmd/entry/woa_data.go:54`：`/v7/dev/woa_data/index/export` 走 `middleware.InnerSvrAuth()`（AKSK 服务间鉴权），并非 `UserLoginAuth()` 浏览器登录态路由。调用方是持内部 AKSK 的可信后端服务，请求体携带 `corp_id` 指定导出目标租户属该内部接口的设计语义，故不构成越权。

规则：Go 安全编码 > GS16 外部数据未校验（越权 / 租户隔离）

忽略：是

- [已忽略] GS16 output_data_app.go:198 **同上，误报撤回**。`/v7/dev/woa_data/detail/export`（`cmd/entry/woa_data.go:56`）同样走 `InnerSvrAuth()`。

规则：Go 安全编码 > GS16 外部数据未校验（越权 / 租户隔离）

忽略：是

- [已忽略] storage_service.go:36（原第 11 项）`BizSource = "subscription"`** 经业务确认是有意为之，原判撤回**。导出文件需落在**订阅号的盘**，故取 lib/storage 的 `SubscriptionBizSource`（`vendor/.../chat/lib/storage/model.go:245`）而非本服务自身的 `WoaDataStat`。本轮已恢复为 `"subscription"`，并补注释说明意图，避免后续 CR 再次误判为复制遗留。

规则：通用代码质量 > 魔法字符串 / 跨服务业务标识错配

忽略：是

#### 遗留待确认

- `etc/data.compose.toml:49` 与 `etc/data.toml.j2:54` 中本分支新增的默认值仍为 `koa-storage`。storage 已并入 `woa-collection`，请确认未注入 `KAE_GRPC_SERVER_STORAGE` 的环境（如 compose 本地起服务）下这两个兜底值是否也应指向 collection。

**旁证**：`etc/data.toml.j2:613`（历史既有，非本分支改动）的 `[storageConfig] basePath` 一直在用 `http://koa-storage:3190`，说明 `koa-storage` 是该文件既有的服务名；故该项大概率无需改动，但仍需按实际拓扑确认。

**未改动**：属待确认项，未纳入本轮修复。

### 总结

| **级别**     | **数量**              |
| ---------- | ------------------- |
| 必须修复       | 13 项（已修复 10 / 撤回 3） |
| 建议优化       | 8 项（已修复 8）          |
| 已忽略（确认非问题） | 4 项                 |

### 修复涉及文件

| **文件**                                                        | **改动**                                                                                                                                  |
| ------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| `internal/woa-data/infrastructure/storage/storage_service.go` | HC3 改 lib transport；删签名 URL 日志；`fmt.Errorf` → `libErr.Errorf`；清理 `crypto/tls`、`fmt` import；`BizSource` 补注释说明意图（值保持 `"subscription"` 不变） |
| `internal/pkg/ks3/xz_store.go`                                | 删除重复且无调用点的 `PutObjectData` / `PutObjectMultipart`（-71 行）；清理 `strings`、`storagev3` import                                                |
| `internal/woa-data/domain/output_data_service.go`             | `log.WarnCtx` → `log.DebugCtx`（2 处）；删除注释死代码（3 处，含 return 后 18 行不可达块）                                                                    |
| `internal/woa-data/infrastructure/storage/model.go`           | 删除死字段 `Hash`                                                                                                                            |
| `internal/woa-data/comm/middleware/auth.go`                   | 新增 `sanitizeXOrigin()` 并接入 x-origin 写入                                                                                                  |

### 说明

- 本次为首轮 CR（`cr/` 目录此前不存在）。
- 分支首次提交信息为 `update idl`，分支名 `feat_export_record_support_appdrive` 中不含 ONES ID，按团队规则 `custom-rules.md` CRR1 以分支名生成描述并省略 ONES ID 段。
- `go.mod`/`go.sum` 的依赖升级（idl-go、kso v0.1.1、sonic 等）属版本例行变更，未逐条计入问题列表。
- `etc/data.toml.j2` 新增行 `storage = "{{conf.env('KAE_GRPC_SERVER_STORAGE', 'koa-storage')}}"` 的模板括号与引号配对正确，未发现 CFG1 问题。
- `go vet` 在变更包报出若干既有问题（`xz_store.go:110/115/144` 的 `%w` 误用、`output_data_service.go:99`、`task_execute_service.go:470`、`task_manage_service.go:239/710/841/844` 的格式化参数类型不符），经比对 diff hunk，**均不在本次改动行内**，系历史遗留，未纳入本轮修复。
- 工作区中 `.gitignore` 出现一处非本次修复产生的改动（追加 `/cr/`），已保留原样。
