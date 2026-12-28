# workbench-grade-restore_2433457_cr_1

## CR 审查报告

**审查范围**：`feat_workbench_grade_restore` vs `master` 三点 diff，共 16 个文件（+1919 / -64），已排除 `vendor/`

**审查模式**：增量审查（`git diff master...HEAD`）；subagent 分片并行 + 主 agent 全量复核

**涉及规则**：Go 编码（GO、GS、GC、S1、SEC、R）、错误处理与日志（L、E、G、LOG）、HTTP 接口（H、HTTP）、通用代码质量

### 问题列表

#### [必须]

1. [必须] SEC1 client_workbench_route.go:84 **审批路由移出 **`workbenchEditor`** 分组后，仅剩数据域校验，缺少「审批人身份」校验，任意命中数据域的管理员都能审批**。`workbenchV1` 只挂 `forwardAuthMiddleware`，新中间件 `authWorkbenchApplicationAuditor` 只做 `EnsureCanAuditWorkbenchApplication`；而 domain 层 `AuditCustomWorkbenchReleaseApplication`（6888-6947）全程未调用 `ensureUserIsWorkbenchReleaseApprover`。与之等价的 wpsplus 审批 `HandleWorkbenchApplication` 是要求审批人的，两条审批路径鉴权口径不一致。建议：在 `authWorkbenchApplicationAuditor` 或 `AuditCustomWorkbenchReleaseApplication` 中补 `ensureUserIsWorkbenchReleaseApprover`。

规则：安全规范 > SEC1 接口无鉴权（非明确豁免）

忽略：否

```go
workbenchV1.PUT("/:id/audit_application", s.authWorkbenchApplicationAuditor(), s.auditCustomWorkbenchReleaseApplication)
```

1. [必须] LOG10 custom_workbench.go:198 **新增的请求/响应 Info 日志属冗余调试残留，且把用户搜索词 **`keyword`** 以 Info 落盘**。`router.go:26` 已全局挂 `RequestLogMiddleware()` 打印出入参，domain 层 `workbench.go:838` 也已打印同样的 `compId/userId/page/count/keyword`；198-199 行与 207-209 行两段日志只是重复。建议：删除这两段日志（出入参交给 `RequestLogMiddleware`）；若要观测数据域过滤效果，改用 metrics，不要每请求打 Info，`keyword` 也不应原文落盘。

规则：错误处理与日志原则 > LOG10 一行代码一行日志 / 无效日志

忽略：否

```go
klog.InfoCtx(ctx, "[getCustomWorkbenchs] request compId=%d userId=%d page=%d count=%d keyword=%q isPrivate=%v yunDocLite=%v",
	compId, userId, args.Page, args.Count, args.Keyword, conf.IsPrivate(), conf.IsYunDocLite())
```

1. [必须] LOG3 permission.go:117 **新增中间件把 4xx 权限拒绝统一打成 Error 级别**。这两个中间件最常见的失败原因就是无权限（`ErrPermissionDenied` / `ErrWorkbenchApplicationNoPermission`，均为 4xx），却都用 `klog.ErrorCtx`（117-118 行、150-151 行），导致 4xx 与真正的 5xx 在日志级别上无法区分、误触告警。仓库内已有正确范式：`custom_workbench.go:313-318` 按 `bizErr.Code` 区分 Info/Error。建议：抽一个按 code 选级的 helper，4xx 走 `klog.InfoCtx`，仅 5xx 走 `ErrorCtx`。

规则：错误处理与日志原则 > LOG3 HTTP 层非 500 打印 / 4xx 未用 Info

忽略：否

```go
klog.ErrorCtx(ctx, "[authWorkbenchOwningDeptManage] EnsureCanOperateWorkbench, compId=%v, userId=%v, workbenchId=%v, err:%v",
	compId, userId, workbenchId, err)
```

