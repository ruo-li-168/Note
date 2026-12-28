# group-chat-add-robot-timeout_cr_2

## CR 审查报告

**审查范围**：三仓库当前分支 `bugfix_group_chat_add_robot_timeout` 相对各自 master 的三点 diff（`master...HEAD`，自动排除 merge 带入的变更与 `vendor/`）

- `D:\WorkCode\admin`：28 个文件，+1636 / -47（游标分页主链路）
- `D:\WorkCode\woa-im-logic`：10 个文件，+44 / -25（`pagination_mode` / `page_token` 透传）
- `D:\WorkCode\woa-im-api`：4 个文件，+16 / -6（xapi `pagination_mode` / `page_token` / `next_page_token` 适配）

**审查模式**：增量审查（仅变更行及直接上下文）；主 agent 串行审查（三仓库调用链联动，未启用 subagent 并行）

**涉及规则**：Go 代码风格与命名（GO1-GO10）、Go 安全编码（GS1-GS26）、Go 并发与控制流（GC1-GC12）、错误处理与日志（L1-L6 / G1-G6 / LOG1-LOG14）、数据库与 SQL（D1 / SQL1-SQL18）、复用与设计模式（R1-R4）、通用代码质量检查

**参考前次报告**：`group-chat-add-robot-timeout_cr_1.md`，已忽略 0 项（前次 30 项均标记 `忽略：否`）；本次承接其中仍然成立的条目，并标注 `（承接 cr_1 #N）`

**编译校验**：三仓库均在仓库外缓存（`GOCACHE=%TEMP%\gocache-*-verify`）下构建通过 —— admin `go build ./internal/... ./cmd/...`、woa-im-logic / woa-im-api `go build ./internal/...`，均 `EXIT=0`

### 问题列表

#### [必须]

1. [必须] 通用 service_expand_userauthchatapps.go:139 **切游标时把「本轮已扫描但未返回」的后续源候选当成已消费，未回退其游标，导致这些应用在后续页永久缺失**。`cursorAfter` 表达的是「本轮已扫描到哪」，返回给客户端的 token 必须表达「已返回给客户端到哪」；而 `applyUserAuthChatAppCursorCut` 只回写切点所在源的游标（166-187），切点之后的源（切点在官方 → 自建/ISV/OP；切点在自建 → ISV/OP；切点在 ISV → OP）本轮已被扫描并 append 进 `candidates`，却被 `temps[:need]`（第 123 行）截断丢弃，游标却保留 `after` 的推进值，自建/ISV 还会被直接置 `-1`（视为耗尽）。建议把进入本轮的 `cursorBefore` 一并传入 `applyUserAuthChatAppCursorCut`，对切点之后的源统一回退为 `cursorBefore` 的对应字段（OP 需同时回退 `PageToken`/`OPSkip`），或改为按「已返回量」推进游标。

状态：**已修复（本次）** —— `applyUserAuthChatAppCursorCut` 增加 `before` 入参，对切点之后的源统一回退为「进入本轮时」的游标（OP 同时回退 `PageToken`/`OPSkip`）；新增 `TestApplyUserAuthChatAppCursorCut_*` 5 个用例（含「源未被动过时回退幂等」）。

规则：通用代码质量检查 > 分页游标推进语义错误（已扫描≠已返回，静默丢数据）

忽略：否

```go
cursor = applyUserAuthChatAppCursorCut(cursorAfter, cut) // 只回写切点源，切点之后的源保持 after 推进值
...
case app_mod.UserAuthChatAppSourceOfficial:
	next.OfficialAppCursor = cut.CursorId // 自建/ISV/OP 仍是 after（本轮已扫描过）的值
```

复现（第 1 页，`count=50`、`dbBatch` 默认 500）：某用户可见且可添加的官方应用 60 个、协作侧自建应用 30 个。Phase A 候选 = 60 官方（`OfficialAppCursor` → -1）+ 30 自建（`CompanyAppCursor` 0 → -1）；Phase B 前 50 个通过项全为官方，切点在官方 → 返回 token 中 `CompanyAppCursor=-1`；第 2 页官方源取完剩余 10 个后，自建源因游标为 -1 被整段跳过，那 30 个自建应用将永远不出现，且已发出的 token 无法回退。

1. [必须] GO4 service_expand_userauthchatapps.go:50 `cursorPage`** 共 105 行（含注释与空行），超过 60 行上限**。单函数同时承担解码 token、类型集合构建、取部门、多轮 Phase A/B 编排与切游标。建议拆出 `decodeCursor` / `ensureDepartmentIDs` / `applyCut`，主函数只保留轮次编排。（承接 cr_1 #7）

状态：**已修复（本次）** —— `cursorPage` 现 36 行（`service_expand_userauthchatapps.go:53`），仅保留轮次编排；拆出 `runCursorPageRound`(23) / `decodeCursorPageToken`(9) / `buildAuthChatAppTypeSet`(18) / `resolveAuthChatAppsDBBatch`(8) / `ensureDepartmentIDsInCtx`(11) / `nextCursorAtCut`(15)。

规则：Go 代码风格与命名 > GO4 单函数 >60 行

忽略：否

```go
func (s *AdminService) cursorPage(ctx context.Context, compID, userID int64, pageToken string, count int64, appTypes ...app_mod.RobotType) ([]*app_mod.AppRobot, int64, bool, string, error) {
```

1. [必须] GO4 service_expand_userauthchatapps.go:198 `filterUserAuthChatAppCandidates`** 共 105 行，超过 60 行上限**。函数混装候选预处理、窗口并发调度、批量结果合并与按序重建 + need 截断四段逻辑。建议把「窗口并发取批」抽为 `fetchAuthAppsByWindow`，合并/截断抽为 `mergeAccepted`。（承接 cr_1 #8）

状态：**已修复（本次）** —— 现 55 行（`service_expand_userauthchatapps.go:253`）；拆出 `normalizeAuthChatAppCandidates`(12) / `fetchAuthAppBatchWindow`(28) / `mergeAuthAppBatchResults`(18) / `collectAcceptedInOrder`(19)，并把 `filterBatchSize`/`filterConcurrent` 提为包级常量（与建议第 29 项同向）。

规则：Go 代码风格与命名 > GO4 单函数 >60 行

忽略：否

```go
func (s *AdminService) filterUserAuthChatAppCandidates(ctx context.Context, compID, userID int64,
	candidates []app_mod.UserAuthChatAppCandidate, typeSet map[app_mod.RobotType]struct{}, need int64) ([]*app_mod.AppRobot, []app_mod.UserAuthChatAppCandidate, error) {
```

