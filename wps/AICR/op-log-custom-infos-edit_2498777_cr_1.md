# op-log-custom-infos-edit_2498777_cr_1

## CR 审查报告

**审查范围**：两个仓库的同一需求分支 `feat_op_log_custom_infos_edit`（ONES-2498777）

- **woa-portal-panel**（`D:\WorkCode\woa-portal-panel`，6 个文件）：

`internal/model/i18n/lang_words_gen.go`、`internal/portalpanel/comm/old_admin/i18n/lang.go`、

`internal/portalpanel/comm/old_admin/i18n/lang_words_gen.go`、`internal/portalpanel/comm/old_admin/op_log/log_event.go`、

`internal/portalpanel/comm/old_admin/tab_bar/item_custom_info.go`、`internal/portalpanel/domain/old_admin/old_navbar_service.go`

- **woa-init-job**（`D:\WorkCode\woa-init-job`，8 个文件）：

`internal/rollingscript/engine/svr_admin_fixscript.go`、`internal/rollingscript/engine/svr_admin_inittask.go`、

`internal/rollingscript/service/admin/fixscript/init_tab_bar_config/init.go`、

`internal/rollingscript/service/admin/inittask/op_log/admin_op/model.go`、

`internal/rollingscript/service/admin/inittask/op_log/admin_op/op_log_dynamic_i18n_test.go`、

`internal/rollingscript/service/admin/inittask/op_log/admin_op/op_log_tab_bar_config_i18n.go`、

`pkg/multilang/lang.go`、`pkg/multilang/lang_words_gen.go`

**审查模式**：增量审查（三点 diff，`git diff master...HEAD`）。woa-portal-panel 为 subagent 并行审查（2 个 subagent），woa-init-job 为主 agent 串行审查 + 构建/用例验证。

**涉及规则**：Go 编码风格（GO1-GO11）、Go 安全编码（GS1-GS26）、并发与控制流（GC1-GC12）、场景组（S1-S2）、安全规范（SEC1-SEC24）、复用与设计（R1-R4）、错误处理与日志规范（L1-L6/E1-E2/G1-G6/LOG1-LOG14）、通用代码质量

> 说明：第二节（woa-init-job）的文件属于同级仓库，链接会跨仓库失效，因此该节以 `路径:行号` 形式标注，仓库根为 `D:\WorkCode\woa-init-job`。

### 问题列表

#### 一、woa-portal-panel

##### [必须]

1. [必须] 通用 old_navbar_service.go:2636 **旧名称多语言读取失败后继续比对，会把「名称没变」误报成「所有语种都是本次新增」，审计数据与事实不符**。`fillItemCustomInfosI18n` 失败时直接 return，`oldCustomItems[*].I18nItems` 必然为 nil，`buildCustomNameChanges` 逐语种取到的 `originName` 全是 `""`，于是每个语种都生成一条 `origin="" → new=当前名称` 的变更明细。建议把「旧名称是否可用」显式传给上报函数：失败时只上报图标变更（`icon_changes`），名称明细整体跳过；宁可少记也不要记错，并保留 `log.ErrorCtx` 留痕。

规则：通用审查准则 > 审计明细数据正确性（降级不得产出与事实不符的记录）

忽略：否

修复状态：已修复（`oldNamesAvailable` 标记 + 降级时跳过名称比对，只保留图标明细并以 `entry_name` 老格式兜底上报；`log.WarnCtx` 提升为 `log.ErrorCtx`）

```go
if fillErr := s.fillItemCustomInfosI18n(ctx, oldCustomItems); fillErr != nil {
    log.WarnCtx(ctx, "BatchUpdateItemCustomInfos, fill old custom info i18n err: %v", fillErr)
}
```

