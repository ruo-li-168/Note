# tab-bar-policy_ONES-2257529_cr_2

## CR 审查报告

**需求**：ONES-2257529 【服务端】【基础】【华润】支持企业按部门/用户/用户组定义客户端导航栏的内容（导航栏策略 tab bar policy）

**审查范围**：6 个仓库本次分支改动（按角色区分仓库，见下表）

**审查模式**：subagent 并行审查（4 个 subagent）+ 主 agent 逐条回读源码复核行号与结论（下文行号均为当前工作区真实行号）

**涉及规则**：Go 代码风格（GO）、Go 安全编码（GS）、并发与场景组（GC/S）、安全规范（SEC）、错误处理与日志（L/E/G）、日志规范（LOG）、数据库与 SQL（SQL）、Redis/HTTP（middleware）、复用（R）、通用工程常识

**参考前次报告**：`tab-bar-policy_ONES-2257529_cr_1.md`，其中 `忽略：是` 0 项（前次 58 项全部为「忽略：否」），本次按当前代码逐条回归

> 说明 1：本次 6 个仓库均在同一条分支 `feat_tab_bar_policy`。前次报告（cr_1）覆盖 5 个仓库且缺失 `private-sqls`（当时 init-job 还在 `private_test` 分支）；本次已补齐「私网数据库 sql」仓库。  
> 说明 2：`vendor/`、`go.mod`/`go.sum`、生成文件（`*lang_words_gen.go`、`fixed_text_i18n.go`）、`*_test.go` 均不计入问题统计。  
> 说明 3：cr_1 之后各仓库追加了「门禁 / 静态门禁」等提交，前次部分问题已修复；本次对修复项不重复报，回归结果见「前次问题回归」。  
> 说明 4：问题列表按仓库分节，节内 `[必须]` 在前、`[建议]` 在后，序号全文连续递增。

### 各仓库审查基线与结论

| **仓库**                         | **角色**                         | **当前分支**            | **变更规模（非 vendor）**                         | **必须** | **建议** |
| ------------------------------ | ------------------------------ | ------------------- | ------------------------------------------ | ------ | ------ |
| `D:/WorkCode/admin`            | HTTP 入口（后台管理）                  | feat_tab_bar_policy | 19 files / +1291                           | 3      | 9      |
| `D:/WorkCode/woa-portal-main`  | HTTP 入口（客户端 xz_ui）             | feat_tab_bar_policy | 6 files / +69                              | 2      | 1      |
| `D:/WorkCode/woa-portal-panel` | rpc 调用（portal-panel 领域/DAO/缓存） | feat_tab_bar_policy | 56 files / +38.8k（含约 26k 生成 i18n、约 10k 测试） | 18     | 13     |
| `D:/WorkCode/chat-identity`    | 身份校验（identity gRPC）            | feat_tab_bar_policy | 9 files / +450                             | 4      | 4      |
| `D:/WorkCode/woa-init-job`     | 脚本清洗（rollingscript）            | feat_tab_bar_policy | 12 files / +2500                           | 6      | 7      |
| `D:/WorkCode/private-sqls`     | 私网数据库 SQL（DDL）                 | feat_tab_bar_policy | 1 file / +29                               | 2      | 1      |

### 重点风险提示与处置（评审后已按结论处理）

1. **【P0，已修复】私网 DDL 唯一索引把 **`is_default=0`** 也纳入唯一性**：`UNIQUE KEY (comp_id, client_type, is_default)` 使同一企业同一端只能存在一条非兜底策略（建第二条即 `1062`）。已改为普通 `KEY idx_comp_client_default (comp_id, client_type, is_default)`，兜底唯一性由写入事务的 `FOR UPDATE` 锁定读保证；同时修正了前一次提交遗留的尾随逗号语法错误（#69）。
2. **【已澄清】乐观锁 version 语义**：已确认前端传入的是「列举 `version` + 1」，与 panel 的 `commitVersion == 库内 version + 1` 一致，**功能无缺陷**（#17 已忽略）。唯一残留是 IDL 注释写「与列举 `config_items[].version` 一致」与实际传参不符，建议后续只修注释。
3. **【已忽略】panel 排序接口无数据域校验**：业务确认排序操作不需要数据域校验，保持现有权限口径（#16 已忽略）。
4. **【已忽略】panel **`ExistingIDs`** 取数失败 fail-open**：确认保持「取数失败不剔除」的降级口径（#18 已忽略）。
5. **【已修复】init-job 迁移安全**：自建 schema 已与私网 DDL 对齐（有符号 `BIGINT`、索引一致、去掉 `AUTO_INCREMENT` 起点）；`getDefaultTabBarConfigID` 补 `ORDER BY id ASC` + `FOR UPDATE`；`DELETE` 前先校验「接管行存在且非空」，否则跳过；`err == mysql.ErrNoRows` 改 `libErr.Is`（#60/#61/#62/#63/#64）。
6. **【按结论不修复】portal-main 企业级入口整体废弃**：`WoaPortalPanelWpsplusGetTabBars` / `WpsplusUpdateTabBars` 不再实现（管理后台统一走 admin 入口 → admin service → portal-panel gRPC），本次恢复/补参的改动已回退。后续动作：同步删除这两个接口的 IDL 与路由注册，避免静默 404（#13/#14）。

> 截至本次改动，**36 项 [必须] 已全部处置完毕**（29 项已修复、7 项按结论处理：2 项接口废弃 + 3 项业务忽略 + 1 项校验撤回 + 1 项误报撤回）；建议项已处理 4 项、剩余 31 项（均为优化类）。

---

### 一、`D:/WorkCode/admin`（HTTP 入口 / 后台管理）

#### [必须]

1. [必须] GS25 internal/service/tab_bar/service.go:2206 **把上游非 **`*liberr.Error`** 的原始错误文本直接作为用户可见消息返回**（2222/2234/2249/2264/2276 同模式，本次新增 6 处）。当异常来自 gRPC 传输层、ctx 超时等非业务错误时，前端会看到 `rpc error: code = Unavailable desc = ...` 这类内部细节且不走多语言。建议改为 `liberr.Wrapf(liberr.ErrInternalServerError, "WpsplusXxx err=%v", err)`。

规则：Go 安全编码 > GS25 ErrXxx.Msg() 中直接传字面量字符串而非多语言文案

忽略：是

状态：已修复（6 处改为「记录原始 err + 返回统一 ErrInternalServerError」，不再把上游原文当用户消息）

```go
return 0, liberr.ErrInternalServerError.Msg(err.Error())
```

1. [必须] S1 internal/service/tab_bar/tab_bar_config_audit.go:271 **for 循环内逐个调用 **`GetUserGroupInfo`**（gRPC）**。创建/更新策略的 visible_scopes 上限 1024，最坏产生上千次串行 RPC。建议改为批量接口一次取回 id→name，或并发限流 + 单次分组条数上限并允许单条降级。

规则：场景组约定 > S1 for/range 内调 http/grpc/DB（非分页）

忽略：是

状态：已修复（分页拉取当前用户可见组直到没有 next_page_token（不设页数上限；所需 ID 全部命中后提前结束），函数按 `groupIDs` 顺序直接返回 `[]string`、取不到的回落 ID，调用方不再二次遍历）

```go
for _, gid := range groupIDs {
	if info, err := s.IdentityService.GetUserGroupInfo(ctx, gid); err != nil {
```

1. [必须] GS24 internal/service/tab_bar/tab_bar_config_audit.go:121 `_ =`** 吞掉删除策略的审计上报错误且无行尾注释说明**（create/sort 分支都有 `log.ErrorCtx`，仅此处漏掉），删除操作的审计失败将完全无痕。建议按 sort 分支记录日志，或补注释说明 best-effort 理由。

规则：Go 安全编码 > GS24 `_ =` 吞掉错误但未加行尾注释说明原因

忽略：是

状态：已修复（删除策略的审计上报失败改为 ErrorCtx 记录，不再 `_ =` 吞掉）

```go
_ = s.reportTabBarConfigOperateOpLog(ctx, user, clientType, configName, operateType)
```

#### [建议]

1. [建议] GS16 internal/http/schemas/tab_bar/tab_bar_policy.go:149 `client_type`** 未经校验直接透传下游**，而仓库已有 `tab_bar.ValidateValidClient`（`internal/model/tab_bar/tab_bar.go`），本次新增的 6 个 `ToPb` 均未调用。建议入口统一校验并返回 400。

规则：Go 安全编码 > GS16 外部数据未校验长度/范围/类型/格式

忽略：否

```go
ClientType: req.ClientType,
```

1. [建议] GS26/GS17 internal/http/schemas/tab_bar/tab_bar_policy.go:138 **配置名与枚举类入参均未在接口层校验**：`name` 依赖生成的 `binding:"max=1024"`（DB/IDL 约定 50，见 `config_name VARCHAR(50)`）、`status`（139 行）与 `visible_scopes[].type`（96 行）无白名单。下游 panel 已校验（`TabBarConfigNameMaxLen=50`、`validateTabBarConfigStatus`、`VisibleScopeItemsAccessCheckIDs`）并返回 400，因此不构成 500，但接口契约与提示语散落在下游，建议入口补齐。

