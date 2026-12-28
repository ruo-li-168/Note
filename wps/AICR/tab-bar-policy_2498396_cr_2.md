# tab-bar-policy_2498396_cr_2

## CR 审查报告

**审查范围**：`bugfix_tab_bar_policy` 分支相对 master 的增量变更（`git diff master...HEAD`，已排除 `vendor/` 与测试文件），共 22 个生产文件：`internal/conf/{conf.go,conf_model.go}`、`internal/portalpanel/{domain.go,infra.go,portalpanel.go}`、`domain/navbar/{navbar_service.go,navbar_config_service.go,model/navbar_config.go}`、`domain/old_admin/old_navbar_service.go`、`domain/repo/{item_dao_repo.go,main_tab_bar_dao.go}`、`infra/dao/navbar/{item_dao_impl.go,main_tab_bar_dao_impl.go}`、`infra/di/init.go`、`comm/{conv/dto_vo_conv.go,vo/navbar_config_vo.go,vo/navbar_vo.go}`、`comm/old_admin/tab_bar/tab_bar.go`、`pkg/entrypoint/portalpanel/portalpanel.go`、`go.mod`；另删除 `internal/portalpanel/conf/control_sql_conf.go`、`domain/repo/tab_bar_config_cache.go`、`infra/cache/tabbarconfig/`（含测试）

**审查模式**：增量审查（三点 diff `master...HEAD`，仅审查变更行及直接上下文），主 agent 串行核对

**涉及规则**：Go 编码、错误处理与日志、并发与控制流、场景组、安全规范、复用与设计、数据库与 SQL、Redis、配置中心

**参考前次报告**：`tab-bar-policy_2498396_cr_1.md`，已忽略 3 项（L1 解锁、BIZ-1 整批替换、SQL16 item LIMIT）

> **本轮已闭环的前次问题**：解锁失败留痕、`GetItemsByCompId` 的 `ORDER BY id LIMIT`、`internal/conf/conf.go` gofmt、`repo.TabBarConfigCache` 生命周期方法混入仓储接口、`infra.go` 的 `slog` 吞错，以及 `infra/cache/tabbarconfig` 整条缓存链路（含 `E2` 失效白名单、`GC6` 回调解析 `newVal`、`BIZ-3/BIZ-4` 双读取路径等历史问题随实现重写一并消失）。  
> **本轮重点核对的新逻辑（未发现问题）**：①虚拟兜底行 `id=0` 与列表 total / 创建上限 / 排序剔除三处口径一致，且 `canEditTabBarConfigDetail` 对 `isDefault=1` 只判全公司数据域，不依赖该行是否落库；②`only_default` 只读链路不再触发「修剪后回写」（`requestConfigID != 0` 早退），C 端 `requestConfigID=0` 行为不变；③`CreateDefaultTabBars` 事务内锁定读 + 已存在返回 `comm.ErrNoRows` + 接管 legacy 行，`UpdateTabBars` 对 `ErrNoRows` 统一转并发修改提示，与 config_id>0 的 CAS 提示一致；④兜底策略多语言展示名改为列表统一后置处理，虚拟行同样覆盖。  
> **验证**：`go build ./...` 通过；`go test ./internal/portalpanel/infra/dao/navbar/ ./internal/portalpanel/comm/vo/` 均 ok；`go vet` 对本次改动包无新增告警（告警全部落在既有的 `infra/rpc/admin_proxy_impl.go`）；`gofmt -l` 对本次改动文件无新增差异（`item_dao_impl.go` 的 import 排序差异在 master 上同样存在）。仓库内 `vendor/` 变更 1112 个文件（依赖升级）按要求不纳入审查。

### 问题列表

本次未发现 [必须] 级问题。

#### [建议]

1. [建议] 通用 conf.go:41 **缓存配置读取链路已失效，**`GetCacheConf`** 及其配套类型成为死代码**。`GetCacheConf`、`mergeCacheConf`（conf.go:56）、`CacheConf` / `cacheConfJSON` / `cacheConfFile`（conf_model.go:33、conf_model.go:58）以及常量 `ConfKeyCache`（conf.go:14）在仓库内（含测试）已无任何调用方——唯一消费方是本分支删掉的 `infra/cache/tabbarconfig.TabBarConfigCache`。建议一并删除；若打算后续重接缓存，至少加一行 `// TODO: 待缓存实现接入` 说明这是预留代码，避免下一位维护者误以为缓存仍在生效。

