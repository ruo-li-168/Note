# grpc-enrichhomepage-from-op_cr_merged（ONES-2467417）

## CR 审查报告（cr_1 + cr_2 合并版）

**审查对象**：分支 `bugfix_grpc_enrichhomepage_from_op`（领先 `master` = `837fa8823b13a0bcf02b38aed82531e592fa8632` 共 10 个提交）

**审查范围**：master...HEAD 三点 diff，11 文件 +402/-35 —— internal/grpc/app.go、internal/grpc/app_homepage_enrich_test.go、internal/model/app/app_model.go、internal/model/app/app_model_homepage_test.go、internal/dao/app/app_dao_impl.go、internal/service/app/apply.go、internal/service/app/workspace_apps.go、internal/service/isvapp/apply.go、internal/service/isvapp/service.go、internal/service/isvapp/version.go、internal/service/service_event.go

**审查模式**：增量审查。第一轮为单文件 90 行改动，主 agent 串行审查；第二轮为全量 diff，subagent 并行审查（service 层分片返回 5 项、经逐条核验后合并；grpc/model/dao 分片超时终止，该分片由主 agent 独立复核，含构建、`-race` 单测与 SDK/DDL/IDL 源码核对）

**涉及规则**：Go 编码（GO1-GO11）、安全编码（GS1-GS26）、并发与控制流（GC1-GC12）、场景组（S1-S2）、复用与设计（R1-R4）、错误处理与日志（L1-L6/E1-E2/G1-G6/LOG1-LOG14）、数据库与 SQL（D1/SQL1-SQL18）

**本报告**：由 `grpc-enrichhomepage-from-op_cr_1.md` 与 `grpc-enrichhomepage-from-op_cr_2.md` 合并而成，含两轮共 12 项问题及最终处置状态。12 项均未标记忽略（忽略 0 项），原文件保留备查

### 问题总览

| **轮次** | **序号** | **级别** | **规则** | **问题摘要**                                             | **最终状态**                                |
| ------ | ------ | ------ | ------ | ---------------------------------------------------- | --------------------------------------- |
| cr_1   | 1      | [必须]   | GO4    | `enrichAppHomepageFromOpenPlatform` 69 行，超单函数 60 行上限 | 已修复（拆分为 4 个函数）                          |
| cr_1   | 2      | [建议]   | GO8    | 打开方式映射与仓库内 3 处既有实现重复                                 | 已修复（下沉为公共函数，替换 6 处）                     |
| cr_1   | 3      | [建议]   | 通用     | 批次错误一律 `return nil`，外层 err 分支成死代码且静默降级               | 已修复（错误上抛，出口统一返回）                        |
| cr_1   | 4      | [建议]   | 通用     | 类型白名单与 `EnrichAppsWithHomepage` 不一致                  | 已修复（统一为 `IsCorpOrIsvAppType`）           |
| cr_1   | 5      | [建议]   | S1     | 循环内串行调用开放平台 SDK，耗时按批次线性叠加                            | 已修复（并发 3 + 整体 5s 超时）                    |
| cr_2   | 1      | [必须]   | GO3    | 主页赋值被注释掉后作为残留代码提交，且无原因说明                             | 已修复（删除并写明原因）                            |
| cr_2   | 2      | [建议]   | GO9    | `isvapp/service.go` 未通过 gofmt                        | 已修复（随 cr_2#1）                           |
| cr_2   | 3      | [建议]   | 通用     | 「不回写主页」与排除标识重算、gRPC 本地优先三处口径                         | 已修复（协作为准 kim_app，排除标识改用 `app.HomePage`） |
| cr_2   | 4      | [建议]   | 通用     | `Unknown` 端清空本地主页，属对外行为变更                            | 已修复（打开方式一并清零）+ 判据已核实                    |
| cr_2   | 5      | [建议]   | 通用     | 重复 AppId 仅首个实例被开放平台兜底                                | 已修复（遍历全部实例补全）                           |
| cr_2   | 6      | [建议]   | 通用     | 同类接口主页口径未对齐                                          | 已处理（覆盖范围写入 doc 注释）                      |
| cr_2   | 7      | [建议]   | 通用     | 开放平台扇出调用无入参规模上限                                      | 评估后不采纳（初版实现已撤销）                         |

### 总结

