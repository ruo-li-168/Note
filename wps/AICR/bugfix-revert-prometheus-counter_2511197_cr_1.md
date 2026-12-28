## CR 审查报告

**审查范围**：当前分支 `bugfix_revert_prometheus_counter` 相对 `master` 的增量变更（4 文件：`internal/logic/app_msg_db_isolation.go`、`internal/logic/app_msg_priority.go`、`internal/logic/service/thirdparty/plussvr/service.go`、`internal/logic/service/thirdparty/service.go`）
**审查模式**：增量审查（基于 master...HEAD diff），subagent 并行审查（2 个 subagent）
**涉及规则**：Go 编码（GO/GS/GC）、错误处理与日志（L/E/LOG）、场景组（S）、复用与设计（R）、通用代码质量

### 问题列表

#### [必须]

1. [必须] E1 (`internal/logic/service/thirdparty/plussvr/service.go:137`) **映射 RPC 失败后仅打 Warn 并降级返回未对齐的 `user_id`，错误未向上传递**。该处虽已有 `log.WarnCtx` 与降级注释，但仍属以“不影响主流程”为由吞错，且降级时响应中的 `user_id` 口径（wps_uid）与接口注释声明的统一口径（woa_uid）不一致，调用方无从感知。须与团队规范确认是否豁免：若不豁免，应将 `err` 返回或由上层明确标记降级；若允许降级，须补充可观测性（如降级指标）以对齐既定的错误处理约定。
规则：错误处理与日志原则 > E1 以「不影响主流程」为由吞错、不校验返回值
忽略：否

```go
resp, err := s.identityService.GetUserByWpsUserNotDoRegister(c, wpsUsers, false)
if err != nil {
	log.WarnCtx(c, "thirdPartyProxy GetDepartmentUsersByAppForClient normalize user_id err[%v] corpId:%d count:%d", err, corpId, len(wpsUsers))
```

#### [建议]

2. [建议] 通用 (`internal/logic/app_msg_db_isolation.go:41`) **恢复的 `init()` 存在与 lib 侧同名注册并存时重复注册 panic 的风险（当前 HEAD 全仓搜索未发现同名重复注册）**。`promutils.CreateCounter` 在默认 pull 模式下走 `register.MustRegister`（`vendor/ksogit.kingsoft.net/chat/lib/promutils/impl.go:105`），同名指标重复注册将直接 panic 并导致进程启动失败；历史上同一 `init()` 正是在提交 `7db25d7b04`「feat: 容器无法启动」中被注释掉，而 `feat_im_arch_202611_2434309` 分支的提交 `ddbe96b752` 已将同名指标（`koa_kim_app_msg_db_pool_route_counter`）注册到 `lib/promutils/app_msg` 供合并服务共用，本次 revert 提交未说明当初容器无法启动的根因已消除。建议合并前确认部署形态（standalone kim / 合并服务 / private_test），避免两处注册并存；长期建议统一走 lib 侧注册、删除本地 `init()`。
规则：通用代码质量 > 指标注册唯一性（CreateCounter 重复注册即 panic）
忽略：否

```go
func init() {
	appMsgDBIsolationRouteCounter = promutils.CreateCounter(
		"koa_kim_app_msg_db_pool_route_counter",
```

3. [建议] 通用 (`internal/logic/app_msg_priority.go:52`) **恢复的 `init()` 中两个 counter 与 lib 侧同名注册并存时存在重复注册 panic 风险（当前 HEAD 全仓搜索未发现同名重复注册）**。同第 2 项：`CreateCounter` 默认 pull 模式下 `MustRegister`，重复注册即 panic；该 `init()` 曾在提交 `7db25d7b04`「容器无法启动」中被注释，`feat_im_arch_202611_2434309` 分支 `ddbe96b752` 已在 `lib/promutils/app_msg` 注册同名指标（`koa_kim_app_msg_priority_entry_route_counter`、`koa_kim_app_msg_priority_topic_route_counter`）。建议合并前确认部署形态，避免双注册，长期统一走 lib 侧注册。
规则：通用代码质量 > 指标注册唯一性（CreateCounter 重复注册即 panic）
忽略：否

```go
func init() {
	appMsgPriorityEntryRouteCounter = promutils.CreateCounter(
		"koa_kim_app_msg_priority_entry_route_counter",
```

4. [建议] GO8 (`internal/logic/service/thirdparty/plussvr/service.go:132`) **`wps_uid` 批量查 `woa_uid` 并构建 map 的逻辑未复用 identity 层现有封装**。`identity.Service` 已有 `BatchGetWoaUid`、`GetSameCorpWoaUsersByWpsUsers` 等批量映射实现，但前者为 `DoRegister=true` 且未传 `CorpId`、后者仅返回 woa_uid 列表，均不能直接替代本次含 `CorpId` 的 `NotDoRegister` 映射。建议在 identity 层抽取/扩展含 `CorpId` 语义的批量映射 helper，`plussvr` 只负责字段写回，避免同一 RPC 与 map 构建逻辑在多处维护。
规则：Go 代码风格与命名 > GO8 大段与仓库内已有方案重复，未查找现有方案直接复用
忽略：否

```go
wpsUsers = append(wpsUsers, &identity.WpsUser{WpsUid: user.UserId, CorpId: corpId})
```

5. [建议] 通用 (`internal/logic/service/thirdparty/plussvr/service.go:118`) **`normalizeDeptUserIDs` 关键逻辑无单测**。该函数包含映射成功、RPC 失败降级、重复 `user_id` 去重、`WpsUserid` 补全、查不到原样保留等分支，本次变更未新增测试（现有 `service_test.go` 仅有 `TestHidePhone`）。建议补充表驱动单测覆盖上述场景。
规则：通用代码质量 > 关键逻辑无单测
忽略：否

```go
func (s *Service) normalizeDeptUserIDs(c context.Context, corpId int64, users []*plussvr.DeptUser) {
```

### 总结

| 级别 | 数量 |
|------|-----|
| 必须修复 | 1 项 |
| 建议优化 | 4 项 |
| 已忽略（前次） | 0 项 |

附：已核实无问题项 — `plussvr.New` 签名变更的唯一调用方 `thirdparty/service.go:32` 已同步更新；`normalizeDeptUserIDs` 为单次批量 RPC，非循环内调用（不违反 S1）；新增日志均使用 `WarnCtx` 且仅输出 `corpId`/`count`，无敏感信息；函数长度与嵌套深度均在 GO4/GO5 限制内。

处理记录：问题 1（E1）已按方案 A 修复——`normalizeDeptUserIDs` 改为返回 `error` 并透传 RPC 错误，`GetDepartmentUsersByAppForClient` 打 `ErrorCtx` 日志后返回错误，不再静默降级；问题 2–5 未处理，`忽略：否` 保持不变。验证：`go test -vet=off ./internal/logic/service/thirdparty/plussvr/ -count=1` 通过（`go vet` 在 611/622 行有存量日志格式报错，与本次修改无关）。
