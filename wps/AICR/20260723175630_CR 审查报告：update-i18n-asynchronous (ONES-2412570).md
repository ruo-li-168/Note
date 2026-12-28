# CR 审查报告：update-i18n-asynchronous (ONES-2412570)

**审查范围**：`internal/rollingscript/engine/svr_admin_fixscript.go`, `internal/rollingscript/service/admin/fixscript/update_official_app_lang/init.go`

**审查模式**：增量审查（基于 master → bugfix_update_i18n_asynchronous diff）；主 agent 串行审查（subagent 启动失败已回退）

**涉及规则**：Go 编码（GO/GS/GC）、错误处理与日志（L/E/LOG）、Redis（RD）

## 问题列表

### [必须]

1. **[必须] L1**`init.go:187` — `syncESAsync` 将原同步 ES 更新改为 fire-and-forget，调用方不再感知失败且缺少 best-effort 说明注释。L1 对异步吞错的豁免要求：旁有注释说明理由，且异步内部已打日志；建议在调用处补充注释（为何不阻塞主流程 / 失败仅依赖日志），必要时增加失败告警或可观测指标。
- 规则：错误处理与日志原则 > L1 对 err 未处理即继续执行
- 忽略：否

```go
if s.multiSearchSvr != nil && len(updatedAppKeys) > 0 {
    s.syncESAsync(ctx, appIdsToInvalidate, updatedAppKeys)
}
```

1. **[必须] GO5**`init.go:248` — `runESWithLock` 中 `for` + `if/else` + 内层 `if` 嵌套超过 2 层，且未用 early continue/return 降层。建议改为先判断加锁结果并 early return/continue，去掉 `else` 分支。
- 规则：Go 代码风格与命名 > GO5 控制流嵌套 >2 层且未早 return/continue
- 忽略：否

```go
for {
    if err := lock.ReentrantLock(ctx, officialAppESAsyncLockRenewSec); err == nil {
        defer lock.ReentrantUnLock()
        s.execESUpdate(ctx, taskID, isIncremental, appIds, updatedAppKeys)
        break
    } else {
        if !errors.Is(err, mutex.ErrAcquireTimeout) {
```

### [建议]

1. **[建议] GC2**`init.go:235` — 异步 goroutine 直接复用脚本 `ctx`，而 `ReentrantLock` 内部 `context.WithCancel(ctx)` 会随父 ctx 取消而触发续期退出并 `UnLock()`。脚本结束后若父 ctx 被取消/进程退出，可能出现锁被提前释放、ES 更新仍在执行，或任务被中途打断。建议异步路径使用 `context.WithoutCancel(ctx)`（或等价 detach）再进入加锁与 ES 更新。
- 规则：Go 并发与控制流 > GC2 goroutine 无退出条件（context）
- 忽略：否

```go
util.SafeGoV2(ctx, &util.SafeGoInfo{ErrorMsg: taskID}, func() {
    if s.appStore == nil {
        log.WarnCtx(ctx, "%s appStore is nil, skip ES async lock, taskID=%s", logTag, taskID)
        s.execESUpdate(ctx, taskID, isIncremental, appIdsCopy, appKeysCopy)
```

1. **[建议] GO3**`init.go:257` — 抢锁超时后无锁 fallback 执行是关键降级策略，但缺少「为什么可以无锁跑」的说明。建议补充注释：超时仍执行的原因、可接受的并发风险、以及与主流程成功态的关系。
- 规则：Go 代码风格与命名 > GO3 复杂逻辑无注释或只写「做什么」
- 忽略：否

```go
if time.Now().After(deadline) {
    log.WarnCtx(ctx, "%s acquire lock timeout, fallback run without lock, taskID=%s", logTag, taskID)
    s.execESUpdate(ctx, taskID, isIncremental, appIds, updatedAppKeys)
    return
}
```

1. **[建议] 通用**`init.go:245` — 新增异步抢锁 + ES 更新路径缺少单测覆盖。建议至少覆盖：加锁成功执行、抢锁失败重试、超时 fallback、`appStore == nil` 跳过锁。
- 规则：通用代码质量 > 关键逻辑无单测
- 忽略：否

```go
func (s *Service) runESWithLock(ctx context.Context, taskID string, isIncremental bool, appIds []int64, updatedAppKeys []string) {
```

## 总结

| 级别      | 数量  |
| ------- | --- |
| 必须修复    | 2 项 |
| 建议优化    | 3 项 |
| 已忽略（前次） | 0 项 |