| **级别** | **数量** |
| ------ | ------ |
| 必须修复   | 2 项    |
| 建议优化   | 10 项   |
| 已忽略    | 0 项    |

最终处置：**已修复 10 项**（含审查后补充修复 cr_2 #3，见「十、审查后补充」）；**以注释/文档收口、未改动代码 1 项**（cr_2 #6）；**评估后不采纳 1 项**（cr_2 #7）。

---

### 一、第一轮问题明细（cr_1）

#### [必须]

**1. [必须] GO4 ****app.go:346**** 新增函数 **`enrichAppHomepageFromOpenPlatform`** 共 69 行（去空行 65 行），超过单函数 60 行上限**

建议拆分为三个小函数：`collectHomepageAppIds`（过滤应用类型 + 去重收集 appIds）、`batchGetHomepageMap`（分批拉取 + 降级）、`applyHomepageToAppInfos`（逐字段覆盖）。

规则：Go 代码风格与命名 > GO4 单函数 >60 行

```go
func (s *server) enrichAppHomepageFromOpenPlatform(ctx context.Context, appInfos []*app_mod.AppRobot) {
	// ... 69 行：过滤收集 appIds / 分批拉取 homepage / 覆盖 HomePageObject
}
```

#### [建议]

**2. [建议] GO8 ****app.go:417**** 新增的 **`appHomepageCapacityOpenModeToPcOpenMode`** 与仓库内已有映射逻辑重复**

（app/apply.go:319-324、app/apply.go:385-390、isvapp/apply.go:789-794 均为同一套 `xz_inner → 应用内`、`website → 外部浏览器` 判断）。建议在 model 层抽一个公共转换函数并让既有调用点复用，避免各端打开方式映射漂移。

规则：Go 代码风格与命名 > GO8 大段与仓库内已有方案重复，未先查现有方案

```go
case appconfig_mod.AppHomepageCapacityOpenModeWebsite:
	return app_mod.AppHomepageOpenModeExternalBrowserInt, true
case appconfig_mod.AppHomepageCapacityOpenModeXzInner:
	return app_mod.AppHomepageOpenModeAppInt, true
```

**3. [建议] 通用 ****app.go:380-391**** 批次内错误一律 **`return nil`**，使第 390 行的 **`if err != nil`** 成为永不进入的死代码；同时拉取失败仅 Warn 静默降级**

「搜索漏出」这一被修复的问题在失败时无法被感知（日志只有 Warn、接口无任何标识）。建议二选一：把批次错误聚合后上抛、由调用处统一决定是否降级并提升为 Error 级日志；或保留降级语义但删除第 390-393 行的无效分支。

规则：通用代码质量 > 死代码 / 无效错误处理分支

```go
batchHomepageMap, err := s.logic.AppService.BatchGetAppHomepageUniversalConfig(ctx, batchAppIds)
if err != nil {
	// 查询失败降级为本地主页，不阻塞主流程
	log.WarnCtx(ctx, "[enrichAppHomepageFromOpenPlatform] BatchGetAppHomepageUniversalConfig fail, appIds=%v, err=%v", batchAppIds, err)
	return nil // ← 回调永不返回 err，外层 err 判断成为死代码
}
```

**4. [建议] 通用 ****app.go:363**** 应用类型白名单与注释声称的「对齐工作台列表/常用接口」不一致**

`EnrichAppsWithHomepage`（workspace_apps.go:1119-1124）只处理 `RobotCorp`/`RobotISV`，本处额外纳入 `RobotISVTest`；而 `RobotTest`（测试应用，仓库多处与自建应用同类处理，如 service.go:4238）未纳入。建议确认 ISV 测试/测试应用是否具备开放平台 homepage 能力，并让两条链路白名单保持一致，避免出现反向的「列表有主页但搜索无主页」不一致。

规则：通用代码质量 > 逻辑一致性

```go
if appInfo.Type != app_mod.RobotCorp && appInfo.Type != app_mod.RobotISV && appInfo.Type != app_mod.RobotISVTest {
	continue
}
```

**5. [建议] S1 ****app.go:377-389**** 在 **`BatchExecV2`** 循环内串行调用开放平台 SDK（HTTP，SDK 单批超时 3s）**

