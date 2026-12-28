# hab-management_2496413_cr_1

## CR 审查报告

**审查范围**：

- `d:/WorkCode/kim`（分支 `bugfix_hab_management` → `master`）：`internal/logic/app_msg_db_isolation.go`、`internal/logic/app_msg_priority.go`、`internal/logic/conf/conf.go`、`internal/logic/conf/conf_configcenter.go`、`internal/logic/http/third_party_plussvr.go`、`internal/logic/service/thirdparty/plussvr/service.go`
- `D:/WorkCode/idl`（分支 `bugfix_hab_management` → `master`）：`newapi/identity/v3alpha1/wpsplus.proto`
- `D:/WorkCode/udm`（分支 `bugfix_hab_management` → `master`）：`api/wpsplus/adapter/v7/iam_org_impl.go`、`api/wpsplus/adapter/wps365_wpsplus_adapter.go`、`api/wpsplus/api.go`、`proxy/wpsplus.go`、`v6/wpsplus/api/wpsplus.go`、`v7/iam/api/iam_organziation.go`
- `D:/WorkCode/identity`：当前处于 `master` 分支，无分支增量或未提交变更（本次未包含）

**审查模式**：subagent 并行审查（3 个 subagent），增量审查（基于 `bugfix_hab_management` → `master` diff）

**涉及规则**：Go 代码风格与安全编码、错误处理与日志规范、HTTP 与服务间调用、WPS 365 API 规范、通用代码质量

### 问题列表

#### [必须]

