# bugfix-app-send-message-to-chatgroupmember_cr_1.md

## CR 审查报告

**审查范围**：`internal/conf/conf.go`, `internal/service/message/service.go`（未提交工作区变更）

**审查模式**：增量审查（未提交 diff）

**涉及规则**：Go 编码、错误处理与日志、通用质量

**审查方式**：主 agent 串行审查（变更约 30 行、单逻辑点，未拆 subagent）

### 问题列表

#### [必须]

1. [必须] 通用 service.go:2078 `BatchExecV2`** 回调未使用 **`userIds[start:end]`**，每批仍传入全量 **`userIds`**，分批完全失效**。须改为 `userIds[start:end]`，否则仍会单次打满 identity，无法解决 3s 超时问题，且多批时会重复请求同一全量列表。

规则：通用代码质量 > 分批边界错误（对照仓库内 `BatchExecV2` 惯例）

忽略：否（已修复）

```go
tmp, err := s.identity.BatchGetUserInfoByWoaUids(c, userIds)
```

1. [必须] 通用 service.go:2076 `make([]*userv3.UserInfo, len(userIds))`** 预置 length 后再 **`append`**，结果前半段为 nil，后续 **`u.CorpId`** 会空指针 panic**。须改为 `make([]*userv3.UserInfo, 0, len(userIds))`，或 `var users []*userv3.UserInfo`。

规则：通用代码质量 > slice 预分配误用 length 而非 capacity

忽略：否（已修复）

```go
var users = make([]*userv3.UserInfo, len(userIds))
// ...
users=append(users, tmp...)
```

1. [必须] 通用 service.go:2075 **分批 pageSize 误用 **`QueryCaseAppApplyTableAppID`**（申请表 app_id 场景），未使用本次新增的 **`QueryCaseRPCBatchGetChatsMemberIds`。动态配置无法按预期生效，可能读到无关 case 的 limit。须改为 `conf.QueryCaseRPCBatchGetChatsMemberIds`。

规则：通用代码质量 > 配置 key 用错

忽略：否（已修复）

```go
limit := conf.GetPageSize(c, conf.QueryCaseAppApplyTableAppID, 500)
```

#### [建议]

1. [建议] GO3 conf.go:66 **注释与常量语义不一致，且配置值拼写错误**。注释写的是 `BatchGetChatsMemberIds`，实际分批的是 `BatchGetUserInfo`；常量值 `rpc_batch_get_chats_memebers` 中 `memebers` 疑似 `members` 笔误，若线上已按错拼配置需先确认再改。

规则：Go 代码风格与命名 > GO3 复杂逻辑注释须写清「为什么/用途」

忽略：否（已修复）

```go
//identity rpc BatchGetChatsMemberIds 分批pageSize
QueryCaseRPCBatchGetChatsMemberIds = "rpc_batch_get_chats_memebers"
```

1. [建议] 通用 service.go:2088 **遗留已注释的旧实现，应删除**。合并前清掉死代码，避免后续误读/误恢复。

规则：通用代码质量 > 删除注释掉的死代码

忽略：否（已修复）

```go
// users, err = s.identity.BatchGetUserInfoByWoaUids(c, userIds)
// if err != nil {
// 	return nil, pkgerr.WithMessagef(err, "BatchGetUserInfoByWoaUids, userIds=%v", userIds)
// }
```

1. [建议] GO9 service.go:2082 `users=append`** 缺少空格，未 gofmt**。合并前执行 `gofmt`。

规则：Go 代码风格与命名 > GO9 未通过 gofmt/golint

忽略：否（已修复）

```go
users=append(users, tmp...)
```

### 总结

| **级别**  | **数量** |
| ------- | ------ |
| 必须修复    | 3 项    |
| 建议优化    | 3 项    |
| 已忽略（前次） | 0 项    |

### 建议改法（参考）

```go
limit := conf.GetPageSize(c, conf.QueryCaseRPCBatchGetChatsMemberIds, 500)
users := make([]*userv3.UserInfo, 0, len(userIds))
err = util.BatchExecV2(len(userIds), limit, func(start int, end int) error {
	tmp, err := s.identity.BatchGetUserInfoByWoaUids(c, userIds[start:end])
	if err != nil {
		return err
	}
	users = append(users, tmp...)
	return nil
})
```