1. [必须] GS24 permission.go:133 **三处 **`strconv.ParseInt`** 直接丢弃错误且无行尾注释，非法 **`:id`** 与「路由无该参数」无法区分**。涉及 110 行（`authWorkbenchOwningDeptManage`）、133 行与 135 行（`authWorkbenchApplicationAuditor`）；133 行的解析结果还决定是否进入 `application_id` 回退分支，非数字 id 会被误判为「无 `:id` 路由」。建议：显式接收 `parseErr`，非 nil 时直接返回 400 `ErrInvalidArgument`；若确实有意靠 `<=0` 兜底，须按 GS24 在行尾补注释说明。

规则：安全编码 > GS24 `_ =` 吞掉错误但未加行尾注释

忽略：否

```go
workbenchId, _ := strconv.ParseInt(c.Param("id"), 10, 64)
```

1. [必须] 通用 permission.go:149 **审批中间件未按 **`WorkbenchDimension`** 分流，个人工作台的审批会被 403 拦截，与 domain 层放行逻辑矛盾**。`AuditCustomWorkbenchReleaseApplication:6897` 明确「非 User 维度才做数据域校验」，`IsWorkbenchAdmin:9920` 也对 User 维度直接跳过部门路径；但中间件无条件调用 `EnsureCanAuditWorkbenchApplication`，个人工作台 `OwningDepartmentID=0` 且操作者非超管时必然返回 `ErrWorkbenchApplicationNoPermission`。建议：中间件按相同维度规则跳过校验，或把维度判断下沉到 `EnsureCanAuditWorkbenchApplication` 内部。

规则：通用代码质量 > 校验口径一致性

忽略：否

```go
if err := s.customWorkbenchService.EnsureCanAuditWorkbenchApplication(ctx, compId, userId, workbenchId); err != nil {
```

1. [必须] SEC1 wpsplus_workbench_template_route.go:30 **分级管理只覆盖了写动作与列表，读动作 **`GET /:id`**、**`GET /:id/export`** 仍未做数据域校验，可按工作台 ID 直接读取/导出其它部门的工作台内容**。本次已给 `PUT /:id`、`PUT /:id/status`、`DELETE /:id`、`PUT /:id/admins`、`POST /:id/copy` 全部挂上 `authWorkbenchOwningDeptManage`，但同组内 `GET /:id`（详情）与 `GET /:id/export`（导出正式内容）仍只有 `checkWorkbenchAdminPermissionMiddleware`（公司级权限点 + 同企业校验）。`GetCustomWorkbench(ctx, workbenchID)` / `ExportCustomWorkbench(ctx, compID, workbenchID)` 签名里没有 `userID`，domain 层根本无法做数据域收敛。结果是「列表看不到，但拿 ID 能读全量内容」，与 `feat: 读添加数据域校验` 的目标不符。建议：给这两个读接口补 `EnsureCanOperateWorkbench`（domain 方法增加 userID），或显式确认「同企业内读放开」并留痕评审记录。

规则：安全规范 > SEC1 接口无鉴权（非明确豁免）

忽略：否

```go
wpsplusWorkbenchTemplateAdmin.GET("/:id", s.getCustomWorkbench)
```

1. [必须] GO3 workbench.go:496 `canOperateWorkbenchByOwningDepartment`** 是分级管理的核心判定，整函数无注释，未说明为何 **`OwningDepartmentID == 0`** 时部门管理员不可操作、为何 **`isAll`** 直接放行**。同文件其余 `Ensure*` 方法都有注释，唯独这个被它们共同依赖的判定函数没有。建议：补注释说明判定优先级与每条分支的业务理由，尤其是「企业级（owning=0）工作台只有超管/isAll 可操作」这一安全口径。

规则：Go 代码风格与命名 > GO3 复杂逻辑无注释或只写「做什么」

忽略：否

```go
func (s *Service) canOperateWorkbenchByOwningDepartment(ctx context.Context, compID, userID int64, workbench *workbench_mod.DaoWorkbench) (bool, error) {
```

1. [必须] E2 workbench.go:588 `userID <= 0`** 时直接回退为「企业全量工作台」，数据域过滤在异常入参下被绕过（fail-open）**。本次改动的核心就是数据域裁剪，异常入参却放大可见范围；且传入的 `"invalid_user_id"`（对应形参 `listReason`）在函数体内未被使用，连可观测性也没有。建议：`userID <= 0` 返回 `admin.ErrInvalidArgument`，或返回空列表；不要静默走全量分支。