1. [必须] GO4 service.go:12436 `GetUserAppIDsFromOpenPlatformByCursorPage`** 共 185 行，超过 60 行上限**（cr_1 提报时约 136 行，本次进一步膨胀）。四个数据源（官方/自建/ISV/OP）的游标推进逻辑全部内联，自建与 ISV 两段下标游标逻辑几乎相同。建议按源拆分，自建与 ISV 合并为一个带参数的方法。（承接 cr_1 #4）

状态：**已修复（本次）** —— 现 44 行（`app/service.go:12458`）；按源拆为 `resolveAuthChatAppFetchPlan`(27) + `collectOfficialAppCandidates`(50) / `collectCompanyAppCandidates`(24) / `collectIsvAppCandidates`(20) / `collectOpenPlatformAppCandidates`(18)；自建与 ISV 共用的下标游标骨架抽为 `appendIndexCursorCandidates`(22)，`appIDsFetchAllCount` 提为包级常量。

规则：Go 代码风格与命名 > GO4 单函数 >60 行

忽略：否

```go
func (s *Service) GetUserAppIDsFromOpenPlatformByCursorPage(ctx context.Context, compID, userID int64,
	includeIsvApp bool, cursorAndPageToken app_mod.AppCursorAndPageToken, xzCount int64, opCount int64) ([]app_mod.UserAuthChatAppCandidate, app_mod.AppCursorAndPageToken, error) {
```

1. [必须] GO4 service.go:2568 `GetIsvAppIdsByUserIdCursorPage`** 共 84 行，超过 60 行上限**。建议拆为「游标查询」「mid 去重」「已安装过滤 + 批量取 AK」三段，其中 mid 去重可与下一个方法共用。（承接 cr_1 #5）

状态：**已修复（本次）** —— 现 54 行（`member/service.go:2568`）；拆出 `dedupIsvCursorMidRows`(16) / `isvMidSet`(10) / `buildIsvAppIdCursorRows`(15)。

规则：Go 代码风格与命名 > GO4 单函数 >60 行

忽略：否

```go
func (s *Service) GetIsvAppIdsByUserIdCursorPage(c context.Context, compId, userId, cursor, count int64, departmentIds ...int64) ([]app_mod.AppIdCursorRow, int64, error) {
```

1. [必须] GO4 service.go:2655 `GetIsvTestAppIdsByUserIdCursorPage`** 共 93 行，超过 60 行上限**，且与第 5 项流程高度一致（游标校验→查记录→mid 去重→批量查应用→按条件过滤→取 AK→组 CursorId），仅数据源与过滤条件不同，建议一并抽取公共流程。（承接 cr_1 #6）

状态：**已修复（本次）** —— 现 56 行（`member/service.go:2625`）；与第 5 项共用 `dedupIsvCursorMidRows`/`buildIsvAppIdCursorRows`，另抽 `isvTestMidSet`(15)。

规则：Go 代码风格与命名 > GO4 单函数 >60 行

忽略：否

```go
func (s *Service) GetIsvTestAppIdsByUserIdCursorPage(c context.Context, compId, userId, cursor, count int64) ([]app_mod.AppIdCursorRow, int64, error) {
```

#### [建议]

1. [建议] GO9 app_admin.go:3790 **以下 3 个变更文件未通过 gofmt**：`internal/http/app_admin.go:3790`（多余空行）、`internal/http/router.go:94`（多余空行）、`internal/service/app/service.go:12316`（行尾多余空白）。前次提报的 `internal/grpc/app.go`、`internal/service/service_expand_userauthchatapps.go` 已修正，但 `app/service.go:12316` 是本次新增的同类回归（该行在 diff 中为 `+` 行）。建议 `gofmt -w` 并在 CI 增加 gofmt 校验。（承接 cr_1 #10）

状态：**已修复（本次）** —— 对 `internal/http/app_admin.go`、`internal/http/router.go`、`internal/service/app/service.go` 执行 `gofmt -w`（各 1 处多余空白，含本分支新增的 `app/service.go` 行尾空白）；3 文件 `gofmt -l` 已干净。CI 校验属流程优化，未在本次落地。

规则：Go 代码风格与命名 > GO9 未通过 golint、go vet 检查

忽略：否

```go
	}
	
	return s.listUserVisibleAppIdsFromOpenplatformSerial(ctx, wpsUidStr, appTypeMap, firstResp)
```

1. [建议] 通用 conf.go:405 **注释声明的默认值与常量实际值不一致**。`GetUserAuthChatAppsCursorDBBatchSize` 注释写「默认 2000」，但 `DefaultGetUserAuthChatAppsCursorDBBatchSize = 500`（`conf.go:215`），`service_expand_userauthchatapps.go:49` 注释同样写 2000。建议确认期望值后统一注释与常量。（承接 cr_1 #11）

状态：**已在工作区修复**（注释改为「默认 500」，与 `DefaultGetUserAuthChatAppsCursorDBBatchSize = 500` 一致）；该改动非本次必须项修复所产生，截至复核时尚未提交。

规则：通用代码质量检查 > 注释与常量实际值不一致

忽略：否

```go
// 配置：woa_admin_control_sql_conf.case_limit.get_user_auth_chat_apps_cursor_db_batch，默认 2000。
return int64(DefaultGetUserAuthChatAppsCursorDBBatchSize)
```

1. [建议] 通用 conf.go:419 `GetApiPageSize`** 使配置中心下发的 **`default_limit`** 永不生效，且与同族函数行为不一致**。函数用 `defaultSize` 构造 `defaultConf.DefaultLimit`，最终却 `return defaultSize`；同族 `GetPageSize`（`conf.go:363`）、`GetFilterVisibleAppsBatchSize`（`conf.go:387`，逻辑与本函数几乎相同）均返回 `conf.DefaultLimit`。建议统一为 `return conf.DefaultLimit`，或补注释明确不支持下发、并让 `FilterVisibleAppsBatchSize` 复用本函数。（承接 cr_1 #12）

