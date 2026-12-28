## CR 审查报告（四仓合并版）

**审查范围**：`feat_sperate_server_suit_lang_and_unittest` 分支相对 `master` 的增量变更（三点 diff，排除 `vendor/`），覆盖 4 个仓库：woa-portal-main（5 文件）、woa-portal-panel（5 文件）、woa-portal-component（10 文件）、woa-portal-workbench（19 文件）。内容含多语言三态切换（各仓 `multilang_corpus_conf.go`、`fixed_text_i18n.go` 尾部、`internal/model/i18n/lang_words_gen.go`、`global.go` 接入）与 admin 单测迁移适配。技术依据：《2026-12-16【需求】【门户】【工作台】多语言语料仓库&单测适配新仓库》v1.0.3、《2026-12-17【正式盘点】admin空间多语言语料盘点》§5、《2026-12-17【盘点】admin单测迁移四仓映射清单》。
**审查模式**：增量审查，subagent 并行审查（3 个 subagent）+ 主 agent 逐项核对行号与调用链
**涉及规则**：Go 编码（GO4/GO5）、Go 安全编码（GS1/GS9）、并发与控制流（GC6/GC9）、错误处理与日志（L1、LOG1/LOG7）、通用质量
**合并说明**：四仓三态切换尾部逻辑经归一化对比完全同构，合并时同构问题只列一条并列全四仓位置（计 1 条、覆盖 4 处），仓库特有问题按仓分组。分仓计数为：必须修复 main 2 / panel 2 / component 3 / workbench 5（合计 12 处，合并为 5 条）；建议优化 main 7 / panel 9 / component 16 / workbench 14（合计 46 处，合并为 25 条）。

**验证汇总**：
- 四仓 `go build -mod=vendor` 变更包均通过；panel `go vet`（conf/i18n/tab_bar）无告警。
- 新语料 key 数与盘点一致且每 key 20 语言满格、无空值/重复：main 3、panel 30、component 40、workbench 247。代码引用（常量口径）命中：main 3/3、panel 30/30、component 40/40、workbench 246/251（缺失 5 个见问题 3；另变量传参引用 `workstation_user_workbench_default_name` 已补入导入共 252 引用/247 入库）。
- 实跑通过：panel `tab_bar`、`comm/old_admin/i18n`；workbench model 层迁移单测；component `biz_handler`、filestore 相关用例。
- 存量失败（非本分支引入，不计入下表）：main/component `Test_CheckInitI18nInfo` 失败（旧语料含 `i18n_lang_code_pt_pt`/`xz_app.read` 而 `KeyStrMapping` 无此条目，master 同样失败）；workbench `comm/old_admin/i18n` 测试在 master 即因 `newWordGenWithPlurals` 未定义编译失败（旧生成文件从未定义、仅测试引用；本分支 chore 只删了新文件中的定义）。

**修订记录（2026-12-23）**：问题 1 已修复（`ParseCorpusMode` 补 `old` 分支、去掉 `true/false` 兼容并删除 `SetNewCorpusEnabled/NewCorpusEnabled`，四仓）；问题 2 已修复（单快照一次发布 + `corpusMu` 串行化全部切换入口，四仓）；问题 4 已修复（三处新增 `TestMain` 改为 `os.Exit(code)`/`os.Exit(m.Run())`，component 1 处、workbench 2 处）；问题 5 已修复（`TestWorkbenchPoint_GetHeaderPoint` 改为真实断言，Unmarshal/Marshal 失败即 `t.Fatalf`）；问题 3 经用户确认忽略（`忽略：是`），正式切流前仍须三选一处置、处置前 workbench 停留在 audit/old。以上修复在开发分支 `feat_sperate_server_suit_lang_and_unittest` 工作区验证通过（四仓编译、相关单测通过），尚未提交。

### 问题列表

#### [必须]

