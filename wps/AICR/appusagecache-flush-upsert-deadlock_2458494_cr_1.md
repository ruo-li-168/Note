# appusagecache-flush-upsert-deadlock_2458494_cr_1

## CR 审查报告

**审查范围**：internal/dao/appgroup/app_group_usage_dao_impl.go、internal/dao/appgroup/app_group_usage_dao_impl_test.go（分支 bugfix_kim_app_recent_usage_deadlock，2 个提交）

**审查模式**：增量审查（基于 master → bugfix_kim_app_recent_usage_deadlock 三点 diff），subagent 并行审查（1 个 subagent）

**涉及规则**：Go 编码与并发、错误处理与日志规范、数据库与 SQL、通用代码质量

### 问题列表

#### [必须]

1. [必须] G4 app_group_usage_dao_impl.go:99 **死锁判定在生产路径必然失效，重试机制（修复手段 2）等于没生效**。该 DAO 的 db 句柄由 `internal/service/service.go:559` 的 `xmysqlv2.NewErrorHandlerWrap(libErr.WithStack)` 构造，`ExecWithCtx` 返回的 err 被包装为 `*errors.withStack`；而 `mysql.ErrorEqual` 内部是对 `*mysql.MySQLError` 的**裸类型断言**（`vendor/ksogit.kingsoft.net/kgo/mysql/db_wrap.go:801-811`，不做 Unwrap/As），因此 `isDeadlockError()` 恒为 false，首个死锁错误会直接 `return err`，第 78-93 行的 3 次重试在生产上永远不会执行。实测验证：裸 `*mysql.MySQLError{Number:1213}` → `ErrorEqual=true`；`libErr.WithStack(...)` 后（类型 `*errors.withStack`）→ `ErrorEqual=false`；`libErr.Cause(...)` 解包后 → `true`。须按仓库既有写法解包后再判定，例如 `return mysql.ErrorEqual(libErr.Cause(err), mysql.ErrLockDeadlock)`（参考仓库 20+ 处 `mysql.ErrorEqual(libErr.Cause(err), mysql.ErrDupEntry)`）。

规则：框架级错误实现 > G4 错误判定未穿透包装（对照 `errors.Is` 要求）

忽略：否

```go
func isDeadlockError(err error) bool {
	return mysql.ErrorEqual(err, mysql.ErrLockDeadlock)
}
```

1. [必须] LOG2 app_group_usage_dao_impl.go:92 **DAO 层新增了日志打印**，违反「DAO 只做数据访问，日志由入口/service 层统一记录」的约定；本次变更让该文件成为包内唯一在 DAO 里打日志的代码。建议删除该 `klog.WarnCtx` 及 `klog` import，死锁重试的告警交给调用方（`internal/service/app/app_usage_cache.go:71-74` 已 `log.ErrorCtx` 记录该 err），或改为 metric 计数上报；若确需保留，`LOG12` 也要求前缀用简短业务标签（如 `[AppRecentUsage]`）而非完整方法名。

规则：日志规范 > LOG2 DAO 层打印日志

忽略：否

```go
klog.WarnCtx(ctx, "BatchInsertOrUpdateAppRecentUsage deadlock, retry attempt=%d err=%v", attempt+1, err)
```

1. [必须] LOG4 app_group_usage_dao_impl.go:92 **同一次失败的 SQL 被重复打印**。kgo/mysql 的 `ExecWithCtx` 内部已 `log.Error("mysql.DB.Exec err=...")`（`vendor/ksogit.kingsoft.net/kgo/mysql/db_wrap.go:905`），service 层 `app_usage_cache.go:73` 还会再记一次，这里每轮重试又各打一条 Warn，一次死锁最多产生 5 条日志。建议只在重试耗尽时记录一次（或直接交给上层），避免重试期间刷屏。

规则：日志规范 > LOG4 重复打印同一 err

忽略：否

```go
for attempt := 0; attempt < 3; attempt++ {
	...
	klog.WarnCtx(ctx, "BatchInsertOrUpdateAppRecentUsage deadlock, retry attempt=%d err=%v", attempt+1, err)
}
```

#### [建议]

1. [建议] 通用 app_group_usage_dao_impl.go:78 **重试次数 **`3`** 是硬编码魔法数字**，缺少业务含义说明，后续调整容易与注释/日志不一致。建议提取为带注释常量，如 `const deadlockMaxRetry = 3 // 死锁重试上限（含首次执行）`。

规则：通用代码质量 > 魔法数字/字符串

忽略：否

```go
for attempt := 0; attempt < 3; attempt++ {
```

1. [建议] 通用 app_group_usage_dao_impl.go:78-93 **重试缺少退避与抖动，且未监听 ctx 取消**。死锁后立即无间隔重试同一批 SQL，在并发 flush 场景下容易再次冲突并放大 DB 压力；`ctx` 已超时/取消时仍会跑完剩余重试。建议加入指数退避 + 随机抖动，并用 `select { case <-ctx.Done(): return ctx.Err() ... }` 提前退出。

规则：通用代码质量 > 重试策略缺少退避/抖动

忽略：否

```go
for attempt := 0; attempt < 3; attempt++ {
	tmpRecords := records[i:j]
```

1. [建议] 通用 app_group_usage_dao_impl_test.go:97-110 **本次修复的核心手段（按 **`(user_id, app_id)`** 全序排序）没有任何单测覆盖**。当前用例只覆盖了去重与重试分支；而在问题 1 修复前，排序恰恰是生产中唯一真正生效的防死锁手段，属于「关键逻辑无单测」。建议用 stub 捕获 `ExecWithCtx` 收到的 SQL，断言 `VALUES` 中记录按 `(user_id, app_id)` 升序拼接，防止后续重构破坏全序保证。

规则：通用代码质量 > 关键逻辑无单测

忽略：否

```go
sort.Slice(records, func(i, j int) bool {
	if records[i].UserId != records[j].UserId {
```

1. [建议] 通用 app_group_usage_dao_impl_test.go:103 **单测用的是裸 **`*mysqlDriver.MySQLError`**，与生产错误形态不一致，掩盖了问题 1**。stub 返回裸错误时 `mysql.ErrorEqual` 能命中，测试通过；生产返回的是 `libErr.WithStack` 包装后的错误则命中不了。建议补一条用 `libErr.WithStack(deadlockErr)` 驱动重试的用例，使单测能真实锁定生产判定逻辑。

规则：通用代码质量 > 测试断言无法证明生产行为

忽略：否

```go
testMainMysqlStub.ExecWithCtxSeq(0, 3, nil, deadlockErr, nil, deadlockErr)
```

### 总结

| **级别**  | **数量** |
| ------- | ------ |
| 必须修复    | 3 项    |
| 建议优化    | 4 项    |
| 已忽略（前次） | 0 项    |
