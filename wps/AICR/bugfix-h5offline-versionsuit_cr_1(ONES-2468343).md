# bugfix-h5offline-versionsuit_cr_1(ONES-2468343)

## CR 审查报告

**审查范围**：`internal/conf/conf.go`、`internal/conf/conf_model.go`、`internal/http/app_admin.go`、`internal/model/const.go`、`internal/service/app/service.go`

**审查模式**：增量审查（基于 `master...HEAD` 三点 diff）

**涉及规则**：Go 编码风格、错误处理与日志、通用代码质量

### 问题列表

#### [建议]

1. [建议] 通用 conf.go:253 **最低协作版本默认值 **`"5.54.0"`** 在结构体默认值与 **`defaultWorkbenchOfflineH5GrayMinVersion`** 常量中重复维护**。后续改版本需改两处，易漏改；建议仅保留 `const defaultWorkbenchOfflineH5GrayMinVersion`，在 `GetFeatureSwitchConfig` 的 default 字面量中引用该常量。

规则：通用代码质量 > 魔法数字/字符串

忽略：否

```go
WorkbenchOfflineH5GrayMinVersion:     "5.54.0",
// ...
const defaultWorkbenchOfflineH5GrayMinVersion = "5.54.0"
```

1. [建议] GO3 service.go:17510 `workbench_gray`** 分支同时依赖白名单、版本门槛与鸿蒙豁免，关键业务规则未在代码处说明「为什么」**。配置字段注释已说明含义，建议在 `versionAllowed` / `IsHarmonyPlatform` 判断旁补充一行注释（非鸿蒙须满足最低版本；鸿蒙仅看白名单），便于后续维护与排查灰度问题。

规则：Go 代码风格与命名 > GO3 复杂逻辑须注释「为什么」

忽略：否

```go
minVersion := conf.GetWorkbenchOfflineH5GrayMinVersion(ctx)
versionAllowed := !model.VersionLtTarget(appVersion, minVersion)
if conf.GetWorkbenchOfflineWhitelist(ctx, compId, depthIds, platform) &&
    (versionAllowed || model.IsHarmonyPlatform(platform)) {
```

1. [建议] 通用 service.go:17510 **本次新增的版本门槛与 **`IsHarmonyPlatform`** 无对应单测**。建议为 `GetClientGray` 的 `workbench_gray` 路径或 `IsHarmonyPlatform` 补充表驱动测试（白名单命中/未命中、版本低于/高于/等于阈值、非法版本串、鸿蒙各 platform 常量）。

规则：通用代码质量 > 关键逻辑无单测

忽略：否

```go
versionAllowed := !model.VersionLtTarget(appVersion, minVersion)
```

### 总结

| **级别**  | **数量** |
| ------- | ------ |
| 必须修复    | 0 项    |
| 建议优化    | 3 项    |
| 已忽略（前次） | 0 项    |

### 审查说明（非问题）

- `VersionLtTarget` 在无法解析版本时返回 `false`，从而 `versionAllowed` 为 `true`，与 `custom_workbench` 等现有用法一致，本次未单独提报。
- `GetClientGray` 签名扩展后仅 `app_admin.getClientGray` 一处调用，调用链已同步传入 `device.AppVersion`。
