# 2026-12-17【测试】【盘点】admin_back 测试环境造数数据预览（正式环境导出样本）

导出时间：2026-12-17

数据来源：

- 技术文档：`2026-12-16【需求】【门户】【工作台】多语言语料仓库&单测适配新仓库.md`
- 正式环境：`woa-app-GA`（SRE 集群 1448）`woa_international` 库，`admin` 空间（id=28）
- 人员模板：测试环境（`woa-Beta`，集群 751）`woa_international` 的 `testfff` 空间（id=225）
- 目标：在测试环境新造空间 `admin_back`，信息取正式 admin 数据，人员参照 testfff；样本只求能测试（12 个物料 / 240 行文案）

## 1. 空间主行模板（源：正式 admin id=28）

| 字段 | 正式 admin 值 | admin_back 取值建议 |
|---|---|---|
| name | admin | **admin_back** |
| description | （空） | （空） |
| creator | 100041475846 | 待定：正式创建者，或 testfff 创建者 100002594211（见决策点 1） |
| status_code | 2（启用） | 2 |
| ctime | 1762841399 | 执行时刻 |

## 2. 语言配置模板（源：正式 admin，19 行照抄）

sourcelang 全部 `zh-CN`，finished/total 全部 0，目标语言 19 个：

ar-SA、de-DE、en-US、es-ES、es-MX、fr-CA、fr-FR、id-ID、ja-JP、ko-KR、ms-MY、pl-PL、pt-BR、pt-PT、ru-RU、th-TH、vi-VN、zh-HK、zh-TW

注：正式行 creator 为 100011644721 / 100041475846 混填；testfff 的 19 行语言与这 19 个完全一致且 creator 统一为 100002594211。若人员统一替换，语言行 creator 也一并改为 100002594211。

## 3. 人员模板（源：测试 testfff 的 namespace_auth，2 行）

| auth_type | subject_type | subject_id | creator | ctime |
|---|---|---|---|---|
| 1（普通使用者） | 3（企业） | 648112656 | 100002594211 | 1797417607 |
| 2（管理员） | 1（用户） | 100002594211 | 100002594211 | 1797417607 |

testfff 空间主行：name=testfff，creator=100002594211，status_code=2，自身 0 个物料（空壳空间，适合当人员/语言模板）。

## 4. 样本物料清单（源：正式 admin，12 条）

desc、pictures 全部为空；每条带 6 个平台 key 行（仅 server 有值，其余 android/ios/web/pc/harmonyos 为空字符串占位行），20 种语言文案（plurals 全为空）。

| 正式 material_id | server key | version | tags | creator | updateby | 覆盖说明 |
|---|---|---|---|---|---|---|
| 82421 | identity_login_require_woa_wps_account | V5.53 | admin | 127716302 | 127716302 | portal-main 三 key 之一 |
| 82123 | admin_permission_check_failed | V5.53 | admin | 127716302 | 127716302 | portal-main 三 key 之一 |
| 82616 | admin_rbac_no_permission | V5.53 | admin | 127716302 | 127716302 | portal-main 三 key 之一 |
| 82213 | workbench_at_least_one_visible | V5.53 | admin | 127716302 | 127716302 | workbench |
| 82791 | workbench_banner_intro_title | V5.53 | （空） | 127716302 | 127716302 | workbench 组件介绍 |
| 82508 | workbench_approve_approved | V5.53 | admin | 127716302 | 127716302 | workbench |
| 64301 | workstation_assistant_apply_pass_btn | V5.235 | （空） | 100011644721 | 100041475846 | workstation |
| 82801 | workstation_app_version_scope_etc | V5.53 | （空） | 127716302 | 127716302 | workstation |
| 82266 | tab_bar_add_non_app_entry_not_supported | V5.53 | admin | 127716302 | 127716302 | panel（导航栏 tab_bar） |
| 82294 | tab_bar_entry_invalid | V5.53 | admin | 127716302 | 127716302 | panel（导航栏 tab_bar） |
| 82195 | admin_no_permission | V5.53 | admin | 127716302 | 127716302 | admin 通用 |
| 82212 | identity_login_not_support_personal_account | V5.53 | admin | 127716302 | 127716302 | identity |

## 5. 文案样本（主 key 三语预览，全部 240 行见同目录 `admin_back样本文案导出.txt`）

| key | zh-CN | en-US | ja-JP |
|---|---|---|---|
| identity_login_require_woa_wps_account | 请使用已开通WOA的WPS账号登录 | Sign in with a WOA-enabled WPS account | WOAが有効なWPSアカウントでログインしてください |
| admin_permission_check_failed | 权限检查错误 | Permission check error. | 権限チェックエラー |
| admin_rbac_no_permission | RBAC检验后该用户没有权限 | You do not have permission after RBAC verification. | RBAC検証の結果、このユーザーには権限がありません |

## 6. 建空间行数与字典

- 合计：1 空间 + 19 语言 + 2 权限 + 12 物料 + 240 文案 + 72 key = **346 行**
- 字典（material_dictionary）不照抄正式全量，复制后按样本物料汇总重建：tags 场景值 `{admin}`、version 场景值 `{V5.53, V5.235}`，共 3 行

## 7. 待确认决策点

1. **creator 等人员字段**：namespace/语言/权限的 creator 用 testfff 创建者（100002594211）统一替换（推荐，与“人员参照 testfff”口径一致）；物料的 creator/updateby 是保留正式导出值（127716302 等），还是也统一替换？
2. **时间字段**：ctime/utime 用脚本执行时刻（推荐），还是保留正式导出原值？
3. **样本范围**：12 个物料是否够测试，或是否要扩大（例如按四仓冻结清单全量 296 个 key）。