规则：错误处理与日志原则 > E2 明显绕过业务逻辑

忽略：否

```go
if userID <= 0 {
	return s.listAllCustomWorkbenchsByPage(ctx, compID, keyword, workbenchTypes, offset, count, "invalid_user_id")
}
```

1. [必须] 通用 workbench.go:597 **超管判定被放在可能失败的数据域查询之后，且未识别 **`ErrPermissionDenied`**，导致无 IAM 部门数据域的超管/权限点持有者整个列表接口报错**。`isSuperAdmin` 在 592 行已算出，却到 601 行才参与判断；597 行的 `getAdminScopeWithChildrenDepts` 在「Scope 为空 / 无 AccessDepts」时返回 `ErrPermissionDenied`，直接 `return` 使列表接口 403/500。同文件 `IsWorkbenchAdmin:9925` 对同一错误显式 `libErr.Is(...) → return false, nil` 兜底，本处是唯一漏判的调用点。建议：592 行后立刻 `if isSuperAdmin { return listAll... }` 早返回；再对 `ErrPermissionDenied` 兜底（无数据域 = 无可见工作台），不要让「无权限」变成接口错误。

规则：通用代码质量 > 逻辑分支顺序 / 错误分类处理

忽略：否

```go
userDeptIDSet, isAll, err := s.getAdminScopeWithChildrenDepts(ctx, permission, compID, userID, kcontexts.WpsSid(ctx))
if err != nil {
	return nil, 0, libErr.Wrapf(err, "getAdminScopeWithChildrenDepts failed compId=%d userId=%d", compID, userID)
}
```

1. [必须] S1 workbench.go:674 `expandDepartmentIDsWithDescendants`** 在 for 循环内逐部门串行调用 **`GetChildrenDept`**（gRPC 且内部还会分页），部门数 N 即 N 次远程调用**。该函数被 `validateOwningDepartmentIDWritable`（写路径）与 `canOperateWorkbenchByOwningDepartment`（每个鉴权请求）调用，数据域越大越慢且无缓存。建议：改为一次批量拉取部门树后本地裁剪，或对 `compId+deptId` 的 children 结果加短 TTL 缓存。

规则：场景组约定 > S1 for/range 内调 http/grpc/DB（非分页）

忽略：否

```go
children, err := s.identity.GetChildrenDept(ctx, compID, deptID)
if err != nil {
	return nil, libErr.Wrapf(err, "GetChildrenDept compId=%d deptId=%d", compID, deptID)
}
```

1. [必须] GO3 workbench.go:692 `getAdminScopeWithChildrenDepts`** 的三元返回契约（**`isAll=true`** 时 map 为 nil）无任何注释，调用方只看 map 会静默拿到空数据域**。这是本次分级管理最关键、也最容易误用的函数：超管与 `CanAccessAllDept` 两处短路都返回 `nil, true, nil`，而「无数据域」返回的是 error。建议：补注释写明「isAll 表示全部门可见，此时 set 为 nil，调用方必须先判 isAll」，并说明 `IsSuperadmin` / `CanAccessAllDept` 短路的原因。

规则：Go 代码风格与命名 > GO3 复杂逻辑无注释或只写「做什么」

忽略：否

```go
func (s *Service) getAdminScopeWithChildrenDepts(ctx context.Context, permission string, compID, userID int64, wpsSid string) (map[int64]struct{}, bool, error) {
```

1. [必须] LOG10 workbench.go:757 `approverCandidateIDSetByDepartment`** 每次调用固定打 3 条 Info 日志并携带最多 30 个 userId 样例，在列表场景被按工作台逐个调用，日志量成倍放大**。每个权限各 1 条 + 1 条 final，一次审批列表请求即可产生数十条 Info（含 userId 列表）；该函数同时是读路径过滤器，日志级别与内容都不宜为 Info。建议：合并为 1 条汇总并降为 Debug；userId 样例属可标识数据，不应在 Info 级输出。

规则：错误处理与日志原则 > LOG10 一行代码一行日志 / 无效日志

忽略：否

