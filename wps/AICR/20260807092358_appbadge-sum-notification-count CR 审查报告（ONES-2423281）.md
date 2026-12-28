# appbadge-sum-notification-count CR 审查报告（ONES-2423281）

**审查范围**：internal/service/app_badge/service.go

**审查模式**：增量审查（基于 master → bugfix_appbadge_sum_notification_count diff）；subagent 并行审查（1 个 subagent）

**涉及规则**：Go 编码（GO/GS）、错误处理与日志（L/G/LOG）、通用质量检查

### 问题列表

#### [必须]

无。

#### [建议]

1. [建议] 通用 service.go:189**`GetSumAppBadgesByUserId` 将可见性过滤改为 `FilterVisibleAppIdsFromOpenPlatform`，缺少对可见/不可见角标汇总行为的单测覆盖**。建议补充单测：mock `FilterVisibleAppIdsFromOpenPlatform` 分别返回空列表与部分可见 appIds，断言 `sumNotificationCount` 不计不可见应用角标，且空结果仍返回 0 而非错误。

规则：通用代码质量 > 关键逻辑无单测

忽略：否

处理：已补充 `internal/service/app_badge/service_test.go`（空可见 / 部分可见 / 过滤失败）

```go
appIds, err := s.appService.FilterVisibleAppIdsFromOpenPlatform(ctx, compId, userId, dbBadgeAppIds)
if err != nil {
    err = pkgerr.WithMessagef(err, "FilterVisibleAppIdsFromOpenPlatform, compID=%d, userId=%d", compId, userId)
    return
}
```

### 总结

| 级别      | 数量  |
| ------- | --- |
| 必须修复    | 0 项 |
| 建议优化    | 1 项 |
| 已忽略（前次） | 0 项 |

### 审查备注

- 变更将汇总角标路径的可见性从 `GetUserAllAppIDs` 本地交集，切换为与 HTTP `getAppBadges` 一致的 `FilterVisibleAppIdsFromOpenPlatform`，注释说明了「为什么」（开放平台可见性更严，避免多计），符合 GO3。
- err 使用 `pkgerr.WithMessagef` 包装后返回，符合 GS5/G5；空 `appIds` 早返回且 `sumNotificationCount` 仍为 0，与旧语义一致。
- `app_badge` 包当前无 `*_test.go`，建议项指向本次关键逻辑补测。