状态：**已按使用方要求改造（本次）** —— 删除仅有单一调用点的通用函数 `GetApiPageSize`（其 `default_limit` 语义与同族不一致，且全仓库仅 1 处调用），改为新增专用函数 `GetVisibleAppsPageSize(ctx, defaultSize)`：**默认值即调用点传入的 **`50`（不读取配置中心下发的 `default_limit`），仅保留 `api_control_conf.case_limit[openplatform_visible_apps_page_size]` 覆盖能力（无需发版即可临时调整）；调用点改为 `opSize := conf.GetVisibleAppsPageSize(ctx, 50)`，并同步修正 `QueryCaseVisibleAppsPageSize` 的注释。`GetFilterVisibleAppsBatchSize` 保持原实现、本次零改动（不做复用）。**无行为变更**（原 `GetApiPageSize` 本就返回入参 `defaultSize`，属等价替换）。

规则：通用代码质量检查 > 配置读取行为与同族函数不一致 / 重复实现

忽略：否

```go
if len(conf.CaseLimit) > 0 && len(queryCase) > 0 && conf.CaseLimit[queryCase] > 0 {
	return conf.CaseLimit[queryCase]
}
return defaultSize
```

1. [建议] 通用 app_dao_impl.go:1174 **参数校验条件与错误消息不一致**：判定为 `count <= 0`，消息却写 `"count < 0"`，排查时会误导调用方，建议改为 `"count <= 0"`。（承接 cr_1 #13）

状态：**已修复（本次）** —— 错误文案改为 `"count <= 0"`，与判定条件一致。

规则：通用代码质量检查 > 错误消息与校验条件不一致

忽略：否

```go
if count <= 0 {
	return nil, 0, admin.ErrInvalidArgument.Msg("count < 0")
```

1. [建议] 通用 app_dao_impl.go:1187 **只校验了 **`types`**，未校验 **`whereStatus`** 非空**。`whereStatus` 为空时 `util.Join` 生成空串，SQL 退化为 `status IN ()` 语法错误并返回 500；同文件 `GetAppInfosByPage` 对 `whereStatus` 有非空校验。建议补齐校验保持一致。（承接 cr_1 #15）

状态：**已修复（本次）** —— 在 `types` 校验之前补 `len(whereStatus) <= 0 → ErrInvalidArgument("whereStatus len is 0")`（文案对齐同文件 `GetAppInfosByPage`），并在 `app_cursor_page_dao_test.go` 补对应校验用例。

规则：通用代码质量检查 > 入参校验缺失（与同文件既有实现不一致）

忽略：否

```go
if len(types) <= 0 {
	return nil, 0, admin.ErrInvalidArgument.Msg("types len is 0")
}
```

1. [建议] SQL18 app_dao_impl.go:1189、app_members_dao_impl.go:630 **两条新增游标 SQL 的索引未覆盖「等值 + id 范围 + ORDER BY id」形态，会 filesort 且回表**。`kim_app` 现有 `KEY comp_id(comp_id)`、`KEY idx_type_status_id(type,status,id)`，缺 `comp_id` 等值前缀；`kim_comp_app_members` 现有 `idx_comp_id_department_id`、`idx_comp_id_user_id`，但 WHERE 是 `(department_id=0 AND user_id=0) OR (department_id=0 AND user_id=?) OR (department_id IN … AND user_id=0)` 的 OR 组合。两表均可正常走索引（不判 SQL18 违规），建议按下列 DDL 补联合索引以避免 order by id 排序与回表。

状态：**仅报告，未落地代码（本次决策）** —— 仓库内不存在 `*.sql` 文件，也没有迁移脚本约定，DDL 无法随代码合入；本条保留 DDL 文本，需由 DBA 在变更单中执行。索引未最优（两表仍可走索引）故不计必须项。

规则：数据库与 SQL > SQL18 WHERE/JOIN 列索引缺失（本次为索引未最优，故降级为建议）

忽略：否

```sql
ALTER TABLE kim_app ADD KEY idx_comp_type_status_id (comp_id, type, status, id);
ALTER TABLE kim_comp_app_members ADD KEY idx_comp_dept_user_status_id (comp_id, department_id, user_id, status, id);
```

1. [建议] 通用 comp_isv_app_visibility_dao_test.go:504 **单测用 **`ShouldEqual`** 直接比较 error 值**，错误比较应使用 `ShouldBeError`/`ShouldResemble`；本次新增的 `app_cursor_page_dao_test.go` 已采用 `So(err, ShouldBeError, exceptErr)`，两处写法不一致，错误被包装时会误判。（承接 cr_1 #16）

状态：**已修复（本次）** —— 本分支新增的该处断言改为 `So(err, ShouldBeError, stubErr)`；同文件另有 5 处同类写法（319/339/401/427/453 行）为 master 既有、本次未改（不属本分支引入）。

规则：通用代码质量检查 > 单测断言规范

忽略：否

```go
_, err := compIsvAppVisibilityDao.GetUserVisibleIsvAppIdsWithCursor(ctx, 10001, 1001, nil, 0, 10)
So(err, ShouldEqual, stubErr)
```

1. [建议] 通用 app_members_dao_impl.go:620 `count <= 0`** 或 **`id < 0`** 时静默返回 **`(nil, -1, nil)`，调用方无法区分「参数非法」与「游标已耗尽」；本批次其它新增游标 DAO（`GetAppInfosByCursorPage`、`GetUserVisibleIsvAppIdsWithCursor`、`GetIsvAppMembersByRoleAndUserWithCursor`）在同类场景均返回 `ErrInvalidArgument`，语义不统一。（承接 cr_1 #17）

状态：**已修复（本次）** —— 两处静默返回改为 `admin.ErrInvalidArgument.Msg("count <= 0")` / `Msg("id < 0")`，与同批新增游标 DAO 语义统一；同步更新 `app_members_cursor_page_test.go` 的期望值（原断言即固化了静默行为）。**行为变更**：非法入参由「静默空页」改为显式错误。

规则：通用代码质量检查 > 参数非法静默返回（与同批新增 DAO 语义不一致）

忽略：否

```go
if count <= 0 {
	return nil, -1, nil
}
if id < 0 {
	return nil, -1, nil
}
```

1. [建议] 通用 app.go:416 **灰度开关降级时客户端无法感知**。`DisableGetUserAuthChatAppsCursorPage=true`（或降级）时静默走 offset 分支，响应 `NextOffset` 为 offset 语义、`NextPageToken` 恒为空，而 `HasNext` 仍可能为 `true`；只读 `next_page_token` 判断结束的客户端（`woa-im-logic` 已把 `NextPageToken` 透出到 xapi）会把「开关关闭」误判为「已到末页」而静默截断列表。建议降级时返回显式错误码/字段，或在 `woa-im-api` 侧按 token 缺失回退到 `next_seq` 语义。