每批 100 个 appId，机器人数量多时耗时会按批次线性叠加，而该段新增在 `GetAppInfoByRobotIds` 这类接口路径上，会拉长接口 P99。建议评估入参 appIds 上限（或限制参与 enrich 的数量），并改为并发批量拉取（parallel 包）+ 整体超时兜底；若上游确实限制单次批量大小，请在注释中说明该上限来源。

规则：场景组约定 > S1 for/range 内调 http/grpc/DB

```go
err := util.BatchExecV2(len(appIds), app_mod.AppBatchSize, func(startIndex, endIndex int) error {
	batchAppIds := appIds[startIndex:endIndex]
	batchHomepageMap, err := s.logic.AppService.BatchGetAppHomepageUniversalConfig(ctx, batchAppIds)
```

---

### 二、第二轮问题明细（cr_2）

#### [必须]

**1. [必须] GO3 ****service.go:1611**** **`SyncWPS365AppInfo`** 更新分支把 **`HomePage`** / **`MobileHomePage`** / **`PcOpenMode`** 三个赋值注释掉后作为残留代码提交，且代码中没有任何「为什么」的说明**

这既是被注释掉的业务逻辑（死代码），也让维护者无法区分「有意停同步」与「调试残留」；同分支主页补全逻辑仍按「本地已有主页优先」取值，主页权威来源因此变得不可读。建议删除这三行，并在 `newAppData` 上方用注释写明主页改由哪条链路更新（或改为由 feature 开关显式控制）。

规则：Go 代码风格与命名 > GO3 复杂逻辑无注释或只写「做什么」/ 通用代码质量 > 注释掉的代码（死代码）

```go
// HomePage:       &pcHomepage,
// MobileHomePage: &mobileHomepage,
// PcOpenMode:     &pcOpenMode,
```

#### [建议]

**2. [建议] GO9 ****service.go:1608**** 该文件未通过 gofmt（被注释行破坏了字段对齐），CI 的格式/lint 校验会拦截**

规则：Go 代码风格与命名 > GO9 未通过 golint、go vet 检查

```go
Avatar:         &newApp.Logo,   // gofmt 期望：Avatar: &newApp.Logo,
Desc:           &newApp.Desc,   // gofmt 期望：Desc:   &newApp.Desc,
Status:         &newStatus,     // gofmt 期望：Status: &newStatus,
```

**3. [建议] 通用 ****service.go:1642**** 「已有 app 不再回写主页」与相邻的排除标识重算、以及 gRPC 侧「本地主页优先」三处口径相互矛盾，需确认权威来源**

已有 app 的 `kim_app.home_page/mobile_home_page` 就此冻结（`needUpdateApp` 中三个判断因指针恒为 nil 而失效，见 service.go:1479-1485），但同一分支第 1642 行仍用**开放平台最新值**重算排除标识：开放平台清空主页而本地仍是旧值时，会出现「本地主页非空、排除标识却标记为无主页」（`CalHomePageExclude("")` 返回 1，见 apply.go:864）；反过来开放平台改了主页，gRPC 侧因「本地已有主页优先」会长期返回冻结的旧 URL。建议二选一对齐：① 主页权威在开放平台 → gRPC 侧改为开放平台优先，并保留此处排除标识的现有算法；② 主页权威在本地 → 第 1642 行改用本地 `app.HomePage` / `app.MobileHomePage` 计算排除标识，并保留主页同步。

规则：通用代码质量 > 逻辑一致性（同一口径多处实现需一致）

**处置（初版）**：曾按「`setting/batch_read` 数据来自协作侧」仅补注释、仍用 `pcHomepage`/`mobileHomepage` 入参。

**处置（审查后收口）**：作者确认**协作为准 = kim_app 表**（`home_page` / `mobile_home_page` 已落库字段），与「已有应用不再用 batch_read 回写主页」一致；`SaveAppHomePageExclude` 仅更新 `pc_*_exclude` / `mobile_*_exclude` 四列（见 apply.go:880、app_dao_impl.go:1830），入参改为 `app.HomePage` / `app.MobileHomePage`；无主页开关仍来自 `GetCfgValByAppID(AppHomePage)`。

```go
err = s.appService.SaveAppHomePageExclude(ctx, app.Mid, appId, app.HomePage, app.MobileHomePage, pcHomepageSwitch, mobileHomepageSwitch)
```