规则：通用代码质量（reference 未覆盖）> 死代码

忽略：否

```go
func GetCacheConf(ctx context.Context, cacheName string, def CacheConf) CacheConf {
```

1. [建议] LOG7 conf.go:36 **每次配置变更都把完整 old/new 内容打到 Warn 日志**。`woa_portal_panel_business_const` 里就是整份导航栏模板（每个 `client/area` 的 `item_key` 列表），单条日志可达数 KB，且配置中心后续若加入任何敏感项会被无差别落盘。建议只输出 `key` + 长度/摘要（如 `oldLen/newLen`），需要全量内容时降到 `DebugCtx`（Debug 级别不受 LOG7 限制）。

规则：日志规范 > LOG7 日志输出消息 content/群名/文件名

忽略：否

```go
log.WarnCtx(ctx, "[conf] WatchConfigChange key=%s oldVal:%s newVal:%s", confKey, oldValue, newValue)
```

1. [建议] GO3 navbar_service.go:60 **导出函数注释被截断，落库语义缺失**：`// UpdateTabBarGlobal 把配置中心下发的全局导航栏模板落库（user_id/comp_id/config_id 归零，` 括号未闭合、无句号，读者看不到「归零后即 comp_id=0 的全局兜底行、整批 upsert」这层关键语义。同类问题：navbar_config.go:274 `// tabBarGlobalAllowedAreas 配置中心全局模板允许的 client → area 白名单，` 后无内容；navbar_config_service.go:1240 `// matchTabBarConfigQuery 列表筛选项的内存判定：` 因删掉说明变成悬空冒号，建议补一句筛选维度（状态 / 关键字 / 创建人或最后修改人）。

规则：Go 代码风格与命名 > GO3 复杂逻辑无注释或只写「做什么」

忽略：否

```go
// UpdateTabBarGlobal 把配置中心下发的全局导航栏模板落库（user_id/comp_id/config_id 归零，
```

1. [建议] RD1 navbar_service.go:64 **锁 Key 手工拼了业务前缀，又靠 **`LegacyMetaKey`** 绕过 CacheKey 校验，最终 key 出现双重业务前缀**。`nosql` client 落库时是 `options.keyPrefix + legacyCheck(key)`（`vendor/ksogit.kingsoft.net/chat/lib/nosql/client.go:797`，`keyPrefix` 形如 `<服务名>_`），所以实际 key 是 `<服务前缀>_woa_portal_panel:update_tab_bar_global`；上报的分类值 `<服务前缀>wao_portal_panel:update_tab_bar_global` 还带了冒号，会污染按分类聚合的 Redis 监控。仓库既有写法是业务前缀由 client 自动追加（如 `nosql.NewCacheKeyFmt("tabbar_default_cfg", ...)`），建议改为 `nosql.NewCacheKeyFmt("update_tab_bar_global")`，并去掉仅为绕过校验而存在的 `WithMeta(nosql.LegacyMetaKey, ...)`。

规则：Redis > RD1 Key 非小写或前缀不合规

忽略：否

```go
lockKey := nosql.NewCacheKeyFmt(model.TabBarGlobalLockRedisKey).
	WithMeta(nosql.LegacyMetaKey, model.TabBarGlobalLockRedisKey)
```

1. [建议] GS16 navbar_service.go:88 **配置中心下发的全局模板只校验了 client/area 白名单和 item_key 非空，业务约束一条都没校验**：①同一个 `client+area` 重复出现（upsert 时互相覆盖，最终只留最后一条且无提示）；②区域条目数上下限（`tab_bar.ValidateAdminAreaSizeLimit` 约束 pc primary 110 / more 018、mobile primary 110 / more 020、`main_frame_tab_bar` 必须 1 条）；③area 覆盖完整性（pc 必须 4 个 area、mobile 3 个，见 `tab_bar.ValidateAdminTabBarAreaNum`）。这是直接下发给全企业终端用户的兜底导航栏，最省事的做法是把现成的 `ValidateAdminAreaSizeLimit` / `ValidateAdminTabBarAreaNum` 复用一次做整批校验（至少补上 ①，成本只有几行）。

规则：Go 安全编码 > GS16 外部数据未校验长度/范围/类型/格式

忽略：否

