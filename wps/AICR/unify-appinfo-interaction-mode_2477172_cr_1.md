# unify-appinfo-interaction-mode_2477172_cr_1

## CR 审查报告

**审查范围**：`internal/dao/app/app_dao_impl.go`（`master...HEAD` 三点 diff，已排除 vendor）

**审查模式**：增量审查（分支 `bugfix_app_cache_not_have_interaction_mod` → `master`）

**涉及规则**：Go 编码（GO8）、通用审查准则、AI 清单（Bug / 安全 / 性能 / 复杂度）

### 问题列表

#### [必须]

（无）

#### [建议]

1. [建议] GO8 app_dao_impl.go:142 `AppRobot`** 详情 SELECT 列在 17+ 处字符串复制，字段增删易再次漏列（本次 ONES-2477172 根因）**。建议抽包级常量（如 `appRobotCoreColumns` / 按场景分子集），`ListAppsByFilter`、分页与单条查询统一引用；新增 `db` 字段时只改一处。

规则：Go 编码 > GO8 大段与仓库内已有方案重复，未查找现有方案

忽略：否

```go
sql := `SELECT ... push_status,buss_type,pc_interaction_mode,mobile_interaction_mode FROM %s WHERE id=%d`
```

1. [建议] — app_dao_impl.go:1010 **同 MR 在部分分页 SQL 中顺带补选 **`buss_type`**（原仅 **`push_status`** 结尾）**。行为上修复原先 `BussType` 恒为 0 的问题，建议在 MR/发布说明中单独写清，避免评审与回归只盯 `interaction_mode`。

规则：通用审查准则 > 行为变更需可观测说明

忽略：否

```go
kim_app.push_status,kim_app.buss_type,kim_app.pc_interaction_mode,kim_app.mobile_interaction_mode
```

1. [建议] — cache.go:84 **上线后 Redis/L1 中已缓存的 **`AppRobot`** 仍可能是旧结构（缺 interaction 字段的零值）直至 TTL 失效**。若生产已出现错误过滤，评估是否按 key 前缀批量失效或缩短 TTL；否则在发布说明注明「缓存自然刷新窗口」。

规则：AI 清单 > 可用性与性能

忽略：否

1. [建议] — （分支历史）`master..HEAD`** 含门禁 / i18n 中间件 feat 与多次 revert，相对 master 文件 diff 已净化为 DAO 改动，但 commit 历史噪音大**。建议 merge 前 squash 为 1～2 条清晰提交，便于 cherry-pick 与 blame。

规则：通用审查准则 > 可维护性

忽略：否

### 总结

| **级别**  | **数量** |
| ------- | ------ |
| 必须修复    | 0 项    |
| 建议优化    | 4 项    |
| 已忽略（前次） | 0 项    |

### 变更评价（摘要）

- **意图**：在多条 `kim_app` 查询中补全 `pc_interaction_mode`、`mobile_interaction_mode`，与 `AppRobot` 模型及 `GetAppRobotByMids`（master 上已含两字段）对齐；`ListAppsByFilter` 变更直接修复 `kim_app` 缓存 miss 加载缺字段问题。
- **Bug 与优化**：增量内未发现新逻辑错误；映射依赖 `db` tag，列顺序无关，合理。
- **安全**：变更行未引入新的 SQL 拼接问题；既有 `fmt.Sprintf` 拼 SQL 为历史债务，不在本次 diff 范围。
- **性能**：每条 SELECT 多 2 个 `tinyint` 列，开销可忽略；WHERE 未变，索引影响无。
- **复杂度**：纯列名增补，无新增分支。