**4. [建议] 通用 ****app.go:401**** 该端 **`interaction_mode == Unknown`** 时把本地主页归一化为空，属对外行为变更**

master 上 `GetAppInfoByRobotIds` 无条件返回 `kim_app.home_page` / `mobile_home_page`；改动后「本地有主页但 `pc_interaction_mode` / `mobile_interaction_mode` 仍为 0」的存量应用会由「有主页」变成「无主页」（`InteractionModeUnknown = 0`，见 app_model.go:106）。该口径与 `FilterUserVisibleApps`（workspace_apps.go:632）一致本身合理，但前提是开放平台已为存量企业自建/ISV 应用写入该字段。建议灰度前核对存量数据；若占比不可忽略，建议仅在字段为 Unknown 时保留本地旧值作为兼容，而非清空。

规则：通用代码质量 > 行为变更（对外字段语义变更需评估存量数据）

**处置**：判据已核实成立——该字段由开放平台写入 `kim_app`（详见文末「问题 4 判据依据」），无需数据核对；同时修掉该归一化引入的不一致：清空主页时把 `PcOpenMode` 一并归零。

```go
if mode == app_mod.InteractionModeUnknown {
    return "", false // 该端无交互方式，视为无主页
}
```

**5. [建议] 通用 ****app.go:407**** 同一 **`AppId`** 重复出现时只有第一个实例会被开放平台兜底，导致同一响应内同一应用的主页不一致**

`normalize` 对每个实例都生效，但只有首个实例进入 `appInfoMap`，其余重复实例不会被 `applyAppHomepageFromOpenPlatform` 补全。该场景真实存在：`req.RobotIds` 含重复 id 且落在不同批次时，DAO 每个批次各自 `WHERE id in (...)` 都会返回该行（app_dao_impl.go:175-183），而 `GetAppInfoByRobotIds` 会为每个 `appInfos` 元素各输出一条。建议对同 AppId 的全部实例补全，或在入口先按 AppId 去重。

规则：通用代码质量 > 逻辑一致性（同一应用在单一响应内字段不一致）

```go
if _, ok := appInfoMap[appInfo.AppId]; ok {
    continue // 其余同 AppId 实例不会被兜底补全
}
appInfoMap[appInfo.AppId] = appInfo
```

**6. [建议] 通用 ****app.go:254**** 只有 **`GetAppInfoByRobotIds`** 接入了新口径，同为「按机器人/应用 id 返回应用信息」的 **`AppInfoByRobotIDs`** 与 **`GetAppInfoByAppIds`** 未接入，三个接口主页口径不一致**

两者同样经 `GetAppRobotByMids` / `GetAppRobotByAppKeys` 构造 `HomePageObject` 返回，未做主页补全，仍会出现「列表有主页、这些接口没有」的现象。建议确认「搜索侧」实际调用的接口；若上述接口也在链路上，请统一接入，或在函数注释中显式写明覆盖范围仅限 `GetAppInfoByRobotIds`。

规则：通用代码质量 > 逻辑一致性（同类接口口径未对齐）

**处置**：已在三个接口的 doc 注释中写明覆盖范围；未给后两者接入 enrich（未确认其调用方与耗时预算前不改其行为）。

```go
// AppInfoByRobotIDs：同样按 robotIds 返回 HomePageObject，但无 enrichAppHomepageFromOpenPlatform
appInfos, err := s.logic.AppService.GetAppRobotByMids(ctx, req.RobotIDs)
```

**7. [建议] 通用 ****app.go:435**** 新增的开放平台扇出调用没有入参规模上限，而 **`RobotIds`** 在 IDL 中也无长度约束**

（`RobotIds []int64`，见 `vendor/ksogit.kingsoft.net/chat/idl-go/api/app/v3/app.pb.go:1837`，无 validate/binding 区间）。本接口一次请求会按 `ceil(N/100)` 扇出开放平台 `AppConfigBatchGet` 远程调用（application_sdk.go:50）。当前由「并发 3 + 整体 5s 超时」兜底、风险可控，但超大列表会把接口耗时推到 5s 上限并放大下游压力。cr_1 #5 中「评估入参 appIds 上限」这一半尚未落地，建议补一个上限或超限降级，并在注释说明取值来源。

规则：通用代码质量 > 外部入参规模未设上限（容量评估）

