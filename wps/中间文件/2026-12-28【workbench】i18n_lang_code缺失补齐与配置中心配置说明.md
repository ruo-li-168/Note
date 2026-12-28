# 2026-12-28【workbench】i18n_lang_code 缺失补齐与配置中心配置说明

> 结论：线上灰度 workbench 跑新三态代码后，配置中心仍是旧配置（特性开关 JSON 里没有 `multilang_corpus_mode` 字段、Diff Keys 未配），服务回退到缺省 audit 态；审计影子对比报出的 5 个 key 只是新语料空间整族缺失 `i18n_lang_code_*`（共 19 条）的冰山一角。本轮已把这 19 条补进 `woa-portal-workbench_all.xlsx` 导入模板；配置中心按本文 §4 配置（在现有 JSON 上追加字段，不要新建同名配置、不要只配新命名空间）。

## 1. 线上日志证据（woa-portal-workbench，k8s_yxy_gray）

启动初始化（2026-12-25，灰度各 pod 均如此）：

```text
[conf] WatchMultilangNewCorpusSwitch unknown value="", fallback to audit
[conf] WatchMultilangNewCorpusSwitch initial key=woa_admin_feature_switch_conf multilang_corpus_mode= mode=audit
[conf] WatchMultilangCorpusDiffKeys initial key=woa_multilang_corpus_diff_keys len=0
```

即：现有 `woa_admin_feature_switch_conf` 的 JSON 里没有 `multilang_corpus_mode` 字段 → 空值回退 audit；`woa_multilang_corpus_diff_keys` 未配（len=0）。

审计差异（2026-12-28 01:00–03:15（+8）共 82 条、16 个批次，每批 5 条在同一秒内）：

| key | 次数 |
| --- | --- |
| i18n_lang_code_zh_cn | 18 |
| i18n_lang_code_en_us | 16 |
| i18n_lang_code_ja_jp | 16 |
| i18n_lang_code_th_th | 16 |
| i18n_lang_code_zh_hk | 16 |

audit 态对外仍服务旧语料，用户侧文案不受影响；差异只出现在影子新语料对比 warn（不去重，有请求触发就报）。

## 2. 根因：新空间整族缺失语言名 key（19 条）

- 导入模板更新前 `woa-portal-workbench_all.xlsx` 共 247 条物料，按「服务端key」查 `i18n_lang_code` 为 **0 命中**；仓内新语料生成文件 `internal/model/i18n/lang_words_gen.go` 同样 0 命中。
- admin 源空间 `admin_all (1).xlsx` 有完整一族 **19 条**：`i18n_lang_code_zh_cn/en_us/zh_tw/ja_jp/th_th/zh_hk/de_de/pt_br/es_mx/ar_sa/id_id/pt_pt/fr_fr/es_es/pl_pl/ru_ru/ko_kr/vi_vn/ms_my`（版本 V5.48、标签「工作台」、源编号 73933–73951）。
- 代码侧只有 10 条被真正引用：`comm/old_admin/i18n/lang.go` 的 `langCodeToI18nKey` 映射了 zh_cn/en_us/zh_tw/ja_jp/th_th/zh_hk/de_de/pt_br/es_mx/ar_sa，`LangCodeToTextI18n` 取文案、取不到回退中文硬编码。12-17 扫描口径按 `MLang*` 常量与字面量引用，漏掉了这组经映射表间接引用的 key，所以整族没迁。
- 日志只报 5 条，是因为只有这 5 个语言名在当前流量/调用路径里被请求（zh_tw/de_de/pt_br/es_mx/ar_sa 等其余引用条目未触发）；其余 9 条未引用条目也一并缺失，补齐时按整族 19 条补，避免后续触发再报。

## 3. 导入模板表已更新

文件：同目录 `woa-portal-workbench_all.xlsx`，247 → 266 条物料。