状态：**已按建议调整（本次，取「保留降级 + 补可辨识信号」方案）** —— 降级分支新增 `log.WarnCtx(..., "cursor page disabled, fallback to offset")`，并在代码注释中固化契约「`next_page_token` 为空时以 `next_seq`/`next_offset` 为准，不可据 token 为空判定末页」；未改为返回错误码（避免影响存量客户端与灰度回滚）。

规则：HTTP 与服务间调用 > 降级链路缺少可辨识信号（客户端可能误判分页结束）

忽略：否

```go
if !conf.IsGetUserAuthChatAppsCursorPageDisabled(ctx) && req.PaginationMode == appV3.PaginationMode_PAGINATION_MODE_CURSOR {
	appInfos, nextOffset, hasNext, nextPageToken, err = s.logic.GetUserAuthChatAppsV2(...)
} else {
	appInfos, nextOffset, hasNext, err = s.logic.GetUserAuthChatApps(...) // nextPageToken 保持空
}
```

1. [建议] 通用 app.go:423 **错误日志文案未标识实际走了哪条链路**。新增游标分支后日志仍打印 `GetUserAuthChatApps`，且无 `mode` 标识，线上无法判断 V1/V2 哪条出错。建议补充分支标识（如 `mode=cursor/offset`）。（承接 cr_1 #18）

状态：**已修复（本次）** —— 错误日志增加 `mode=%s`（取值 `cursor` / `offset` / `offset(disabled)`），可据日志区分 V1/V2 链路。

规则：通用代码质量检查 > 日志与实现一致

忽略：否

```go
log.ErrorCtx(ctx, "[GetUserAuthChatAppsV3] GetUserAuthChatApps, compId=%v, userId=%v, offset=%v, count=%v, pageTokenLen=%d, appTypes=%v, err=%v",
```

1. [建议] 通用 app_model.go:3628 **分页 token 使用标准 base64（含 **`+`** / **`/`**），且长度无上限**（同一编码也用于 `DeCodeCursor:3601` 的解码），存在两处跨服务契约风险：① `woa-im-api` 以 `form:"page_token"`（`V2GetChatRobotsRequest`）接收回传 token，表单/query 解码会把 `+` 还原为空格，`base64.StdEncoding.DecodeString` 随即失败并返回 400；② idl 对 `page_token` 有 `binding:"omitempty,max=1024"` 约束，而 token 长度随 OP 原始 token 线性增长（`{"official_app":…,"op_token":"…","op_skip":…}` 的 base64，未做长度校验）。建议改用 `base64.URLEncoding`（或 RawURLEncoding），并校验/限制 token 长度。

状态：**已修复（本次）** —— 编码改用 `base64.URLEncoding`（不含 `+` `/`，form/query 安全）；解码先按 URL-safe 再回退 `StdEncoding`，兼容滚动发布期间在途的旧 token；新增 4096 字节长度上限，超限返回 `ErrInvalidArgument`。新增 `TestEnCodeCursorIsFormSafe`、`TestDeCodeCursorAcceptsStdEncodingToken`、`TestDeCodeCursorRejectsTooLongToken` 三个单测。

规则：通用代码质量检查 > 传输编码不安全字符 / 入参长度未校验

忽略：否

```go
b, err := base64.StdEncoding.DecodeString(encode) // '+' '/' 在 form/query 中不安全
return base64.StdEncoding.EncodeToString(b)
```

1. [建议] L1 app_model.go:3624 `EnCodeCursor`** 在 **`json.Marshal`** 失败时静默返回空串**，而空串同时表示「全部游标耗尽」这一正常语义，调用方会把编码失败当成翻页结束而静默截断数据。建议改为返回 `(string, error)`，或加注释说明该结构体字段均为 int64/string、不可能 marshal 失败。（承接 cr_1 #19）

状态：**已按建议调整（本次，取「加注释」方案）** —— 保留 `(string)` 签名（三处调用点均按「空串=耗尽」消费，改签名会放大改动面），加注释说明字段均为 int64/string、`json.Marshal` 不会失败，并警示若将来引入不可序列化字段必须同步改签名为 `(string, error)`。行为不变。

规则：错误处理与日志原则 > L1 对 err 未处理即继续执行

忽略：否

```go
b, err := json.Marshal(cursor)
if err != nil {
	return ""
}
```

1. [建议] 通用 service.go:12360 `resp == nil || len(resp.Items) == 0`** 直接当「已耗尽」返回，可能静默丢页**。对「上游返回空页但仍有 `NextPageToken`」的合法分页形态会提前结束并丢掉后续数据；master 的并行实现曾显式把 `resp == nil` 当错误处理。建议 `resp == nil` 记录日志并返回错误，空页时按 `NextPageToken` 决定是否继续。（承接 cr_1 #22）

状态：**已修复（本次）** —— `resp == nil` 改为记录 Warn 并返回错误（与 master 并行实现一致，不再静默当耗尽）；空页仅在 `NextPageToken` 为空或未推进时视为耗尽，给出新 token 则继续翻页。**行为变更**：上游 `(nil, nil)` 由「静默耗尽」改为显式错误。

规则：通用代码质量检查 > 返回值未校验/静默丢弃数据

忽略：否

```go
if resp == nil || len(resp.Items) == 0 {
	// 无更多数据：耗尽
	return cands, -1, "", nil
}
```

1. [建议] 通用 service.go:12404 **残留注释掉的死代码，且引用的是已被删除的函数**。`listUserVisibleAppIdsFromOpenplatformWithLoopCount` 在本分支已不存在（cr_1 #20/#21 指向的 `loopCount`/`maxPages` 旧实现已随重构删除），但这段注释块仍保留引用，会误导后续维护。建议直接删除。（承接 cr_1 #20，形态变化）

状态：**已修复（本次）** —— 删除引用已删函数 `listUserVisibleAppIdsFromOpenplatformWithLoopCount` 的注释块。

规则：通用代码质量检查 > 死代码

忽略：否

```go
// func (s *Service) listUserVisibleAppIdsFromOpenplatform(ctx context.Context, compID, userID int64, appTypes []udmOpenplatformModel.AppMode) ([]string, error) {
// 	data, _, err := s.listUserVisibleAppIdsFromOpenplatformWithLoopCount(ctx, compID, userID, appTypes, -1, "")
```

