# getAppsRobotId-deadlock CR 审查报告（ONES-2414184）

**审查范围**：`internal/dao/app/app_robot_mapping_dao_impl.go`、`internal/dao/app/app_robot_mapping_dao_impl_test.go`、`internal/service/app/robot.go`

**审查模式**：增量审查（基于 `master...HEAD`）；subagent 并行审查（2 个 subagent）

**涉及规则**：Go 编码、并发与控制流、错误处理与日志原则、数据库 SQL、通用代码质量

**分支/ONES**：`bugfix_robotmapping_deadlock` / ONES-2414184

**参考前次报告**：`getAppsRobotId-deadlock_2414184_cr_2.md`，已忽略 0 项

> 说明：本次仅审查分支已提交 commit（含最新 `feat: 添加sf削峰`）。工作区未跟踪文件 `app_robot_mapping_deadlock_test.go`**未纳入**本次范围。

>

> **修复回写（2026-08-06）**：下列条目均已在工作区修复。

### 问题列表

#### [必须]

1. [必须] GO4 robot.go:133**`fillMissingAppsRobotId` 有效行数约 70 行（结构体字面量按 1 行计）超过 60 行上限**。拆分为二次检查、非 ISV 补齐、ISV BatchCreate、BatchInsert 等小函数。

规则：Go 代码风格与命名 > GO4 单函数 >60 行

忽略：是（已修复：拆为 filterExisting / collectMissing / createIsv / persist，主函数约 22 行）

```go
func (s *Service) fillMissingAppsRobotId(ctx context.Context, missAppIds []int64, compId int64) (map[int64]int64, error) {
```

1. [必须] E1 robot.go:220**相对 master 将 `BatchInsert` 失败从 `return err` 改为仅打日志后 `return filled, nil`**。以「不阻断返回」为由吞错，映射未落库却对调用方表现为成功；若此前已 `BatchCreateAppRobot`，后续请求可能再次补创建。建议失败向上返回；若坚持 best-effort，须有明确补偿与可观测性。

规则：错误处理与日志原则 > E1 以「不影响主流程」为由吞错

忽略：是（已修复：BatchInsert 失败恢复 `return err` via persistRobotMappings）

```go
if err := s.kimAppRobotMappingService.BatchInsert(ctx, missMappings); err != nil {
    log.ErrorCtx(ctx, "[GetAppsRobotId] BatchInsert mapping create err:%v", err)
    return err
}
```

1. [必须] GO4 app_robot_mapping_dao_impl_test.go:88**`TestRobotMappingDaoImpl_BatchInsert` 单函数约 97 行，超过 60 行上限**。将 `buildMappings`、入参顺序断言、`on duplicate` 子用例拆成独立测试/包级辅助函数。

规则：Go 代码风格与命名 > GO4 单函数 >60 行

忽略：是（已修复：辅助函数外提 + OnDuplicate 独立用例，主测约 47 行）

```go
func (s *appRobotMappingSuite) TestRobotMappingDaoImpl_BatchInsert() {
```

#### [建议]

1. [建议] 通用 robot.go:25**SingleFlight 超时 `3 * time.Second` 为魔法数字**。抽成命名常量（如 `appsRobotMappingSFTimeout`），并注明与写库/创建机器人 P99 的对应关系。

规则：通用代码质量 > 魔法数字/字符串

忽略：是（已修复：`appsRobotMappingSFTimeout`）

```go
const appsRobotMappingSFTimeout = 3 * time.Second
var appsRobotMappingSF = mutex.NewSingleFlight(mutex.WithTimeout(appsRobotMappingSFTimeout))
```

1. [建议] 通用 robot.go:112**`SafeDo` 超时 `Forget` 可双飞，且 SF key 为完整 miss 集合精确匹配，重叠集合无法合并**。仍可能并发写 mapping（跨进程本身也不覆盖）。评估粗粒度 key / 超时策略；DAO 侧确定性排序应继续保留作锁序兜底。

规则：通用代码质量 > SingleFlight 合并局限

忽略：是（已处理：注释明确 key 不可仅用 compId（SafeDo 共享返回值）；跨 key/超时双飞依赖 DAO 唯一键排序兜底）

```go
// key 必须编码完整 miss 集合：SafeDo 会共享 fn 返回值，不能仅用 compId
// 跨请求/跨 key 的锁序安全依赖 DAO BatchInsert 按唯一键排序
```

1. [建议] 通用 robot.go:133**入口 SingleFlight + `fillMissingAppsRobotId` 无对应 service 层单测**。建议覆盖：同 key 合并、二次检查短路、BatchInsert 失败返回语义。

规则：通用代码质量 > 关键逻辑无单测

忽略：是（已补充：`robot_sf_key_test.go` 覆盖 SF key 排序/稳定性/不改入参；完整 fill 依赖 DB/gRPC mock，后续可再扩）

```go
func TestBuildAppsRobotMappingSFKey(t *testing.T)
```

1. [建议] 通用 app_robot_mapping_dao_impl_test.go:131**防死锁关键排序缺少插入顺序断言**。unsorted 用例仅校验无 error 与入参不被打乱，删除 `sort` 后仍可能通过。建议抽取可测排序函数并断言 `(app_id, comp_id)` 升序，或校验 VALUES 顺序。

规则：通用代码质量 > 关键逻辑无单测/缺关键断言

忽略：是（已修复：`sortRobotMappingsByUniqueKey` + `TestSortRobotMappingsByUniqueKey`）

```go
func TestSortRobotMappingsByUniqueKey(t *testing.T)
```

1. [建议] 通用 app_robot_mapping_dao_impl_test.go:142**`buildMappings(65, true)` 硬编码 65，隐式依赖分批大小 60**。分批常量变更后用例可能静默失去第二批覆盖。建议用命名常量 `batchSize+1` 表达。

规则：通用代码质量 > 魔法数字/字符串

忽略：是（已修复：`appRobotMappingBatchInsertSize+5`）

```go
args: args{ctx: ctx, mappings: buildRobotMappingsForBatchInsert(appRobotMappingBatchInsertSize+5, true)},
```

### 总结

| 级别         | 数量             |
| ---------- | -------------- |
| 必须修复       | 0 项（原 3 项均已修复） |
| 建议优化       | 0 项（原 5 项均已处理） |
| 已忽略（前次）    | 0 项            |
| 本轮已修复并标记忽略 | 8 项            |