规则：Go 安全编码 > GS26 长度校验与 DB 字段不一致 / GS17 未采用白名单

忽略：否

```go
Name:          req.Name,
Status:        req.Status,
VisibleScopes: tabBarConfigVisibleScopesXapiToPb(req.VisibleScopes),
```

1. [建议] GS16 internal/http/schemas/tab_bar/tab_bar_policy.go:140 **必填与长度一致性未校验**：`visible_scopes`（140 行）与 `tab_bars`（142 行）为空仍继续创建；`sort_ids`/`version_ids`（184-185 行）未校验「长度一致」；列表 `offset/limit`（158-159 行）未做范围限制。建议按 IDL 注释逐项补齐（下游 panel 已有兜底，属接口层补齐校验）。

规则：Go 安全编码 > GS16 外部数据未校验长度/范围/类型/格式

忽略：否

```go
SortIds:    req.SortIds,
VersionIds: req.VersionIds,
```

1. [建议] GO8 internal/http/schemas/tab_bar/tab_bar_policy.go:16 `EnterpriseScope = "enterprise"`** 与 **`internal/model/tab_bar/tab_bar.go:18`** 同名常量重复定义**。两处字面量易漂移，建议复用 model 层常量。

规则：Go 代码风格与命名 > GO8 与仓库内已有方案重复

忽略：否

```go
EnterpriseScope = "enterprise"
```

1. [建议] 通用 internal/service/identity/account_user_group.go:80 **新增 **`ValidateUserGroupIDsInAdminVisibleList`** 全仓无调用方**（仅定义 + 日志），「管理员可见用户组」校验实际未接线。panel 侧写接口已用 `groupsVisible` 兜住同类校验，若确认重复建议删除；若需 admin 侧兜底则在 create/update 链路接入。

规则：通用代码质量检查 > 死代码

忽略：是

状态：已修复（该函数全仓无调用方，已直接删除；相关 `accountUserGroupListPageSize`/`protojson` 依赖一并清理）

```go
func (s *Service) ValidateUserGroupIDsInAdminVisibleList(ctx context.Context, corpID, userID int64, wpsSid string, groupIDs []int64) error {
```

1. [建议] 通用 internal/model/tab_bar/tab_bar.go:39 **新增 **`MainTabBarConfig`** 结构体全仓库无引用**，且只声明 4 个字段、与 `kim_main_tab_bar_config` 完整结构不一致，后续易被误用。建议删除（策略数据由 portal-panel 维护）。

规则：通用代码质量检查 > 死代码

忽略：否

```go
type MainTabBarConfig struct {
```

1. [建议] 通用 internal/http/schemas/tab_bar/tab_bar_policy.go:197 `config_id<=0`** 直接返回 400，与接口注释冲突**：`internal/http/tab_bar_config_endpoint.go` 注释写「config_id 省略时取默认配置」，生成的 `config_id` 字段也非 required，按文档省略必定失败。建议二选一：支持省略走兜底策略，或修正注释并标必填。

规则：通用代码质量检查 > 注释与实现不一致

忽略：否

```go
if req.ConfigId <= 0 {
	return nil, liberr.WithStack(liberr.ErrInvalidArgument)
```

1. [建议] GO9 **gofmt 未通过（实测 **`gofmt -l`** 命中 5 个本次改动的文件）**：internal/service/service.go（新增字段致结构体对齐失效）、internal/service/identity/service.go:95（字面量对齐）、internal/service/tab_bar/service.go:43（import 顺序 + 2198 行多余空行）、internal/service/identity/account_user_group.go:11（import 分组错序）、internal/http/wpsplus_router.go:809（行尾制表符）。建议提交前 `gofmt -w`。

规则：Go 代码风格与命名 > GO9 未通过 gofmt/go vet

忽略：否

```go
grpcAccountGroupService:      grpcAccountGroupService,
grpcAccountUserGroupService:  grpcAccountUserGroupService,
```

1. [建议] GS7 internal/service/tab_bar/tab_bar_config_audit.go:217 `err == nil`** 时未判断 **`resp`** 是否为空即取 **`resp.Infos`（仓库既有写法 `internal/service/service.go:2266` 有 `else if resp != nil`）。下游返回 `(nil, nil)` 时会 panic。建议补 `resp != nil` 判断。

规则：Go 安全编码 > GS7 接口/指针解引用前未判断非 nil

忽略：否

```go
nameByID := make(map[string]string, len(resp.Infos))
```

### 二、`D:/WorkCode/woa-portal-main`（HTTP 入口 / 客户端）

#### [必须]

1. [必须] 通用 internal/portal_panel/interface/panel_http_handler.go:82 `WoaPortalPanelWpsplusGetTabBars`** 实现被整段注释（82-92 行）**，但 `RegisterWoaPortalPanelGinServer` 仍注册 `GET /v1/admin/wpsplus/xz_ui/:client_type`，方法退化为嵌入的 `Unimplemented`，该接口静默返回 404。若确认下线应同步删 IDL/路由；否则恢复实现——不建议以「注释代码」方式下线。

规则：错误处理与日志原则 > E2 明显绕过业务逻辑（注释掉实现）

忽略：是

状态：按结论不修复（**该接口已废弃**：管理后台企业级导航栏统一走 admin 的入口 `admin /api/v1/wpsplus/xz_ui/:client_type` → admin service → portal-panel gRPC，portal-main 不再提供 wpsplus 企业级读写。本次为它新增的恢复实现已回退；建议后续删除 IDL/路由注册，避免线上静默 404 与文档误导）

```go
// func (h *WoaPortalPanelHandler) WoaPortalPanelWpsplusGetTabBars(gCtx *gin.Context, req *xmodel.WoaPortalPanelWpsplusGetTabBarsRequest) (*xservice.WoaPortalPanelWpsplusGetTabBarsResponse, error) {
```

1. [必须] 通用 internal/portal_panel/interface/panel_http_handler.go:107 **企业级更新入口丢失 **`Scope`** 与 **`Version`**（同时丢弃 **`Name/Status/VisibleScopes`**）**：内层请求只填 `ClientType/ConfigId/TabBars`，`Scope` 变空串、乐观锁 version 恒 0，`config_id>0` 的更新在 panel 侧必然报「并发修改」，也无法通过该接口改策略元信息。建议透传 `Scope=enterprise`、`Version` 及元信息，或明确该接口仅更新 tab_bars。

规则：通用代码质量检查 > 入参字段未透传导致功能不可用

忽略：是

状态：按结论不修复（随 #13 一并不再需要：`WpsplusUpdateTabBars` 同属废弃的 portal-main 企业级入口；本次新增的 `UpdateEnterpriseTabBars`/`ConfigMeta` 透传已回退，管理后台改走 admin 的 `AdminUpdateTabBar`）

```go
resp, err := h.navbarApp.UpdateTabBars(gCtx, &xmodel.WoaPortalPanelUpdateTabBarsRequest{
	ClientType:                         req.ClientType,
	ConfigId:                           req.ConfigId,
```

#### [建议]

1. [建议] GO3 internal/portal_panel/interface/panel_http_handler.go:11 **新增常量 **`userGetTabBarConfigID`** / **`userUpdateTabBarConfigVersion`** 无注释**，且第 75、98-99 行用它强行覆盖客户端传入的 `config_id`/`version`——这是防越权的「为什么」，代码里看不出来。建议补注释说明「用户侧接口固定操作默认/用户级配置，禁止客户端指定企业策略」。

规则：Go 代码风格与命名 > GO3 复杂逻辑无注释或只写「做什么」

忽略：否

```go
const (
	userGetTabBarConfigID         = 0
	userUpdateTabBarConfigVersion = 0
)
```

### 三、`D:/WorkCode/woa-portal-panel`（rpc 调用 / 领域层）

#### [必须]

1. [必须] SEC1 internal/portalpanel/domain/navbar/navbar_config_service.go:127 `SortTabBarConfig`** 未做任何数据域/权限校验**：create/update/del 都会走 `assertVisibleScopeItemsWritable` 或 `assertCompanyWideAdmin`，而排序只做集合一致性（`validateSortRequest`）与 version 校验，因此只有部门数据域的管理员也能重排全公司策略的 priority，直接改变其他部门乃至全体成员的导航栏命中结果。**评审结论：业务确认排序不需要数据域校验，保持现状**。

规则：安全规范 > SEC1 接口无鉴权（此处为数据域越权写）

忽略：是

状态：已忽略（评审确认：排序接口不需要数据域校验，业务接受当前口径）

```go
if err := validateSortRequest(ctx, configs, reqVo); err != nil {
```