```go
log.InfoCtx(ctx, "[approverCandidateIDSetByDepartment] GetCompanyDeptAdmins compId=%d deptId=%d permission=%s returned=%d mergedTotal=%d sampleUserIds=%v",
	compId, departmentId, permission, len(adminIDs), len(idSet), sampleInt64IDsForLog(adminIDs, 30))
```

1. [必须] GS25 workbench.go:1339 **错误文案为硬编码英文字面量，未走多语言**。本次改动在该函数内新增了数据域判定（不在候选集内则 `break` 落到这一行），使这条消息成为「是审批人但超出数据域」的新场景返回文案，会经 PUT 审批链路回给终端用户；本分支其他新增错误均已使用 `i18n_mod.GetI18nMsgFromContext`。建议：改用 `i18n_mod.MLangWorkbenchApplicationNoPermission` 等已有 key，并为「超出数据域」补充与「非审批人」可区分的提示。

规则：安全编码 > GS25 ErrXxx.Msg() 直接传字面量字符串而非多语言文案

忽略：否

```go
return errstack.Trace(ctx, admin.ErrPermissionDenied.Msg("user is not workbench approver"))
```

1. [必须] S1 workbench.go:9397 **审批申请列表在 for 循环内对每个工作台串行调用 **`EnsureCanAuditWorkbenchApplication`** + **`ensureUserIsWorkbenchReleaseApprover`**，产生 N 倍远程调用**。单次循环内至少包含 `getWorkbenchRejectDeleted`(DB)、`CompanySuperAdminID` ×2、`GetAdminAccessScope`、`GetChildrenDept` ×N、`GetCompanyDeptAdmins` ×2，即每个工作台 6+ 次 IO；工作台多时列表 RT 与 IAM 压力线性放大。另外 `ensureUserIsWorkbenchReleaseApprover` 会经 `getWorkbenchApproverMembersWithLazyInit` 在**列表接口里写库**（惰性初始化审批人）。建议：循环外一次性取超管标识、数据域集合与工作台所属部门，改内存集合过滤；惰性初始化不要放在列表路径。

规则：场景组约定 > S1 for/range 内调 http/grpc/DB（非分页）

忽略：否

```go
for _, wbID := range validWorkbenchIDs {
	if err := s.EnsureCanAuditWorkbenchApplication(ctx, compId, userId, wbID); err != nil {
		continue
	}
```

1. [必须] L1 workbench.go:9403 **循环内把权限拒绝与系统故障一并 **`continue`** 吞掉，无日志、无向上传递**。`EnsureCanAuditWorkbenchApplication` / `ensureUserIsWorkbenchReleaseApprover` 除了业务拒绝，还可能因 `getWorkbenchRejectDeleted`、`GetAdminAccessScope` 失败返回系统错误；此时审批列表会静默变小且无任何痕迹，用户表现为「待审申请凭空消失」。建议：区分错误类型——`ErrPermissionDenied` 可继续过滤（建议 Debug 日志），其余错误必须 `log.ErrorCtx` 记录 `workbenchId` 或直接返回。

规则：错误处理与日志原则 > L1 对 err 未处理即继续执行

忽略：否

```go
if err := s.ensureUserIsWorkbenchReleaseApprover(ctx, wb, userId); err != nil {
	continue
}
```

#### [建议]

1. [建议] 通用 lang_words_gen.go:27326 **本 MR 新增了 **`card_column_elements_required`** 的 20 条多语言文案，但无对应常量、无任何代码引用，且与本需求（分级管理）无关**。全仓库 grep 该 key 只命中这份生成文件，`fixed_text_i18n.go` 中也没有对应 const。建议：确认是否误带（可能来自其它分支的生成产物）；若确实需要，请补 const 与使用点，否则剔除，避免留下孤儿文案。

规则：通用代码质量 > 无效数据 / 需求外改动

忽略：否

```go
newWordGen("zh-CN", "card_column_elements_required", "分栏中必须包含组件"),
```