1. [建议] 通用 service.go:12443 **注释声称放宽了截断，实际仍为 2000**。注释写「放宽旧逻辑 maxCount=2000 的截断」，但常量值仍是 `2000`（与旧逻辑一致），且该上限会静默丢弃第 2000 条之后的应用。建议修正注释，或把上限提为可配置项并明确超限行为。（承接 cr_1 #23）

状态：**已修复（本次，取「修正注释」方案）** —— 注释改为「与旧逻辑 maxCount=2000 保持一致：该源按全量列表下标推进游标，超上限的尾部应用在本次请求内不可见」，不再声称放宽截断；未改为可配置项（改配置会牵动游标下标语义）。

规则：通用代码质量检查 > 注释与实现不一致

忽略：否

```go
// 协作源全量拉取上限：放宽旧逻辑 maxCount=2000 的截断
const appIDsFetchAllCount int64 = 2000
```

1. [建议] 通用 service.go:12450 **注释声称 ISV 协作源「已排除官方」，实现未排除**。函数头注释（12435）与变量注释（12450）均写「自建/ISV 的 member 列表可能混入官方应用，按 app.type=RobotWOA 排除」，但自建源调用了 `excludeRobotWOAAppKeys`（12537），ISV 源只做了 `dedupSortAppKeys(isvAppIds)`（12579）。建议二选一：补上 `excludeRobotWOAAppKeys`，或修正注释以反映实际语义。

状态：**已修复（本次，取「修正注释」方案）** —— 注释改为「自建源取自成员表，可能混入官方应用，按 `type=RobotWOA` 排除；ISV 源取自 ISV 可见性表（`comp_isv_app_visibility`），只会返回 ISV 应用，无需排除」。经复核 `GetIsvAppIdsByUserId` 读取的 DAO 仅返回 ISV 可见性表记录，故 `dedupSortAppKeys(isvAppIds)` 保持不变。

规则：通用代码质量检查 > 注释与实现不一致

忽略：否

```go
companyAppAll, err = s.excludeRobotWOAAppKeys(ctx, dedupSortAppKeys(appIds)) // 自建：已排除官方
isvAppAll = dedupSortAppKeys(isvAppIds)                                      // ISV：未排除官方
```

1. [建议] 通用 service.go:12541 **协作侧游标是「每次重新加载全量列表后的下标」，跨请求不稳定**。`dedupSortAppKeys` 的结果依赖当次成员/可见性数据，两次分页请求之间若成员配置或应用类型变化，`CompanyAppCursor` / `IsvAppCursor` 指向的元素会漂移，导致跨页重复或遗漏（越界时才兜底视为耗尽）。建议改用稳定位点（AK 或成员表主键 id）作游标，或在文档中明确该一致性边界。（承接 cr_1 #24）

状态：**已按建议调整（本次，取「文档明确边界」方案）** —— 在 `appendIndexCursorCandidates` 注释中明确「游标为当次全量列表下标、跨请求配置变化会漂移」的一致性边界与稳定位点（AK/成员表主键）改造方向；改为稳定游标属跨端契约变更，需单独立项，本次未改。

规则：通用代码质量检查 > 分页游标稳定性

忽略：否

```go
start := int(next.CompanyAppCursor)
if start >= len(companyAppAll) {
	next.CompanyAppCursor = -1
```

1. [建议] 通用 service.go:1385 `shouldUseAppConfigCache`** 在高频路径打印 Info 日志**。该函数在 `getCfgValsByAppIDs` 的每个批次（50 个 appID，Phase B 内还有 3 路并发）都会调用，新游标链路下单请求会刷出数十条同义 Info；且 `contexts.ShouldSkipCacheForCommonCache` 内部已有同类 Debug 输出，属重复日志。建议降级为 `log.DebugCtx` 或只在入口打一次。（承接 cr_1 #25）

状态：**已修复（本次）** —— 降级为 `log.DebugCtx` 并注明原因（批次循环内高频命中，`contexts` 内部已有同类 Debug 输出）。

规则：通用代码质量检查 > 日志级别与重复日志

忽略：否

```go
log.InfoCtx(ctx, "[shouldUseAppConfigCache] skip cache by ctx flag")
```

1. [建议] GO8 service.go:2453 **整簇 ISV/自建游标分页方法全仓库无调用方，属死代码**。`GetAppIdsByUserIdCursorPage`(2453)、`GetIsvAppIdsByUserIdCursorPage`(2568)、`GetIsvTestAppIdsByUserIdCursorPage`(2655)、`GetIsvAppIdsByUserIdWithTestCursorPage`(2752) 中，后两者仅被 2752 调用，而 2752 与 2453 无任何入口（游标链路 Phase A 实际走的是 `AppService.GetUserAppIDsFromOpenPlatformByCursorPage`，ISV 源仍调用旧的 `GetIsvAppIdsByUserId`）；对应的 DAO 方法 `GetAppIdsByUserIdCursorPage` / `GetUserVisibleIsvAppIdsWithCursor` / `GetIsvAppMembersByRoleAndUserWithCursor`（及 `service.go:2593` 与 `service.go:2680` 两处重复的 `type midRow struct` 定义）也仅服务于这段死代码。建议补上调用方与集成路径，或整簇删除（含新增单测）。（承接 cr_1 #26）

状态：**保留并归档（本次决策）** —— 按评审确认保留该簇游标实现（含 DAO 与两处重复的 `midRow`）作为后续接入的预留能力，不删除；本条转为技术债登记，接入调用方或整体清理需单独立项。

规则：复用与设计模式 > GO8 未先查现有方案（死代码）

忽略：否

```go
func (s *Service) GetAppIdsByUserIdCursorPage(c context.Context, compId, userId, id, count int64, departmentIds ...int64) ([]app_mod.AppIdCursorRow, int64, error) {
```

1. [建议] 通用 service_expand_userauthchatapps.go:31 `GetUserAuthChatAppsV2`** 的 **`offset`** 参数全程未被读取**，仅做 `if offset < 0 { offset = 0 }` 归一化后即弃用（调用点 `internal/grpc/app.go:417` 传 `req.Offset`），属死代码且易误导为仍走 offset 分页。建议删除该归一化，或注释说明「仅为签名兼容」。（承接 cr_1 #27）

状态：**已修复（本次）** —— 删除 `offset` 归一化，改为注释说明「仅为签名兼容：游标模式下位点由 `page_token` 表达，响应 `nextOffset` 恒为 -1，`offset` 不参与分页」。

规则：通用代码质量检查 > 死代码/未使用参数

忽略：否

```go
if offset < 0 {
	offset = 0
}
```