1. [必须] A9 [D:/WorkCode/idl/newapi/identity/v3alpha1/wpsplus.proto:1035](file:///D:/WorkCode/idl/newapi/identity/v3alpha1/wpsplus.proto#L1035) **企业 ID 字段命名不规范，使用了 **`corp_id`** 和 **`comp_id`**（且存在两个同义的企业 ID 字段），未统一使用规定的 **`company_id`。新增接口建议统一使用 `company_id` 表示企业 ID，避免同时定义 `corp_id` 和 `comp_id`。

规则：WPS 365 API 规范 > A9 「某 ID」未用规定名

状态：已修复（已合并统一为 `string company_id = 1;`，并同步更新 `kim` 调用方）

忽略：否

```
  int64 corp_id = 1;
  // 父部门id
  string parent_id = 2;
  // 企业id，corp_id 为空时兜底使用
  int64 comp_id = 3;
```

1. [必须] A6 [D:/WorkCode/idl/newapi/identity/v3alpha1/wpsplus.proto:1035](file:///D:/WorkCode/idl/newapi/identity/v3alpha1/wpsplus.proto#L1035) **企业 ID 字段 **`corp_id`** 和 **`comp_id`** 使用了 **`int64`** 整型而非 **`string`** 字符串类型**。将 ID 字段类型改为 `string`（如 `string company_id = 1;`）；若因历史内部兼容必须使用 `int64`，建议补充明确豁免说明。

规则：WPS 365 API 规范 > A6 ID 应为字符串

状态：已修复（已改为 `string company_id = 1;`，并同步更新 `kim` 调用方）

忽略：否

```
  int64 corp_id = 1;
  // 父部门id
  string parent_id = 2;
  // 企业id，corp_id 为空时兜底使用
  int64 comp_id = 3;
```

1. [必须] OA2 [D:/WorkCode/idl/newapi/identity/v3alpha1/wpsplus.proto:1044](file:///D:/WorkCode/idl/newapi/identity/v3alpha1/wpsplus.proto#L1044) `GetDepartmentCurLevelByAppForClientResponse`** 中的 **`result`** 和 **`infos`** 字段缺少注释及格式/枚举说明；Request 中 **`parent_id`**、**`org_dimension_id`** 也缺少格式、范围或空值约定说明**。为 `result` 补充取值枚举/格式说明（如 `"ok"` 等），为 `infos` 补充字段注释，并在 Request 字段注释中补充 `parent_id`（如根部门传值约定）、`org_dimension_id` 的格式与取值范围说明。

规则：WPS 365 API 规范 > OA2 字段缺格式/长度/范围/枚举说明或注释

状态：已修复（已补充 Request/Response 字段注释及格式、枚举说明）

忽略：否

```
message GetDepartmentCurLevelByAppForClientResponse {
  string result = 1;
  repeated identity.v3alpha1.LevelInfo infos = 2;
}
```

#### [建议]

1. [建议] 通用 kim/internal/logic/service/thirdparty/plussvr/service.go:62 `GetDepartmentUsersByAppForClient`** 新增了按 **`wpsplus.Active`** 过滤非激活成员并修正 **`total`**（含 **`total < 0`** 兜底）的关键逻辑，但 **`service_test.go`** 中未补充对应单元测试**。在 `internal/logic/service/thirdparty/plussvr/service_test.go` 中为 `GetDepartmentUsersByAppForClient` 补充单元测试，覆盖全 active、混合状态过滤、total 扣减及小于 0 归零等边界场景。

规则：通用代码质量 > 关键逻辑无单测

忽略：否

```go
func (s *Service) GetDepartmentUsersByAppForClient(
	c context.Context,
	corpId, deptId, page, count, display int64,
	recursive bool,
) (result *plussvr.GetDepartmentUsersForClientResponse, err error)
```

1. [建议] A7 [D:/WorkCode/idl/newapi/identity/v3alpha1/wpsplus.proto:1037](file:///D:/WorkCode/idl/newapi/identity/v3alpha1/wpsplus.proto#L1037) **字符串字段 **`parent_id`** 和 **`org_dimension_id`** 未限制最大长度**。在字段注释或校验规则中明确 `parent_id` 和 `org_dimension_id` 的最大长度限制。

规则：WPS 365 API 规范 > A7 / OPS3 未限制 string/数组长度

状态：已修复（已在注释中补充长度上限 64 说明）

忽略：否

```
  string parent_id = 2;
  // 企业id，corp_id 为空时兜底使用
  int64 comp_id = 3;
  // 条线id(多维组织id)
  string org_dimension_id = 4;
```

1. [建议] 通用 [D:/WorkCode/udm/api/wpsplus/adapter/v7/iam_org_impl.go:1189](file:///D:/WorkCode/udm/api/wpsplus/adapter/v7/iam_org_impl.go#L1189) **新增关键方法 **`GetDepartmentCurLevelByAppForClient`** 缺少单元测试**。补充针对参数校验、分页拉取及错误返回路径的单元测试。

规则：通用代码质量 > 关键逻辑无单测

忽略：否

```go
func (i *IamOrgImpl) GetDepartmentCurLevelByAppForClient(ctx context.Context, params *model.GetDepartmentCurLevelForClientRequest) (res *model.GetDepartmentCurLevelForClientResponse, err error)
```

1. [建议] 通用 [D:/WorkCode/udm/api/wpsplus/adapter/v7/iam_org_impl.go:1202](file:///D:/WorkCode/udm/api/wpsplus/adapter/v7/iam_org_impl.go#L1202) **分页大小 **`100`** 与最大分页次数 **`5`** 为魔法数字**。参考 `Wps365WpsPlusAdapter` 定义具名常量（如 `pageSize`、`maxPages`）替代字面量。

规则：通用代码质量 > 魔法数字/字符串

忽略：否

```go
	limit := int64(100)
	//某些部门可能子部门超过100， 所以多拉几次
	for j := int64(0); j < 5; j++ {
```

1. [建议] GS7 [D:/WorkCode/udm/api/wpsplus/adapter/v7/iam_org_impl.go:1210](file:///D:/WorkCode/udm/api/wpsplus/adapter/v7/iam_org_impl.go#L1210) `levelInfo`** 指针在解引用 **`levelInfo.Depts`** 前未判断非 **`nil`。在访问 `levelInfo.Depts` 前增加 `if levelInfo == nil { break }` 或返回错误处理。

规则：Go 代码风格与安全编码 > GS7 接口/指针解引用前未判断非 nil

忽略：否

```go
		page := make([]*model.LevelInfo, 0, len(levelInfo.Depts))
```

1. [建议] 通用 [D:/WorkCode/udm/api/wpsplus/adapter/wps365_wpsplus_adapter.go:657](file:///D:/WorkCode/udm/api/wpsplus/adapter/wps365_wpsplus_adapter.go#L657) **新增关键方法 **`GetDepartmentCurLevelByAppForClient`** 缺少单元测试**。在 `api/wpsplus/adapter/wps365_wpsplus_adapter_test.go` 中补充 `page_token` 分页、`org_dimension_id` 透传及异常分支的单元测试。

规则：通用代码质量 > 关键逻辑无单测

忽略：否

```go
func (a *Wps365WpsPlusAdapter) GetDepartmentCurLevelByAppForClient(ctx context.Context, params *model.GetDepartmentCurLevelForClientRequest) (*model.GetDepartmentCurLevelForClientResponse, error)
```

1. [建议] 通用 [D:/WorkCode/udm/api/wpsplus/adapter/wps365_wpsplus_adapter.go:720](file:///D:/WorkCode/udm/api/wpsplus/adapter/wps365_wpsplus_adapter.go#L720) **响应结果字段使用魔法字符串 **`"ok"`。建议抽取或复用统一的常量（如 `OKResult`）替代硬编码字符串 `"ok"`。

规则：通用代码质量 > 魔法数字/字符串

忽略：否

```go
		Result: "ok",
```

1. [建议] 通用 [D:/WorkCode/udm/v6/wpsplus/api/wpsplus.go:1305](file:///D:/WorkCode/udm/v6/wpsplus/api/wpsplus.go#L1305) **新增关键方法 **`GetDepartmentCurLevelByAppForClient`** 缺少单元测试**。在 `v6/wpsplus/api/wpsplus_test.go` 中补充单元测试。

规则：通用代码质量 > 关键逻辑无单测

忽略：否

```go
func (c *WpsplusClient) GetDepartmentCurLevelByAppForClient(
```

1. [建议] 通用 [D:/WorkCode/udm/v6/wpsplus/api/wpsplus.go:1321](file:///D:/WorkCode/udm/v6/wpsplus/api/wpsplus.go#L1321) **分页大小 **`100`** 与最大分页次数 **`5`** 为魔法数字**。定义具名常量（如 `pageSize`、`maxPages`）替代字面量。

规则：通用代码质量 > 魔法数字/字符串

忽略：否

```go
	limit := int64(100)
	for j := int64(0); j < 5; j++ {
```

1. [建议] GS7 [D:/WorkCode/udm/v6/wpsplus/api/wpsplus.go:1335](file:///D:/WorkCode/udm/v6/wpsplus/api/wpsplus.go#L1335) `childrenResp`** 指针在解引用 **`childrenResp.Depts`** 前未判断非 **`nil`。在访问 `childrenResp.Depts` 前增加 `if childrenResp == nil { break }` 或返回错误处理。

规则：Go 代码风格与安全编码 > GS7 接口/指针解引用前未判断非 nil

忽略：否

```go
		for _, dept := range childrenResp.Depts {
```

1. [建议] 通用 [D:/WorkCode/udm/v6/wpsplus/api/wpsplus.go:1351](file:///D:/WorkCode/udm/v6/wpsplus/api/wpsplus.go#L1351) **响应结果字段使用魔法字符串 **`"ok"`。建议抽取或复用统一的常量替代硬编码字符串 `"ok"`。

规则：通用代码质量 > 魔法数字/字符串

忽略：否

```go
		Result: "ok",
```

1. [建议] 通用 [D:/WorkCode/udm/v7/iam/api/iam_organziation.go:548](file:///D:/WorkCode/udm/v7/iam/api/iam_organziation.go#L548) **新增关键方法 **`GetDeptCurLevelByApp`** 缺少单元测试**。在 `v7/iam/api/iam_organziation_test.go` 中补充鉴权头（`Authorization`、无 Cookie/KsoToken）及参数校验的单元测试。

规则：通用代码质量 > 关键逻辑无单测

忽略：否

```go
func (c *IamV7Client) GetDeptCurLevelByApp(ctx context.Context, companyId int64, deptId string, offset, limit int64, orgDimensionId string) (res *model.OrgDeptList, err error)
```

### 总结

| **级别**  | **数量** | **已修复** |
| ------- | ------ | ------- |
| 必须修复    | 3 项    | 3 项     |
| 建议优化    | 12 项   | 1 项     |
| 已忽略（前次） | 0 项    |         |