1. [建议] 通用 permission.go:105 **新增的两个鉴权中间件是本次数据域鉴权的唯一收口点，但 http 包内无任何单测覆盖**（现有测试只覆盖 gather/degrade 中间件）。`authWorkbenchOwningDeptManage` 与 `authWorkbenchApplicationAuditor`（含 `id`/`application_id` 跨路由回退分支）一旦改错就直接是越权或误拒。建议：补表驱动用例——非法 id → 400、非本部门工作台 → 403、超管/本部门管理员 → 放行、`application_id` 分支补「申请不存在/跨企业」。

规则：通用代码质量 > 关键逻辑无单测

忽略：否

```go
func (s *Server) authWorkbenchOwningDeptManage() gin.HandlerFunc {
```

1. [建议] GO9 workbench.go:1 **5 个改动文件未通过 **`gofmt`**，其中 2 个是本次新写入的 UTF-8 BOM**。`gofmt -l` 命中：`domain/old_admin/workbench/workbench.go`（BOM + 601 行 `if isAll ||isSuperAdmin{`）、`domain/old_admin/workbench/workbench_approver_test.go`（BOM + import 未排序）、`endpoint/http/permission.go:14`（import 未排序）、`endpoint/http/server.go:30/55`（结构体字段与字面量未对齐）、`infra/rpc/identity_repo_impl.go:20`（`account_mod` 后为 Tab 不是空格）。建议：提交前执行 `gofmt -w` 统一处理，避免 BOM 这类无意义二进制差异进主分支。

规则：Go 代码风格与命名 > GO9 未通过 golint、go vet

忽略：否

```go
﻿package workbench
```

1. [建议] R2 workbench.go:527 `EnsureCanOperateWorkbench`** 与 **`EnsureCanAuditWorkbenchApplication`** 流程完全同构**（取工作台 → enterprise enabled → `canOperateWorkbenchByOwningDepartment` → 不同错误码），仅「是否先判超管」与拒绝错误不同。建议：抽私有模板方法，两个导出方法只传不同的拒绝错误，避免后续规则调整漏改一处。

规则：复用与设计模式 > R2 多处相同流程仅细节不同

忽略：否

```go
func (s *Service) EnsureCanOperateWorkbench(ctx context.Context, compID, userID, workbenchID int64) error {
```

1. [建议] 通用 workbench.go:546 **新增导出方法 **`EnsureCanOperateBlock`** 全仓库无调用方，属死代码**。注释写「供中间件调用」，但 `permission.go` 只用了 `EnsureCanOperateWorkbench`，组件维度验权实际未接入。建议：本 MR 内接入或删除，避免留下「看起来已覆盖组件维度」的假象。

规则：通用代码质量 > 未使用代码

忽略：否

```go
func (s *Service) EnsureCanOperateBlock(ctx context.Context, compID, userID, blockID int64) error {
```

1. [建议] 通用 workbench.go:584 **本次数据可见性的核心分支无单测**。`getCustomWorkbenchsByPageWithDepartmentVisibility` / `listAllCustomWorkbenchsByPage` 覆盖超管、isAll、部门域、`userID<=0` 四条路径，新增的 `workbench_approver_test.go` 只覆盖了 `approverCandidateIDSetByDepartment`、`getAdminScopeWithChildrenDepts`、`canOperateWorkbenchByOwningDepartment` 等，列表分支未覆盖。建议：补表驱动用例，断言是否传 `owningDepartmentIDs` 以及 `userID<=0` 的期望行为。

规则：通用代码质量 > 关键逻辑无单测

忽略：否

```go
func (s *Service) getCustomWorkbenchsByPageWithDepartmentVisibility(ctx context.Context, compID, userID int64, keyword string, offset, count int64) ([]*workbench_mod.DaoWorkbench, int64, error) {
```

1. [建议] 通用 workbench.go:624 **新增形参 **`listReason`** 在函数体内完全未使用**，两处调用仍传 `"invalid_user_id"` / `"admin_scope_all_dept"` 字面量，应是删除日志后遗留的死参数。建议：删除该形参；若要保留可观测性，改为在分支处打一条 Info 并用常量替代字符串。

规则：通用代码质量 > 未使用参数

忽略：否