1. [建议] GS13 service_expand_userauthchatapps.go:81 `make`** 容量直接取客户端可控的 **`count`**，无上限校验**。`GetUserAuthChatAppsV2` 只把 `count <= 0` 兜底为 50，`req.Count` 由调用方传入（`woa-im-api` 侧有 `ChatRobotMaxCount=100` 兜底，但 admin gRPC 无此限制）；超大 `count` 会导致巨量预分配（OOM 或 `makeslice: cap out of range` panic）。建议增加合理上限（截断或返回参数错误），预分配改用 `min(count, 上限)`。（承接 cr_1 #28）

状态：**已修复（本次）** —— 新增上限：`count > maxAuthChatAppsCount(1000)` 直接返回 `ErrInvalidArgument("count too large")`；预分配改为 `make([]*app_mod.AppRobot, 0, min(count, authChatAppsPreallocCount(200)))`。**行为变更**：超大 `count` 由「照单预分配」改为显式拒绝。

规则：Go 安全编码 > GS13 new/make 大小未校验（非负、容量、上限）

忽略：否

```go
res := make([]*app_mod.AppRobot, 0, count)
```

1. [建议] 通用 service_expand_userauthchatapps.go:83 `maxRounds = 100`** 保险丝过大，最坏情况的请求耗时/资源不可控**。`appTypes` 由客户端指定，若传入匹配不到任何应用的 `robot_types`，Phase B 每轮全拒；DB 源耗尽后每轮仍会向 OP 取 1 页，最坏情况单请求可发起约 100 次 `ListVisibleApps` 分页调用 + 100 轮 DB 过采。建议降低轮数、改为「累计处理量上限」，并在超限时返回明确的错误/`hasNext` 语义。（承接 cr_1 #29）

状态：**已修复（本次）** —— `maxRounds` 100 → 包级常量 `maxCursorPageRounds = 20`（每轮最多 1 次协作侧过采 + 1 次 OP 取页，单请求外部调用次数有上界）；触发上限时游标不回退、`hasNext=true` 并打 `WarnCtx` 日志，客户端按 token 继续翻页即可，不丢数据。未采用「累计处理量上限」写法（轮数上界已等价约束调用量）。

规则：通用代码质量检查 > 循环保险丝过大（资源放大）

忽略：否

```go
// maxRounds 仅作保险丝，防止过滤全拒时死循环；非业务翻页上限
const maxRounds = 100
```

1. [建议] R2 service_expand_userauthchatapps.go:223 **Phase B 的批量遍历流程与同文件既有实现重复**。`filterUserAuthChatAppCandidates` 重新实现了「按 50 小批量调用 `getUserAuthChatApps`、累计够了提前终止」，与 `pagingFetchUserAuthChatApps`（同文件 `const forCount = 50`）结构相同、仅终止条件不同，批量大小 50 亦重复定义两处。建议抽取公共批量遍历函数并把批量大小提为包级常量。（承接 cr_1 #30）

状态：**已修复（本次）** —— 抽出 `forEachAppKeyBatch`（按包级 `filterBatchSize` 串行批量调用 `getUserAuthChatApps` + 提前终止回调）供 `pagingFetchUserAuthChatApps` 复用，批边界统一由 `nextBatchEnd` 计算，删除重复的 `const forCount = 50`；Phase B 因需 3 路并发窗口，保留其并发编排但共用同一批量口径与切分函数。行为等价：逐批输入与终止条件不变，顺带消除旧实现末尾对空批的一次多余调用。

规则：复用与设计模式 > R2 多处相同流程仅细节不同

忽略：否

```go
const (
	filterBatchSize  = 50
	filterConcurrent = 3
)
```

1. [建议] 通用 chat_robot.go:197 (woa-im-logic) `PaginationMode`** 在领域模型中用 **`int32`** 承载枚举语义，类型安全被削弱**。同批改动在 4 处做了 `int32` ↔ 枚举互转（`app/model/chat_robot.go:197`、`domain/chat/model/chat_robot.go:317`、`domain/support/model/app.go:200`、`endpoint/grpc/model/conv/chat_robot.go:293`、`infra/bridge/app/model/conv/app.go:104`），注释以「0: offset 1: 游标」代替类型约束，后续新增模式需靠人工同步。建议在 support/domain 层定义只读的枚举类型（或复用 `appv3.PaginationMode`）而不是裸 `int32`，避免非法取值静默透传到 admin。

状态：**已修复（本次）** —— 在 woa-im-logic `domain/support/model/app.go` 定义 `type PaginationMode int32` + `PaginationModeOffset/PaginationModeCursor` + `IsValid()`，app/domain 两层模型字段改用该枚举，conv 处改为显式转换（`supportModel.PaginationMode(request.GetPaginationMode())`）；`GetUnAddedAppRobots` 对非法取值返回 `ErrInvalidArgument`。**行为变更**：非法 `pagination_mode` 不再静默按 offset 分页。

规则：通用代码质量检查 > 枚举以裸整型透传（类型安全弱化）

忽略：否

```go
PaginationMode   int32  // 分页模式 0: offset 1: 游标
PageToken        string // 游标分页token
```

#### [必须]（修复复核补充提报）

> 编号接续第 30 项，以免重排既有条目编号与其交叉引用（如「第 17、30 项」）。两项均为**修复复核阶段新发现**：按与本次其余 GO4 项一致的「函数总行数（含注释与空行）」口径判定。

1. [必须] GO4 service.go:12325 `listUserVisibleAppIdsFromOpenplatformWithOffset`** 共 78 行，超过 60 行上限（修复复核补充提报）**。该函数为本分支新增（master 无此函数），内含 OP 分页循环 + 游标跳过 + 候选组装。前次提报时依「扣除注释/空行后约 66 行、属边界」的口径未提报（见备注 2），与其余 GO4 项按总行数的口径不一致。建议拆出「取一页」与「组候选」两段。

规则：Go 代码风格与命名 > GO4 单函数 >60 行

状态：**已修复（本次）** —— 现 56 行；拆出 `fetchVisibleAppsPage`(14) / `appendVisibleAppCandidates`(20)，所有提前返回（空页耗尽、整页已被消费、`NextPageToken==""` 耗尽、取满 `pageSize` 停、防御兜底）逐条保留。

忽略：否

```go
func (s *Service) listUserVisibleAppIdsFromOpenplatformWithOffset(ctx context.Context, compID, userID int64,
```