1. [必须] GO4 old_navbar_service.go:3203 `BatchUpdateItemCustomInfoPOs`** 由 master 的 55 行增至 71 行，已超过单函数 60 行阈值**。本次新增的「按入参顺序重建旧自定义入口」整块与前面的主流程职责不同，建议抽成独立 helper（如 `buildOldItemCustomInfos(itemCustomInfos, dbItemCustomInfoPOs)`），把主流程压回 55 行左右；抽出的 helper 同时可以按 id 对齐而不是按下标对齐（见第 11 项）。

规则：Go 代码风格与命名 > GO4 单函数 >60 行 拆分或提取结构体

忽略：否

修复状态：已修复（抽出 `buildOldItemCustomInfos` 与 `remapCustomInfoItemIds`，函数回落到 53 行 / 41 行有效代码）

```go
func (s *NavbarService) BatchUpdateItemCustomInfoPOs(ctx context.Context, operator *lib_mod.Identity, clientType int64, itemCustomInfos []*tab_bar.ItemCustomInfo) (oldItemCustomInfos []*tab_bar.ItemCustomInfo, err error) {
```

##### [建议]

1. [建议] 通用 lang_words_gen.go:27858 **生成文件混入 580 行与本需求无关的语料（29 个 **`chat_file_auto_clean_notify_*`** key × 20 语种），仓库内无任何 Go 代码引用**。本需求真正用到的 `i18n_lang_code_*` 词条在 master 已存在，本次并未新增，因此这 580 行属于重新执行 `tri multilang generate` 时从平台空间一并拉入的其它需求语料；`internal/portalpanel/comm/old_admin/i18n/lang_words_gen.go` 有逐行相同的第二份。建议与多语言平台确认归属，能剥离就剥离，避免 1160 行 diff 噪音并降低与其它分支同文件冲突的概率（两份文件必须保持字节一致）。

规则：通用代码质量 > 变更范围最小化（无关生成内容混入 MR）

忽略：否

```go
newWordGen("ar-SA", "chat_file_auto_clean_notify_action_delete", "حذف"),
newWordGen("zh-CN", "chat_file_auto_clean_notify_chat_group", "群聊"),
```

1. [建议] 通用 lang.go:111 `I18nLangCodeItIt → "i18n_lang_code_it_it"`** 是无效映射：生成文件里该 key 的条目数为 0**（其余 19 个 `i18n_lang_code_*` key 各有 19 条，仅缺 zh-TW 行）。因此 `LangCodeToNativeText(it-IT)` 两次 `GetI18nMsg` 都拿到空串，最终落到 `LangCodeToText` 输出中文硬编码「意大利语」，与第 89-90 行新增注释「必须覆盖 AllLangCode 的全部语种」相冲突。建议二选一：在多语言平台补齐 `i18n_lang_code_it_it`（至少 zh-CN/en-US）后重新生成；或在注释里写明 it-IT 目前只能回退中文名，避免后来者误以为该 key 生效。

规则：通用代码质量 > 多语言词条完整性（新增 key 须在生成文件中真实存在）

忽略：否

```go
I18nLangCodeItIt: "i18n_lang_code_it_it",
```

1. [建议] 通用 lang.go:132 `LangCodeToNativeText`** 的第二级「回退简体中文」不可达，属死代码**。`GetI18nMsg` 内部已在子 locale 缺失时用 `GetDefaultLangText` 兜底（`defaultMLangOrder` 首位是 zh-CN），且启动时 `InitI18nInfo(true)` 会把缺失语种回填默认语言，所以第 129 行对已存在的 key 不会返回空串；注释举例的 it-IT 实际走的是最后一行 `LangCodeToText`，不是这段逻辑。建议删掉第二次 `GetI18nMsg` 调用，并让注释与实际链路一致。

规则：通用代码质量 > 冗余/不可达逻辑；GO3 注释须说明「为什么」且与实际行为一致

忽略：否

```go
// 自身 locale 没有词条时回退简体中文
if text := GetI18nMsg(key, MLangZhCn); text != "" {
```