```go
func (s *Service) listAllCustomWorkbenchsByPage(ctx context.Context, compID int64, keyword string, workbenchTypes []workbench_mod.WorkbenchType, offset, count int64, listReason string) ([]*workbench_mod.DaoWorkbench, int64, error) {
```

1. [建议] GS1 workbench.go:654 **IAM 返回的部门 ID 解析失败被静默 **`continue`**，无日志**。数据域会因此少一个部门，最终只表现为「无权限」，难以定位。建议：补 Warn 日志（含 `dept.ID` 与 `parseErr`）。

规则：安全编码 > GS1 err 吞没，未打日志或向上传递

忽略：否

```go
deptID, parseErr := strconv.ParseInt(strings.TrimSpace(dept.ID), 10, 64)
if parseErr != nil || deptID <= 0 {
	continue
}
```

1. [建议] GS1 workbench.go:682 **子部门 ID 解析失败同样被静默 **`continue`。与第 23 条同构，子部门被丢弃后数据域偏小，只能靠最终鉴权失败反推。建议：补 Warn 日志，或把两处解析收敛到一个带日志的 helper。

规则：安全编码 > GS1 err 吞没，未打日志或向上传递

忽略：否

```go
childID, parseErr := strconv.ParseInt(strings.TrimSpace(child.GetId()), 10, 64)
if parseErr != nil || childID <= 0 {
	continue
}
```

1. [建议] GS1 workbench.go:745 `GetCompanyDeptAdmins`** 失败仅 Warn + **`continue`**，函数仍返回「不完整但看起来正常」的候选集，且被读路径用于过滤**。`approverCandidateIDSetByDepartment` 既用于写侧校验，也被 `filterWorkbenchApproverUserIDsInAdminScope`、`formatWorkbenchApprovers`、`ListWorkbenchReleaseApproverUserIDs` 用于**过滤**：IAM 抖动时审批人会被静默过滤为空，审批通知退化为回退到创建者。建议：读路径上让错误向上返回由调用方决定降级，或额外返回「候选集不完整」标志，避免缺数据时静默产出更小的权限集合。

规则：安全编码 > GS1 err 吞没，未打日志或向上传递

忽略：否

```go
resp, getErr := s.identity.GetCompanyDeptAdmins(ctx, compId, departmentId, permission)
if getErr != nil {
	log.WarnCtx(ctx, "[approverCandidateIDSetByDepartment] GetCompanyDeptAdmins failed compId=%d deptId=%d permission=%s err=%v",
```

1. [建议] 通用 workbench.go:758 **日志取样上限 **`30`** 为魔法数字，第 767 行重复出现同一取值**。建议：抽成命名常量（如 `logSampleUserIDLimit`）或配置项，两处引用同一常量。

规则：通用代码质量 > 魔法数字/字符串

忽略：否

```go
compId, departmentId, permission, len(adminIDs), len(idSet), sampleInt64IDsForLog(adminIDs, 30))
```

1. [建议] 通用 workbench.go:12057 `ListWorkbenchReleaseApproverUserIDs`** 增加数据域过滤后，历史工作台的审批人可能被整体过滤，通知接收人会静默变成创建者**。该方法的调用方是 `endpoint/event/workbench.go:73/255`（提交申请/审批的通知接收人解析）：老数据里若配置的是「企业级权限点管理员」，而工作台所属部门已收敛到某部门，新的 `approverCandidateIDSetByDepartment` 不再包含这些公司级管理员，`approverIDs` 变空后 `ResolveWorkbenchReleaseApplicationReceivers` 回退到 creator（个人工作台即申请人自己）。建议：确认是否需要数据迁移或过渡期兼容（保留原审批人与数据域过滤结果取并集），并补一条监控。

规则：通用代码质量 > 行为变更兼容性

忽略：否

```go
ids = libutil.UniqueInt64Slice(ids)
return s.filterWorkbenchApproverUserIDsInAdminScope(ctx, workbench.CompId, workbench.OwningDepartmentID, ids)
```

### 总结

| **级别**  | **数量** |
| ------- | ------ |
| 必须修复    | 15 项   |
| 建议优化    | 12 项   |
| 已忽略（前次） | 0 项    |