**处置**：评估后不采纳。曾实现 `homepageEnrichMaxAppIds` 并在超限时截断 appIds，复核后认为截断会让超出部分的应用漏补全、重新回到「搜不到」，等于用真实功能缺口去换一个已被超时覆盖的风险，故撤销。

```go
for begin := 0; begin < len(appIds); begin += app_mod.AppBatchSize {
    para.Go(func(ctx context.Context) error { ... }, batchAppIds[0]) // 请求侧无长度上限
}
```

---

### 三、修复记录（两轮合并）

| **轮次** | **序号** | **级别** | **规则** | **状态**               | **修复方式**                                                                                                                                                                                                                   |
| ------ | ------ | ------ | ------ | -------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| cr_1   | 1      | [必须]   | GO4    | 已修复                  | `enrichAppHomepageFromOpenPlatform` 拆为 `collectHomepageEnrichApps` / `batchGetAppHomepageMap` / `applyAppHomepageFromOpenPlatform`，主函数收敛到 20 行级                                                                            |
| cr_1   | 2      | [建议]   | GO8    | 已修复                  | 映射下沉为 `app_mod.AppHomepageCapacityOpenModeToPcOpenModeInt`，并替换 4 个文件里 6 处既有重复实现                                                                                                                                            |
| cr_1   | 3      | [建议]   | 通用     | 已修复                  | 批次错误改为由回调返回，统一在 `batchFetchAppHomepageMap` 出口返回，调用方一条 Warn 日志降级；原「永不进入的 err 分支」已消除                                                                                                                                         |
| cr_1   | 4      | [建议]   | 通用     | 已修复（口径按确认：仅企业自建/ISV） | 新增 `app_mod.IsCorpOrIsvAppType`；gRPC 链路去掉 `RobotISVTest`，`EnrichAppsWithHomepage` 同步改用同一谓词，两条链路不再漂移                                                                                                                        |
| cr_1   | 5      | [建议]   | S1     | 已修复                  | 批次改为并发拉取（`parallel`，并发 3、整体超时 5s），结果 map 由锁保护并在 Wait 后持锁快照，规避 `Wait` 提前返回时的并发读写                                                                                                                                            |
| cr_2   | 1      | [必须]   | GO3    | 已修复                  | 删除三行注释掉的 `HomePage`/`MobileHomePage`/`PcOpenMode` 赋值，改为在 `newAppData` 上方写明原因（口径按作者确认）：开放平台 `setting/batch_read`（`BatchReadAppSettings`，见 service.go:13242）返回的主页配置来源即为协作侧数据，已有应用无需重复同步；新建应用仍按开放平台配置写入（`app == nil` 分支）      |
| cr_2   | 2      | [建议]   | GO9    | 已修复（随 cr_2#1）        | 注释行移除后字段对齐恢复，`gofmt -l internal/service/isvapp/service.go` 无输出                                                                                                                                                             |
| cr_2   | 3      | [建议]   | 通用     | 已修复（审查后收口）           | 初版仅补注释仍用 batch_read 主页字符串；作者确认协作为准 kim_app 后，service.go:1643 改为 `app.HomePage` / `app.MobileHomePage` 计算排除标识，与不回写 batch_read 主页、gRPC 本地主页优先一致                                                                              |
| cr_2   | 4      | [建议]   | 通用     | 已修复（一致性）             | app.go:400-408 该端 `interaction_mode=Unknown` 时，清空主页的同时把 `PcOpenMode` 一并归零，消除「无主页但有打开方式」的不一致组合；单测补充该断言。Unknown 清空本地旧主页的设计未改动（属既定口径对齐），判据依据见文末                                                                               |
| cr_2   | 5      | [建议]   | 通用     | 已修复                  | `collectHomepageEnrichApps` 只返回去重后的 `[]string`（appId，仍按 interaction_mode 归一化），`applyAppHomepageFromOpenPlatform` 改为遍历全部实例、按 `AppId` 从 `homepageMap` 取值补全（守卫条件幂等），同一 AppId 重复出现时每个实例都会被补全（app.go:390、app.go:481）；单测新增重复实例断言 |
| cr_2   | 6      | [建议]   | 通用     | 已处理（覆盖范围显式化）         | 为 `GetAppInfoByRobotIds`、`GetAppInfoByAppIds`、`AppInfoByRobotIDs` 补充 doc 注释，明确只有前者做主页补全、后两者不做；未给后两者接入 enrich                                                                                                               |
| cr_2   | 7      | [建议]   | 通用     | 评估后不采纳（初版实现已撤销）      | 先按建议新增 `homepageEnrichMaxAppIds = 5 * app_mod.AppBatchSize` 并在超限时截断 appIds；复核后认为截断会让超出上限的应用跳过补全、重新回到「搜不到」，故删除该常量与截断逻辑，恢复为「入参多少就补全多少」                                                                                       |