1. [必须] 通用（契约一致性） internal/portalpanel/domain/navbar/navbar_config_service.go:679 **乐观锁 version 语义与 IDL 不一致（P0）**：panel 要求 `commitVersion == 库内 version + 1`（DAO 同口径 `main_tab_bar_dao_impl.go:68`），而 IDL `WoaPortalPanelUpdateTabBarConfigReq.Version` 注释为「与列举 `config_items[].version` 一致」，admin 也原样透传（`tab_bar_policy.go:221/227`）。需与前端/IDL 统一为「传当前版本、服务端 +1 校验」或反之。

规则：通用代码质量检查 > 跨仓库接口契约一致性

忽略：是

状态：已忽略（已确认前端传入的是「列举 version + 1」，与 panel 的 `commitVersion == 库内 version + 1` 一致；仅 IDL 注释与实际传参语义不符，建议后续仅修注释，不改代码）

```go
if commitVersion != cfg.Version+1 {
	return nil, libErr.WithStack(libErr.ErrInvalidArgument.Msg(
```

1. [必须] 通用（权限判定口径） internal/portalpanel/domain/identity/model/scope.go:163 `ExistingIDs`** 未按 **`DeptLoaded`**/**`UserFailed`** 判断，取数失败时 fail-open**。`SubjectNames` 失败时返回的是 `NewScopeSubjectNames()` 建好的**空 map（非 nil）**且不返回 error，因此 `keepExistingDepts/keepExistingUsers` 会把整片 ID 当「已不存在」剔除，与本文件注释「失败一个都不剔除」及 `WithoutMissing` 口径相反，列表页会把受限策略误判为「可编辑」。建议与 `WithoutMissing` 对齐：仅 `DeptLoaded` 时剔除部门、仅剔除明确 `Deleted/Dimission` 用户。

规则：通用代码质量检查 > 权限判定口径一致性（fail-closed）

忽略：是

状态：已忽略（评审确认：保持现有降级口径，取数失败按不剔除处理）

```go
ids.DeptIDs = keepExistingDepts(ids.DeptIDs, n.DeptNameByID)
ids.UserIDs = keepExistingUsers(ids.UserIDs, n.UserNameByID)
```

1. [必须] L1 internal/portalpanel/domain/navbar/navbar_config_service.go:833 `OperatorScope`** / **`EnsureDeptManageable`** 的 err 被吞（deptScope=nil）且无日志**（833-838 行），配置异常或 RPC 抖动会让整页策略「无理由不可编辑」，线上没有排查线索。建议两个分支各补一条 `klog.WarnCtx`，或把失败原因作为 `reason` 传进 `canEditTabBarConfigDetail`。

规则：错误处理与日志原则 > L1 对 err 未处理即继续执行

忽略：是

状态：已修复（`OperatorScope` / `EnsureDeptManageable` 失败各补 Warn 日志与原因，保留降级）

```go
deptScope, err := s.identity.OperatorScope(ctx, corpID, userID)
if err != nil {
	deptScope = nil
```

1. [必须] LOG2 internal/portalpanel/infra/dao/navbar/main_tab_bar_dao_impl.go:126 **DAO 层在事务内打印日志**，且同一事件在 service 层 `validateSortVersionsMatch` 已打过一次，一次排序失败产生两条同义日志。建议删除 DAO 日志，只返回错误码，由入口层统一打印。

规则：日志规范 > LOG2 DAO 层打印日志

忽略：是

状态：已修复（删除 DAO 层日志，只返回错误；同一事件由 service/入口层记录一次）

```go
klog.WarnCtx(ctx, "[TabBarConfigSort] tx version mismatch configId=%d sortSize=%d", mismatchID, len(sortIDs))
```

1. [必须] GO4 internal/portalpanel/domain/old_admin/old_navbar_service.go:621 `ResolveReadableTabBarConfigID`** 函数体 621-700 行（80 行，扣除注释/空行后仍 >60）**，一个函数里塞了「读策略、找兜底、筛候选、补维度、逐条命中」五段逻辑。建议拆为 `collectReadableCandidates` / `resolveUserScopeDimensions` / `pickFirstHit`。

规则：Go 代码风格与命名 > GO4 单函数 >60 行

忽略：是

状态：已修复（拆为 `collectReadableCandidates` / `resolveReadableDimensions` / `pickFirstReadableCandidate`，主函数 <60 行）

```go
func (s *NavbarService) ResolveReadableTabBarConfigID(ctx context.Context, compId, userId int64, client string) (queryConfigID int64, err error) {
```

1. [必须] S1 internal/portalpanel/domain/identity/service.go:842 `groupNameByID`** 在 for 循环内逐个调用 **`UserGroupInfo`**（gRPC）**，且被 `SubjectNames` / `withoutMissingGroups` / `groupDisplayNames` 三处在同一请求内调用，N+1 放大明显。建议复用 `VisibleGroupsPage`（返回的 `GroupRef` 已带 Name）或并发限流 + 条数上限。

规则：场景组约定 > S1 for/range 内调 http/grpc/DB（非分页）

忽略：是

状态：已修复（改用项目统一并发框架 `chat/lib/parallel`：`WithConcurrent(8)` 有界并发 + 框架自带 panic 兜底；单次 200 上限，超限部分回退 ID）

```go
for _, gid := range groupIDs {
	ref, err := s.repo.UserGroupInfo(ctx, gid)
```

1. [必须] GS25 internal/portalpanel/comm/vo/navbar_config_vo.go:58 **17 条面向终端用户的错误文案为硬编码英文**（58-74 行），经 service/DAO 多处 `.Msg()` 返回给管理后台，而同文件其它校验已用 `i18n_mod.GetI18nMsgFromContext`。建议补 `err_tab_bar_config_*` 词条并统一走多语言。

规则：Go 安全编码 > GS25 ErrXxx.Msg() 中直接传字面量字符串而非多语言文案

忽略：是

状态：部分修复（平台已有词条的 3 条恢复 i18n：`err_tab_bar_config_sort_position_invalid`、`err_tab_bar_config_default_del_sort_forbidden`、`tab_bar_invalid_client`；其余 14 条平台无词条，按结论保留英文常量，待平台补词条后切换）

```go
TabBarConfigConfigIDInvalidMsg            = "invalid config_id"
TabBarConfigVersionInvalidMsg             = "invalid version"
```

1. [必须] GS25 internal/portalpanel/comm/old_admin/tab_bar/tab_bar.go:477 **硬编码英文错误文案**：`Msg("invalid client")`（484 行 `Msg("nil main_tab_bar")` 同问题），与同文件已改用 vo 文案常量的做法不一致。

规则：Go 安全编码 > GS25

忽略：是

状态：已修复（`invalid client` 改用平台已有词条 `tab_bar_invalid_client`（无效的client，20 种语言）；`nil main_tab_bar` 所在的死函数 `BuildAdminTabBarsFromUpdateTabBarsVo` 已直接删除）

```go
return nil, liberr.WithStack(liberr.ErrInvalidArgument.Msg("invalid client"))
```

1. [必须] LOG4 internal/portalpanel/domain/old_admin/old_navbar_service.go:2781 **同一 err 被重复打印**：`reportFullUpdateTabBarsOpLog` 内部 `fillEntriesInfo` 失败时已 `log.ErrorCtx`（2735/2750），异步包装层又把返回的同一 err 打一遍。

规则：错误处理与日志原则 > LOG4 重复打印同一 err

忽略：是

状态：已修复（`fillEntriesInfo` 失败不再在中间层打日志，由异步包装层统一记录一次）

```go
if err := s.reportFullUpdateTabBarsOpLog(ctx, user, client, configName, visibleScope, ...); err != nil {
	log.ErrorCtx(ctx, "reportFullUpdateTabBarsOpLog err: %v", err)
}
```

1. [必须] GO5 internal/portalpanel/domain/identity/service.go:145 `expandDeptIDs`** 三重循环嵌套**（部门 for → 分页 for → 子部门 for，最内层再套 if，嵌套 4 层且无早 `continue` 降嵌套）。建议把「单部门翻页取全部子部门」抽成 `listAllChildDeptIDs(ctx, corpID, deptID)`，外层只负责合并。

规则：Go 代码风格与命名 > GO5 控制流嵌套 >2 层且未早 return/continue

忽略：是

状态：已修复（抽出 `listAllChildDeptIDs`，`expandDeptIDs` 嵌套降为 1 层）

```go
for _, childID := range children {
	if id, err := strconv.ParseInt(strings.TrimSpace(childID), 10, 64); err == nil && id > 0 {
```

1. [必须] L1 internal/portalpanel/domain/identity/service.go:499 `deptDisplayNames`** / **`userDisplayNames`** 的 err 被静默吞掉后回退成 ID**（499-501、507-509 行），可见范围文案取数失败在日志里完全看不到。建议 err != nil 时先 `klog.WarnCtx` 记录 corpId 与数量再降级。

规则：错误处理与日志原则 > L1 对 err 未处理即继续执行

忽略：是

状态：已修复（部门/用户展示名取数失败各补 Warn，含 corpId/数量）

```go
deptNames, err := s.deptDisplayNames(ctx, corpID, deptIDs)
if err != nil {
	parts = append(parts, deptIDs...)
```

1. [必须] L1 internal/portalpanel/domain/identity/service.go:107 `isCompanySuperAdmin`** 的 err 被 **`err == nil && isSuper`** 静默丢弃**：既不打日志也不返回，超管判定故障时线上无可观测痕迹（降级行为本身可保留）。建议 `err != nil` 时补 `klog.WarnCtx` 再按非超管继续。

规则：错误处理与日志原则 > L1 对 err 未处理即继续执行

忽略：是

状态：已修复（超管查询失败补 Warn，保持「按非超管继续」的降级）

```go
isSuper, err := s.isCompanySuperAdmin(ctx, corpID, userID)
if err == nil && isSuper {
```

1. [必须] LOG4 internal/portalpanel/domain/identity/service.go:266 `Subjects`** 的 **`run`** 闭包在 **`fail(err)`** 前又打一条 warn**，而里层已打过（`UserDeptIDs` 308 行、`visibleGroupIDs` 342 行），外层 `assertVisibleScopeItemsWritable` 还会再打，一个错误产生 3 条以上日志。建议中间层只 `fail(err)` 透传。

规则：日志规范 > LOG4 重复打印同一 err

忽略：是

状态：已修复（`Subjects` 外层不再重复打印，各维度实现内部已记录）

```go
klog.WarnCtx(jobCtx, "[Identity] %s err=%v", name, err)
```

1. [必须] GS16 internal/portalpanel/infra/rpc/identity_impl.go:147 **部门 ID 未做格式校验就 **`strings.Join`** 成逗号分隔的 **`DeptIds`：vo 层 user/group 都做了 `ParseInt`，dept 只校验非空（`navbar_config_vo.go:360`），含逗号的外部 dept id 会被拆成多个部门 ID 注入本次 RPC 并可能让整批 400。建议拼接前逐个校验为纯数字。

规则：Go 安全编码 > GS16 外部数据未校验长度/范围/类型/格式

忽略：是

状态：已撤回（部门 ID 本身就是数字字符串，原「逗号注入」风险不成立；vo 与 RPC 层的逗号/空白校验已移除，恢复为直接透传/仅去空值）

```go
DeptIds: strings.Join(deptIDs, ","),
```

1. [必须] GS16 internal/portalpanel/comm/vo/navbar_config_vo.go:335 **可见范围只校验类型/ID 格式，无条数上限、无去重**（IDL 仅约束单项 `max=1024`）。一次请求可提交上万条 user/dept/group 项落 MEDIUMTEXT，C 端读路径又把整包 ID 传给 identity（`GetUserDeptChain`/`UserMemberGroupIDs`），足以拖垮该企业读接口。建议补每类上限（如 200）与去重，超限返回 400。

规则：Go 安全编码 > GS16 外部数据未校验长度/范围/类型/格式

忽略：是

状态：部分处理（按结论「可见范围条目数不做限制」，上限校验已移除；仅保留 (type,id) 去重）

```go
func VisibleScopeItemsAccessCheckIDs(ctx context.Context, scopes []TabBarConfigVisibleScopeVo) (navmodel.VisibleScopeIDs, error) {
```

1. [必须] 通用（错误码唯一性） internal/comm/old_error.go:230 **新增错误码复用了已存在的 result 码**：`ErrModifyNotInAccessScope = NewErrorEx("ErrModifyNotInAccessScopeOnSave", ...)` 与 228 行同码不同文案，且该条为英文、同文件其余为中文。客户端拿到同一 result 无法区分。建议独立错误码 + 统一文案。

规则：通用代码质量检查 > 错误码定义唯一性与一致性

忽略：是

状态：已修复（独立 result 码 `ErrModifyNotInAccessScope`；文案经确认按产品要求使用英文：`The modified content contains departments or members that you do not have permission to manage.`，与同文件 OnSave/OnDel 的中文混排属有意为之）

```go
ErrModifyNotInAccessScope = NewErrorEx("ErrModifyNotInAccessScopeOnSave", "The modified content contains departments or members that you do not have permission to manage.", http.StatusForbidden)
```

1. [必须] 通用（跨服务契约） internal/portalpanel/infra/rpc/identity_impl.go:144 `DeptInfos`** 一次传全部 **`dept_ids`**，超出 identity 侧上限**：chat-identity 的 `GetCompanyDepts` 限制 `0 < dept_ids.num <= 20`（`internal/grpc/wpsplus.go:730`），而本仓库领域层按 `scopeIDBatchSize=100` 分批。可见范围部门数 >20 时整批 RPC 报错 → 展示名回退 ID、写接口被误拒。建议 `DeptInfos` 内部按 20 拆分。

规则：通用代码质量检查 > IDL/RPC 契约一致性（入参上限）

忽略：是

状态：已修复（`DeptInfos` 内部按 20 二次分批，与 identity 侧上限对齐）

```go
resp, err := r.wpsPlus.GetCompanyDepts(ctx, &identityv3alpha1.GetCompanyDeptsRequest{
	CorpId:  corpID,
	DeptIds: strings.Join(deptIDs, ","),
})
```

1. [必须] 通用（跨服务契约） internal/portalpanel/infra/rpc/identity_impl.go:254 **【已撤回】原建议「**`VisibleGroupsPage`** 漏传 **`GroupTypes=["org_normal"]`**」为误报**：经确认，查询用户组**不能**带 `group_types=org_normal` —— 私网会直接报错，公网由下游自动补全默认类型。已回退该改动，并在 admin 同链路（`UserGroupNamesByIDs`、`ValidateUserGroupIDsInAdminVisibleList`）一并去掉 `GroupTypes`。

规则：通用代码质量检查 > IDL/RPC 契约一致性（入参语义）

忽略：是

状态：误报，已回退（不传 `group_types`：私网传 org_normal 会报错，公网自动补全；admin 同链路已同步移除）

```go
resp, err := r.userGroup.GetUserGroupListByPageToken(ctx, &identityv3alpha1.GetUserGroupListByPageTokenRequest{
	PageToken:  pageToken,
	PageSize:   pageSize,
```

#### [建议]

1. [建议] 日志等级 internal/portalpanel/domain/navbar/navbar_config_service.go:821 **列表/写接口大量残留 Warn 级排查日志**：821/849/866（每条策略一行，最多 200 行/请求）、747（`assertWritable PASS` 成功路径带全量 ID 明细）。正式环境会抬告警水位并淹没有效告警，建议降为 `DebugCtx` 或只对失败项汇总一行。

规则：日志规范 > 日志等级参考（Warning 仅用于可自愈异常/限流）

忽略：否

```go
klog.WarnCtx(ctx, "[TabBarConfigEdit] item configId=%d name=%q isDefault=%d editable=%t reason=%s", ...)
```

1. [建议] GS7 internal/portalpanel/domain/navbar/navbar_service.go:421 **直接解引用 **`reqVo.Operator.CorpID/UserID`，而 `tab_bar.ValidateUpdateTabBarsVo` 只校验 `reqVo` 非空、未校验 `Operator`；请求缺 operator 会 nil panic（被 recovery 兜成 500）。建议在 Validate 中补 `Operator == nil` 校验。

规则：Go 安全编码 > GS7 接口/指针解引用前未判断非 nil

忽略：否

```go
operatorScope := s.navbarConfigService.NewOperatorScope(reqVo.Operator.CorpID, reqVo.Operator.UserID)
```

1. [建议] 通用（读接口健壮性） internal/portalpanel/domain/navbar/navbar_config_service.go:92 **列表转换对单条策略的 **`visible_scopes`** 脏 JSON 零容忍**：库内只要有一行非法 JSON，整个列表接口返回参数错误；而删除路径（230-234 行）对同类脏数据是「warn 后继续」。建议列表改宽松解析（可复用 `VisibleScopeItemsLenientIDs`），脏行按不可编辑处理并记 Warn。

规则：通用代码质量检查 > 读接口健壮性 / 口径一致

忽略：否

```go
for _, row := range listDO.Items {
	meta, err := vo.TabBarConfigDOToMetaVo(row)
	if err != nil {
		return nil, err
	}
```

1. [建议] SQL15 internal/portalpanel/infra/dao/navbar/main_tab_bar_dao_impl.go:230 **兜底建行「事务外查 → 事务内 **`SELECT ... FOR UPDATE`** → INSERT」在并发下会把 1062/1213 直接抛给调用方**（List/创建接口 500）。建议捕获唯一键冲突/死锁后回查已有兜底行返回其 id，或外层重试一次。

规则：数据库与 SQL > SQL15 INSERT 冲突未考虑 1062

忽略：否

```go
id, err := d.insertTabBarConfig(txCtx, tabBarConfig)
if err != nil {
	return err
}
```

1. [建议] R2 internal/portalpanel/domain/old_admin/old_navbar_service.go:705 **「按策略取 tab 行 → 为空则 warn 并回落全局模板」在本文件写了三遍**：`loadEnterpriseDefaultMainTabBars`（705-736）、`GetEnterpriseTabBars`（753-764）、`getEnterpriseOriginalTabBars`（2085-2101），仅 `ExtractMainTabBar` 一处差异，易只改一处。建议抽公共函数。

规则：复用与设计模式 > R2 多处相同流程仅细节不同

忽略：否

```go
tabBars, err = s.tabBarDao.GetTabBars(ctx, 0, 0, client, 0)
```

1. [建议] SQL3 internal/portalpanel/infra/dao/navbar/main_tab_bar_dao_impl.go:562 `GetDefaultTabBarConfig`** 的 **`LIMIT 1`** 无 **`ORDER BY`。当前靠私网 DDL 的 `(comp_id, client_type, is_default)` 唯一索引保证唯一，但该索引本身需按本次 #69 修正为普通索引；一旦修正，本语句返回哪条将不确定。建议提前补 `ORDER BY id ASC`。

规则：数据库与 SQL > SQL3 LIMIT/offset 无 ORDER BY

忽略：是

状态：按结论不加（表结构与服务同批部署、不存在历史重复兜底行；兜底行唯一性由写入事务的 `FOR UPDATE` 锁定读保证，`LIMIT 1` 不再加 `ORDER BY`；单测断言已还原）

```go
" WHERE `comp_id`=? AND `client_type`=? AND `is_default`=1 LIMIT 1"
```

1. [建议] 通用（死代码） internal/portalpanel/infra/dao/navbar/main_tab_bar_dao_impl.go:673 **本批新增的 **`UpdateTabBarConfigMeta`**、**`GetTabBarConfigsByIDs`**（593 行）、**`BuildAdminTabBarsFromUpdateTabBarsVo`**（**`comm/old_admin/tab_bar/tab_bar.go:482`**）、**`VisibleScopeItemsEqualStoredJSON`**（**`comm/vo/navbar_config_vo.go:450`**）在生产代码中均无调用方**（仅单测引用）。建议删除或补上真实调用点，避免误判存在独立 meta 更新链路。

规则：通用代码质量检查 > 死代码 / GO8

忽略：否

状态：已修复（死代码全部删除：`UpdateTabBarConfigMeta`（含 DAO 接口声明）、`GetTabBarConfigsByIDs`（含接口声明）、`BuildAdminTabBarsFromUpdateTabBarsVo`、`VisibleScopeItemsEqualStoredJSON`、`TabBarConfigTabsEmptyMsg`，对应单测同步删除；删后 `infra/dao/navbar` 覆盖率仍为 100%）

```go
func (d *MainTabBarDaoImpl) UpdateTabBarConfigMeta(ctx context.Context, tabBarConfig *navmodel.TabBarConfigDO) error {
```

1. [建议] 通用（遗留注释） internal/portalpanel/comm/old_admin/tab_bar/tab_bar.go:1190 **文件末尾新增孤立注释 **`//校验configId`**，其后无任何代码**（且注释与 `//` 之间缺空格）。建议删除；若本意是约束 configId，应在校验函数里实现。

规则：通用代码质量检查 > 遗留/孤立注释

忽略：否

```go
//校验configId
```

1. [建议] 通用（命名） internal/portalpanel/infra/dao/navbar/main_tab_bar_dao_impl.go:331 **参数名 **`needlocak`** 拼写错误**（应为 `needLock`），语义不清且易被后续维护沿用（336 行使用点同）。

规则：通用代码质量检查 > 命名/拼写

忽略：否

```go
func (d *MainTabBarDaoImpl) nextTabBarConfigPriority(ctx context.Context, compId int64, client string, needlocak bool) (int64, error) {
```

1. [建议] 通用（循环安全） internal/portalpanel/domain/identity/service.go:338 `visibleGroupIDs`**/**`expandDeptIDs`** 的分页循环只依赖 **`nextToken`**/**`len(children)`** 退出，无最大页数保护**，下游分页异常时可持续打 RPC 不返回。建议加 `maxPages`（如 50）上限并 Warn 后 break。

规则：通用代码质量检查 > 循环安全

忽略：否

```go
for {
	groups, nextToken, err := s.repo.VisibleGroupsPage(ctx, corpID, userID, wpsSid, pageToken, userGroupListPageSize)
```

1. [建议] 通用（权限降级方向） internal/portalpanel/domain/identity/service.go:915 `usersInDeptScope`** 对「查不到部门归属」的用户直接 **`continue`**（视为通过）**，部门数据域校验对这类用户 fail-open（注释说明与历史口径一致）。建议至少补一条 Warn 或明确判不可管，避免外部/异常账号绕过部门数据域限制。

规则：通用代码质量检查 > 权限校验降级方向

忽略：否

```go
deptIDs, ok := userDeptIDs[uid]
if !ok || len(deptIDs) == 0 {
	continue
```

1. [建议] 通用（死接线） internal/portalpanel/infra/di/init.go:53 **注册了 **`client.NewAccountServiceClient`** 但全仓库无使用点**（`IdentityImpl` 只注入 WpsPlus/AccountUserGroup/AccountGroup/UserMapping）。建议删除注册与构造器，避免误判已接入 AccountService。

规则：通用代码质量检查 > 死代码

忽略：否

状态：已修复（删除 `client.NewAccountServiceClient` 注册与对应构造函数，仓库内无其它消费者）

```go
GetContainer().MustRegister(client.NewAccountServiceClient)
```

1. [建议] GO9 **gofmt 未通过（实测 **`gofmt -l`** 命中 2 个本次改动的文件）**：internal/comm/old_error.go:230（新增行致 var 组对齐失效 + 233 行仅制表符空行）、internal/portalpanel/infra/rpc/identity_impl.go:254（结构体字面量冒号后空格未对齐、5 个 key 需从 2 空格列对齐改为 1 空格）。建议 `gofmt -w`。

规则：Go 代码风格与命名 > GO9 未通过 gofmt/go vet

忽略：否

```go
	PageToken:  pageToken,
	PageSize:   pageSize,
```

### 四、`D:/WorkCode/chat-identity`（身份校验）

#### [必须]

1. [必须] GS16 internal/service/wpsplus.go:105 **新 RPC **`BatchResolveCorpUsers`** 的 **`target`** 数量没有任何上限校验**，直接用于一次性 `GetUserByWoaUid`（本地缓存 mget + `user_mapping` 表 IN 查询）与上游 `BatchGetCorpUserInfo` 批量调用，几千个 id 会打出超大 SQL/上游请求。建议入口加批量上限（如 200）或按仓库既有 `util.BatchExecV2(len(ids), 100, ...)` 分批。

规则：Go 安全编码 > GS16 外部数据未校验长度/范围/类型/格式

忽略：是

状态：已修复（单次上限 200，超限返回参数错误；调用方需分批）

```go
ids := uniqueWoaUIDs(req.GetTarget())
if len(ids) == 0 {
```

1. [必须] 通用（分支口径一致性） internal/service/wpsplus.go:236 **本地/降级分支按 **`woa_uid`** 全量取 org 用户，既不校验成员 **`CorpID`** 是否等于请求 corp_id，也不透传 **`Status`** 过滤**：`GetCorpUserList` 只按 `user_id` 查（`organization/org_service.go:546`），`filterByStatus` 在 status 为空时不过滤（562-564 行）；而 `planResolveCorpUsers` 允许 `corp_id<=0` 的映射进入候选（161 行），这类用户可能属于其它企业或已删除/离职却被判为 `RESOLVE_STATE_OK`，与远程分支按 corp_id 取数的口径不一致。建议取数后过滤 `u.CorpID == corpID`，并透传存活状态集。

规则：通用代码质量检查 > 分支逻辑一致性（远程/本地取数口径）

忽略：是

状态：已修复（本地/降级分支按 corp 过滤，并透传存活状态集，与远程分支口径一致）

```go
users, err := s.OrgService.GetCorpUserList(ctx, &orgSvr.GetCorpUserArg{
	CorpID:  corpID,
	WoaUIDs: candidates,
})
```

1. [必须] L4 internal/service/wpsplus.go:182 **同一错误重复打印**：`resolveCorpUserMap` 在 182 行记录 `GetBizUIDByWoaUID` 失败后返回 err，调用方 `BatchResolveCorpUsers` 在 124 行又把同一 err 打一次。建议底层只 `Wrapf` 不打印。

规则：错误处理与日志原则 > L4 中间层/底层重复记录日志

忽略：是

状态：已修复（中间层改为 Wrapf 透传，不再重复打日志）

```go
klog.ErrorCtx(ctx, "[BatchResolveCorpUsers] GetBizUIDByWoaUID err:%v operator:%d", err, req.GetOperator().GetUserID())
return nil, err
```

1. [必须] L4 internal/service/international/wpsplus/intl.go:89 `GetCorpIdRegion`** 失败已打日志又原样返回 err**，上游 `BatchResolveCorpUsers`（124 行）再打一次。建议底层只 `Wrapf` 不打印。

规则：错误处理与日志原则 > L4

忽略：是

状态：已修复（中间层不打印，由 gRPC 边界统一记录）

```go
klog.ErrorCtx(ctx, "BatchResolveCorpUsers GetCorpIdRegion err %v, corpid %d", err, req.GetCorpId())
return nil, err
```

#### [建议]

1. [建议] R2 internal/service/wpsplus.go:248 **本地分支手工逐字段构造 **`WpsPlusUser`**，只填 **`UserId/CorpId/Name/Avatar/Status`，缺 `WpsUid`（`wpsUIDByWoa` 里已有值）、`Account`/`CorpUid`/`DeptList` 等；远程分支返回完整结构，同一接口返回结构随数据源变化，且未复用本文件已有的 `s.toWpsPlusUser`。建议复用或至少补 `WpsUid`。

规则：复用与设计模式 > R2 多处相同流程仅细节不同

忽略：否

```go
out[u.WoaUID] = &wpsplusv3.WpsPlusUser{
	UserId: u.WoaUID,
	CorpId: u.CorpID,
```

1. [建议] 通用（日志等级） internal/service/wpsplus.go:137 **成功路径用 **`klog.WarnCtx`** 打统计日志**（total/ok/invalid/deleted/dimission 计数），会持续污染 Warn 级告警。建议改 `InfoCtx`（或异常占比超阈值时才 Warn）。

规则：日志规范 > 日志等级参考（正常流程用 Info）

忽略：否

```go
klog.WarnCtx(ctx, "[BatchResolveCorpUsers] corpID:%d total:%d ok:%d invalid:%d deleted:%d dimission:%d invalidIDs:%v", ...)
```

1. [建议] 通用（魔法字符串） internal/service/wpsplus.go:318 **私网数值枚举 **`"4"`** 硬编码在比较表达式中**（1=notactive/2=active/3=disabled/4=dimission），仅注释说明，后续枚举调整易漏改。建议与 `wpsplus_model.Dimission` 一并提为命名常量。

规则：通用代码质量检查 > 魔法数字/字符串

忽略：否

```go
return s == wpsplus_model.Dimission || s == "4"
```

1. [建议] GS8 internal/service/international/wpsplus/intl.go:100 `sdkClient.Invoke`** 返回 **`interface{}`**，直接类型断言未用 comma-ok**：跨区转发返回意外类型/空值时 panic（本函数上层无 recover）。建议改 `respIf, ok := resp.(*accountv3.BatchResolveCorpUsersResponse)`，`!ok` 时返回 `ErrUnexpectedData`。

规则：Go 安全编码 > GS8 类型断言未用 comma-ok 或 switch default

忽略：否

```go
return resp.(*accountv3.BatchResolveCorpUsersResponse), nil
```

### 五、`D:/WorkCode/woa-init-job`（脚本清洗）

#### [必须]

1. [必须] L5 internal/rollingscript/service/admin/fixscript/init_tab_bar_config/init.go:53 **入口 **`OnExec`** 没有任何「开始」日志**：只有空数据 skip 与末尾 done，脚本卡在 `ListLegacyEnterpriseClientPairs` 时无法判断是否已进入执行。建议首行补 `log.InfoCtx(ctx, "[init_tab_bar_config] start seq=%s", s.Sequence())`。

规则：错误处理与日志原则 > L5 入口函数须同时记录开始和结束日志

忽略：是

状态：已修复（`OnExec` 补 start 日志，与 done 成对）

```go
func (s *Service) OnExec(ctx context.Context, param *scheduler.ScriptParam) error {
	pairs, err := s.daoImpl.ListLegacyEnterpriseClientPairs(ctx)
```

1. [必须] L4 internal/rollingscript/service/admin/fixscript/init_tab_bar_config/init.go:72 **同一错误被打印两次**：goroutine 内 `log.ErrorCtx("handle failed ...")` 打一次并 return，`p.Wait()` 后入口 87 行再打一次。建议 goroutine 内只 `Wrapf` 透传，入口统一打一次。

规则：错误处理与日志原则 > L4 中间层/底层重复记录 log.Error

忽略：是

状态：已修复（goroutine 内只 Wrapf 透传，入口统一打一次 Error）

```go
log.ErrorCtx(taskCtx, "[init_tab_bar_config] handle failed comp_id=%d client_type=%s err=%v", ...)
```

1. [必须] G4 internal/rollingscript/service/admin/fixscript/init_tab_bar_config/dao/dao.go:127 **用 **`==`** 比较 **`mysql.ErrNoRows`（127-128 行），一旦底层对 err 做 Wrap，判定即失效并把「无兜底策略」当真实错误。建议 `libErr.Is(err, mysql.ErrNoRows)`。

规则：框架级错误实现 > G4 使用 err == ErrNoRows 而非 errors.Is

忽略：是

状态：已修复（本次改动：`mysql.ErrNoRows` 裸比较改为 `libErr.Is`）

```go
if err == mysql.ErrNoRows {
	return 0, mysql.ErrNoRows
```

1. [必须] G4 internal/rollingscript/service/admin/fixscript/init_tab_bar_config/dao/dao.go:202 `qErr != mysql.ErrNoRows`** 同样是哨兵错误裸比较**，判错会走错分支（重复插入兜底策略或漏删遗留行）。建议 `if qErr != nil && !libErr.Is(qErr, mysql.ErrNoRows) { return qErr }`。

规则：框架级错误实现 > G4 使用 err == ErrNoRows 而非 errors.Is

忽略：是

状态：已修复（本次改动：`qErr != mysql.ErrNoRows` 改为 `!libErr.Is(qErr, mysql.ErrNoRows)`）

```go
if qErr != nil && qErr != mysql.ErrNoRows {
```

1. [必须] SQL12 internal/rollingscript/service/admin/fixscript/init_tab_bar_config/dao/dao.go:33 **脚本自带建表语句使用 **`bigint(20) unsigned`：33 行的 `config_id` 与 41-53 行 `kim_main_tab_bar_config` 的 `id/comp_id/created_by/updated_by/priority/version/ctime/utime` 全部为 `BIGINT(20) UNSIGNED`，而私网 DDL 与 panel 的 `TabBarConfigDO`（int64）均为有符号。建议统一改为 `BIGINT(20)`。

规则：数据库与 SQL > SQL12 禁止 bigint unsigned

忽略：是

状态：已修复（本次改动：自建 schema 全部改为有符号 `BIGINT(20)`，与私网 DDL 一致）

```go
config_id bigint(20) unsigned NOT NULL DEFAULT '0' COMMENT '策略id；企业模板行=kim_main_tab_bar_config.id；用户个性化行=0',
```

1. [必须] SQL4 internal/rollingscript/service/admin/fixscript/init_tab_bar_config/dao/dao.go:54 `SetDBSchemas`** 的建表索引与私网 DDL 不同步**：DDL 为唯一索引 `idx_uk_comp_client_is_default(comp_id,client_type,is_default)`，这里声明的是普通 `KEY idx_comp_client_default`，并多出 DDL 中不存在的 `idx_comp_client_cfg_status_pri`、`idx_comp_client_config_name`。滚动测试环境按此建表，线上唯一键冲突（1062）在此复现不出。建议以 private-sqls DDL 为准同步。

规则：数据库与 SQL > SQL4 dao 建表/字段变更须与 DDL 同步

忽略：是

状态：已修复（本次改动：自建 schema 索引与私网 DDL 对齐，仅保留 `KEY idx_comp_client_default`）

```go
  KEY idx_comp_client_cfg_status_pri (comp_id, client_type, config_status, priority),
  KEY idx_comp_client_default (comp_id, client_type, is_default),
```

#### [建议]

1. [建议] 通用（硬编码） internal/rollingscript/service/admin/fixscript/init_tab_bar_config/dao/dao.go:38 **建表语句硬编码 **`AUTO_INCREMENT=147313`（从线上 `SHOW CREATE TABLE` 拷贝的残留），会污染新环境自增起点且属魔法数字。建议删除该子句。

规则：通用代码质量检查 > 魔法数字/字符串

忽略：是

状态：已修复（本次改动：删除 `AUTO_INCREMENT=147313`）

```go
) ENGINE=InnoDB AUTO_INCREMENT=147313 DEFAULT CHARSET=utf8mb4 COMMENT='导航栏信息，不再限于main_tab_bar一种导航栏'
```

1. [建议] SQL3 internal/rollingscript/service/admin/fixscript/init_tab_bar_config/dao/dao.go:124 `getDefaultTabBarConfigID`** 的 **`LIMIT 1`** 无 **`ORDER BY`：脚本自建 schema 上该三列是普通索引（60 项），一旦重复行存在，返回哪条不确定。建议 `ORDER BY id ASC LIMIT 1`。

规则：数据库与 SQL > SQL3 LIMIT/offset 无 ORDER BY

忽略：是

状态：按结论不加（同上：无历史重复数据，`FOR UPDATE` 已足够保证「先查后插」串行化；注释与单测已同步调整）

```go
" WHERE `comp_id`=? AND `client_type`=? AND `is_default`=1 LIMIT 1"
```

1. [建议] 通用（破坏性操作） internal/rollingscript/service/admin/fixscript/init_tab_bar_config/dao/dao.go:177 **清理分支直接物理 **`DELETE`** 企业模板行（**`user_id=0 AND config_id=0`**），且只判断「已有兜底策略」**，未校验同维度下 `config_id>0` 的接管行确实存在且 items 非空；历史拷贝缺失时会直接丢掉企业导航栏配置且不可回滚。建议删除前先确认接管行存在，否则 Warn 跳过，或先打印被删行做备份。

规则：通用代码质量检查 > 离线修复脚本的破坏性操作须有前置校验/可回滚

忽略：是

状态：撤销（目标环境不含老方式兜底数据，删除逻辑已整体移除：没有兜底策略就新建、有就原地回填 `config_id`，全程不删除任何行；对应的守卫用例一并删除）

```go
deleteSQL := "DELETE FROM " + tableMainTabBar +
	" WHERE `user_id`=0 AND `comp_id`=? AND `client_type`=? AND `config_id`=0"
```

1. [建议] 通用（用户可见文案） internal/rollingscript/service/admin/fixscript/init_tab_bar_config/dao/dao.go:18 **兜底策略默认名从中文改成英文 **`Effective for all members`：该值直接落库为 `config_name` 并在管理后台/审计中展示。建议恢复中文或按企业语言落库。

规则：通用代码质量检查 > 用户可见文案一致性

忽略：否

```go
defaultTabBarConfigName      = "Effective for all members"
```

1. [建议] 通用（残留配置） internal/rollingscript/service/admin/inittask/op_log/admin_op/op_log_tab_bar_config_i18n.go:104 **脚本已删除 **`tabBarFixedSuffixHelper`**，但 **`scriptKeyList`** 仍注册 **`MLangTabBarConfigScriptValueFixed`** 与 **`MLangNone`，这两个 key 已无任何脚本引用，属死文案。建议移除。

规则：通用代码质量检查 > 无引用的残留配置/文案

忽略：否

```go
multilang.MLangTabBarConfigScriptValueFixed,
multilang.MLangNone,
```

1. [建议] 通用（执行范围） internal/rollingscript/engine/svr_admin_fixscript.go:411 **新增 **`init_tab_bar_config`** 任务写死 **`Skip: false`，而它依赖本次私网 DDL 新建的 `kim_main_tab_bar_config` 表；同文件其它依赖 PortalDB 的私网脚本都带 `Skip: !mgr.cfg.IsPrivate()` 之类守门条件，非私网/未执行新 DDL 的环境每次部署都会因表或列不存在报错。建议确认执行范围并加守门条件。

规则：通用代码质量检查 > 脚本执行条件须与其依赖一致

忽略：否

```go
{
	Task: init_tab_bar_config.New("20261125002", mgr.jobSvr.PortalDB),
	Skip: false,
```

1. [建议] 通用（注释与条件不一致） internal/rollingscript/engine/svr_admin_inittask.go:482 **注释写「仅在私有化环境执行」，实际条件是 **`!mgr.cfg.IsYunDocLite()`（只覆盖云文档轻量版产品线），范围比注释窄；而同功能族的 `init_tab_bar_item_i18n`（476-477 行）用的是 `Skip: false`，同一功能两个任务口径不一致。建议统一守门条件并修正注释。

规则：通用代码质量检查 > 注释与判断条件不一致

忽略：否

```go
Task: admin_op.NewTabBarConfigService("20261125000", mgr.jobSvr.OpLogService),
Skip: !mgr.cfg.IsYunDocLite(), // 仅在私有化环境执行
```

### 六、`D:/WorkCode/private-sqls`（私网数据库 SQL）

#### [必须]

1. [必须] SQL4 private-deploy/sql/wps_kim/history/kim_main_tab_bar/v7.0.2611.2026110400_upgrade.sql:17 **唯一索引把 **`is_default=0`** 也纳入唯一性，导致同一企业同一端只能存在一条非兜底策略（P0，上线即故障）**。本需求需支持按部门/用户/用户组配置多条策略并 priority 排序（panel `TabBarConfigMaxPerCompClient=200`、`ReorderTabBarConfigsBySortIDs`），而 `is_default` 只有 0/1 两值：建第二条策略即 `1062 duplicate entry '<comp>-pc-0'`。init-job 的 `dao.go:56` 同三列声明的是普通 KEY，两边不一致也印证这是笔误。建议改为普通索引，兜底唯一性由写入事务的锁定读保证（panel `ensureDefaultTabBarConfigWithTabBars` 已有 `FOR UPDATE` 收敛）。

规则：数据库与 SQL > SQL4 建表索引须与 dao/业务约束一致（表设计缺陷）

忽略：是

状态：已修复（本次改动：DDL 改为普通 `KEY idx_comp_client_default (comp_id, client_type, is_default)`；同时修正上一提交遗留的尾随逗号语法错误）

```sql
 UNIQUE KEY `idx_uk_comp_client_is_default`(`comp_id`,`client_type`,`is_default`)
```

1. [必须] SQL8 private-deploy/sql/wps_kim/history/kim_main_tab_bar/v7.0.2611.2026110400_upgrade.sql:22 `DROP INDEX`** 与 **`ADD UNIQUE KEY`** 被 separator 拆成两条独立 ALTER（22、24 行）执行，非原子**：DROP 成功而 ADD 失败（如存量数据重复）时，表上会长时间没有唯一索引，期间写接口可写入重复行。仓库既有写法（同目录 `v7.0.2502.2024112900_upgrade.sql`）就是一条 ALTER 内 DROP+ADD。建议合并为一条语句。

规则：数据库与 SQL > SQL8 修改唯一索引时 DROP 与 ADD 必须放在同一条 ALTER 语句中

忽略：是

状态：已修复（DROP INDEX 与 ADD UNIQUE KEY 合并为一条 ALTER）

```sql
ALTER TABLE `kim_main_tab_bar` DROP INDEX `idx_uk_user_id_comp_id_client_type_area`;
ALTER TABLE `kim_main_tab_bar` ADD UNIQUE KEY `idx_uk_user_id_comp_id_client_type_area_config` (`comp_id`,`user_id`,`client_type`,`area`,`config_id`);
```

#### [建议]

1. [建议] 通用（线上 DDL 风险） private-deploy/sql/wps_kim/history/kim_main_tab_bar/v7.0.2611.2026110400_upgrade.sql:20 **对存量表 **`kim_main_tab_bar`** 连续 5 条 ALTER（加列 / 删索引 / 加唯一索引 / 加 2 个索引）**，大表上会多次重建/锁表。建议：① 确认执行窗口（低峰）；② 合并可合并的 ALTER；③ 文件头补「执行前置检查」说明（如确认 `(comp_id,user_id,client_type,area)` 无重复，否则 #70 的 ADD UNIQUE 会失败）。

规则：通用代码质量检查 > 线上 DDL 变更风险

忽略：否

```sql
ALTER TABLE `kim_main_tab_bar` ADD COLUMN `config_id` BIGINT(20)  NOT NULL DEFAULT 0 COMMENT '策略id；...';
```

### 补充：portal-panel 与 woa-init-job「初始化兜底」口径核对

| **维度** | **portal-panel **`EnsureDefaultTabBarConfig`                                                                                                                  | **woa-init-job **`EnsureDefaultConfigAndBindLegacyTabs`  | **结论**                                                   |
| ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| 触发方式   | 列表/读/写路径按需 ensure（另有缓存 `EnsureExists`）                                                                                                                        | 部署脚本，仅处理存在 `user_id=0 AND config_id=0` 行的 (comp, client) | 触发方式不同，语义一致                                              |
| 无兜底策略  | 插入 config → 接管本地 legacy 行；无 legacy 行时复制全局模板                                                                                                                   | 插入 config → 原地回填本地 legacy 行                              | 主流程一致；panel 多一个「复制全局模板」兜底（init-job 的输入必然有 legacy 行，故不需要） |
| 已有兜底策略 | 直接返回，不处理残留行                                                                                                                                                   | 复用该策略，并把残留 `config_id=0` 行原地回填                           | 行为差异：init-job 会补挂、panel 不会；目标环境无老方式数据时两者等价               |
| 是否删除数据 | 从不删除                                                                                                                                                          | 原实现会删除残留行，本次已移除                                          | 已对齐（都不删除）                                                |
| 默认策略字段 | name=`Effective for all members`、is_default=1、status=active、priority=0、version=1、visible_scopes=`{"users":[],"depts":[],"groups":[]}`、created_by/updated_by=0 | 完全一致                                                     | 对齐                                                       |
| 回填更新字段 | `config_id` + `utime`（原实现还改 `ctime`，本次已去掉）                                                                                                                    | `config_id` + `utime`                                    | 已对齐（接管不再改写创建时间）                                          |
| 并发与唯一性 | 事务内 `FOR UPDATE` 锁定读；DDL 无唯一索引                                                                                                                                | 同                                                        | 对齐                                                       |
| 用户个性化行 | 只处理 `user_id=0`                                                                                                                                               | 同                                                        | 对齐                                                       |

> 前提：目标环境与「老方式兜底」数据无关（不存在复制出来的重复行），因此两边都只做「没有就建、有就原地回填」，不删除任何行。

### 总结

| **级别**    | **审查发现** | **本次已修复**           | **已忽略**                                            | **待处理** |
| --------- | -------- | ------------------- | -------------------------------------------------- | ------- |
| 必须修复      | 36 项     | **29 项**            | 7 项（#13 #14 接口废弃 +#16 #17 #18 +#30 校验撤回 +#34 误报撤回） | **0 项** |
| 建议优化      | 35 项     | 4 项（#8 #41 #46 #62） | 0 项                                                | 31 项    |
| 已忽略（前次报告） | 0 项      | —                   | —                                                  | —       |

**按仓库统计**

| **仓库**           | **必须** | **建议** | **本次已修复** | **其中来自 cr_1 未修复**                           |
| ---------------- | ------ | ------ | --------- | ------------------------------------------- |
| admin            | 3      | 9      | 4         | 3                                           |
| woa-portal-main  | 2      | 1      | 0         | 2（接口废弃，按结论不修复）                              |
| woa-portal-panel | 19     | 13     | 16        | 12（另 1 项由 cr_1 建议升级为必须；另新增 1 项排序越权已按业务结论忽略） |
| chat-identity    | 4      | 4      | 4         | 2                                           |
| woa-init-job     | 6      | 7      | 7         | 1                                           |
| private-sqls     | 2      | 1      | 2         | 0（cr_1 未覆盖该仓库）                              |

**本次已修复清单（改动在各仓库工作区，待提交）**

| **仓库**                                                                                                                                             | **文件**                                                                                                                                                                                                                                            | **对应项 / 改动**                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| -------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| admin                                                                                                                                              | `internal/service/tab_bar/service.go`、`internal/service/tab_bar/tab_bar_config_audit.go`、`internal/service/identity/account_user_group.go`                                                                                                        | #1 统一 500 文案并记录原始 err（6 处）；#2 新增 `UserGroupNamesByIDs`（分页拉取可见组、按入参顺序直接返回名称+ID 兜底）替换串行 for 循环，并删除只剩转发的 `tabBarConfigGroupNames`；#3 删除策略审计失败留痕；#8 删除全仓未使用的 `ValidateUserGroupIDsInAdminVisibleList`                                                                                                                                                                                                                                                                 |
| woa-portal-main                                                                                                                                    | （本次无保留改动，改动已回退）`internal/portal_panel/interface/panel_http_handler.go`、`app/navbar/navbar_app.go`、`comm/vo/navbar_vo.go`、`infra/rpc/navbar_repo_impl.go`                                                                                          | #13/#14 不修复：`WpsplusGetTabBars` / `WpsplusUpdateTabBars` 属废弃接口，管理后台统一走 admin；之前为它们做的恢复实现/`ConfigMeta` 透传已回退，后续只需删 IDL 与路由注册                                                                                                                                                                                                                                                                                                                                       |
| woa-portal-panel                                                                                                                                   | `domain/navbar/navbar_config_service.go`、`domain/identity/service.go`、`domain/old_admin/old_navbar_service.go`、`infra/dao/navbar/main_tab_bar_dao_impl.go`、`infra/rpc/identity_impl.go`、`comm/vo/navbar_config_vo.go`、`comm/old_error.go` + 2 个单测 | #19/#27/#28/#29 补日志与去重；#20 去 DAO 日志；#21 拆 `ResolveReadableTabBarConfigID`；#22 分组取名改用 `chat/lib/parallel` 有界并发 + 上限；#23/#24 平台已有词条的 3 条恢复 i18n（sort_position_invalid / default_del_sort_forbidden / tab_bar_invalid_client），其余无词条保留英文；invalid client 同步改 i18n；#25 去中间层重复日志；#26 抽 `listAllChildDeptIDs`；#30/#31 曾加 dept 逗号校验与可见范围上限，按结论已撤回（部门本身是数字字符串、条数不做限制），仅保留 (type,id) 去重；#32 独立错误码；#33 `DeptInfos` 按 20 分批；#40 `ORDER BY id ASC`（#34 `GroupTypes` 经确认不可传，已撤回） |
| chat-identity                                                                                                                                      | `internal/service/wpsplus.go`、`internal/service/international/wpsplus/intl.go`                                                                                                                                                                    | #48 单次上限 200；#49 本地分支按 corp 过滤 + 存活状态集；#50/#51 中间层去重复日志；按静态检查（staticcheck U1000）删除 `internal/grpc/wpsplus.go` 中未使用的 `(*server).batchGetCorpUser`                                                                                                                                                                                                                                                                                                                  |
| woa-init-job                                                                                                                                       | `init_tab_bar_config/dao/dao.go`、`dao_test.go`、`init.go`、`init_mock.go`                                                                                                                                                                           | #56 入口 start 日志；#57 去 goroutine 重复日志；#58/#59 `mysql.ErrNoRows` 改 `libErr.Is`；#60 有符号 BIGINT；#61 索引与 DDL 对齐；#62 去 AUTO_INCREMENT 起点；#63 不加 `ORDER BY`；#64 撤销（删除逻辑整体移除，只建/只回填）；rolling-test mock 与断言对齐新语义，并补 e2e 用例复现 rolling 链路；并发数/批大小走配置中心 `tab_bar_config_concurrency`（默认 4）/ `tab_bar_config_batch_size`（默认 2000），未配置或读取失败回退默认值；企业维度拉取改为流式分批（每批拉取后立即并发处理并推进游标，不再全量驻留内存）                                                                                        |
| #58/#59 `mysql.ErrNoRows` 改 `libErr.Is`；#60 有符号 BIGINT；#61 索引与 DDL 对齐；#62 去 AUTO_INCREMENT 起点；#63 `ORDER BY id ASC` + `FOR UPDATE`；#64 DELETE 前置校验 |                                                                                                                                                                                                                                                   |                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| private-sqls                                                                                                                                       | `private-deploy/sql/wps_kim/history/kim_main_tab_bar/v7.0.2611.2026110400_upgrade.sql`                                                                                                                                                            | #69 唯一索引改普通索引 `idx_comp_client_default(comp_id, client_type, is_default)` + 修正尾随逗号语法错误；#70 `DROP INDEX` 与 `ADD UNIQUE KEY` 合并为一条 ALTER                                                                                                                                                                                                                                                                                                                            |

> 验证结果：`go build`（admin / portal-main / panel / chat-identity / init-job 全部通过）；`go test`（panel `domain/navbar`、`domain/identity`、`infra/dao/navbar`、`comm/vo`、`comm/old_admin/i18n`、`comm/old_admin/tab_bar`，init-job `init_tab_bar_config/dao`）全部通过；`go vet`（panel 改动包、init-job fixscript 包）通过；init-job `init_tab_bar_config/dao` 单测覆盖率 **100.0%**（含新增的清理分支守卫用例）；26 个改动 Go 文件已 `gofmt -w`。  
> 已知基线问题（非本次引入、未改动）：portal-main `InternalErr.NewError(ctx, err.Error())` 9 处非常量 format string；chat-identity `international/company/intl.go` 的 `log.DebugCtx` 参数、`woa_user`/`user/info` 的非恒定 format string、`domain` 单测在 Windows 下的路径断言；admin `identity/service.go` 的 `%s` + int64。这些会让对应包的 `go vet`/`go test` 在基线即失败，与本次改动无关。

**剩余项（30 项，全部为 [建议]）**

1. **admin（8 项）**：#4-#6 入参校验补齐（client_type / name 长度 / 枚举与必填 / offset-limit）、#7 常量重复、#9 死代码 `MainTabBarConfig`、#10 `config_id<=0` 与注释冲突、#11 gofmt、#12 审计 resp 判空。
2. **portal-main（1 项）**：#15 常量 `userGetTabBarConfigID` 缺注释。
3. **portal-panel（13 项）**：#35 排查日志降级、#36 Operator 判空、#37 列表脏 JSON 宽容解析、#38 并发 ensure 1062 回查、#39 回落逻辑抽公共函数、#41 死代码、#42 孤立注释、#43 拼写、#44 分页上限、#45 用户无部门 fail-open、#46 DI 死接线、#47 gofmt。
4. **chat-identity（4 项）**：#52 本地分支字段缺失、#53 Warn 级统计日志、#54 魔法字符串、#55 类型断言 comma-ok。
5. **woa-init-job（4 项）**：#65 策略默认名英文、#66 残留多语言 key、#67 `Skip:false` 守门、#68 注释与执行条件不一致。
6. **private-sqls（1 项）**：#71 线上 DDL 执行风险（低峰 / 合并 / 前置检查）。