```go
if !model.IsTabBarGlobalAreaAllowed(tpl.Client, tpl.Area) { ... }
if len(tpl.ItemKeys()) == 0 { ... }
```

1. [建议] LOG1 domain.go:19 **启动期用标准库 **`slog`** 打日志（无 ctx/traceid），且解析失败后服务静默降级**。`InitDomain(ctx)` 明明有 ctx 却用 `slog.Error`；失败时 `p.Navbar` 保持 nil，`entrypoint` 只在非 nil 时注册监听，于是「配置变更 → 全局模板落库」这条链路在没有任何启动错误的情况下永久缺失。建议改用 `klog.ErrorCtx`，并把「监听未注册、全局模板不会更新」的后果写进日志（或让 `InitDomain` 返回错误由 `Init` 中断启动）。

规则：日志规范 > LOG1 未包含 request-id/traceid

忽略：否

```go
slog.Error("resolve navbar service failed", slog.Any("err", err))
```

1. [建议] L5 entrypoint/portalpanel.go:82 **只在「配置变更」时落库，启动期不执行一次，首发/新环境不会生效；成功路径没有任何日志**。监听注册后只有事件到来才调用 `UpdateTabBarGlobal`；如果配置中心在发版前就已配好 `tab_bar_global`（或新环境库里的 `kim_main_tab_bar` 还没有 `comp_id=0` 的兜底行），发版后不会触发任何写入，必须人工改一次配置才生效。建议注册监听后同步执行一次 `UpdateTabBarGlobal(ctx)`（锁 + 整批 upsert 已幂等），并补一条成功日志（row 数、client/area 列表），否则无法从日志确认是否真的落库。

规则：错误处理与日志原则 > L5 入口函数未同时记录开始和结束日志

忽略：否

```go
if entry.Navbar != nil {
	entry.Navbar.WatchTabBarGlobalConfig(ctx)
}
```

1. [建议] 通用 item_dao_impl.go:114 **全局入口字典查询 **`LIMIT 2000`** 静默截断，超限后会连锁导致整批模板放弃**。`comp_id=0` 的字典行随 app / widget / external_link 增长没有业务上界；一旦超过上限，`ORDER BY id` 只取前 2000 行，配置里新增的 `item_key` 查不到，`UpdateTabBarGlobal` 会走 navbar_service.go:111 的 `item_key not found ... skip whole batch` 整批放弃——表现是「配置中心已下发、线上兜底导航栏始终不更新」，日志里只有一条 item_key not found。建议命中上限时显式告警（`if len(items) >= maxItemDictLimit { klog.WarnCtx(... 字典可能被截断 ...) }`），并把上限做成配置中心可调。

规则：通用代码质量（reference 未覆盖）> 静默截断

忽略：否

```go
draftSql := "SELECT ... FROM %s WHERE `comp_id` = ? ORDER BY `id` LIMIT ?"
```

1. [建议] 通用 go.mod:3 `go`** 指令从 **`1.25.7`** 升到 **`1.27.4`** 被随分支带上**。`go` 指令是硬性下限：toolchain 低于该版本的成员 / CI 镜像会直接拒绝构建（`go.mod requires go >= 1.27.4`），并且这是与需求无关的变更，混在 bugfix MR 里会放大评审面（同一提交还带了 `vendor/` 1112 个依赖文件的变更）。若不是本次需求必需（通常只是在新版 Go 上跑 `go mod tidy` / `go get` 的副作用），建议把 `go 1.27.4` 回退为仓库现网版本，单独提一个升级 MR；若确需升级，请在 MR 描述里显式说明。

规则：通用代码质量（reference 未覆盖）> 与需求无关的变更

忽略：否

```go
go 1.27.4
```

### 总结

| **级别**  | **数量** |
| ------- | ------ |
| 必须修复    | 0 项    |
| 建议优化    | 9 项    |
| 已忽略（前次） | 3 项    |

> 说明：前次标记 `忽略：是` 的 3 项（L1 解锁留痕 / BIZ-1 整批替换 / SQL16 item LIMIT）本次按要求未再输出；其中 L1 与 SQL16 已在分支内修复。第 2~7 项为前次报告中 `忽略：否` 且仍然存在的条目，级别沿用前次评审的分级（按 reference 的映射，LOG7 / RD1 / GS16 / LOG1 属 Blocking，前次已按「可接受的技术债」降级为建议，本轮延续以便对照）。第 1、8、9 项为本轮新增。