- 在表末尾追加第 249–267 行（数据行）：19 条 `i18n_lang_code_*`，整行复制自 `admin_all (1).xlsx`（20 个语言列文案、客户端版本 V5.48、标签「工作台」、各端 key 空缺与 admin 源一致）。
- zh-TW 列特殊处理：admin 源中这 19 条的「台湾繁体」列全部为空，平台导入时以「zh-TW 翻译结果为空」拒绝导入；而本表原有 247 行该列全部非空（多数与香港繁体列相同）。按同一惯例，这 19 行的台湾繁体以**香港繁体列文案填充**（如 `i18n_lang_code_zh_tw` 填「繁體中文（中國台灣）」），全表 zh-TW 空值清零后再导入。
- 「编号」列清空（原表 247 行也均为空），导入时由平台为新空间分配编号，避免与 admin 源编号 73933–73951 冲突。
- 导入操作：多语言平台 `woa-portal-workbench` 空间导入时可按「服务端key」筛选这 19 行单独导入（或全量导入本表，内容与现空间存量一致）。
- 导入后在 workbench 仓重新生成新语料并发布：`tri multilang generate -n woa-portal-workbench -o internal/model/i18n`，提交 `lang_words_gen.go` 变更后走正常发版。

## 4. 配置中心应该怎么配置

### 4.1 命名空间：写回现有配置所在的默认命名空间，不要新建 woa-portal-common

现行代码（`internal/portalworkbench/conf/multilang_corpus_conf.go`）用 `client.GetAs/GetString`（无 Ns 变参）读两个 key，只认本服务默认命名空间（`KAE_CONFIG_DEFAULT_NAMESPACE`，仓库部署模板默认值为 `woa-collection`，以线上该环境变量实际值为准）。现有 `woa_admin_feature_switch_conf` 就在这个命名空间里（其余开关字段在用）。

⚠️ 与本地需求文档《2026-12-16【需求】【门户】【工作台】多语言语料仓库&单测适配新仓库》的配置变动表（`woa-portal-common` 统一开关）口径不一致：代码没有按命名空间参数读 `woa-portal-common`，只把配置写到新建命名空间不会生效；以代码为准，在现有默认命名空间里追加字段。真要统一命名空间需改代码走 `GetAsWithNs/AddKeyListenerWithNs`，当前未实现。

### 4.2 特性开关：在现有 JSON 上追加字段（不要整段替换掉原有字段）

键：`woa_admin_feature_switch_conf`（默认命名空间），在原 JSON 基础上追加一个字段，其余字段保持原值（整段替换成只含该字段会把其他开关打回缺省 false）:

```json
{
  "<现有其他字段保持不变>": "...",
  "multilang_corpus_mode": "audit"
}
```

三态取值（大小写/空白不敏感；空或未知值回退 audit 并打 warn）:

- `"old"`：对外走旧全量语料（`comm/old_admin/i18n`），无影子对比。
- `"audit"`：对外仍走旧语料，后台用新语料影子对比，文案不一致的 key+lang 打 `corpus audit diff` warn（已配 Diff Keys 的条目除外）。
- `"new"`：对外走新语料（`internal/model/i18n`）并合并 Diff Keys 覆盖层。
- 历史二态值 `"true"/"false"` 不再兼容：`true` 会被当作未知值回退 audit（不是 new！），不要再写回 true/false。

发布顺序：先在灰度命名空间把该字段显式写 `"audit"`（与当前回退行为一致，仅消除 unknown warn 并让状态可观测）→ 导入补齐并发布新生成语料 → 看审计 diff 清零 → 改 `"new"`。回滚随时改回 `"old"`，热切换无需重启/发版（监听回调整表重建发布）。

### 4.3 Diff Keys（过渡期可选）：先配它可立即止住 warn 并垫付 new 切换

键：`woa_multilang_corpus_diff_keys`（同默认命名空间），值为字符串形式的平铺 JSON：`{"<key>": {"<lang>": "<文案>"}}`，lang 用 BCP 47 形式（与代码 `GetI18nMsg` 的 lang 参数一致，如 `zh-CN`）。效果：audit 态已配 key+lang 不再报 diff；new 态建表时把覆盖项合并进生效表并补入缺失 key。