1. [必须] 通用 **显式 `old`/`false` 永远切不到旧语料模式，三态回退链路断裂（四仓，已修复）**。调用链：conf 层 `normalizeMultilangCorpusMode` 正确把 `old`/`false` 归一为字符串 `"old"`，`WatchMultilangNewCorpusSwitch` 以归一值回调 `SetCorpusModeByRaw` → `ParseCorpusMode`；但 `ParseCorpusMode` 只有 `new/true/audit` 分支，`"old"`（含 `false` 归一后）落 `default` 返回 `CorpusAudit`。配置中心设 `multilang_corpus_mode="old"` 时影子对比不停、`CorpusModeCurrent()` 与配置值不一致，与技术文档「显式 old 走老文件、改回 old 立即回滚」及注释「false->old」不符；`SetNewCorpusEnabled(false)` 直调枚举路径不受影响，更隐蔽。须补 `case "old", "false": return CorpusOld` 与 conf 层对齐（或 conf 层直接传枚举只归一一次），并补 `old/false/OLD/空白` 直调单测。
位置：main [fixed_text_i18n.go:1495](../../woa-portal-main/internal/comm/old_admin/i18n/fixed_text_i18n.go#L1495)；panel [fixed_text_i18n.go:761](../../woa-portal-panel/internal/portalpanel/comm/old_admin/i18n/fixed_text_i18n.go#L761)；component [fixed_text_i18n.go:1500](../../woa-portal-component/internal/portalcomponent/comm/old_admin/model/i18n/fixed_text_i18n.go#L1500)；workbench [fixed_text_i18n.go:1508](../../woa-portal-workbench/internal/portalworkbench/comm/old_admin/i18n/fixed_text_i18n.go#L1508)
规则：通用代码质量（reference 未覆盖）> 功能错误，与技术文档配置契约不符
忽略：否

```go
case "audit":
    return CorpusAudit
default:
    return CorpusAudit
```

2. [必须] GC6 **三态热切换状态发布非原子、配置回调无串行化，切换窗口可观察混合快照且可丢失更新（四仓，已修复）**。①`rebuildCorpus` 以 `switch currentCorpusMode()` 构建、尾部再次读 mode，serving 与 shadow 分两次 `atomic.Value` 发布，`getI18nMsg` 多次读 mode/serving/shadow，瞬间可见 mode=new 但 serving 仍旧等不一致组合。②配置 SDK 回调经异步 goPool 分发，`SetCorpusMode` 的 Load→Store→rebuild check-then-act 无锁，旧 serving 可覆盖新发布；`SetCorpusDiffOverrides` 旧 raw 晚到可覆盖新覆盖层且幂等记账错位，解析亦不校验空 key/lang/空文案。③初始化窗口：各仓先注册监听后 `InitI18nInfo`，建表期间回调只 Store 不 rebuild，发布变更前快照后不再重建。须同一 `sync.Mutex` 串行化 `SetCorpusMode/SetCorpusDiffOverrides/rebuildCorpus/InitI18nInfo`，`{mode,serving,shadow}` 单快照一次发布、`getI18nMsg` 只 Load 一次，Diff 增加空条目校验。
位置：main rebuild [fixed_text_i18n.go:1537](../../woa-portal-main/internal/comm/old_admin/i18n/fixed_text_i18n.go#L1537)、SetCorpusMode 1574、Diff 1629；panel rebuild [fixed_text_i18n.go:803](../../woa-portal-panel/internal/portalpanel/comm/old_admin/i18n/fixed_text_i18n.go#L803)、840、895；component rebuild [fixed_text_i18n.go:1542](../../woa-portal-component/internal/portalcomponent/comm/old_admin/model/i18n/fixed_text_i18n.go#L1542)、1579、1634；workbench rebuild [fixed_text_i18n.go:1550](../../woa-portal-workbench/internal/portalworkbench/comm/old_admin/i18n/fixed_text_i18n.go#L1550)、1587、1642
规则：Go 并发与控制流 > GC6 共享数据未用 sync 或 channel 须同步
忽略：否

```go
publishFixedTextMap(serving)
publishShadowTextMap(nil)
```

3. [必须] 通用 **workbench 5 个在用 key 不在新语料中，禁止直接切 `new` 模式**：`workbench_block_data_chart_get_failed`、`workbench_block_template_data_chart_intro_content`、`workbench_block_template_gov_todo_intro_content`、`workbench_block_template_gov_work_data_statistics_intro_content`、`workbench_block_template_metric_card_intro_content`（正式源 admin 无此 5 条，盘点 §5 已记录）。引用真实存在且面向用户：`domain/old_admin/workbench/workbench.go:5648-5651` 四个模板介绍文案、`endpoint/http/client_custom_workbench.go:918` 错误提示；切 new 后返回空串，audit 期逐请求报 diff。须三选一处置后才可切流：平台补建语料重新导入、Diff 覆盖兜底、或删引用改代码；处置前该仓停留在 audit/old。（2026-12-23 用户确认忽略本条：`忽略：是`；忽略仅放行本次 CR 门禁，不等于可直接切流，正式切流前仍须三选一处置。）
位置：workbench [fixed_text_i18n.go:884](../../woa-portal-workbench/internal/portalworkbench/comm/old_admin/i18n/fixed_text_i18n.go#L884)
规则：通用代码质量（reference 未覆盖）> 与技术文档盘点契约不符（切流阻断项）
忽略：是

```go
MLangWorkbenchBlockTemplateGovTodoIntroContent = "workbench_block_template_gov_todo_intro_content"
```

4. [必须] 通用 **`TestMain` 丢弃 `m.Run()` 退出码，失败可能以 0 退出假绿（component 1 处 + workbench 2 处新增文件，已修复）**。component `app_package_dao_impl_test.go:37`（`m.Run(); mysqlBuilder.Close()` 后直接返回，系本仓 DAO 单测唯一入口）；workbench `infra/cache/main_test.go:23`、`infra/cache/kim_comp_custom_workbench_block_config/main_test.go:72` 均为本分支新增。须改为 `code := m.Run(); ...; os.Exit(code)`（无清理钩子时 `os.Exit(m.Run())`）。
位置：component [app_package_dao_impl_test.go:37](../../woa-portal-component/internal/portalcomponent/infra/dao/app_package/app_package_dao_impl_test.go#L37)；workbench [cache/main_test.go:23](../../woa-portal-workbench/internal/portalworkbench/infra/cache/main_test.go#L23)、[kim_comp main_test.go:72](../../woa-portal-workbench/internal/portalworkbench/infra/cache/kim_comp_custom_workbench_block_config/main_test.go#L72)
规则：通用代码质量 > 对返回值未处理直接继续；TestMain 须正确传递退出码
忽略：否

```go
m.Run()
mysqlBuilder.Close()
```

5. [必须] L1 **workbench `TestWorkbenchPoint_GetHeaderPoint` 解析失败静默 return 且丢弃核心结果，恒假绿（已修复）**。Unmarshal 失败直接 `return` 跳过断言；`got := p.GetHeaderPoint()` 后 `_ = got`，仅 `fmt.Println` 打印 Marshal 结果，`want` 为空占位。须 err 非 nil 时 `t.Fatalf` 并对 header point 做真实结构断言（或补真实用例删除占位）。
位置：workbench [workbench_json_test.go:33](../../woa-portal-workbench/internal/portalworkbench/comm/old_admin/custom_workbench/workbench_json_test.go#L33)
规则：错误处理与日志原则 > L1 对 err 未处理即继续执行（测试内静默吞错）
忽略：否

```go
if err := json.Unmarshal([]byte(content), p); err != nil {
    return
}
got := p.GetHeaderPoint()
_ = got
```

#### [建议]

**四仓同构建议（每条覆盖 4 仓）**

6. [建议] GO5 **`getI18nMsg` 审计分支嵌套 4 层**（Audit → shadow 非 nil → 未配该 key+lang → shadowMsg 不等），未用 guard 压平。建议提前返回压至 1-2 层。
位置：main [fixed_text_i18n.go:1826](../../woa-portal-main/internal/comm/old_admin/i18n/fixed_text_i18n.go#L1826)；panel [fixed_text_i18n.go:1092](../../woa-portal-panel/internal/portalpanel/comm/old_admin/i18n/fixed_text_i18n.go#L1092)；component [fixed_text_i18n.go:1831](../../woa-portal-component/internal/portalcomponent/comm/old_admin/model/i18n/fixed_text_i18n.go#L1831)；workbench [fixed_text_i18n.go:1839](../../woa-portal-workbench/internal/portalworkbench/comm/old_admin/i18n/fixed_text_i18n.go#L1839)
规则：Go 代码风格与命名 > GO5 控制流嵌套 >2 层且未早 return/continue
忽略：否

7. [建议] 通用 **审计 warn 每次触发都打、无去重；注释过期、参数未用**。「每次触发报」为技术文档确认的设计（不作缺陷），但 `CorpusAudit` 注释「同 key+lang 只打一次」与实现相反须修正，`warnAuditDiff` 的 `oldMsg/newMsg` 未使用应删；审计长期开启建议采样/限流（workbench 另见问题 3 的已知缺失）。
位置：main [fixed_text_i18n.go:1768](../../woa-portal-main/internal/comm/old_admin/i18n/fixed_text_i18n.go#L1768)；panel [fixed_text_i18n.go:1034](../../woa-portal-panel/internal/portalpanel/comm/old_admin/i18n/fixed_text_i18n.go#L1034)；component [fixed_text_i18n.go:1773](../../woa-portal-component/internal/portalcomponent/comm/old_admin/model/i18n/fixed_text_i18n.go#L1773)；workbench [fixed_text_i18n.go:1781](../../woa-portal-workbench/internal/portalworkbench/comm/old_admin/i18n/fixed_text_i18n.go#L1781)
规则：通用代码质量 > 过期注释与未用参数
忽略：否

8. [建议] 通用 **`rebuildCorpus` 对空/nil 语料无保护**：new 分支空表整表替换生效语料，audit 空 shadow 使每旧 key 都报 diff，`buildTextMap` 未判 word nil 可在回调中 panic。建议发布前校验非空/元素非 nil，空表保留上一份并告警一次。
位置：同问题 2 的四仓 `rebuildCorpus` 行
规则：通用代码质量 > 空语料无保护
忽略：否

9. [建议] GC6 **`I18nTemplate` 返回已发布语料内部 map 引用**，获得者可用 `I18N.Set` 原地修改已发布表，与「发布后不再修改」不变式冲突（现调用方仅读取，潜伏风险；本次发布语义变更后放大）。建议返回深拷贝并审计调用方。
位置：main [fixed_text_i18n.go:1791](../../woa-portal-main/internal/comm/old_admin/i18n/fixed_text_i18n.go#L1791)；panel [fixed_text_i18n.go:1057](../../woa-portal-panel/internal/portalpanel/comm/old_admin/i18n/fixed_text_i18n.go#L1057)；component [fixed_text_i18n.go:1796](../../woa-portal-component/internal/portalcomponent/comm/old_admin/model/i18n/fixed_text_i18n.go#L1796)；workbench [fixed_text_i18n.go:1804](../../woa-portal-workbench/internal/portalworkbench/comm/old_admin/i18n/fixed_text_i18n.go#L1804)
规则：Go 并发与控制流 > GC6 共享数据须同步（潜伏风险降级建议）
忽略：否

10. [建议] 通用 **Watch 先读初值回调、后注册监听，存在变更丢失窗口**：SDK `addKeyListener` 仅 PushBack 不回放当前值，窗口内变更永久丢失直至下次变更（Diff 监听同）。建议先注册再读值回调，或注册后重读比对。
位置：main [multilang_corpus_conf.go:62](../../woa-portal-main/internal/conf/multilang_corpus_conf.go#L62)；panel [multilang_corpus_conf.go:62](../../woa-portal-panel/internal/conf/multilang_corpus_conf.go#L62)；component [multilang_corpus_conf.go:64](../../woa-portal-component/internal/portalcomponent/conf/multilang_corpus_conf.go#L64)；workbench [multilang_corpus_conf.go:49](../../woa-portal-workbench/internal/portalworkbench/conf/multilang_corpus_conf.go#L49)
规则：通用代码质量 > 初始化时序
忽略：否

11. [建议] LOG1 **无 ctx 入口 `GetI18nMsg` 审计/未命中 warn 不带 request-id/traceid**。建议请求路径统一走 `GetI18nMsgFromContext`，无 ctx 入口在注释中限定启动期/离线使用。
位置：main [fixed_text_i18n.go:1818](../../woa-portal-main/internal/comm/old_admin/i18n/fixed_text_i18n.go#L1818)；panel [fixed_text_i18n.go:1084](../../woa-portal-panel/internal/portalpanel/comm/old_admin/i18n/fixed_text_i18n.go#L1084)；component [fixed_text_i18n.go:1823](../../woa-portal-component/internal/portalcomponent/comm/old_admin/model/i18n/fixed_text_i18n.go#L1823)；workbench [fixed_text_i18n.go:1831](../../woa-portal-workbench/internal/portalworkbench/comm/old_admin/i18n/fixed_text_i18n.go#L1831)
规则：日志规范 > LOG1 未包含 request-id/traceid 须用 Ctx 日志
忽略：否

12. [建议] 通用 **核心三态逻辑无单测**（`ParseCorpusMode/SetCorpusMode/SetCorpusDiffOverrides/rebuildCorpus`），问题 1 映射断裂正因无门禁。建议表驱动补：三态全映射（含大小写/空白）、坏 Diff 保旧、同 raw 幂等、切换与并发回调（`-race`）。
位置：同问题 1 的四仓 `ParseCorpusMode` 行
规则：通用代码质量 > 关键逻辑无单测
忽略：否

**panel 特有**

13. [建议] GO4 **迁移测试两函数超长**：`TestBuildFinalEntries` 133 行、`TestMergeAndEnrich` 119 行（admin 原文件迁移、表格内联，按迁移范围降级）。建议用例表提取或拆子测试。
位置：panel [item_test.go:14](../../woa-portal-panel/internal/portalpanel/comm/old_admin/tab_bar/item_test.go#L14)、[item_test.go:148](../../woa-portal-panel/internal/portalpanel/comm/old_admin/tab_bar/item_test.go#L148)
规则：Go 代码风格与命名 > GO4 单函数 >60 行
忽略：否

14. [建议] 通用 **`TestMergeAndEnrich` 弱断言**：仅比长度后逐项 DeepEqual，`want=nil` 用例无法区分 nil 与空切片，与同文件严格断言不一致。建议补 `(got==nil)==(want==nil)` 或整体 DeepEqual。
位置：panel [item_test.go:255](../../woa-portal-panel/internal/portalpanel/comm/old_admin/tab_bar/item_test.go#L255)
规则：通用代码质量 > 弱断言
忽略：否

**component 特有**

15. [建议] 通用 **DAO 迁移用例空表无行为断言**（admin 照搬，删错 SQL/无操作更新可假绿）：`DeletePackageVersionByIdAndAppID`（269）、`SortDeletePackageVersionByIDs`（558）、`UpdatePackageVersionByID`（602）、`BatchUpdatePackageVersionStatus`（640）、`BatchUpdatePackageVersionStatusByStatus`（686）、`SortDeletePackageVersionByAppID`（722，`args.ids` 从未传入）。建议先造数、调用后查行断言目标与非目标行。
位置：component [app_package_dao_impl_test.go:269](../../woa-portal-component/internal/portalcomponent/infra/dao/app_package/app_package_dao_impl_test.go#L269)
规则：通用代码质量 > 无行为断言的空操作用例
忽略：否

16. [建议] 通用 **恒真/弱断言残留**：`len(all)>=0` 恒真且硬编码 ids `{1,2}`（1365-1366）、种子错误 `_,_` 吞没且结果丢弃（306）、`TestNewAppPackageDaoImpl` 无断言（771）、`TestGetNotificationCountByUserIdAndAppIds` 名实不符（1522）、appID=0 全量仅断言 `len>=1`（1493）。建议回填字段断言，空用例/名实不符删除。
位置：component [app_package_dao_impl_test.go:1366](../../woa-portal-component/internal/portalcomponent/infra/dao/app_package/app_package_dao_impl_test.go#L1366)
规则：通用代码质量 > 恒真断言/弱断言；GS1 err 吞没
忽略：否

17. [建议] 通用 **Suite shim 清理不全与顺序依赖**：`TearDownTest` 只 TRUNCATE 主表，尾部独立测试以 `_clean(false)` 入场仅 defer 清理，单独 `-run`/前序失败易污染。建议统一清理三表、入场先 `_clean(true)`。
位置：component [app_package_dao_impl_test.go:76](../../woa-portal-component/internal/portalcomponent/infra/dao/app_package/app_package_dao_impl_test.go#L76)
规则：通用代码质量 > 共享状态污染/未清理数据
忽略：否

18. [建议] 通用 **Suite shim 无 `t.Run` 隔离且全局 stub 无 defer 恢复**：同一 `*testing.T` 顺序直调，任一 panic 中断其后全部用例并跳过该方法 TearDown；`testMainMysqlStub` 手动 Reset（如 193 行起）panic 时泄漏。建议 `t.Run` 包裹 + `defer Reset`。
位置：component [app_package_dao_impl_test.go:124](../../woa-portal-component/internal/portalcomponent/infra/dao/app_package/app_package_dao_impl_test.go#L124)
规则：通用代码质量 > 全局桩未恢复、共享状态污染
忽略：否

19. [建议] GO4 **迁移 Suite 方法超长**：`BatchCreatePackageVersion` 76 行、`GetPackageVersionListByQueryParam` 93 行且三例重名 002。建议提取数据构造或拆分场景。
位置：component [app_package_dao_impl_test.go:138](../../woa-portal-component/internal/portalcomponent/infra/dao/app_package/app_package_dao_impl_test.go#L138)、464
规则：Go 代码风格与命名 > GO4 单函数 >60 行
忽略：否

20. [建议] GS1 **`TestUpdatePackageVersionMtime` 造数吞错**：裸 SQL 造数（硬编码 id 9999）错误以 `_,_` 吞没，造数失败时更新不存在行仍可 err 为 nil。建议断言造数 err 并查 mtime 变化。
位置：component [app_package_dao_impl_test.go:1167](../../woa-portal-component/internal/portalcomponent/infra/dao/app_package/app_package_dao_impl_test.go#L1167)
规则：Go 安全编码 > GS1 err 吞没
忽略：否

21. [建议] 通用 **filestore `shouldFix=false` 死期望**：提前 return 跳过 DecodeKey，前两条用例的 `expectedKey/expectedStoreID/expectedPrefix` 永不验证（含冒号段 StoreID 完整解码未真正断言）。建议该分支同样 Decode 并断言三字段。
位置：component [store_rpc_test.go:101](../../woa-portal-component/internal/portalcomponent/domain/service/filestore/store_rpc_test.go#L101)
规则：通用代码质量 > 弱断言/失效断言
忽略：否

22. [建议] 通用 **filestore 注释声称覆盖与实际不符**：全表无 `shouldFix=true` 用例，V4 重编码与 countryCode 分支无覆盖。建议补可达中间态用例，或确认不可达后删生产死分支并修正注释。
位置：component [store_rpc_test.go:230](../../woa-portal-component/internal/portalcomponent/domain/service/filestore/store_rpc_test.go#L230)
规则：通用代码质量 > 关键逻辑无单测/注释与覆盖不符
忽略：否

23. [建议] 通用 **`GetPackageStoreKey` 成功路径未断言 StoreKey**：fake PO 未设 StoreKey 且仅断言 Version，DTO 映射写空不会被发现。建议设 StoreKey 并断言响应。
位置：component [grpc_offline_package_test.go:102](../../woa-portal-component/internal/portalcomponent/endpoint/grpc/biz_handler/grpc_offline_package_test.go#L102)
规则：通用代码质量 > 关键字段弱断言
忽略：否

**workbench 特有**

24. [建议] 通用 **迁移用例弱断言三处**：`overWriteI18nData` 仅断言 `len!=0`（58，替换失效也能过）；`getBlockTypeIdFromWorkbenchContent` 为 TODO 占位，`want*` 从未断言（98）；`calcWorkbenchIsNewByBaseline` fallback 同义反复（357）。建议逐字段断言。
位置：workbench [workbench_test.go:58](../../woa-portal-workbench/internal/portalworkbench/domain/old_admin/workbench/workbench_test.go#L58)
规则：通用代码质量 > 弱断言/占位用例
忽略：否

25. [建议] GS1 **测试内 err 以 `_,_` 丢弃**：`GetBlockPoint` 与两次 `Marshal`；`workbench_test.go:133` 的 `Marshal(got)` err 丢弃致误判。建议接收 err 并 `t.Fatalf`。
位置：workbench [workbench_json_test.go:42](../../woa-portal-workbench/internal/portalworkbench/comm/old_admin/custom_workbench/workbench_json_test.go#L42)
规则：Go 安全编码 > GS1 err 吞没
忽略：否

26. [建议] GO4 **迁移测试函数超长三处**：`TestAssembleWideFromMobileHeaderAndPC` 74 行、`TestUpdateCustomWorkbenchDTO_JSON_ApproversOmitVsEmpty` 67 行、`TestImportedArticleListDraft_ArticlesOwnedByNewBlock` 79 行，均未表驱动。建议拆分或抽 helper。
位置：workbench [workbench_json_test.go:73](../../woa-portal-workbench/internal/portalworkbench/comm/old_admin/custom_workbench/workbench_json_test.go#L73)；另 `workbench_update_approvals_json_test.go:14`、`workbench_import_scope_test.go:19`
规则：Go 代码风格与命名 > GO4 单函数 >60 行
忽略：否

27. [建议] 通用 **`patchDefaultSettingSwitches` 默认打桩掩盖未打桩路径**：可见性默认全可见、初始化默认全已初始化、内容默认必然存在，未显式覆盖用例断言初始化/可见性/半成品过滤时易假绿。建议默认改为未打桩即失败或返回未初始化/ErrNoRows（现有显式覆盖用例不受影响）。
位置：workbench [main_test.go:70](../../woa-portal-workbench/internal/portalworkbench/domain/old_admin/workbench/main_test.go#L70)
规则：通用代码质量 > 全局默认打桩掩盖未打桩路径
忽略：否

28. [建议] 通用 **包级全局共享且 Reset 依赖自觉调用**：`ctx/customStub/s` 共享，任一用例改字段/漏 Reset 污染后续；`overWriteI18nData` 结尾才 Reset、无 defer（61），panic 时泄漏。建议局部构造 + `defer CustomPatchReset`。
位置：workbench [main_test.go:16](../../woa-portal-workbench/internal/portalworkbench/domain/old_admin/workbench/main_test.go#L16)
规则：通用代码质量 > 全局变量污染/用例顺序依赖
忽略：否

29. [建议] 通用 **`resetTestRedis` 不删键、清理名不副实**：仅复位补丁不删 Redis 键，builder 未保留故 `Clean()` 从未执行；排序缓存 920001/920002 从不 Del，同进程 `-count=2` 必失败；kim_comp 同模式且注释与实际不符。建议 builder.Clean() 或显式 Del。
位置：workbench [cache/main_test.go:26](../../woa-portal-workbench/internal/portalworkbench/infra/cache/main_test.go#L26)、`cache_test.go:89`、kim_comp `main_test.go:82`
规则：通用代码质量 > cleanup 缺失（Redis key 残留）
忽略：否

30. [建议] 通用 **kim_comp 运行盐隔离不彻底**：`UnixNano%1e9` 每秒周期重复，`salt*1000+n` 在 n≥1000 碰撞；`TestCreateBlockConfigs` 复用 `uniqueBlockID(5)` 与写失效用例同一 blockId，残留可污染预热。建议完整纳秒+进程号并保证序号不重叠。
位置：workbench [service_test.go:21](../../woa-portal-workbench/internal/portalworkbench/infra/cache/kim_comp_custom_workbench_block_config/service_test.go#L21)、289
规则：通用代码质量 > 时间随机 flaky/共享 Redis 残留
忽略：否

### 总结

| 级别 | 数量 |
|------|------|
| 必须修复 | 0 条未处理（原 5 条：4 条已修复、1 条已忽略；分仓口径 main 2 / panel 2 / component 3 / workbench 5 共 12 处） |
| 建议优化 | 25 条（覆盖 46 处：main 7 / panel 9 / component 16 / workbench 14） |
| 已忽略 | 1 项（问题 3，见修订记录；正式切流前仍须处置） |

**CR 结论**：通过（必须项已清零：4 条已修复、1 条经确认忽略；建议项保留待分诊。注：修复改动尚在开发分支工作区、未提交，提 MR 前需提交并按门禁重跑 CR 确认）
