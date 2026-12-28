# workbench-approver-align_2493085_cr_1

## CR 审查报告

**审查范围**：`bugfix_workbench_grade_2` vs `master` 三点 diff，共 3 个文件（+217 / -210），已排除 `vendor/`；另含工作区**未提交**的注释改动（见建议 4）

**审查模式**：增量审查（`git diff master...HEAD`）。变更集中在单文件 3 个 hunk（创建校验、审批人候选集、删除旧候选集实现），由主 agent 串行逐条比对规则；`go test` 相关用例通过，`go vet` 仅报出 `identity_repo_impl.go:722` 的历史告警（非本次改动）

**涉及规则**：Go 编码（GO3、GS1、S1）、安全（SEC1）、通用代码质量

### 问题列表

#### [必须]

1. [必须] SEC1 workbench.go:286-296 **空 **`OwningDepartments`** 时跳过数据域校验，部门管理员可创建「自己看不见也管不了」的企业级工作台**。master（af450629 引入）对创建侧是**无条件** `normalizeOwningDepartmentID` + `validateOwningDepartmentIDWritable`；本分支改成 `len(args.OwningDepartments) > 0` 才校验。于是任何持有 `woa_work_platform.manage/customize` 权限点的账号（`GetDevPermission` 不带 range，部门级管理员同样命中）只要 POST 不带 `owning_departments`，就能落库一条 `OwningDepartmentID = 0` 的企业级工作台。而企业级工作台在后链路全部被收紧：列表按 `owning_department_id IN deptSet` 过滤且显式剔除 0（704-711）、`canOperateWorkbenchByOwningDepartment` 对 `== 0` 直接返回 false（561-566）、`authWorkbenchOwningDeptManage` 又用它做二次验权（`permission.go:116`）。结果是创建者既在列表里看不到，也不能 `GET/PUT/DELETE /:id`，只留下一条无人可管的孤儿数据；该工作台后续申请发布也会因为申请人取不到详情而卡住。建议：区分「内部调用」（模板创建/复制 `official_template/template.go:1658/1698`、zip 导入 `workbench_import.go:79`、组件预览 `workbench_block.go:134`，它们确实不带归属部门）与「用户直建」——内部调用传显式豁免参数（或由调用方显式填入归属部门），用户直建保持无条件校验（`validateOwningDepartmentIDWritable(ctx, compID, oprID, 0)` 会按超管/isAll 判定并拒绝部门管理员）。

规则：安全规范 > SEC1 接口无鉴权（数据域越权）

忽略：否

```go
// 未传归属部门时即为企业级（owning_department_id=0），不做数据域校验，与更新侧同口径。
owningDepartmentID := int64(0)
if len(args.OwningDepartments) > 0 {
	owningDepartmentID, err = normalizeOwningDepartmentID(ctx, compID, args.OwningDepartments)
	if err != nil {
		return nil, err
	}
	if err = s.validateOwningDepartmentIDWritable(ctx, compID, oprID, owningDepartmentID); err != nil {
		return nil, err
	}
}
```