下行按 **19 个 key、仅中文** 配置：key 取 §3 补齐的整族 19 条（代码引用的 10 条 + 其余 9 条预防），每个 key 只配 `zh-CN` 一条（文案取源表简体中文列）。按现行代码语义（audit 按 key+lang 精确匹配才抑制、new 态合并覆盖条目生效），该配法仅压制 zh-CN 请求的审计 warn，其他语言请求仍会报；new 态中文返回配置文案，其他语言经默认语言回退返回中文。

```json
{
  "i18n_lang_code_ar_sa": {"zh-CN":"阿拉伯语（沙特阿拉伯）"},
  "i18n_lang_code_de_de": {"zh-CN":"德文"},
  "i18n_lang_code_en_us": {"zh-CN":"英文"},
  "i18n_lang_code_es_es": {"zh-CN":"西班牙语（西班牙）"},
  "i18n_lang_code_es_mx": {"zh-CN":"西班牙文（墨西哥）"},
  "i18n_lang_code_fr_fr": {"zh-CN":"法语（法国）"},
  "i18n_lang_code_id_id": {"zh-CN":"印尼语"},
  "i18n_lang_code_ja_jp": {"zh-CN":"日文"},
  "i18n_lang_code_ko_kr": {"zh-CN":"韩语"},
  "i18n_lang_code_ms_my": {"zh-CN":"马来语"},
  "i18n_lang_code_pl_pl": {"zh-CN":"波兰语"},
  "i18n_lang_code_pt_br": {"zh-CN":"葡萄牙文（巴西）"},
  "i18n_lang_code_pt_pt": {"zh-CN":"葡萄牙语（葡萄牙）"},
  "i18n_lang_code_ru_ru": {"zh-CN":"俄语"},
  "i18n_lang_code_th_th": {"zh-CN":"泰文"},
  "i18n_lang_code_vi_vn": {"zh-CN":"越南语"},
  "i18n_lang_code_zh_cn": {"zh-CN":"简体中文"},
  "i18n_lang_code_zh_hk": {"zh-CN":"繁体中文（中国香港）"},
  "i18n_lang_code_zh_tw": {"zh-CN":"繁体中文（中国台湾）"}
}
```

使用提醒：Diff Keys 只是过渡垫付，配上后只是压掉已配 key+lang（本例为全部 19 个 key 的 zh-CN）的审计 warn，不能再当作「生成语料已补齐」的验证信号；正道仍是 §3 导入补齐 + 重新生成 + 发版，生成语料生效且 audit 无 diff 后应清空该键（删除配置或置空字符串），再切 `"new"`。JSON 格式错误时服务打 warn 并保留上一份覆盖，不会整表崩。

## 5. 验证方法

1. 改配置后看启动/变更日志：`WatchMultilangNewCorpusSwitch initial/updated ... multilang_corpus_mode=<值> mode=<值>`，不再出现 `unknown value=""`。
2. Diff Keys 生效时看：`corpus diff overrides applied keys=...`。
3. audit 期持续观察 `corpus audit diff` 是否归零（补齐发版后应为 0；只配了 Diff Keys 时为被压制，不算真归零）。
4. 切 `"new"` 后关注 `corpus key not found ... mode=new`（新链路未命中，同 key+lang 只打一次）：该日志出现即说明生成文件或覆盖层仍有缺口。

## 6. 其他仓待核查（本次未处理）

panel/component/main 三仓的导入导出表与新语料生成文件对 `i18n_lang_code_*` 同样是 0 命中（panel_all 30 条、component_all 40 条、main_all 3 条物料）。三仓代码同样继承了 `langCodeToI18nKey` 映射，灰度切 audit/new 前建议按本文对三仓做同样的日志核查与补齐，补齐源同为 admin 源表这 19 条。
