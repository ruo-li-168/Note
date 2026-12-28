# force-update-workbench-bg-webp_2451933_cr_1

## CR 审查报告

**审查范围**：分支 `feat_add_new_custom_workbench_backpic` 相对 master 的增量变更（三点 diff master...HEAD，已排除 vendor/ 与 merge 带入变更）：

- internal/rollingscript/engine/svr_admin_fixscript.go
- internal/rollingscript/service/admin/fixscript/fix_workbench_bg_images_force_update/service.go（新增）
- internal/rollingscript/service/admin/fixscript/fix_workbench_bg_images_force_update/service_mock.go（新增）
- internal/rollingscript/service/admin/inittask/custom_workbench_bg_images_v2/init.go
- internal/service/custom_workbench/model/resource_config.go
- internal/service/custom_workbench/preset_bg_images.go
- assets/custom_workbench/resource_config/（16 张 png 删除 + 16 张 webp 新增，二进制资源不参与代码审查）

**审查模式**：增量审查（基于 feat_add_new_custom_workbench_backpic → master diff）；主 agent 串行审查（变更规模小、文件间调用链紧密，未启用 subagent）

**涉及规则**：Go 编码风格（GO）、安全编码（GS）、错误处理与日志（L/E/G/LOG）、复用与设计模式（R）、通用代码质量

### 问题列表

#### [必须]

1. [必须] GS1 service_mock.go:36 `libErr.Wrapf(err, ...)`** 中 err 此时恒为 nil，校验失败被静默吞掉**。`OnMockFinished` 中唯一的非 nil err 已在 L28-30 提前 return，进入此处循环时 err 必为 nil；`lib/errors` 的 `Wrapf` 对 nil 入参直接返回 nil（wrap_errors.go:57-58），导致「bg image not found in db」校验失败时返回 nil（成功），mock 校验形同虚设。须改用 `libErr.Errorf` 创建带堆栈的新错误。

规则：Go 安全编码 > GS1 err 吞没，未打日志或向上传递

忽略：否

```go
if !ok {
    return libErr.Wrapf(err, "bg image not found in db: %s", name)
}
```

1. [必须] GS1 service_mock.go:39 `res_content`** 为空校验失败同样被 **`Wrapf(nil)`** 吞掉**。与上条同因：`err` 为 nil 时 `Wrapf` 返回 nil，空值校验不生效。须改用 `libErr.Errorf("bg image res_content is empty: %s", name)`。

规则：Go 安全编码 > GS1 err 吞没，未打日志或向上传递

忽略：否

```go
if rc.ResContent == "" {
    return libErr.Wrapf(err, "bg image res_content is empty: %s", name)
}
```

#### [建议]

1. [建议] R2 service.go:12 `allBGImages`** 硬编码 16 个主题，与 **`model.BGImages`** + **`init.NewBGImages`** 内容重复**。两处 map 已是 webp 映射的事实来源，脚本内再复制一份，后续任一处增删主题都会漂移，可能出现"强制更新脚本漏掉新主题"。建议直接由 `model.BGImages` 与 `init.NewBGImages` 合并生成。

规则：复用与设计模式 > R2 多处相同流程仅细节不同

忽略：否

```go
// allBGImages 一次性脚本：覆盖 v1 + v2 全部预置背景图主题
var allBGImages = model.BGImageName2Path{
    "七彩渐变主题": "ColorfulGradient.webp",
    ...
}
```

1. [建议] R2 preset_bg_images.go:118 `ForceUpdateBGImages`** 与 **`CheckAndUpdateBGImages`** 主体完全一致，仅内部 oss 调用不同**（`CheckStoreKeyUpdate` vs `ForceUpdateStoreKey`），22 行逻辑重复。建议提取公共 helper（如传入回调/标志区分"检查后更新"与"强制更新"）。

规则：复用与设计模式 > R2 多处相同流程仅细节不同

忽略：否

```go
if err := s.oss.ForceUpdateStoreKey(ctx, updater); err != nil {
    return libErr.Wrapf(err, "[pos: Service.ForceUpdateBGImages] [params: updater = %v]", updater)
}
```

1. [建议] 通用 service_mock.go:43 **校验成功/完成通知使用 **`klog.ErrorCtx`**（Error 级）打印**。Error 级仅用于 5xx/外部异常，此处是校验通过的总结消息，应使用 `klog.InfoCtx`（或 WarnCtx）。（注：`init_mock.go` 中同样写法属存量代码，本次不重复提报。）

规则：通用代码质量 > 日志等级使用不当

忽略：否

```go
klog.ErrorCtx(ctx, "[OnMockFinished] all %d bg images force-updated", len(allBGImages))
```

1. [建议] 通用 svr_admin_fixscript.go:9 **import 块内新增多余空行，将同包 import 拆成两段**（`fill_workbench_and_block_id`/`fix_private_drive_app_name`/`fix_workbench_bg_images_force_update` 一组，其余一组），与其他文件 import 风格不一致。建议删除该空行，保持单组排列。

规则：通用代码质量 > 代码风格一致性

忽略：否

```go
	"ksogit.kingsoft.net/chat/woa-init-job/internal/rollingscript/service/admin/fixscript/fix_workbench_bg_images_force_update"

	"ksogit.kingsoft.net/chat/woa-init-job/internal/rollingscript/service/admin/fixscript/fix_comp_app_tag_members"
```

### 修复记录（2026-09-08 已逐项修复）

| **序号** | **级别** | **规则** | **文件**                   | **修复内容**                                                                                     | **状态** |
| ------ | ------ | ------ | ------------------------ | -------------------------------------------------------------------------------------------- | ------ |
| 1      | [必须]   | GS1    | service_mock.go:36       | `libErr.Wrapf(err, ...)` → `libErr.Errorf(...)`，恢复 mock 校验有效性                                | ✅ 已修复  |
| 2      | [必须]   | GS1    | service_mock.go:39       | `libErr.Wrapf(err, ...)` → `libErr.Errorf(...)`，恢复空值校验                                       | ✅ 已修复  |
| 3      | [建议]   | R2     | service.go:12            | `allBGImages` 改为由 `model.BGImages` + `custom_workbench_bg_images_v2.NewBGImages` 合并生成，消除重复维护 | ✅ 已修复  |
| 4      | [建议]   | R2     | preset_bg_images.go:95   | 提取公共 helper `updateBGImages`（回调区分检查/强制更新），两个公开方法瘦身为一行委托                                      | ✅ 已修复  |
| 5      | [建议]   | 通用     | service_mock.go:43       | `klog.ErrorCtx` → `klog.InfoCtx`（成功通知用 Info 级）                                               | ✅ 已修复  |
| 6      | [建议]   | 通用     | svr_admin_fixscript.go:9 | 删除 import 多余空行，并按 gofmt 恢复字母序排列                                                              | ✅ 已修复  |

**验证**：`gofmt -l` 通过；`go build`（fix_workbench_bg_images_force_update / custom_workbench / engine 三包）通过。

### 总结

| **级别**  | **数量** |
| ------- | ------ |
| 必须修复    | 2 项    |
| 建议优化    | 4 项    |
| 已忽略（前次） | 0 项    |
| 已修复     | 6 项    |