1. [建议] 通用 log_event.go:10 `CustomNameChange.Lang`** 的注释与实现不一致**：注释写「由上报方按操作人语言渲染好」，实际唯一构造点（old_navbar_service.go:2736）用的是 `LangCodeToNativeText`，即语言本族名（English / 日本語 / Русский），不随操作人语言变化。建议按实际语义改写注释，并注明 it-IT 等缺词条语种会退化为中文名。

规则：通用代码质量 > 注释与实现一致；GO3 注释须准确描述行为

忽略：否

```go
// Lang 为语言展示名，由上报方按操作人语言渲染好；Origin 为空表示该语言原来没有自定义名称。
Lang   string `json:"lang"`
```

1. [建议] 通用 log_event.go:28 **PC 审计结构新增的两个切片字段没有 **`omitempty`**，nil 时序列化为 **`null`。上报函数只在两者不同时为空时才写日志，因此「只改名称」时 `icon_changes` 必为 `null`；本文件既有可选字段（如第 54-55 行 `config_name`/`visible_scope`）都带 `omitempty`。init-job 侧新 parser 已用 `data.icon_changes && ...` 容忍 null，但审计 detail 是跨服务的公共数据，建议补 tag 或在构造时初始化为空切片，避免下游按数组解析时踩坑。

规则：通用代码质量 > 数据契约稳健性（nil slice 序列化为 null）

忽略：否

```go
IconChanges []*CustomIconChange `json:"icon_changes"`
Changes     []*CustomNameChange `json:"changes"`
```

