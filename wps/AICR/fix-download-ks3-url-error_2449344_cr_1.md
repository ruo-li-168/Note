# fix-download-ks3-url-error_2449344_cr_1

## CR 审查报告

**审查范围**：internal/http/app_package.go, internal/http/resource.go, internal/service/custom_workbench/workbench_block.go, internal/service/official_template/template.go, internal/service/official_template/template_devops_shared.go

**审查模式**：增量审查（基于 bugfix_fix_download_ks3_url_error → master 三点 diff，共 5 文件 5 处修改）

**涉及规则**：Go 代码风格与命名（GO1-GO11）、Go 安全编码（GS1-GS26）、错误处理与日志（L1-L6, G1-G6, LOG1-LOG14）、复用与设计模式（R1-R4）

### 背景

修复 ONES-2449344：离线包/文件下载链接中，`response-content-disposition` 文件名含空格时被 `url.QueryEscape` 编码为 `+`，不符合 RFC 5987（空格须用 `%20`），导致 KS3 下载文件名错误。修复方式为 `strings.Replace(url.QueryEscape(x), "+", "%20", -1)`。

**修复逻辑核查**（通过）：

- `url.QueryEscape` 仅对空格输出 `+`，文件名字面 `+` 会被编码为 `%2B`，不会被 `Replace` 误替换，替换安全
- 结合既有两次 Encode 流程，最终 KS3 解码一次后得到 `%20`，RFC 5987 解析正确

### 问题列表

#### [必须]

1. [必须] R1 internal/http/app_package.go:819 **相同的空格编码修复逻辑在 5 个文件复制粘贴（4 处连注释都完全一致），未提取公共函数**。本次 bug 修复需要 5 处同步改动，正说明该逻辑应收敛为单一工具函数（如 `pkg/util.EscapeContentDispositionFileName(name string) string`），避免后续同类编码问题再次出现漏改/改错的维护风险。

规则：复用与设计模式 > R1 大段与仓库内其它文件高度相似（CV）

忽略：否

```go
// 5 处完全相同或近似的表达式：
strings.Replace(url.QueryEscape(p.PackageName), "+", "%20", -1)
strings.Replace(url.QueryEscape(q.FileName), "+", "%20", -1)
strings.Replace(url.QueryEscape(p.PackageName), "+", "%20", -1)
strings.Replace(url.QueryEscape(p.PackageName), "+", "%20", -1)
strings.Replace(url.QueryEscape(fileName), "+", "%20", -1)
```

> 涉及位置：  
> internal/http/app_package.go:819 — `replaceAppPackageDownloadUrl`  
> internal/http/resource.go:61 — `requestDownloadFile`  
> internal/service/custom_workbench/workbench_block.go:911 — `replacePackageDownloadUrl`  
> internal/service/official_template/template.go:3081 — `replacePackageDownloadUrl`  
> internal/service/official_template/template_devops_shared.go:205 — `ensureExportDownloadFileName`

#### [建议]

1. [建议] GO6 internal/service/official_template/template_devops_shared.go:205 **该处 **`filename*=UTF-8''`** 使用大写，与其他 4 处 **`filename*=utf-8''`** 小写不一致，且未同步补充「空格按 RFC 5987」注释**。本次改动该行时未统一大小写风格，建议统一为小写 `utf-8''` 并补齐注释，保持 5 处一致。

规则：Go 代码风格与命名 > GO6 驼峰/下划线未统一，相似含义用不同词

忽略：否

```go
query.Set("response-content-disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", strings.Replace(url.QueryEscape(fileName), "+", "%20", -1)))
```

### 总结

| **级别**  | **数量** |
| ------- | ------ |
| 必须修复    | 1 项    |
| 建议优化    | 1 项    |
| 已忽略（前次） | 0 项    |

---

### 修复记录（2026-09-10）

**R1 已修复**：新增 `pkg/util/filename.go` 公共函数 `EscapeContentDispositionFileName`，5 处调用点（`app_package.go:819`、`resource.go:61`、`workbench_block.go:911`、`template.go:3081`、`template_devops_shared.go:205`）全部改为调用公共函数。新增 `pkg/util/filename_test.go` 单测（5 用例全过）。`go build` 通过；`go vet`/存量 `ConvertHourFromTimeZone` 测试失败均为存量问题，与本次改动无关。

**GO6 已修复**：`template_devops_shared.go:205` 的 `filename*=UTF-8''` 统一为小写 `utf-8''`，与其他 4 处一致。
