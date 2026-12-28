# cursor-pagination-dept-delete-tag-callback_2467662_cr_1

## CR 审查报告（修订）

**需求/分支**：ONES-2467662 · `bugfix_send_message_count_error`（相对 `master` 增量）

**审查范围**：`internal/conf/conf.go`、`internal/dao/tag/app_tag_dao.go`、`internal/dao/tag/app_tag_dao_impl.go`、`internal/dao/tag/app_tag_dao_test.go`、`internal/http/app_tag.go`、`internal/model/tag/apptag_model.go`、`internal/service/service_handle_dept_status_delete.go`、`internal/service/tag/service.go`、`internal/service/tag/service_tag_test.go`

**审查模式**：增量审查（`master...HEAD` 三点 diff）；对照初版 CR 逐项核对当前实现

**涉及规则**：Go 编码与安全、错误处理与日志、数据库与 SQL、场景组约定、通用质量

---

### 初版问题处理情况

|     | **初版结论**                                     | **当前状态**                                                                                                                |
| --- | -------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| 1   | [必须] `DeleteTagMembersByTarget` 未带 `comp_id` | **按设计关闭**：已明确仅 `target_type` + `target_id`（参数化 `?`）；部门删除路径先 `ListTagMembersByTarget` 再按 `tag_id` 发事件。残留风险见下文 [建议] 1     |
| 2   | [建议] `offset` 未兼容                            | **仍开放**：成员列表仅 `page_token`，`AdminTagGetListReq.Offset`/`Order` 未使用                                                      |
| 3   | [建议] `GetAdminTagMembers` 过长                 | **已关闭**：拆为 `fillAdminTagMembersPage` / `consumeTagMemberRows` / `buildTagMemberLookups` / `memberInfoFromRow`           |
| 4   | [建议] 部门 ID `ParseInt` 无日志易误删                 | **已关闭**：`buildTagMemberLookups` 打 Warn + `deptLookupIncomplete`，不完整时不标 stale、不 purge                                    |
| 5   | [建议] GET 列表同步写库                              | **已缓解**：`schedulePurgeStaleTagMembers` 异步 `SafeGo`；读路径仍触发后台清理，见 [建议] 3                                                  |
| 6   | [建议] 部门删除与 purge 事件不一致                       | **已关闭**：`deleteTagMembersByDeptInternal` 列表 → `DeleteTagMembersByTarget` → 按 `tag_id` `batchPublishTagUpdate` + 部门可见性缓存 |
| 7   | [建议] 部门事件 N 次串行删成员                           | **部分关闭**：`DeleteTagMembersByDepts` 合并一次 `UpdateAllAppsKeyVersionNum`；仍按部门循环 list+delete，见 [建议] 4                        |
| 8   | [建议] `page_token` 可伪造                        | **按设计接受**：载荷仅成员行 `id`，不绑定 `tag_id`；见 [建议] 5                                                                             |

---

### 问题列表

#### [必须]

（无）当前实现与已确认的设计决策一致，无新增 P0 阻塞项。

#### [建议]

1. [建议] 通用 app_tag_dao_impl.go:616 `DeleteTagMembersByTarget`** / **`ListTagMembersByTarget`** 不按 **`comp_id`** 过滤**。与同表 `DeleteTagMembers`（带 `tag_id` + `comp_id`）语义不一致；若全局部门 ID 可能跨租户碰撞，存在误删/误列范围。已在分支提交中明确取舍；**建议在需求/运维说明中写清假设（部门 ID 企业内唯一）**，或后续加 `comp_id` 条件并与历史 `comp_id=0` 行策略对齐。

规则：Go 安全编码 > 租户边界

忽略：是（产品/架构已确认）

1. [建议] 通用 apptag_model.go:229 **破坏性 API 变更未在结构体侧体现**：标签成员 GET 已改为 `page_token` + `next_page_token`，`offset`/`order` 对成员列表无效（`getAdminTagMembers` 未校验 order）。老客户端只传 `offset` 会一直看到首页。**建议在接口文档/变更说明中声明**，必要时短期兼容或返回明确错误。

规则：通用代码质量 > API 向后兼容