> **修复状态：已修复（工作区未提交）**。按「与分级管理改造前的旧逻辑保持一致」处理：旧版 `CreateCustomWorkbench` 只有 `normalizeOwningDepartmentID`，不做数据域校验，因此现在改为「无条件归一 + 默认校验，仅内部创建显式豁免」——`CreateWorkbenchPO` 新增内部字段 `SkipOwningDepartmentScopeCheck bool \`json:"-"``；用户直建仍走 `validateOwningDepartmentIDWritable`（显式传了 `owning_departments` 时无论是否豁免都校验），组件模板预览（`workbench_block.go`）、zip 导入（`workbench_import.go`）、模板创建/复制（`official_template/template.go`）三处置位豁免，恢复旧行为。新增两个单测覆盖「部门管理员直建企业级被拒（403）」与「内部创建跳过校验」。

1. [必须] 通用 workbench.go:882 **企业级候选集取「根部门管理员」，但企业级工作台的可见性/操作/审批权只认超管与 **`CanAccessAllDept`**，「可用 = 可选」仍有残留缺口**。`approverScopeDeptIDs` 企业级分支返回企业根部门（866-875），候选由此得到根部门管理员；而 `validateOwningDepartmentIDWritable`（502-504）与 `canOperateWorkbenchByOwningDepartment`（561-566）对 `owning_department_id == 0` 只放行 `isCompanySuperAdmin` 或 `isAll`（即 `CanAccessAllDept`），`EnsureCanAuditWorkbenchApplication`（631-637）最终返回 403。因此只要企业根部门上存在「数据域仅根部门、不带 `CanAccessAllDept`」的管理员，他就会被列进 `available_approvers`、被写进 Approver 成员，并被 `filterWorkbenchApproverUserIDsInAdminScope` 保留，点审批时必然 403 —— 正是本次注释里声称要消除的「看不见、审批时也会被 403 拦住」的情况（代码注释也自认是「近似」）。建议二选一：企业级候选改为「`CanAccessAllDept` 的管理员 + 超管」（一次全量取数后按 `GetAdminAccessScope` 的 isAll 收敛），或在 `canOperateWorkbenchByOwningDepartment`/审批中间件放行企业根部门管理员，保证候选与鉴权同源。

规则：通用代码质量 > 校验口径一致性（PR 自述目标未闭环）

忽略：是

忽略原因：（用户 2026-11-19 判定）企业根部门管理员即超管，候选集与鉴权同源，「可选却审不了」的缺口不成立。

```go
//   - 企业级：企业根部门管理员（近似「可访问全部部门」）+ 企业超管。
rootDeptIDStr, err := s.identity.GetCompanyRootDeptID(ctx, compId)
```

1. [必须] S1 workbench.go:902-917 **循环内逐部门串行调用 IAM **`GetCompanyDeptAdmins`**（gRPC），RPC 次数随部门层级线性放大**。`approverScopeDeptIDs` 返回「自身到根」的整条祖先链，本函数对链上每个部门各发一次 `GetCompanyDeptAdmins`，链路深度只取决于 `IDPath` 段数、没有上限，且 `deptIDs` 未去重；该函数被四条路径共用：`GET /:id` 详情（1276）、创建/更新时的审批人校验（11917）、`available_approvers` 列表（12000）、`ListWorkbenchReleaseApproverUserIDs`（11968）。即每次打开详情页、每次保存审批人都要串行 N 次 IAM RPC，IAM 抖动时串行放大超时。建议：合并为一次批量/全量取数后在内存按数据域收敛，或用 `errgroup` 限并发 + 短 TTL 缓存；至少对 `deptIDs` 去重并设上限。另外请确认 IAM `only_closest_access` / `ScopeId=deptId` 是否已覆盖上级部门：若已覆盖，祖先链循环就是纯冗余调用。

规则：Go 编码 > S1 for/range 内调 http/grpc/DB（非分页）

忽略：是

忽略原因：（用户 2026-11-19 判定）IAM 侧没有批量取部门管理员的接口，祖先链只能逐部门查询；该循环属于必要的多次单点查询，不改。

```go
for _, deptID := range deptIDs {
	for _, permission := range permissions {
		resp, getErr := s.identity.GetCompanyDeptAdmins(ctx, compId, deptID, permission)
```

#### [建议]

1. [建议] GO3 workbench.go:837-838 **工作区未提交的改动删掉了 4 行说明「为什么」的注释，只剩两行断句破碎的注释，提交前必须收口**。原注释解释了「部门级取祖先链、企业级取根部门」的理由，删掉后 `approverScopeDeptIDs` 的取舍完全无解释，且当前两行连起来是病句（"…与查询接口保持同口径" + "canOperateWorkbenchByOwningDepartment 保持同一口径："）。建议恢复「为什么」并把「祖先链/根部门」的取舍写清楚。

规则：Go 编码 > GO3 注释须写"为什么"

忽略：否

1. [建议] 通用 workbench.go:12063-12077 `sampleInt64IDsForLog`** / **`sortedInt64SetKeys`** 已成为死代码**。两者唯一的调用方是被删除的 `approverCandidateIDSet`，现在全仓库只剩定义。建议删除（顺带消除上次 CR 第 26 条的魔数 30 问题）。

规则：通用代码质量 > 死代码清理

忽略：否

```go
func sampleInt64IDsForLog(ids []int64, max int) []int64 {
```

> **修复状态：已修复（未提交）**。`sampleInt64IDsForLog` 与 `sortedInt64SetKeys` 已删除（全仓库 grep 仅剩定义、无任何调用），`go build` / `go vet` 通过。

1. [建议] 通用 workbench.go:900-903 `permissions`** 已退化为单元素切片，双层 for 的内层是死循环层；**`make([]int64, 0, 8)`** 的容量 8 与实际链长无关，属误导性魔数**。建议直接 `s.identity.GetCompanyDeptAdmins(ctx, compId, deptID, workbenchOptionalApproverPermission())` 去掉内层循环，并去掉容量常量。

规则：通用代码质量 > 冗余结构 / 魔数

忽略：否

> **修复状态：已修复（未提交）**。删除内层 `permissions` 循环，改为按部门单层遍历并直接传 `workbenchOptionalApproverPermission()`；`make([]int64, 0, 8)` 的误导性容量改为按 `IDPath` 实际段数预估（`strings.Count(dept.IDPath, ",")+1`），注释同步改为「单个部门取数失败」。

1. [建议] 通用 workbench.go:286 **注释「与更新侧同口径」对显式空数组不成立**：创建侧用 `len(args.OwningDepartments) > 0`（`[]` 跳过），更新侧用 `args.OwningDepartments != nil`（`[]` 会 normalize 成 0 并被 `validateOwningDepartmentIDWritable` 拒绝，1659-1672）。同一个前端 payload 在创建与更新上会得到相反结论。建议统一判断方式，或改写注释说明差异（结合第 1 条一起定方案）。

规则：通用代码质量 > 行为一致性

忽略：否

> **修复状态：已修复（未提交）**。创建侧条件改为 `if !args.SkipOwningDepartmentScopeCheck`（用户直建一律校验，nil 与 `[]` 都按企业级 0 校验；内部创建统一跳过），更新侧保留 `args.OwningDepartments != nil`（nil 不变更、`[]` 显式清空需校验），两侧注释都写明同一口径。

1. [建议] GS1 workbench.go:905-908 **取数失败只 **`Warn + continue`**，「服务异常」被伪装成「业务结论」**。写侧会把候选集不完整包装成 400 `ErrCustomWorkbenchApproverUserIdNotAllowed`（11922-11925），读侧会静默把审批人过滤掉（11930-11946）：IAM 抖动时业务侧看到的是「这个人不能当审批人」而不是「服务异常」，排查会被误导（上次 CR 第 25 条的延续，仍未处理）。建议让错误向上返回由调用方决定降级，或额外返回「候选集不完整」标志。

规则：安全编码 > GS1 err 吞没，未打日志或向上传递

忽略：是

> **忽略原因（本次 CR 期间确认）**：IAM 抖动时「返回部分候选集」仍有使用价值（可用于判断、也可让接口继续降级展示），比整体报错让接口直接失败更可接受；保留现有 `Warn + continue` 的 fail-closed 降级（结果只会偏少），不改为向上返回整体报错。

1. [建议] 通用 workbench.go:11968 **审批人口径从「全公司管理员」收窄到「部门祖先链/根部门」，历史工作台上原先配置的审批人会被静默丢弃**，`ListWorkbenchReleaseApproverUserIDs` 返回空后 `ResolveWorkbenchReleaseApplicationReceivers` 退化为创建者（企业级工作台尤其明显，收窄幅度最大）。建议过渡期保留「原审批人 ∪ 过滤结果」并集，或补一条「审批人过滤后为空」的监控（上次 CR 第 27 条的延续）。

规则：通用代码质量 > 行为变更兼容性

忽略：否

1. [建议] GS1 identity_repo_impl.go:525 `GetCompanyRootDeptID`** 未判 **`deptData`**/**`RootDept`** nil**。本分支新增接口方法后，该方法被接进详情/创建/更新/可选审批人四条热路径，IAM 返回空 body 时会直接 panic（进程级故障，非单请求错误）。建议补 nil 判断并返回明确错误。

规则：安全编码 > GS1 空指针风险

忽略：否

```go
deptData, err := s.GetCompanyRootDept(ctx, compID)
if err != nil {
	return "", libErr.WithMessagef(err, "GetCompanyRootDept, compID=%v", compID)
}
return deptData.RootDept.ID, nil
```

> **修复状态：已修复（未提交）**。`GetCompanyRootDeptID` 增加 `deptData == nil || strings.TrimSpace(deptData.RootDept.ID) == ""` 判断，命中时返回 `libErr.Errorf("GetCompanyRootDept empty root dept, compID=%v", compID)`，不再向下传空根部门。`go test -vet=off ./internal/portalworkbench/infra/rpc/` ok。

1. [建议] 通用 workbench_approver_test.go:52 **本次改动的风险分支没有用例**：`CreateCustomWorkbench` 的「空 owning 跳过校验 / 非空仍拒绝越权部门」分支、`approverScopeDeptIDs` 的两条回退（`IDPath` 为空、`GetCompanyRootDeptID` 报错或返回非法 id）都未覆盖；后两条回退分支一旦写错，线上表现是「候选集静默变小」。建议补 2-3 个用例。

规则：通用代码质量 > 关键分支缺测试

忽略：否

### 总结

| **级别**  | **数量**                                       |
| ------- | -------------------------------------------- |
| 必须修复    | 3 项（已修复 1 项：必须 1；已忽略 2 项：必须 2、必须 3）          |
| 建议优化    | 8 项（已修复 4 项：建议 5、6、7、10；已忽略 1 项：建议 8；其余本次不修） |
| 已忽略（前次） | 0 项                                          |