### 四、变更文件

| **文件**                                        | **变更内容**                                                                                          |
| --------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| internal/grpc/app.go                          | 拆分主页补全逻辑（收集/并发拉取/覆盖）、并发批量拉取、复用公共映射、打开方式一并清零、doc 注释；cr_2#7 的入参上限经复核后已移除                            |
| internal/grpc/app_homepage_enrich_test.go     | 新增 4 个单测（过滤/覆盖/并发批量/失败降级）+ 重复实例、打开方式清零断言                                                          |
| internal/model/app/app_model.go               | 新增 `IsCorpOrIsvAppType`、`AppHomepageCapacityOpenModeToPcOpenModeInt`                              |
| internal/model/app/app_model_homepage_test.go | 新增 2 个单测（类型谓词/打开方式映射）                                                                             |
| internal/dao/app/app_dao_impl.go              | 5 处 SELECT 补 `pc_interaction_mode` / `mobile_interaction_mode` 列（列本身已在建表语句中定义）                    |
| internal/service/app/apply.go                 | 3 处打开方式映射改用公共函数                                                                                   |
| internal/service/app/workspace_apps.go        | `EnrichAppsWithHomepage` 改用公共类型谓词                                                                 |
| internal/service/isvapp/apply.go              | 1 处映射改用公共函数，移除不再使用的 appconfig 导入                                                                  |
| internal/service/isvapp/service.go            | 已有应用不回写主页（说明性注释）；`SaveAppHomePageExclude` 以 kim_app 已存主页入参（`app.HomePage` / `app.MobileHomePage`） |
| internal/service/isvapp/version.go            | 1 处映射改用公共函数                                                                                       |
| internal/service/service_event.go             | 1 处映射改用公共函数                                                                                       |

### 五、验证结果

- `gofmt -l internal/grpc/app.go internal/grpc/app_homepage_enrich_test.go internal/service/isvapp/service.go`：无输出（合规）
- `go build ./internal/...`：通过（exit 0；`GOCACHE=%TEMP%\gocache-admin`，缓存与产物均在仓库外）
- `go test ./internal/grpc/ -vet=off -race -count=1 -run "TestCollectHomepageEnrichApps|TestApplyAppHomepageFromOpenPlatform|TestBatchFetchAppHomepageMap"`：ok 3.415s，4/4 PASS（含 `-race`）
- `go test ./internal/model/app/ -vet=off -count=1`：ok 2.285s
- `go vet ./internal/service/isvapp/`：仅剩 master 上既有告警（`comp_isv_app.go:1269/1276`、`service.go:1317/1430`、`version.go:80/982/992`），均不在本次变更行
- `go test ./internal/grpc/` 需带 `-vet=off`：该包存在**既有** vet 失败（`app.go` 中 `DebugCtx` 参数个数，非本次改动）
- `git status --porcelain`：仅上述变更文件被修改，无构建缓存/产物入库

### 六、补充核验（未构成问题，供参考）

- 5 处打开方式映射重构（app/apply.go:317、380、1000；isvapp/apply.go:788；isvapp/version.go:938；service_event.go:10804）**行为等价**：结构体字面量已将 `PCOpenMode` 初始化为 `AppHomepageOpenModeAppInt`(=0)，`XzInner` 显式写 0 不改变结果；未识别/空值走 `ok=false` 保持原值，与旧 `switch` 无匹配分支一致。
- DAO 新增的 `pc_interaction_mode` / `mobile_interaction_mode` 两列**已在建表语句中定义**（app_dao_impl.go:58-59），本次仅补 SELECT 列，不构成 SQL4。
- `parallel.New` 返回 `(*Parallel, context.Context)`，第二返回值是**派生 ctx 而非 error**，`para, _ :=` 丢弃它不影响超时生效（`Parallel` 内部持有该 ctx，并在 `run()` 中以 `callable(p.ctx)` 传入 `fetch`），故不报 GS24/L1。
- 补全结果确实进入 v3 响应：`appInfoFormatPbAppInfo` 从 `HomePageObject` 取值（app.go:318-341），本次改动非 no-op。
- `IsCorpOrIsvAppType` 排除 `RobotISVTest`/`RobotTest` 与工作台列表链路一致，不构成「列表有、搜索无」的反向不一致。