1. [建议] 通用 log_event.go:42 **移动端审计结构存在同样问题：**`icon_changes`**/**`changes`** 未加 **`omitempty`。移动端只改名称时 detail 中必然出现 `"icon_changes":null`，建议与 PC 同步处理，保证两套结构字段形态一致。

规则：通用代码质量 > 数据契约稳健性（nil slice 序列化为 null）

忽略：否

```go
IconChanges []*CustomIconChange `json:"icon_changes"`
Changes     []*CustomNameChange `json:"changes"`
```

1. [建议] 通用 item_custom_info.go:117 **新增的私有函数 **`getCustomItemLogName`** 只是原样转发导出的 **`GetCustomItemLogName`**，属纯冗余包装**，注释「内部调用入口」也未说明任何额外语义；包内唯一调用点（第 93 行）可直接调用导出函数。建议删除该包装。

规则：通用代码质量 > 冗余代码（无逻辑包装函数）；复用与设计 > GO8 已有实现即复用

忽略：否

```go
func getCustomItemLogName(i18nItems []*ItemCustomNameI18n, langCode i18n_mod.I18nLangCode) string {
	return GetCustomItemLogName(i18nItems, langCode)
}
```

1. [建议] 通用 old_navbar_service.go:2741 **名称比对只遍历本次提交的语种（**`newItem.I18nItems`**），仅存在于旧数据的语种不会进入比对**，导致「某语言被删除/清空」这类变更漏报，与 `CustomNameChange` 注释「Origin 为空表示该语言原来没有自定义名称」的增/删语义不对称。建议取新旧两侧语种的并集再比对：`customInfoChangeLangCodes(append(oldI18nItems, newItem.I18nItems...))`。

规则：通用代码质量 > 变更比对覆盖度（删除/清空须能与新增区分上报）

忽略：否

```go
for _, langCode := range customInfoChangeLangCodes(newItem.I18nItems) {
```

1. [建议] 通用 old_navbar_service.go:3281 **旧入口列表按下标与新入参对齐，原先的 **`continue`** 会静默破坏下标一一对应**：一旦某条 PO 查不到被跳过，后续 `buildCustomIconChanges`/`buildCustomNameChanges` 从该位置起会拿 A 入口的旧名称/旧图标去比 B 入口，写出张冠李戴的审计（当前上游 `len(ids) == len(dbPOs)` 校验使该分支基本不可达，但 DAO 过滤/去重或数据异常时就会静默出错）。建议改为保位对齐（缺失追加 nil 占位），或映射失败直接返回错误；更稳妥的做法是按 id 匹配而非下标对齐。

规则：通用代码质量 > 新旧数据对应关系不得用 continue 破坏下标一一对应

忽略：否

修复状态：已修复（`buildOldItemCustomInfos` 按下标保位、查不到时留 nil 占位；`buildCustomNameChanges` 对 nil 旧入口跳过比对，避免把「旧值未知」当成「原来没有名称」上报）

```go
po, ok := dbItemCustomInfoPOMap[itemCustomInfo.Id]
if !ok {
    continue
}
```

#### 二、woa-init-job

##### [必须]

1. [必须] 通用 `internal/rollingscript/engine/svr_admin_fixscript.go:419` **把 master 上已上线、**`Skip: false`** 的存量修复脚本 **`init_tab_bar_config.New("20261125002")`** 改成了永久 **`Skip: true`**，且没有任何注释说明原因与重开条件**。该脚本由 `feat_tab_bar_policy`（master）引入，作用是给存量企业补默认策略并回填企业模板行；永久跳过意味着存量和新建环境都不再执行这段修复，属于静默停用其它特性的数据修复，和本分支同一组提交里的「串行执行防间隙锁死锁」改造直接矛盾（既然已改成串行，就没有再永久禁用的理由）。建议二选一：改回 `Skip: false` 依赖串行修复；或写明原因、生效范围与重开条件（例如 `Skip: !mgr.cfg.IsPrivate()` 这类条件跳过）。

规则：通用审查准则 > 变更安全（不得静默停用已上线的存量数据修复脚本）

忽略：否

修复状态：已按「保留 Skip + 注释说明」处理。已核实 portal-panel 侧有懒加载兜底（`navbar_config_service.go` 的 `ensureDefaultTabBarConfig`，读写链路任意请求都会触发建行），存量数据无需脚本批量修复；本次在原位补了注释，写明懒加载兜底、串行化已修复死锁、执行体保留不删供后续复用。

```go
// 该脚本给存量企业补默认策略并回填企业模板行，现由 portal-panel 的懒加载兜底替代：
// 导航栏配置读写链路会 ensureDefaultTabBarConfig（任意请求都可能触发建行）……
Task: init_tab_bar_config.New("20261125002", mgr.jobSvr.PortalDB),
Skip: true,
```

1. [必须] GC1 `internal/rollingscript/service/admin/fixscript/init_tab_bar_config/init.go:58` **后台 goroutine 仍是裸 **`go func()`**，panic 会直接打挂 init-job 进程**。本次已经改动了 goroutine 内的 ctx（`context.WithoutCancel`），顺手收敛成本很低：仓库自带 `pkg/util.SafeGo`（`internal/rollingscript/engine/rolling_script.go` 等已在用）。另注意第 52 行注释「进程退出时 goroutine 仍会被带走」正是缺少可观测/可取消收尾的体现，建议改用带 recover 的封装并保留现有日志。

规则：Go 并发与控制流 > GC1 直接 go func()（须用 util.SafeGo 等带 recover 封装）

忽略：否

修复状态：已修复（改用 `util.SafeGoV2(runCtx, &util.SafeGoInfo{...}, func(){...})`：既带 recover，又用 runCtx 让 panic 日志保留 traceid，而不是 `SafeGo` 里的无 ctx 日志；临时单测注入 nil DAO 触发 panic，确认 panic 被兜住且打出带堆栈的 `[SafeGo] ... run panic` 日志，进程未退出）

```go
runCtx := context.WithoutCancel(ctx)
go func() {
    if runErr := s.run(runCtx); runErr != nil {
```

##### [建议]

1. [建议] 通用 `internal/rollingscript/service/admin/fixscript/init_tab_bar_config/init.go:97` `failed`** 只累加不产生任何失败信号，**`run`** 结尾仍 **`return nil`**，失败 pair 不会被重试**。`OnExec` 是「起 goroutine 后立即返回 nil」，引擎看不到任何错误，所以这里统计出的 `failed=N` 只出现在 Info 日志里；而第 71 行注释「失败项 config_id 仍为 0，重跑会被重新拉到」实际要求人工重跑（引擎已把脚本标记完成）。建议：`failed > 0` 时用 `log.ErrorCtx` 输出汇总并显式写明「需人工重跑」，同时把 `done` 日志的 `pairs` 与 `failed` 分开表述，避免运维误判为全部成功。

规则：通用代码质量 > 失败可见性（统计了失败却不上报失败状态）

忽略：否

```go
failed++
log.ErrorCtx(ctx, "[init_tab_bar_config] pair failed comp_id=%d client_type=%s err=%v", ...)
```

1. [建议] 通用 `pkg/multilang/lang_words_gen.go:20425` **生成文件新增 1280 行中约 1220 行与本需求无关（53 个 key）**：`woa_admin_chat_manage_*`（自定义表情等）、`woa_admin_file_control_script_auto_delete_*`（自动清理）、`woa_official_app_group_chain_assistant_*` 等，仓库内均无 Go 代码引用；本需求只用到 `woa_admin_tab_bar_config_script_custom_info_icon`/`_change` 两个 key（另有 `pc/app_custom_infos` 的译文微调）。同时该次生成还引入了 `newWordGenWithPlurals` + `multilang.PluralData`（另一特性的复数支持）。建议确认这批语料归属（多半是同一 admin 空间里其它需求的词条），与对应分支协同后再提交，降低与其它 MR 的同文件冲突。

规则：通用代码质量 > 变更范围最小化（无关生成内容混入 MR）

忽略：否

```go
newWordGen("ar-SA", "woa_admin_chat_manage_create_custom_emoji_group", "إضافة مجموعة الرموز التعبيرية"),
newWordGen("ar-SA", "woa_admin_file_control_script_auto_delete_add", "تمت إضافة مهمة التنظيف التلقائي: ..."),
```

1. [建议] R1 `internal/rollingscript/service/admin/inittask/op_log/admin_op/model.go:556` **移动端 parser 与桌面端 parser（525 行起）约 45 行逐行重复，只有兜底词条 key 不同**（`..._script_app_custom_infos` / `..._script_pc_custom_infos`）。建议用一个公共片段做常量拼接（const 字符串可以直接 `+`），或抽成带 fallback key 参数的模板，避免后续改一处漏一处。

规则：复用与设计 > R1 大段与仓库内其它文件高度相似（CV）

忽略：否

```go
ScriptTabBarConfigPcCustomInfos  = `function parser(MetaData) { ... i18next.t('woa_admin_tab_bar_config_script_pc_custom_infos', ...) }`
ScriptTabBarConfigAppCustomInfos = `function parser(MetaData) { ... i18next.t('woa_admin_tab_bar_config_script_app_custom_infos', ...) }`
```

1. [建议] 通用 `internal/rollingscript/service/admin/inittask/op_log/admin_op/model.go:542` `origin`** 为空时文案不可读**：词条 `woa_admin_tab_bar_config_script_custom_info_change` 是「原{{lang}}【{{origin}}】更换为【{{new}}】」，而首次给某语言补名称时 `origin` 为空，渲染结果就是「原英文【】更换为【Search】」（测试用例里也固化了 `原日文【】更换为【検索1】`）。建议在 parser 里按 `origin === ''` 走「新增」分句（或补一条 `_custom_info_add` 词条），让审计详情读起来是「新增英文【Search】」。

规则：通用审查准则 > 面向终端用户的展示文案须可读（审计日志为终端展示）

忽略：否

```javascript
return tr('woa_admin_tab_bar_config_script_custom_info_change', {lang: item.lang, origin: item.origin, new: item.new});
```

### 总结

| **级别**  | **数量**                                                               |
| ------- | -------------------------------------------------------------------- |
| 必须修复    | 4 项（portal-panel 2 项已修复 / init-job 2 项已修复，其中第 12 项按「保留 Skip + 注释」处理） |
| 建议优化    | 13 项（portal-panel 9 项，其中第 11 项已随第 2 项修复 / init-job 4 项待处理）           |
| 已忽略（前次） | 0 项                                                                  |

### 已核实无问题的点（供参考，不计入问题列表）

**woa-portal-panel**

- 错误处理：新增两处 `log.WarnCtx(ctx, "... err: %v", err)` 与同文件既有写法一致（687/2122 行），`log` 与 `klog` 混用是文件既有状况；错误分支均为向上透传到 gRPC 边界统一打印，符合 L2 豁免。
- 破坏性变更：`BatchUpdateItemCustomInfoPOs`、`tab_bar.ExtractCustomItemLogNames` 签名变更后全仓各仅 1 处调用且均已适配（含测试无残留）。
- 新旧数据来源：`oldCustomItems` 的 PO 来自 DAO 独立对象，后续 `replaceItemCustomInfoId` 改写 id 不会污染旧数据；此时入参 id 尚未被改写，按 id 取旧 PO 是对的。
- 图标比对：管理端读取路径（`GetItemCustomInfos` → `CvtItemCustomInfoPoToVo`）返回的是 store_key，未走 `ConvertItemCustomInfosIcon2Url`（该转换只用于客户端渲染的 `customReplaceTabBarItems`），因此 store_key 与 store_key 比对不会误判为「图标已变更」。
- 日志内容：`changes` 的 lang 按固定 `AllLangCode` 顺序输出，结果稳定可复现；变更行内无 err 吞没、无 map 未 comma-ok、无循环闭包变量、无嵌套 >2 层。

**woa-init-job**

- 构建与用例：`go build ./...` 通过（GOCACHE 置于 `%TEMP%\gocache-woa-init-job`）；`go test ./internal/rollingscript/service/admin/inittask/op_log/admin_op/ -run TestDynamicChineseParam -count=1` 通过（node v24.22.2，覆盖图标变更、仅改名、老记录兜底、词条缺失回退四条新路径）；`init_tab_bar_config` 包测试可正常编译。
- `context.WithoutCancel(ctx)` 的引入方向正确，注释也解释了「父 ctx 取消」与「进程退出」两种情况的差异，属于对原实现的真实修复。
- 串行化改造的价值成立：每个 pair 的事务是 `SELECT ... FOR UPDATE` + `INSERT` + `UPDATE`，普通索引上的间隙锁与插入意向锁确实会互撞，注释里的 Error 1213 说明与改动一致；`configSdk` 并发开关的删除没有遗留引用。
- 新增的两个 init 脚本序号（`20261202002` / `20261202003`）在本仓库内唯一，注释解释了「已执行过的序号不会重跑，必须换新序号」；`Skip: !IsYunDocLite()` 与 op key `admin_op.woa_tab_bar_config.*` 的使用方（portal-panel 的 `IsYunDocLite` 分支）一致。
- 空译文防御正确：`resourceMap`/`scriptMap` 跳过空值，避免空串覆盖平台已有译文，注释里的 `" ;  ;  ; "` 场景描述与实现相符。
- `op_log_dynamic_i18n_test.go` 是 master 上已有的测试资产，本次为扩展而非新增临时用例，符合团队「非 DAO 层临时验证测试跑通即删」规则的前提；审查过程中未新增或遗留任何测试文件，工作区无构建缓存/产物（`git status` 干净）。

> 环境说明：验证期间 portal-panel 工作区曾被并发切换到 `bugfix_tab_bar_policy`（该分支自身编译不过），导致当时的构建结论不稳定；回到 `feat_op_log_custom_infos_edit` 后已重新验证：`go build ./internal/portalpanel/...`、`go vet ./internal/portalpanel/domain/old_admin/` 均通过。第 1 项的修复另用临时单测覆盖了「旧名称不可用（不上报名称明细、仅 `entry_name` 兜底）」「名称未变（不写审计）」「名称变化（上报 1 条明细）」三条路径，跑通后已删除测试文件，工作区只剩 `old_navbar_service.go` 的改动。