1. [必须] GO4 app_cursor_page_dao_test.go:36 **新增测试文件中的 **`TestGetAppInfosByCursorPage`** 共 64 行，超过 60 行上限（修复复核补充提报）**。该函数混装 4 组断言（参数校验、id 游标翻页、负数游标、查询错误透传）。按与第 31 项同一口径应计入必须项。

规则：Go 代码风格与命名 > GO4 单函数 >60 行

状态：**已修复（本次）** —— 拆为 `TestGetAppInfosByCursorPage`（56 行：参数校验 + 翻页）+ `TestGetAppInfosByCursorPageQueryError`（12 行），保持原 Convey 执行顺序；`testsuite.Run` 为反射发现，新方法无需注册，已用负向对照（临时注入必失败断言）确认新方法确实被执行。

忽略：否

```go
func (s *appSuite) TestGetAppInfosByCursorPage() {
```

### 总结

| **级别**  | **数量**                                                        |
| ------- | ------------------------------------------------------------- |
| 必须修复    | 8 项（第 1-6、31、32 项，均已修复）                                       |
| 建议优化    | 24 项（本次全部处理：已解决 19 项、按建议择一方案调整 3 项、保留归档 1 项、待 DBA 执行 DDL 1 项） |
| 已忽略（前次） | 0 项                                                           |

### 备注

1. **前次问题已修复（本次核查确认，不再提报）**
    - cr_1 #1 IDL 缺字段导致的编译失败：`vendor/ksogit.kingsoft.net/chat/idl-go/api/app/v3/app.pb.go` 已含 `PaginationMode_PAGINATION_MODE_CURSOR:150`、`GetPageToken():2458`、`NextPageToken:2481`，`go.mod` 三仓库 idl/idl-go 版本一致（`idl v1.2.91-…f54934112a32`、`idl-go v0.0.0-…0d59c439f6b0`），已由 `go build` 验证。
    - cr_1 #2 非法 `page_token` 返回 5xx：`cursorPage` 解码失败已改为 `admin.ErrInvalidArgument.Msg("invalid page_token")`，`DeCodeCursor` 亦返回 `libErr.ErrInvalidArgument`。
    - cr_1 #3 GS16 负游标越界：`DeCodeCursor`（`app_model.go:3609`）已逐字段校验 `< -1` 并拒绝，新增 `TestDeCodeCursorInvalidIsInvalidArgument` 覆盖 6 种非法 token。
    - cr_1 #9 vendor 删除 334 个文件：本分支 `vendor/` 仅 `modules.txt` 变更（`M: 1`），无删除。
    - cr_1 #21 `maxPages` 硬编码 50：旧实现已删除，新函数统一用 `opSize`。
    - cr_1 #14 `app_dao_impl.go:1178` `Id<0` 取绝对值：经 `DeCodeCursor` 校验后，该分支仅剩不可达的防御代码，重复返回数据的风险已消除，本次未提报。
2. **GO4 边界口径（本次已统一）**：前次 CR 对 `listUserVisibleAppIdsFromOpenplatformWithOffset`（`service.go:12325`）共 78 行（含注释与空行）、扣除注释/空行后有效约 66 行，以「属边界」为由未提报（master 无此函数，为本分支新增）。该口径与本次其余 GO4 项（按函数总行数判定）不一致，故本次修复复核按统一口径补报为第 31 项（并顺带按同一口径补报测试函数为第 32 项），两项均已整改；后续 GO4 判定一律以「函数总行数（含注释与空行）> 60」为准。
3. **GC5（闭包捕获循环变量）**：`go.mod` 为 `go 1.25.7`，`for gi := 0; …` 循环变量为 per-iteration 语义；`gs`/`ge` 在循环体内声明，`batchResults[gi]` 各写不同下标并由 `g.Wait()` 建立 happens-before，不构成数据竞争。
4. `parallel.New`** 忽略第二个返回值**：返回的是派生 `ctx`（非 error），callable 内部由库注入 `p.ctx`，与仓库既有用法（含 `parallel` 单测）一致，不提报。
5. **S1（循环内调远程）**：官方游标循环、OP 分页循环与 Phase B 的 50 条批量循环均属分页/批量语义，符合 S1 的「非分页」豁免，不提报。
6. **GS25（**`.Msg()`** 多语言）**：仓库内无 `multilang` 包，`.Msg("...")` 字面量为既有惯例（数千处），延续前次口径不提报；新增 `.Msg()` 均为内部参数校验文案。
7. **LOG7 / LOG2**：新增 `klog.DebugCtx` 打印候选与配置大对象，按 LOG7 对 Debug 级别的豁免不提报；新增 DAO 均未打日志，符合 LOG2。
8. **SQL 注入面**：4 条新增 SQL 拼接值全为内部整型 / 整型切片（`util.JoinInts`、`util.Join` 作用于 `[]int`/`[]int64`/无 `String()` 的枚举），无外部字符串入 SQL，未发现注入面；均无 `SELECT *` 且带 `ORDER BY` + `LIMIT`（SQL1/SQL3/SQL16 通过）。
9. **woa-im-logic 的 gofmt**：`internal/imlogic/app/model/chat_robot.go` 未通过 gofmt（`DeleteChatRobotsResult` 对齐），但 `git show master:…` 同文件同样未格式化，属 master 既有问题，非本分支引入，不提报。
10. `woa-im-api`** 侧未见阻塞级问题**：仅 `model.PaginationMode` 别名与 2 个枚举常量的透传（`PaginationMode_PAGINATION_MODE_UNSPECIFIED` 目前未被引用，属对齐 pb 常量集的完整性保留），`V2GetChatRobotsRequest.PageToken` 已由 idl 的 `binding:"omitempty,max=1024"` 校验；相关风险已并入第 17、30 项。
11. **本次修复复核（必须 1-6 + 补充 31、32）**
    - 性质：全部为**原文搬移式**拆分，未改变判定顺序、游标写回时机与提前返回条件 —— Phase A 的 `opCount` 仍传页大小而非 `need`；`excludeRobotWOAAppKeys` 与 `dedupSortAppKeys` 的调用次序不变；`testMids` 仍由 set 遍历得出（保持原 map 迭代序）；`appMode` 为空时 `OPSkip=-1` 仍在调源之前标记；OP 分页的 5 条提前返回逐条保留。
    - 结果（修前 → 修后）：第 2 项 `cursorPage` 106→36；第 3 项 `filterUserAuthChatAppCandidates` 105→55；第 4 项 `GetUserAppIDsFromOpenPlatformByCursorPage` 185→44；第 5 项 `GetIsvAppIdsByUserIdCursorPage` 84→54；第 6 项 `GetIsvTestAppIdsByUserIdCursorPage` 93→56；第 31 项 `listUserVisibleAppIdsFromOpenplatformWithOffset` 78→56；第 32 项 `TestGetAppInfosByCursorPage` 64→56（+12）。新增 helper 全部 ≤ 50 行，`gofmt -l` 干净。
    - 复用：按第 4 项建议把「自建 / ISV」共用的下标游标骨架抽为 `appendIndexCursorCandidates`；按第 29 项方向把 `filterBatchSize`/`filterConcurrent` 提为包级常量。
    - 验证：`go build ./internal/... ./cmd/...` EXIT=0；`go test -vet=off ./internal/service/ -run 'TestApplyUserAuthChatAppCursorCut|TestDecodeCursorPageToken|TestBuildAuthChatAppTypeSet'` 7/7 PASS；`go test -vet=off ./internal/dao/app/ -run '^TestApp$'` ok（含负向对照）；`internal/service/app`、`internal/service/member`、`internal/dao/{app,member}` 测试包编译通过。上述路径中 member 的 ISV 游标链为死代码（见第 25 项），故只能以「构建 + 测试包编译 + 逐段比对」验证等价性。
    - 后续处理：本条「建议项 24 项本次暂不修改、仅归档」的结论已被备注 12 取代 —— 应评审要求，第 7-30 项建议已全部处理（含第 7 项所述 `internal/service/app/service.go:12316` 行尾空白，已一并 `gofmt -w`）。
    - 说明：工作区中 `internal/conf/conf.go:405` 注释由「默认 2000」改为「默认 500」的改动**非本次修复产生**（本次修复只触碰 `service_expand_userauthchatapps.go`、`app/service.go`、`member/service.go`、`dao/app/app_cursor_page_dao_test.go`）；按当前工作区状态，建议第 8 项已因此解决，但该改动截至复核时未提交，合入前请确认是否纳入本分支。