### 七、问题 4 判据依据（interaction_mode 写入方）

`Unknown(0) = 该端无应用形态` 的判据成立，依据如下：

- app_model.go:412-414 直接写明：「由开放平台写入 kim_app，工作台列表/常用应用按该字段过滤(Unknown 即该端无应用形态)，gRPC 侧主页字段的补全口径需与其保持一致」（本分支 commit `50aeebfe55` 加入）
- 该列由 master 的 `74144c82f5`（2025-09-25，ONES-2158336「公网独立『网页应用』接入开放平台应用能力」）引入，是已上线集成能力的产物，不是本分支新增
- 本仓库确实不写这两列，因为设计上由开放平台写入；仓库内与 interaction mode 有关的写入共 6 处调用（`app/apply.go:1042`、`app/service.go:1029`/`15535`、`app_package/service.go:1424`、`isvapp/version.go:968`、`sysadmin/app_config_mgt.go:953`、`app_synchronization/service.go:1158`），最终都收敛到 application_sdk.go:382 `UpdateAppInteractionMode` → 开放平台 V7 接口 `/v7/dev/inner/apps/base_infos/{app_id}/interaction_mode/update`，即协作把口径推给开放平台，而不是写本地表

结论：本项关闭，无需数据核对。

### 八、与本分支无关的既有问题（未改动）

1. `go build ./...` 在 pkg/redis/pipeline_wrapper.go:11 失败：`libNosql.Pipelined/BatchPipelined/MGetTemplate` undefined（本地代码与 vendored lib 版本不匹配），与本次改动无关。
2. `pkg/parallel` 单测 `TestParallel_TimeoutDone2/错误取消` 失败：`Wait()` 在任一批次报错时会提前返回、不等所有协程结束 —— 这正是本次实现加锁 + 持锁快照的原因。

### 九、流程说明

本报告为 cr_1、cr_2 的合并版，覆盖两轮审查的全部问题与修复记录。按团队规则 CRR3，审查后未进入「问题分诊 / 标记忽略」流程；修复动作均由用户逐项指定后执行，未采纳的项（cr_2#7）已在问题明细中注明理由。

### 十、审查后补充（协作为准 = kim_app）

**背景**：`SyncWPS365AppInfo` 已有应用分支不再把 `BatchReadAppSettings`（setting/batch_read）解析出的 `pcHomepage` / `mobileHomepage` 写回 `UpdateApp`；同分支在 `needUpdate` 为真时仍会调用 `SaveAppHomePageExclude` 重算 `kim_app` 上 4 个主页排除字段。

**口径确认**：协作侧权威数据以 **kim_app 表**为准（`home_page`、`mobile_home_page` 等已持久化列），而非每次同步再从 setting 读入的主页字符串。

**代码变更**（internal/service/isvapp/service.go）：

| **项** | **说明**                                                                                                                                                      |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 修改点   | `SaveAppHomePageExclude` 第三、四入参由 `pcHomepage`、`mobileHomepage` 改为 `app.HomePage`、`app.MobileHomePage`（`RawAppInfoByAppId` 入参时的库内值；本路径未更新主页列，与当前 kim_app 一致） |
| 未改    | 新建应用（`app == nil`）仍用 batch_read 主页创建 robot；`pcHomepageSwitch` / `mobileHomepageSwitch` 仍来自协作侧 `AppHomePage` 配置                                              |
| 关联 CR | 收口 cr_2 #3「不回写主页 vs 排除标识重算 vs gRPC 本地优先」                                                                                                                    |

**说明**：`SyncWPS365AppInfo` 请求 keys 中仍包含 PC/移动主页 setting，供**新建**分支使用；已有应用分支若后续要减少无效 batch_read 字段，可单独评估从 keys 中剔除（不在本次补充范围内）。
