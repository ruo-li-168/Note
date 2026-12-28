## CR 审查报告

**审查范围**：`adbc_master_v7.0.2609...HEAD`（提交 `e9bd31b3 feat: dameng数据库语法转换bug`）— `internal/portalpanel/infra/dao/navbar/main_tab_bar_dao_impl.go`、`internal/portalpanel/infra/dao/navbar/main_tab_bar_dao_sort_sql_test.go`、`internal/portalpanel/infra/dao/navbar/main_tab_bar_dao_write_test.go`
**审查模式**：增量审查（subagent 并行审查，1 个 subagent），基于 `adbc_master_v7.0.2609...HEAD`
**涉及规则**：Go 编码（GO/GS/GC）、错误处理与日志（L/G/LOG）、数据库与 SQL（middleware §5）
**关联需求**：ONES-2512531

### 问题列表

#### [必须]

1. [必须] SQL9 [main_tab_bar_dao_impl.go:553](../../../../WorkCode/woa-portal-panel/internal/portalpanel/infra/dao/navbar/main_tab_bar_dao_impl.go#L553) **CASE 的 id 与 priority 以 `%d` 字面量拼进 SQL，未用占位符参数化**。注释仅证明简单式 `CASE id WHEN ...` 被 sqlhub→达梦代理拒绝（1105/10014），未证明搜索式 `CASE WHEN id = ? THEN ?` 同样不可用；`%d` 拼 int64 无字符串注入面，但违反非参数化查询的强制规则。建议在私网 sqlhub→达梦环境验证搜索式 CASE + 占位符形态，可用则恢复 `WHEN id = ? THEN ?` 传参；确被拒绝时在注释中补齐验证证据（复现 SQL 与错误信息）后按豁免处理。
规则：数据库与 SQL > SQL9 非参数化查询须参数化
忽略：否

```go
fmt.Fprintf(&caseSQL, "WHEN `id` = %d THEN %d ", u.Id, u.Priority)
```

2. [必须] GS18 [main_tab_bar_dao_impl.go:561](../../../../WorkCode/woa-portal-panel/internal/portalpanel/infra/dao/navbar/main_tab_bar_dao_impl.go#L561) **IN 列表以 `%d` 字面量拼接 id，属于拼接 SQL 未参数化**。注释的达梦不兼容证据针对 SET 中的 CASE 值表达式，WHERE 的 `IN (?, ?...)` 占位符形态无被拒绝的证据，改字面量无必要性说明。建议 IN 改回占位符并传参执行（id 仍保留 `Id <= 0` 校验）。
规则：Go 安全编码 > GS18 拼接 SQL 或用不可信输入拼 OS 命令，须参数化
忽略：否

```go
" WHERE `comp_id`=? AND `client_type`=? AND `id` IN (" +
	strings.Join(inLiterals, ",") + ")"
```

#### [建议]

3. [建议] GS16 [main_tab_bar_dao_impl.go:550](../../../../WorkCode/woa-portal-panel/internal/portalpanel/infra/dao/navbar/main_tab_bar_dao_impl.go#L550) **仅校验 `Id > 0`，未校验 `Priority` 范围，字面量写入依赖调用方隐含不变量**。唯一生产调用方 `tabBarConfigPrioritiesFromOrder` 恒算出 `(nNonDefault-rank+1)*100 > 0`（`main_tab_bar_dao_impl.go:498`，step=100，见 `navbar_config.go:20`），负数 Priority 现行链路不可达，故复核降为建议级。建议函数内补 `Priority < 0` 拦截并返回 `ErrInvalidArgument`，同时增加非法 Priority 单测，使函数的字面量拼接在自身边界内安全闭环。
规则：Go 安全编码 > GS16 外部数据未校验长度/范围/类型/格式须校验
忽略：否

```go
if u.Id <= 0 {
	return libErr.WithStack(libErr.ErrInvalidArgument.Msg("invalid tab bar config id in priority update"))
}
```

### 总结

| 级别 | 数量 |
|------|-----|
| 必须修复 | 2 项 |
| 建议优化 | 1 项 |
| 已忽略（前次） | 0 项 |

---

## 处理记录（2026-12-17）

> 注：上方问题条目中的行号与代码片段为提交 `e9bd31b3` 审查态；以下为审查后处理结果。

- **#1 [必须] SQL9**：已修复（工作区未提交，相对 `e9bd31b3` +35/-24，共 3 文件）。`batchUpdateTabBarConfigPriorities` 保持搜索式 `CASE WHEN id = ? THEN ? ... ELSE priority END`，id/priority 改回占位符传参；函数注释同步更新（保留 sqlhub→达梦简单式 CASE 报 1105/10014 的说明）。验证状态：未完成，待私网达梦环境手工验证搜索式占位符形态后方可合入；若仍报错则回退 CASE 字面量并按豁免处理。
- **#2 [必须] GS18**：已修复（同上批改动）。IN 列表改回 `(?, ?...)` 占位符，按「CASE (id, priority) 对 → comp_id → client_type → IN 的 id」顺序传参。`main_tab_bar_dao_sort_sql_test.go` 的 `wrWantSortSQL1/2` 整串期望与 `main_tab_bar_dao_write_test.go` 4 处 `WithArgs` 已同步恢复完整参数。
- **#3 [建议] GS16**：未处理，`忽略：否` 保持不变。现行生产调用方恒算 `(nNonDefault-rank+1)*100 > 0`，负数 Priority 不可达，留待后续按需补 `Priority < 0` 校验与单测。
- **验证**：未执行 `go test`（建议命令：`go test ./internal/portalpanel/infra/dao/navbar -run "TestMainTabBarDaoWriteReorder_SQLExact|TestMainTabBarDaoWriteBatchUpdateTabBarConfigPriorities" -count=1`）；私网达梦验证待执行。