12. **本次建议项整改（第 7-30 项，全部处理）**
    - 处理口径：逐项落地。其中 3 项按「择一方案」处理 —— 第 15 项保留灰度降级、补 Warn 日志并在注释中固化「`next_page_token` 为空时以 `next_seq`/`next_offset` 为准」的契约（不改为错误码，避免影响存量客户端与回滚）；第 18 项保留 `EnCodeCursor` 的 `(string)` 签名、加注释说明 marshal 不会失败并警示后续改签名；第 23 项保留下标游标实现、在 `appendIndexCursorCandidates` 注释中明确一致性边界与稳定位点改造方向。第 25 项按评审决策**保留归档不删除**（含 DAO 与两处重复 `midRow`）。第 12 项 DDL 因仓库无 `*.sql`/迁移约定**只保留在报告中，需由 DBA 执行**。第 9 项按使用方要求改造：删除仅有单一调用点的 `GetApiPageSize`，新建专用函数 `GetVisibleAppsPageSize(ctx, defaultSize)`（默认值即调用点写死的 50，不读取 `default_limit`，保留 `case_limit` 覆盖），`GetFilterVisibleAppsBatchSize` 保持原实现、本次零改动。
    - 行为变更（均已在对应条目 `状态` 行标注）：① 第 14 项 DAO 非法入参、第 19 项上游 `(nil, nil)` 由「静默空页/静默耗尽」改为显式错误；② 第 27 项超大 `count`（>1000）与第 30 项非法 `pagination_mode` 由「照单处理」改为显式拒绝。（第 9 项属等价替换：原 `GetApiPageSize` 本就返回入参 `defaultSize`，删旧建新不改变取值行为，仅不再受 `default_limit` 影响 —— 而该影响在改造前也不存在。）
    - 复用/去重：第 29 项抽出 `forEachAppKeyBatch`（串行批量遍历 + 提前终止回调）与 `nextBatchEnd`，`pagingFetchUserAuthChatApps` 改为复用并删除重复的 `const forCount = 50`（该函数 74→53 行），Phase B 保留 3 路并发编排但共用同一 `filterBatchSize` 口径。第 9 项按使用方要求未做「复用同族函数」改造，而是用专用函数替代通用函数。
    - 跨仓库：第 30 项在 woa-im-logic `domain/support/model/app.go` 定义 `PaginationMode` 枚举（`PaginationModeOffset`/`PaginationModeCursor` + `IsValid()`），app/domain 两层模型字段改为持有该枚举，endpoint grpc conv 与 infra bridge conv 在边界显式转换，`GetUnAddedAppRobots` 拒绝非法取值；im-api 未改动（其 `PaginationMode` 是 idl-go pb 的类型别名，且 go.mod 无本地 replace 指向 im-logic，已用 `go build ./...` 验证不受影响）。
    - 验证：admin `go build ./internal/... ./cmd/...` EXIT=0，`gofmt -l`（17 个改动文件）干净；`go test -vet=off` 通过：`./internal/model/app/`（含新增 `TestEnCodeCursorIsFormSafe`、`TestDeCodeCursorAcceptsStdEncodingToken`、`TestDeCodeCursorRejectsTooLongToken`）、`./internal/service/ -run 'Cursor'`、`./internal/conf/`、`./internal/dao/member/ -run TestAppMembersDaoImpl_GetAppIdsByUserIdCursorPage`、`./internal/dao/app/`（整包 136s）；woa-im-logic `go build ./...` EXIT=0 且 `gofmt -l` 干净；woa-im-api `go build ./...` EXIT=0。第 9 项另单独核对：`GetApiPageSize` 全仓库无残留引用，`git diff HEAD -- internal/conf/conf.go` 仅含「删除旧函数 + 新增 `GetVisibleAppsPageSize` + 常量注释」三处（`GetFilterVisibleAppsBatchSize` 零改动）。
    - 未纳入：第 12 项 DDL（待 DBA）、第 25 项删除与第 23 项稳定游标重构（均需单独立项）、第 13 项同文件另有 5 处同类断言（319/339/401/427/453 行，master 既有、非本分支引入）、第 7 项的 CI gofmt 卡点（流程改造）。第 32 项测试函数在本次补齐校验用例后为 58 行（≤60）。
    - 说明：本次仅修改源码与单测，未提交任何 commit；`internal/conf/conf.go:405` 注释改动仍非本次产生（见备注 11），本次是在其基础上追加第 9 项的函数级改动。