忽略：否

1. [建议] 通用 service.go:1317 **列表读接口仍触发写路径（异步）**：发现 stale 部门成员会后台 `purgeStaleTagMembers`（删库、发事件、清缓存）。失败仅日志，与同步响应解耦，但运维上仍属「读触发写」。若需彻底分离，可改为定时任务或仅打点不删。

规则：通用代码质量 > 读接口副作用

忽略：否

1. [建议] S1 service.go:1521 `DeleteTagMembersByDepts`** 对每个部门仍执行一次 **`ListTagMembersByTarget`** + **`DeleteTagMembersByTarget`，大批量部门删除时 DB 往返为 O(部门数)。已合并应用版本号刷新；若事件批量常见，可考虑按 `dept_id IN (...)` 批量 list/delete（需注意 SQL 长度与索引）。

规则：场景组约定 > S1 循环内 DB

忽略：否

1. [建议] 通用 apptag_model.go:367 `page_token`** 为可伪造的 base64 JSON（仅 **`id`**）**，不绑定 `tag_id`/签名；客户端可任意游标，一般只影响分页顺序。与「纯游标、无 tag 绑定」设计一致；**若开放 API 需防遍历再加强**。

规则：通用代码质量 > 分页令牌完整性

忽略：是（已确认设计）

1. [建议] E1 service.go:1526 `DeleteTagMembersByDepts`** 单部门失败只打 Error 日志并继续**，最终仍可能 `UpdateAllAppsKeyVersionNum` 成功，调用方（Kafka 异步）无法感知部分失败。若需可观测性，可汇总 error 或 metrics。

规则：错误处理与日志原则 > 部分失败可感知

忽略：否

1. [建议] 通用 service.go:1454 **企业类型成员通讯录缺失时跳过展示、不 purge**；部门缺失则 stale 删除。行为不对称，长期可能残留无效企业成员行。按产品决定是否与企业删除事件对齐清理。

规则：通用代码质量 > 行为一致性

忽略：否

1. [建议] P1-性能 app_tag_dao_impl.go:557 **游标列表 **`WHERE tag_id=? AND id>? ORDER BY id`、按 target 清理 `WHERE target_type=? AND target_id=?` 依赖索引；仓库内未附 DDL。**建议核对** `app_admin_tag_member` 是否存在 `(tag_id, id)` 与 `(target_type, target_id)`（或覆盖列顺序的联合索引），避免大标签/高频部门删除全表扫。

规则：可用性与性能 > 索引

忽略：否（索引未核实）

1. [建议] P1-复杂度 service.go:1333 `buildTagMemberLookups`** + **`memberInfoFromRow`** 与既有 **`formatDepartments`** / **`formatUsers`** 在 identity 拉取上重复**，维护两套组装逻辑。可抽公共「按 rows 批量拉 identity」或合并为 `enrichTagMemberRows`，列表路径仍需按行顺序与 stale 规则，不宜回退到按类型整批 append。

规则：代码复杂度 > 重复代码

忽略：否

---

### 测试与质量

| **项** | **说明**                                                                                                                |
| ----- | --------------------------------------------------------------------------------------------------------------------- |
| 新增单测  | `app_tag_dao_test.go`（AfterID / ListByTarget / DeleteByTarget）、`service_tag_test.go`（page_token 往返）                   |
| 建议补充  | Service 层 `consumeTagMemberRows`（stale 异步、补页 `tagMemberListMaxRounds`）集成/单测；部门删除回调与 `DeleteTagMembersByDepts`  mock 测 |

---

### 总结

| **级别** | **数量** | **说明**                                           |
| ------ | ------ | ------------------------------------------------ |
| 必须修复   | **0**  | 初版 [必须] 项已按设计关闭或降级为已接受风险                         |
| 建议优化   | **9**  | 含 2 项标记可忽略（租户假设、page_token 设计）；其余为文档、性能、一致性、可观测性 |
| 初版已关闭  | **6**  | 见上表                                              |

**合并建议**：功能可合入前优先完成 **接口变更说明（offset → page_token）**；其余建议在迭代或运维文档中跟踪。
