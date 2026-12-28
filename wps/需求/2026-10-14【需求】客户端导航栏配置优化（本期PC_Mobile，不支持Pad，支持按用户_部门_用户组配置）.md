# 2026-10-14【需求】客户端导航栏配置优化（本期PC/Mobile，不支持Pad，支持按用户/部门/用户组配置）

# 版本历史

| **版本**     | **变更内容**                                                                                   | **修改人** | **修改时间**   |
| ---------- | ------------------------------------------------------------------------------------------ | ------- | ---------- |
| **v1.0.0** | 方案初稿                                                                                       | @胡瀚引    | 2026-10-20 |
| **v1.0.1** | 评审修改 表结构修改                                                                                 | @胡瀚引    | 2026-10-22 |
| **v1.0.2** | 重新同步接口文档                                                                                   | @胡瀚引    | 2026-11-09 |
| **v1.0.3** | 数据模型索引调整 每个comp+client最多200，索引加快优先，因此只添加comp+client索引 增加comp+client+default索引，保证每个企业只有一个兜底 | @胡瀚引    | 2026-11-18 |

# 评审记录

> 各利益相关方（研发、QA等）对此方案的审核意见，需求负责人可事先@相关人知悉。  
> 注意：在发起产研测（产品、研发、测试）三方评审（公审）的时候，务必在研发内首先通过评审（内审）！  
> 注意：SA级的需求【[云和协作-2025研发数字化.ksheet](https://kdocs.cn/l/cpEe5EOEItJ2)】需更大范围的评审。

# 需求理解

> 😵
>
> 明确需求的**背景、要点**。便于文档阅读方理解后续的实现方案的合理性，同时便于实现者设计更完善的自测用例。
>

> 【**建议**】  
> 一般的需求理解，可能包括这些内容：  
> 1. 产品交互流程是怎样的？  
> 2. 是否与竞品有较大差异？为什么会这样？  
> 3. 是否太复杂而影响体验？我有无在产品方案中提出合理的评论，但因为其他因素而不得不处理？  
> 4. 是否会加重后端系统负载，为了产品体验我将如何规避？比如，一些轮询？  
> 5. 涉及到哪些服务？可粗略评估需求改动面、影响面。

[客户端导航栏配置优化（支持Pad单独配置，支持按用户_部门_用户组配置）.otl](https://365.kdocs.cn/l/cqp8vlA1U7fF)

## **需求背景**

目前，据华润数科、农发行、湖南财信等客户反馈，现有客户端导航栏的“一刀切”静态配置模式，**无法按用户身份、角色或部门进行动态调整，难以满足实际的权限管理与业务需求**

![桌面端](assets/导航栏策略页签_1797563617988.png)

![导航栏配置页面](assets/导航栏配置页面_1797563618866.png)

## **需求要点**

1. 当前一个企业仅有一组导航栏配置，需要策略化导航栏配置，一个策略对应一组导航栏配置，一个企业能创建多条策略
2. 需要支持包括策略创建，更新，列表，搜索，排序功能
3. 

| **需求**  | **说明**                                                                   |
| ------- | ------------------------------------------------------------------------ |
| 策略上限    | 单企业、单 `client_type` 下 **自定义策略最多 200 条**（不含兜底）；展示「已创建 X/200」              |
| 列表顺序    | 新建策略插入自定义列表 **第一位**；编辑元数据/导航 **不改变** 排序位置                                |
| 排序（优先级） | **数值越大越优先**（与「列表越靠前优先级越高」一致）；命中时取 **priority 最大** 的策略                    |
| 兜底策略    | 迁移生成，名称 **「全体成员生效」**；范围 comp；永远 **使用中**；**不可删除、不可停用、不可排序**；列表 **永远最后**   |
| 启停      | 仅自定义策略可「使用中 / 待启用」；兜底始终使用中                                               |
| 名称      | ≤50 字；字符集见需求；同一企业同一端下 **使用中+待启用** 名称不可重复                                 |
| 可见范围    | 创建时至少 1 项；**禁止** 全体成员的自定义策略；每项须在管理员 **分级数据权限** 内                         |
| 命中（客户端） | 取 **status=使用中** 且用户命中可见范围且 存在对应 config 导航数据 的策略中 **priority 最大者**；否则兜底。 |
| 失败兜底    | 请求超时/失败时使用 **全体成员** 策略（见需求 4.2）                                          |
| 分级权限    | **列表查看、排序管理**：所有管理员可见/可排序；**新建、编辑、启停、删除、选择可见范围**：校验分级数据权限                |
| 前置依赖    | 轻打卡、轻审批能力就绪后，管理端再解除移动端主导航配置限制（需求第七节）                                     |

# 实现方案

> 😎
>
> 方案设计的**考量点，实施步骤**等，即如何严格一致地满足产品的需求。本节给一些参考意见，视具体需求方案可选择性填写。
>

## 总览

### 现状

#### 相关接口

**客户端：**

1. GET /v1/xz_ui/pc?scope=user（用户配置）
2. GET /v1/xz_ui/pc?scope=enterprise（企业配置）
3. GET /v1/xz_ui/:client_type/main_tab_bars 客户端 — 查询用户主导航栏 
4. POST  /v1/xz_ui/:client_type/main_tab_bars/add 客户端 — 主导航栏添入口 
5. POST  /v1/xz_ui/:client_type/main_tab_bars/delete 客户端 — 主导航栏删入口 
6. POST  /v1/xz_ui/:client_type/main_tab_bars/update 客户端 — 主导航栏全量排序 （覆盖配置）

**管理后台：**

1. GET /v1/wpsplus/xz_ui/pc?scope=enterprise（企业配置）
2. POST /v1/wpsplus/xz_ui/pc/update?scope=enterprise（更新导航栏企业配置）

#### **数据存储**

配置存储于表**kim_main_tab_bar**中，与kim_main_tab_bar_item关联，存储配置中的实体有三种数据

1. userid>0,compid>0，用户配置（仅主导航栏的primary和more）
2. userid=0,compid>0，企业配置
3. userid=0,compid=0，金山办公兜底默认配置

### 策略化后数据存储方式

```
erDiagram
    kim_main_tab_bar_config ||--o{ kim_main_tab_bar : "1:N 各 area 配置"

    kim_main_tab_bar_config {
        bigint id PK "策略主键"
        bigint user_id "创建人用户id"
        bigint comp_id "企业id"
        varchar client_type "pc | mobile"
        varchar name "策略名称"
        varchar description "策略描述"
        tinyint is_default "1=兜底全体成员"
        tinyint status "0待启用 1使用中"
        bigint priority "越大越优先，兜底=0"
        bigint version "策略版本"
        text visible_scopes "JSON对象字符串，见下"
        bigint ctime
        bigint utime
    }

    kim_main_tab_bar {
        bigint id PK
        bigint user_id "0=企业配置，>0=用户 primary/more"
        bigint comp_id "0=金山全局默认"
        varchar client_type "pc | mobile"
        varchar area "primary|more|main_frame_tab_bar|..."
        bigint config_id "0=未策略化或用户行；关联 config.id"
        varchar items "入口 item id 列表，顺序=展示顺序"
        bigint ctime
        bigint utime
    }

```

1. 创建策略表：**kim_comp_config**
2. 创建策略可见范围表：**kim_comp_config_scope_member**
3. 导航栏表：**kim_main_tab_bar**
    1. 存在唯一键（userid，compid，area，client_type），但策略化后一企业有多组导航栏配置
    2. 增加config_id关联**kim_comp_config表中的id列**
    3. 增加唯一键（userid，compid，area，client_type，config_id），一条策略对应一组导航栏配置
    4. 管理后台企业配置更新時存入多条数据，userid=0，compid（策略表需要关联这些area的数据）

```
    //area
    MainFrameTabBarStr    = "main_frame_tab_bar"
    MainTabBarPrimaryStr  = "primary"
    MainTabBarMoreStr     = "more"
    PersonalCenterMenuStr = "personal_center_menu"
    MeMenuStr             = "me_menu"
```

### 兜底初始化

1. [2026-10-22【脚本】客户端导航栏配置优化数据清洗方案.otl](https://365.kdocs.cn/l/cbiikVnfBQJv)
2. initjob：全部数据清洗（）
    1. 从kim_main_tab_bar中找出user_id=0 AND comp_id>0的distinct(comp_id,client_type)
    2. 每个(comp_id, client_type)：
        1. INSERT一条**kim_comp_config：name：****全体成员生效****，is_default=1，status=使用中，priority=0，...**
        2. UPDATE kim_main_tab_bar SET config_id=<INSERT的策略id> WHERE user_id=0 AND comp_id=? AND client_type=? AND config_id=0
3. 懒加载：通过接口初始化
    1. 请求策略或者导航栏相关接口的时候，检查企业是否有策略
    2. 如果没有创建兜底策略，并查询企业是否有旧导航栏配置
    3. 企业如果有旧配置，将策略关联旧导航栏配置，如果没有使用金山办公默认配置关联当前企业的兜底策略

### 排序数据（优先级）

 稀疏序号（间隙100排序）

- 插到最前：新  = next.priority / 2，如果新priority==0触发全量重排（200条）
- 插到最后（置顶）：新 order = `prev.priority + 100`，如果新priority>65536，触发全量重排
- 插到中间：新 priority= `(prev.priority + next.priority) / 2`，如果新priority=prev.priority，触发全量重排
- 兜底策略，priority=0
- 自定义策略从100起

### 客户端获取导航栏接口

1. 增加额外查询：根据priority查询启用的策略，根据策略查询导航栏设置
    1. 如果未启用策略，使用默认的策略
    2. 如果没有默认的策略，使用金山办公兜底策略

## 接口定义

> **【建议】**一般接口可能包含这些类型：  
> 1. 对外开放的API，按`365API`要求，参考：[365API规范.docx](https://365.kdocs.cn/l/cvtcpgk1eU1y?openfrom=docs)，文档需更新到KBE平台；  
> 2. 其他内部API，一般要求放“青鸟平台”；（是否同步365API的接口到青鸟，可项目组内协商）  
> 3. 服务间的RPC接口；  
> 另：不建议在本文档中提供接口定义，避免后续接口的多份维护。

### 权限校验说明

创建/更新：管理员数据域需要包含创建/更新的可见范围的所有部门

排序/查看：所有管理员都可以，普通成员不行

客户端接口：普通成员

### 创建策略

**变更类型**：新增

**接口定义**： /v1/wpsplus/xz_ui/:client_type/config/create

**接口类型**：POST

**说明**：

    1. 创建策略接口，创建tab_bar复用现有的update接口逻辑，tabbar校验与现在一致
    2. 单企业单端最多 **200 条策略**（含兜底）

**入参**

Path：

| **参数名**       | **类型**   | **必填** | **说明**                    |
| ------------- | -------- | ------ | ------------------------- |
| `client_type` | `string` | 是      | `pc`：桌面端策略；`mobile`：移动端策略 |

Body：

| **参数名**                         | **类型**   | **必填** | **说明**                                          |
| ------------------------------- | -------- | ------ | ----------------------------------------------- |
| `status`                        | `string` | 否      | 默认关闭 pending，开启active                           |
| `name`                          | `string` | 是      | 策略名称,≤50 字符，只允许中文/英文/数字/空格/-_；同企业同端不可重名         |
| `visible_scopes`                | `array`  | 是      | 可见范围,缺权限口径：`visible_scopes` 必须都在当前管理员数据域内，越权直接拒 |
| `visible_scopes[].id`           | `string` | 是      | 成员id                                            |
| `visible_scopes[].type`         | `string` | 是      | 成员类型`user/dept/group`                           |
| `tab_bars`                      | `object` | 必传     | 不传tab_bars不让通过                                  |
| `tab_bars.main_frame_tab_bar`   | `object` |        |                                                 |
| `tab_bars.main_tab_bar`         | `object` |        |                                                 |
| `tab_bars.personal_center_menu` | `object` |        |                                                 |
| `tab_bars.me_menu`              | object   |        | `items` 长度 0～10                                 |

**入参示例**

```json
{
  "name": "销售组A导航栏配置",
  "status": "active",
  "visible_scopes": [
    { "type": "user", "id": "10001"}
  ],
  "tab_bars": {
    "main_frame_tab_bar": {
      "items": [
        { "type": "widget", "item_key": "message", "is_fixed": false }
      ]
    },
    "main_tab_bar": {
      "primary": [
        { "type": "widget", "item_key": "doc", "is_fixed": false },
        { "type": "widget", "item_key": "workbench", "is_fixed": true }
      ],
      "more": [
        { "type": "widget", "item_key": "mail", "is_fixed": false }
      ]
    },
    "personal_center_menu": {
      "items": [
        { "type": "widget", "item_key": "contacts", "is_fixed": false }
      ]
    }
  }
}
```

**出参**

| **参数名**     | **类型**  | **说明** |
| ----------- | ------- | ------ |
| `config_id` | `int64` | 策略ID   |

**出参示例**

```json
{
    "code":0,
    "msg":"success",
    "data":{ 
        "config_id": 9001002003001
    }
}
```

### 更新导航栏

**变更类型**：新增

**接口定义**： /v1/admin/wpsplus/xz_ui/:client_type/update

**接口类型**：POST

**说明：**

    1. 兜底只能改 `name`；传 `visible_scopes` 报 `兜底策略不可设置可见范围`，设 `pending` 报 `兜底策略不可设置为未启用`
    2. tab_bars写入规则与现在的导航栏更新接口一致

**入参：**

Path 

| **参数名**       | **类型**   | **必填** | **说明**          |
| ------------- | -------- | ------ | --------------- |
| `client_type` | `string` | 是      | `pc` / `mobile` |

Query

| **参数名**     | **类型**  | **必填** | **说明** |
| ----------- | ------- | ------ | ------ |
| `config_id` | `int64` | 是      | 策略id   |

Body

与创建接口一致

| **参数名**                         | **类型**   | **必填（pc）** | **说明**                                 |
| ------------------------------- | -------- | ---------- | -------------------------------------- |
| `status`                        | `string` | 否          | 默认关闭 pending，开启active                  |
| `version`                       | `int64`  | 是          | 版本号，如果`config_id>0`，传入对应配置的`version+1` |
| `name`                          | `string` | 是          | 策略名称                                   |
| `visible_scopes`                | `array`  | 是          | 可见范围                                   |
| `visible_scopes[].id`           | `string` | 是          | 成员id                                   |
| `visible_scopes[].type`         | `string` | 是          | 成员类型`user/dept/group`                  |
| `tab_bars`                      | `object` | 必传         | 不传tab_bars不让通过                         |
| `tab_bars.main_frame_tab_bar`   | `object` |            |                                        |
| `tab_bars.main_tab_bar`         | `object` |            |                                        |
| `tab_bars.personal_center_menu` | `object` |            |                                        |
| `tab_bars.me_menu`              | object   |            | `items` 长度 0～10                        |

**入参示例：**

```json
{
  "name": "销售组A导航栏配置-v2",
  "status": "active",
  "version": 8,
  "visible_scopes": [
    { "type": "user", "id": "10001" },
    { "type": "dept", "id": "20002" }
  ],
  "tab_bars": {
    "main_frame_tab_bar": {
      "items": [{ "type": "widget", "item_key": "message", "is_fixed": false }]
    },
    "main_tab_bar": {
      "primary": [{ "type": "widget", "item_key": "doc", "is_fixed": false }],
      "more": [{ "type": "widget", "item_key": "mail", "is_fixed": false }]
    },
    "personal_center_menu": {
      "items": [{ "type": "widget", "item_key": "contacts", "is_fixed": false }]
    }
  }
}
```

**出参:**

```json
{"code":0,"msg":"success","data":{}}
```

### 策略列表+搜索

**变更类型**：新增

**接口定义**：/v1/wpsplus/xz_ui/:client_type/config/list?offset=&limit=&with_total=true

**接口类型**：GET

**说明**：

    1. 策略列表接口，按照优先级高到低排序

**入参**

Path：

| **参数名**       | **类型**   | **必填** | **说明**                    |
| ------------- | -------- | ------ | ------------------------- |
| `client_type` | `string` | 是      | `pc`：桌面端策略；`mobile`：移动端策略 |

Query：

| **参数名**          | **类型**   | **必填** | **说明**                                  |
| ---------------- | -------- | ------ | --------------------------------------- |
| `offset`         | `int`    | 否      | 不传，默认0                                  |
| `limit`          | `int`    | 否      | 不传，默认20，超过100报错                         |
| `with_total`     | `bool`   | 否      | 默认false                                 |
| `keyword`        | `string` | 否      | 搜索策略名称，模糊匹配                             |
| `status`         | `string` | 否      | 搜索生效状态，                                 |
| `search_creator` | `string` | 否      | 我创建或修改的/全部 create_or_update_by_user/all |

**出参**

| **参数名**                                | `类型`     | **说明**                |
| -------------------------------------- | -------- | --------------------- |
| `total`                                | `int`    | 策略总数，用于结算总页数          |
| `config_items`                         | `array`  | 策略列表                  |
| `config_items[].id`                    | `int`    | 带上id就是更新，不带上就是创建      |
| `config_items[].status`                | `string` | 默认关闭 pending，开启active |
| `config_items[].name`                  | `string` | 策略名称                  |
| `config_items[].creator`               | `object` | 创建人                   |
| `config_items[].creator.name`          | `string` | 创建人名字                 |
| `config_items[].creator.id`            | `int64`  | 创建人id                 |
| `config_items[].updater`               | `object` | 创建人                   |
| `config_items[].updater.name`          | `string` | 创建人名字                 |
| `config_items[].updater.id`            | `int64`  | 创建人id                 |
| `config_items[].utime`                 | `int64`  | 更新时间                  |
| `config_items[].version`               | `int64`  | 当前配置版本                |
| `config_items[].visible_scopes`        | `array`  | 可见范围                  |
| `config_items[].visible_scopes[].id`   | `string` | 成员id                  |
| `config_items[].visible_scopes[].type` | `string` | 成员类型                  |
| `config_items[].visible_scopes[].name` | `string` | 成员名字                  |
| `config_items[].is_editable`           | `bool`   | 该配置是否可以被编辑            |
| `config_items[].is_default`            | `bool`   | 是否兜底                  |

**出参示例**

```json
{
  "code": 0,
  "msg": "成功",
  "data": {
    "total": 3,
    "config_items": [
      {
        "id": 9001002003002,
        "name": "销售组A导航栏配置-v2",
        "status": "active",
        "version": 8,
        "utime": 1794196800,
        "is_default": false,
        "is_editable": true,
        "creator": { "id": 10001, "name": "123" },
        "updater": { "id": 10023, "name": "李明" },
        "visible_scopes": [
          { "id": "10001", "type": "user", "name": "123" },
          { "id": "20002", "type": "dept", "name": "销售部" }
        ]
      },
      {
        "id": 9001002003001,
        "name": "市场部导航栏配置",
        "status": "pending",
        "version": 1,
        "utime": 1794100000,
        "is_default": false,
        "is_editable": false,
        "creator": { "id": 10023, "name": "李明" },
        "updater": { "id": 10023, "name": "李明" },
        "visible_scopes": [
          { "id": "20009", "type": "dept", "name": "市场部" }
        ]
      },
      {
        "id": 9001002003000,
        "name": "全体成员生效",
        "status": "active",
        "version": 1,
        "utime": 1793300000,
        "is_default": true,
        "is_editable": true,
        "creator": { "id": 0 },
        "updater": { "id": 0 },
        "visible_scopes": null
      }
    ]
  }
}
```

### 策略对应的导航栏详情

**变更类型**：新增

**接口定义**：/v1/admin/wpsplus/xz_ui/:client_type?config_id=

**接口类型**：GET

**说明**：

1. 策略详情接口，与目前策略详情接口返回一致，resp参考当前的resp

2. 传入config=0，返回兜底策略

3. 用户的接口config=0，返回当前可见范围内生效的策略

**入参**

Path：

| **参数名**       | **类型**   | **必填** | **说明** |
| ------------- | -------- | ------ | ------ |
| `client_type` | `string` | 是      |        |

Query

| **参数名**     | **类型**  | **必填** | **说明**        |
| ----------- | ------- | ------ | ------------- |
| `config_id` | `int64` | 是      | 策略id，不传返回兜底策略 |

**出参**

| **参数名**                     | **类型**   | **说明**                                  |
| --------------------------- | -------- | --------------------------------------- |
| `code`                      | `int`    | `0` 成功                                  |
| `msg`                       | `string` | 提示信息                                    |
| `data`                      | `object` | 见下表                                     |
| `data.main_frame_tab_bar`   | `object` | PC；`items` 数组，可为 null                   |
| `data.main_tab_bar`         | `object` | 必填；`primary`、`more` 数组                  |
| `data.personal_center_menu` | `object` | PC；`items` 数组，可为 null                   |
| `data.me_menu`              | `object` | mobile；`items` 数组，可为 null               |
| `data.source`               | `string` | `user` / `corp` / `default` / `unknown` |

**出参示例**

```json
{
  "code": 0,
  "msg": "成功",
  "data": {
    "main_frame_tab_bar": {
      "items": [
        {
          "id": "1001",
          "type": "widget",
          "item_key": "message",
          "name": "消息",
          "icon": "https://img.wps.cn/xxx.png",
          "is_fixed": false,
          "is_customized": false,
          "is_deeplink": false,
          "operation_setting": 0,
          "fixed_pos": 0
        }
      ]
    },
    "main_tab_bar": {
      "primary": [
        {
          "id": "1002",
          "type": "widget",
          "item_key": "doc",
          "name": "文档",
          "icon": "https://img.wps.cn/xxx.png",
          "is_fixed": false,
          "is_customized": false,
          "is_deeplink": false,
          "operation_setting": 0
        }
      ],
      "more": [
        {
          "id": "1003",
          "type": "app",
          "item_key": "4001",
          "name": "邮件",
          "icon": "https://img.wps.cn/xxx.png",
          "is_fixed": false,
          "is_customized": true,
          "is_deeplink": false,
          "operation_setting": 1
        }
      ]
    },
    "personal_center_menu": {
      "items": [
        {
          "id": "1004",
          "type": "widget",
          "item_key": "contacts",
          "name": "通讯录",
          "icon": "https://img.wps.cn/xxx.png",
          "is_fixed": false,
          "is_customized": false,
          "is_deeplink": false,
          "operation_setting": 0
        }
      ]
    },
    "me_menu": null,
    "source": "corp"
  }
}
```

### 删除策略

**变更类型**：新增

**接口定义**：/v1/wpsplus/xz_ui/:client_type/config/:config_id/delete

**接口类型**：DELETE

**说明**：

    1. 无法删除兜底策略

**入参**

Path：

| **参数名**       | **类型**   | **必填** | **说明** |
| ------------- | -------- | ------ | ------ |
| `config_id`   | `int64`  | 是      | 策略id   |
| `client_type` | `string` | 是      |        |

**出参**

```json
{
  "code": 0,
  "msg": "成功",
  "data": {}
}
```

### 策略排序

**变更类型**：新增

**接口定义**：/v1/wpsplus/xz_ui/:client_type/config/sort

**接口类型**：POST

**说明**：无法排序兜底策略

**入参**

Path：

| **参数名**       | **类型**   | **必填** | **说明** |
| ------------- | -------- | ------ | ------ |
| `client_type` | `string` | 是      |        |

Body：

| **参数名**       | **类型**    | **必填** | **说明**                                      |
| ------------- | --------- | ------ | ------------------------------------------- |
| `sort_ids`    | `[]int64` | 必传     | 排序，必须与当前列表**全量一致**，否则报“sort_ids 与当前策略列表不一致” |
| `version_ids` | `[]int64` | 必传     | 防并发，传入当前列表的每个策略的version+1                   |

**出参**

```json
{
  "code": 0,
  "msg": "成功",
  "data": {}
}
```

## 数据模型

> **注**：云平台的SRE同学已经给了很好的参考规范了，大家可以移步参考并尽量遵守，应该可以避免绝大多数的常见问题了。

### DB表结构

> 参考SRE给的[MySQL使用规范(面向RD)(1).otl](https://365.kdocs.cn/l/clq4Heak1CRL?openfrom=docs)

DDL:

```fortran
CREATE TABLE IF NOT EXISTS `kim_main_tab_bar_config` (
  `id`              BIGINT(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
  `comp_id`         BIGINT(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '企业id',
  `client_type`     VARCHAR(20)         NOT NULL DEFAULT 'pc' COMMENT '端类型：pc | mobile',
  `created_by`      BIGINT(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人用户id',
  `updated_by`      BIGINT(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '修改人用户id',
  `config_name`     VARCHAR(50)         NOT NULL DEFAULT '' COMMENT '导航栏配置名称',
  `is_default`      TINYINT(4)          NOT NULL DEFAULT 0 COMMENT '1=兜底全体成员策略',
  `config_status`   VARCHAR(24)         NOT NULL DEFAULT 'pending' COMMENT 'pending=待启用 active=使用中',
  `priority`        BIGINT(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '命中优先级，越大越优先；兜底建议=0',
  `version`         BIGINT(20) UNSIGNED NOT NULL DEFAULT 1 COMMENT '导航栏配置版本（乐观锁/下发缓存）',
  `visible_scopes`  MEDIUMTEXT          NOT NULL COMMENT '可见范围JSON：{"users":[],"depts":[],"groups":[]}，元素为字符串id',
  `ctime`           BIGINT(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
  `utime`           BIGINT(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_comp_client` (comp_id, client_type),
  UNIQUE KEY `idx_comp_client_is_default`(comp_id,client_type,is_default)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='导航栏配置（main_tab_bar 企业策略）';
导航栏策略表
CREATE TABLE IF NOT EXISTS `kim_main_tab_bar_config` (
  `id`              BIGINT(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
  `comp_id`         BIGINT(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '企业id',
  `client_type`     VARCHAR(20)         NOT NULL DEFAULT 'pc' COMMENT '端类型：pc | mobile',
  `created_by`      BIGINT(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人用户id',
  `updated_by`      BIGINT(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '修改人用户id',
  `config_name`     VARCHAR(50)         NOT NULL DEFAULT '' COMMENT '导航栏配置名称',
  `is_default`      TINYINT(4)          NOT NULL DEFAULT 0 COMMENT '1=兜底全体成员策略',
  `config_status`   VARCHAR(24)         NOT NULL DEFAULT 'pending' COMMENT 'pending=待启用 active=使用中',
  `priority`        BIGINT(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '命中优先级，越大越优先；兜底建议=0',
  `version`         BIGINT(20) UNSIGNED NOT NULL DEFAULT 1 COMMENT '导航栏配置版本（乐观锁/下发缓存）',
  `visible_scopes`  MEDIUMTEXT          NOT NULL COMMENT '可见范围JSON：{"users":[],"depts":[],"groups":[]}，元素为字符串id',
  `ctime`           BIGINT(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
  `utime`           BIGINT(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
  PRIMARY KEY (`id`),
   KEY `idx_comp_client_is_default`(comp_id,client_type,is_default)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='导航栏配置（main_tab_bar 企业策略）';

适配导航栏表，添加config_id和唯一键
ALTER TABLE `kim_main_tab_bar`
  ADD COLUMN `config_id` BIGINT(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '策略id；企业模板行=kim_main_tab_bar_config.id；用户个性化行=0',
  DROP INDEX `idx_uk_user_id_comp_id_client_type_area`,
  ADD UNIQUE KEY `idx_uk_user_id_comp_id_client_type_area_config` (
    `comp_id`,
    `user_id`,
    `client_type`,
    `area`,
    `config_id`
  ),
  ADD KEY `idx_comp_client_config` (`comp_id`, `client_type`, `config_id`),
  ADD KEY `idx_config_id` (`config_id`);

创建导航栏策略表，适配导航栏表，添加config_id和唯一键

CREATE TABLE IF NOT EXISTS `kim_main_tab_bar_config` (
  `id`              BIGINT(20)  NOT NULL AUTO_INCREMENT COMMENT '主键',
  `comp_id`         BIGINT(20)  NOT NULL DEFAULT 0 COMMENT '企业id',
  `client_type`     VARCHAR(20)         NOT NULL DEFAULT 'pc' COMMENT '端类型：pc | mobile',
  `created_by`      BIGINT(20)  NOT NULL DEFAULT 0 COMMENT '创建人用户id',
  `updated_by`      BIGINT(20)  NOT NULL DEFAULT 0 COMMENT '修改人用户id',
  `config_name`     VARCHAR(50)         NOT NULL DEFAULT '' COMMENT '导航栏配置名称',
  `is_default`      TINYINT(4)          NOT NULL DEFAULT 0 COMMENT '1=兜底全体成员策略',
  `config_status`   VARCHAR(24)         NOT NULL DEFAULT 'pending' COMMENT 'pending=待启用 active=使用中',
  `priority`        BIGINT(20)  NOT NULL DEFAULT 0 COMMENT '命中优先级，越大越优先；兜底建议=0',
  `version`         BIGINT(20)  NOT NULL DEFAULT 1 COMMENT '导航栏配置版本（乐观锁/下发缓存）',
  `visible_scopes`  MEDIUMTEXT          NOT NULL COMMENT '可见范围JSON：{"users":[],"depts":[],"groups":[]}，元素为字符串id',
  `ctime`           BIGINT(20)  NOT NULL DEFAULT 0 COMMENT '创建时间',
  `utime`           BIGINT(20)  NOT NULL DEFAULT 0 COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_comp_client_is_default`(comp_id,client_type,is_default)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='导航栏配置（main_tab_bar 企业策略）';

ALTER TABLE `kim_main_tab_bar`
  ADD COLUMN `config_id` BIGINT(20)  NOT NULL DEFAULT 0 COMMENT '策略id，用户个性化行=0',
  DROP INDEX `idx_uk_user_id_comp_id_client_type_area`,
  ADD UNIQUE KEY `idx_uk_user_id_comp_id_client_type_area_config` (
    `comp_id`,
    `user_id`,
    `client_type`,
    `area`,
    `config_id`
  ),
  ADD KEY `idx_comp_client_config` (`comp_id`, `client_type`, `config_id`);
```

**策略表：kim_main_tab_bar_config**

```json

CREATE TABLE `kim_main_tab_bar_config` (
  `id`              BIGINT(20)   NOT NULL AUTO_INCREMENT COMMENT '主键',
  `comp_id`         BIGINT(20)   NOT NULL DEFAULT 0 COMMENT '企业id',
  `client_type`     VARCHAR(24)  NOT NULL DEFAULT 'pc' COMMENT '端类型：pc | mobile',
  `created_by`      BIGINT(20)   NOT NULL DEFAULT 0 COMMENT '创建人用户id',
  `updated_by`      BIGINT(20)   NOT NULL DEFAULT 0 COMMENT '修改人用户id',

  `name`            VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '导航栏配置名称',
  `description`     VARCHAR(128) NOT NULL DEFAULT '' COMMENT '导航栏配置描述',
  `is_default`      TINYINT(4)   NOT NULL DEFAULT 0 COMMENT '1=兜底全体成员策略',
  `status`          VARCHAR(24)   NOT NULL DEFAULT 0 COMMENT 'enable待启用 disable使用中',
  `priority`        BIGINT(20)   NOT NULL DEFAULT 0 COMMENT '命中优先级，越大越优先；兜底=0',
  `version`         BIGINT(20)   NOT NULL DEFAULT 1 COMMENT '导航栏配置版本',
  `visible_scopes`  MEDIUMTEXT   NOT NULL COMMENT '可见范围JSON：{"users":["uid"],"depts":["deptId"],"groups":["groupId"]}；均为字符串数组，缺省写[]',

  `ctime`           BIGINT(20)   NOT NULL DEFAULT 0 COMMENT '创建时间',
  `utime`           BIGINT(20)   NOT NULL DEFAULT 0 COMMENT '更新时间',

  PRIMARY KEY (`id`),
  KEY `idx_comp_client_status_pri` (`comp_id`, `client_type`, `status`, `priority`),
  KEY `idx_comp_client_default` (`comp_id`, `client_type`, `is_default`),
  KEY `idx_comp_client_name` (`comp_id`, `client_type`, `name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='导航栏配置';
```

**导航栏表：kim_main_tab_bar**

有唯一键user_id+comp_id+client_type+area，企业配置是（0，compid），但现在策略要求1个企业对应多个记录。

改动后：pc端一个企业的每个策略对应4条area的数据，mobile端一个企业的每个策略对应3条area的数据

```json
CREATE TABLE `kim_main_tab_bar` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `user_id` bigint(20) NOT NULL DEFAULT '0' COMMENT '用户id',
  `comp_id` bigint(20) NOT NULL DEFAULT '0' COMMENT '公司id',
  `client_type` varchar(20) NOT NULL DEFAULT '' COMMENT '端类型，mobile/pc',
  `area` varchar(20) NOT NULL DEFAULT '' COMMENT '导航栏区域，primary/more',
  `items` varchar(500) NOT NULL DEFAULT '' COMMENT '导航栏入口列表',
  `ctime` bigint(20) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `utime` bigint(20) NOT NULL DEFAULT '0' COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_uk_user_id_comp_id_client_type_area` (`user_id`,`comp_id`,`client_type`,`area`)
) ENGINE=InnoDB AUTO_INCREMENT=497230 DEFAULT CHARSET=utf8mb4 COMMENT='导航栏信息，不再限于main_tab_bar一种导航栏'
```

添加config_id，去掉唯一键，添加新的唯一键

```
ALTER TABLE `kim_main_tab_bar`
  ADD COLUMN `config_id` bigint(20) NOT NULL DEFAULT '0' COMMENT '导航栏策略ID，0表示兜底/未策略化';
//添加唯一键
ALTER TABLE `kim_main_tab_bar`
  ADD UNIQUE KEY `uk_comp_user_client_area_config` (
    `comp_id`,
    `user_id`,
    `client_type`,
    `area`,
    `config_id`
  );

ALTER TABLE `kim_main_tab_bar`
  //拉策略拉全量area
  ADD KEY idx_comp_client_config (comp_id, client_type, config_id),
  //删除策略
  ADD KEY `idx_config_id` (`config_id`);
```

## 日志上报

### 产品文案

| **一级操作类型**                                                                                                                                                                                                                                                                                                                                                                                                          | **二级操作类型**                                                                                                                                                                                                                                                                                                                                                         | **操作详情**                                                                                                                                                                                                                                                   | **来源** |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| 导航栏配置                                                                                                                                                                                                                                                                                                                                                                                                               | 编辑桌面端导航栏配置                                                                                                                                                                                                                                                                                                                                                         | **当可见范围为全体可见时：** 更新配置：**策略名称【策略名称】，可见范围【全体成员】**，门户【入口名称】，左侧栏外置入口【入口A名称、入口B名称、入口C名称、...】，左侧栏更多菜单入口【入口A名称、入口B名称、入口C名称、...】，我的头像菜单入口【入口A名称、入口B名称、入口C名称、...】 如： 更新配置：策略名称【销售组A导航栏配置】，可见范围【全体成员】，门户【消息】，左侧栏外置入口【文档、工作台、我的】，左侧栏更多菜单入口【邮箱、日历、会议】，我的头像菜单入口【通讯录、收藏】 | WPS协作  |
| **当可见范围为部分可见时：** 更新配置：**策略名称【策略名称】，可见范围【部门名1、用户1、用户组1】**，门户【入口名称】，左侧栏外置入口【入口A名称、入口B名称、入口C名称、...】，左侧栏更多菜单入口【入口A名称、入口B名称、入口C名称、...】，我的头像菜单入口【入口A名称、入口B名称、入口C名称、...】 注：可见范围【部门名1】是只保留最后一级的部门 如： 更新配置：策略名称【销售组B导航栏配置】，可见范围【销售部、李总、华中销售组】，门户【消息】，左侧栏外置入口【文档、工作台、我的】，左侧栏更多菜单入口【邮箱、日历、会议】，我的头像菜单入口【通讯录、收藏】                                                                                                                 |                                                                                                                                                                                                                                                                                                                                                                    |                                                                                                                                                                                                                                                            |        |
| 更新配置：策略名称【{{.config_name}}】，可见范围【{{.visible_scope}}】，门户【{{.main_frame}}】，左侧栏外置入口【{{.primary}}】，左侧栏更多菜单入口【{{.more}}】，我的头像菜单入口【{{.personal_center_menu}}】                                                                                                                                                                                                                                                             |                                                                                                                                                                                                                                                                                                                                                                    |                                                                                                                                                                                                                                                            |        |
| 编辑桌面端**导航栏图标及文案配置**                                                                                                                                                                                                                                                                                                                                                                                                 | 编辑了原【入口名称】的配置 如：编辑了原【消息】的配置                                                                                                                                                                                                                                                                                                                                        | WPS协作                                                                                                                                                                                                                                                      |        |
| **操作桌面端导航栏配置**                                                                                                                                                                                                                                                                                                                                                                                                      | **停用/启动/删除了【策略名称】的配置** 如：停用了【销售组A导航栏配置】的配置                                                                                                                                                                                                                                                                                                                         | WPS协作                                                                                                                                                                                                                                                      |        |
| 【{{.operate_type}}】了【{{.config_name}}】的配置                                                                                                                                                                                                                                                                                                                                                                           |                                                                                                                                                                                                                                                                                                                                                                    |                                                                                                                                                                                                                                                            |        |
| **排序桌面端导航栏配置**                                                                                                                                                                                                                                                                                                                                                                                                      | 改变了【XXXX】的配置位置                                                                                                                                                                                                                                                                                                                                                     | WPS协作                                                                                                                                                                                                                                                      |        |
| 编辑移动端导航栏配置                                                                                                                                                                                                                                                                                                                                                                                                          | **当可见范围为全体可见时：** 更新配置：**策略名称【策略名称】，可见范围【全体成员】**，导航栏外置入口【入口A名称(固定)、入口B名称、入口C名称、...】，捷径入口【入口A名称、入口B名称、入口C名称、...】，我的页面菜单入口【入口A名称、入口B名称、入口C名称、...】 如：[有固定入口] 更新配置：策略名称【销售组A导航栏配置】，可见范围【全体成员】，导航栏外置入口【消息(固定)、文档、工作台(固定)、我的】，捷径入口【邮箱、日历、会议】，我的页面菜单入口【通讯录、收藏、待办、会议】 如：[无固定入口] 更新配置：策略名称【销售组A导航栏配置】，可见范围【全体成员】，导航栏外置入口【消息、文档、工作台、我的】，捷径入口【邮箱、日历、会议】，我的页面菜单入口【通讯录、收藏、待办、会议】 | WPS协作                                                                                                                                                                                                                                                      |        |
| **当可见范围为部分可见时：** 更新配置：**策略名称【策略名称】，可见范围【部门名1、用户1、用户组1】**，导航栏外置入口【入口A名称(固定)、入口B名称、入口C名称、...】，捷径入口【入口A名称、入口B名称、入口C名称、...】，我的页面菜单入口【入口A名称、入口B名称、入口C名称、...】 注：可见范围【部门名1】是只保留最后一级的部门 如：[有固定入口] 更新配置：策略名称【销售组B导航栏配置】，可见范围【销售部、李总、华中销售组】，导航栏外置入口【消息(固定)、文档、工作台(固定)、我的】，捷径入口【邮箱、日历、会议】，我的页面菜单入口【通讯录、收藏、待办、会议】 如：[无固定入口] 更新配置：策略名称【销售组B导航栏配置】，可见范围【销售部、李总、华中销售组】，导航栏外置入口【消息、文档、工作台、我的】，捷径入口【邮箱、日历、会议】，我的页面菜单入口【通讯录、收藏、待办、会议】 |                                                                                                                                                                                                                                                                                                                                                                    |                                                                                                                                                                                                                                                            |        |
| 编辑移动端**导航栏图标及文案配置**                                                                                                                                                                                                                                                                                                                                                                                                 | 编辑了原【入口名称】的配置 如：编辑了原【消息】的配置                                                                                                                                                                                                                                                                                                                                        | WPS协作                                                                                                                                                                                                                                                      |        |
| **操作移动端导航栏配置**                                                                                                                                                                                                                                                                                                                                                                                                      | **停用/启动/删除了【策略名称】的配置** 如：停用了【销售组A导航栏配置】的配置                                                                                                                                                                                                                                                                                                                         | WPS协作                                                                                                                                                                                                                                                      |        |
| **排序移动端导航栏配置**                                                                                                                                                                                                                                                                                                                                                                                                      | **置顶/上移/下移了【策略名称】的配置** 如：置顶了【销售组A导航栏配置】的配置 **【策略名称】调整至【策略名称】前面/后面** 如【销售组B导航栏配置】调整至【销售组A导航栏配置】前面                                                                                                                                                                                                                                                                   |                                                                                                                                                                                                                                                            |        |

### 审计日志模板

[2026-11-19【审计日志模板】客户端导航栏配置优化（本期PC_Mobile，不支持Pad，支持按用户_部门_用户组配置）.otl](https://365.kdocs.cn/l/cgFOBVkb8K2C)

## 分级权限

编辑/删/排序——策略内任一 scope 超出管理员数据权限则拒绝，接口会校验用户管理员权限与当前操作的策略的scope

## 兼容性处理

> **【建议】**以下是一些常见的，需要考虑兼容性的场景：  
> 1. 公私网的差异和兼容处理方式，对于后端，尤其要注意**私网XC数据库**的兼容性；  
> 2. 接口入参、返回值等，在不同版本之间的差异和兼容处理方式；  
> 3. 不同客户端表现上的差异和兼容处理方式；  
> 4. 多语言场景的兼容处理；  
> 5. 国际化研发规范[新需求国际化接入检查清单【修订中】.otl](https://365.kdocs.cn/l/cfR2GsVutzEm)  
> 等等……

1. 旧客户端：响应不变，服务端内部改命中逻辑

## 灰度放量设计

> **【建议】**如果功能需求比较复杂，影响面比较大，需要做灰度放量。同时还要考虑到私网的不停服升级兼容性。  
> 【**注**】灰度放量时务必要考虑到消息或者数据结构在不同版本的兼容性

## 代码MR

- idl
- admin
- initjob
- portal-panel
- portal-main
- private_sql
- identity
- urlrouter

# 可靠性评估

> 🗻
>
> 评估需求自身，以及给系统，或者其他第三方带来的可靠性风险。
>

> 一般来说，我们所有的需求（尤其是**服务端**）都要做可靠性评估，最后要给出是否有风险，以及风险如何规避的结论。  
>
> 这里给一些**参考评估方向**：  
> 1. 延迟是否会增高？  
> 2. 失败如何处理？  
> 3. 依赖（第三方的、中间件的等）如何降级？  
> 4. 并发性如何处理？  
> 5. 是否需要限频？  
> 6. 数据一致性如何保障？  
> 7. 容灾问题？  
> 8. 多副本抢占问题？  
> 9. 如何监控和告警？  
> 10. 如何合理输出日志来定位相关问题？

# 安全性评估

> 💥
>
> 安全是红线，评估需求自身所涉及到的数据、行为等是否符合安全规范。
>

> 请参考公司和云协部门的安全规范，这里给一些需求中的常见参考：  
> 1. 如何避免SQL注入？  
> 2. 如何避免打印敏感信息？  
> 3. 敏感信息（密码、账号手机等）是否加密存放？以及是否能存放（GDPR）？  
> 4. API是否使用了合理的鉴权方式？必须要登录，即只能操作自己的数据；当需要处理指定传入的wps_uid、email_addr_id这类能表示其他用户属性的信息时，要务必考虑到数据归属权的校验（一个合法登录的用户不能直接放行操作当我们平台上不属于自己的数据）；  
> 5. 数据的隐私（只能让用户看到且只能看到自己的）如何保障？  
> 6. DB设计时要带上企业和用户属性（比如corp_id）（避免数据写入到别人身上）；

# 容量预估

> 💪
>
> 估算该方案所能承受的最大容量，明确如何保障需求的负载不会超出预期容量，以及超出后如何处置的？
>

> **【建议】**  
> 容量预估是个很难的事情，所以不要求一定精准，但要求大家对自己需求所涉及到的请求量（qps）、资源使用量（Redis内存、DB的QPS等），做到大概的认知，**给出合理的预估结论**，比如：要了解需求涉及到了哪些用户请求场景，大概的用户量是怎样的，用到了哪些资源，大概消耗量多少，等等。最关键的是，要给出**超出预期的限制手段**是怎样的？  
>
> 这里给一些估算的**参考方向**：  
> 1. 参考与变更接口类似的已知API量级（通过接口的监控），估算变更API的预期峰值QPS；  
> 2. 若用到了DB（不管是新增，还是调以前的接口），估算出调用DB的频次（大概等价于，API的qps*每次调用带来的db访问次数）；  
> 3. 若用到了Redis、S3，给出存储的类型、内容参考、容量与哪个维度相关（比如，用户级、文件级、目录级、消息级、邮件级等等）、每条记录的大概空间占用等；  
> 4. 若用到了ES，给出更新的频次，写入的大小，查询复杂度（在测试集群上得到的查询耗时）等；  
> 5. 若涉及到上传和下载，给出单位时间内（比如10分钟内），按相关维度（比如，用户、邮件等），带来的带宽消耗。举个例子，附件上传，若10分钟内，有100个人并行上传，按每个人1个附件，约900KB计算，那么上行带宽约100*1*900*8kb/600s=1.2mbps。  
>
> 另：若实在把握不了需求带来的容量，但明白会带来不少资源的消耗，那就要做一次压测。

1. `kim_main_tab_bar` 行数 ≈ 策略数 × 每策略 area 数（约 4~6）。
    1. 现有kim_main_tab_bar:91789条
    2. 预计增加91789/4=22947条策略
2. 客户端获取导航栏命中增加 1 次策略查询。

# 自测方案

> 🧐
>
> 如何测试自己的代码，一般需要附加单元测试或者自己执行测试用例的截图。
>

> **【建议】**  
> 1. 研发要有自己的自测用例集和自证结果；  
> 2. 研发要能借助QA提供的测试用例（P0、P1）自证通过，*并将其在青鸟平台自动化，为后续QA回归验证使用（可选）*；  
> 3. 保证需求经过前后端的联调，即整个产品交互链路要能走通，**不要只通过接口来触发**，避免产品验收打回；

1. 仅创建策略 → update 导航 → 用户命中。
2. 两策略范围重叠，priority 大者生效。
3. 兜底不可删/停/排序。
4. 200 上限与删除后恢复创建。
5. 名称校验与重名。
6. 迁移后兜底内容与迁前企业配置一致。
7. `update` 不传 `config_id` 等价兜底。
8. 分级权限：无权限管理员编辑他人 scope 策略 → 拒绝。
9. 两策略重叠 scope，priority 高者生效。
10. 高 priority 未配导航被跳过。
11. 操作日志内容与需求样例一致。
12. update 不传 config_id = 改兜底。
13. 迁移后客户端拉取与升级前一致（PC + mobile 各抽一家）。

## 接口测试

### 测试用例

[2026-11-11【测试】客户端导航栏配置优化（本期PC_Mobile，不支持Pad，支持按用户_部门_用户组配置）.otl](https://365.kdocs.cn/l/cgnUWmktwXxa)

|        |                         |     |
| ------ | ----------------------- | --- |
| 208818 | 策略排序-全量排序后命中随顺序切换       |     |
| 208823 | 策略排序-跨端隔离与幂等            |     |
| 208839 | 策略排序-全量序列移动到指定位置        |     |
| 208852 | 策略排序-全量序列移动到自定义列表末尾     |     |
| 208924 | 策略排序-sort_ids与当前列表一致性校验 |     |
| 208815 | 策略排序-全量序列置顶目标策略         |     |
| 208914 | 策略排序-全量序列移动兜底策略被拒绝      |     |

```javascript
// 列表参数
187107072
vars.put("offset", """0""")
vars.put("limit", """200""")
vars.put("with_total", """true""")
vars.put("client_type", """pc""")
vars.put("status","")
```

```javascript
import groovy.json.JsonSlurper
import groovy.json.JsonOutput

/* ------------------------------------------------------------------
 * 输入：quick_add_items 响应（prev.getResponseDataAsString()）
 *
 * 输出变量
 *   tab_bars            create 用的 tab_bars
 *   tab_bars_update     update 用的另一份 tab_bars
 *   create_/update_ 前缀各产出（area 见下）
 *     <p>_<area>_count
 *     <p>_<area>_<i>_item_key      i = 0..n-1
 *     <p>_<area>_first_item_key
 *     <p>_<area>_keys / <p>_<area>_ids
 *   area = main_frame_tab_bar | main_tab_bar_primary | main_tab_bar_more
 *        | personal_center_menu(pc) | me_menu(mobile)
 *
 * 可选变量
 *   client_type            不配则按响应结构推断
 *   primary_count/more_count/menu_count   默认 4 / 3(pc)|0(mobile) / 2
 *   allow_app              默认 true
 *   include_name_icon      默认 false
 * ------------------------------------------------------------------ */

def die = { String m ->
    log.error('[tabbar] ' + m)
    vars.put('tabbar_build_error', m)
    prev.setSuccessful(false)
    throw new IllegalStateException('[tabbar] ' + m)
}

def asItems = { node, area = null ->
    if (node == null) return []
    if (area != null) { def a = node[area]; return (a instanceof List) ? a : [] }
    if (node instanceof List) return node
    def a = node['items']
    return (a instanceof List) ? a : []
}

/* ---------------- 1. 解析响应 ---------------- */
def raw = prev.getResponseDataAsString()
if (raw == null || raw.trim().length() == 0) die('quick_add_items 响应为空')

def root
try { root = new JsonSlurper().parseText(raw) } catch (Exception e) { die('响应不是合法 JSON: ' + e.message) }
if (!(root instanceof Map)) die('响应不是 JSON Object')
if (root['code'] != null && (root['code'] as int) != 0) die('quick_add_items 失败 code=' + root['code'] + ' msg=' + root['msg'])

def data = root['data']
if (!(data instanceof Map)) die('响应缺少 data')

def clientType = (vars.get('client_type') ?: '').trim().toLowerCase()
if (clientType.length() == 0) {
    clientType = (data['main_frame_tab_bar'] != null || data['personal_center_menu'] != null) ? 'pc' : 'mobile'
}
if (!(clientType == 'pc' || clientType == 'mobile')) die('client_type 非法: ' + clientType)

def mainTabBar = data['main_tab_bar']
if (!(mainTabBar instanceof Map)) die('响应缺少 data.main_tab_bar')

/* ---------------- 2. 候选池 ---------------- */
def kOf = { it -> (it['item_key'] ?: '').toString() }
def tOf = { it -> (it['type'] ?: '').toString() }
def keyOf = { it -> tOf(it) + '|' + kOf(it) }

def usable = { it ->
    if (!(it instanceof Map)) return false
    def t = tOf(it)
    if (!(t == 'widget' || t == 'app')) return false          // 外链类型未知，默认不选
    if (t == 'app' && !(vars.get('allow_app') ?: 'true').toBoolean()) return false
    if (kOf(it).length() == 0) return false
    if (t == 'widget') {                                      // widget 必须有正整数 id
        def sid = (it['id'] ?: '').toString()
        if (!(sid ==~ /^[0-9]+$/) || (sid as long) <= 0L) return false
    }
    return true
}
// widget 排前面，保证 primary 首个是可展示入口
def prep = { List src ->
    src.findAll { usable(it) }.sort(false) { a, b -> (tOf(a) == 'widget' ? 0 : 1) <=> (tOf(b) == 'widget' ? 0 : 1) }
}

def pool = [
    primary  : prep(asItems(mainTabBar, 'primary')),
    more     : prep(asItems(mainTabBar, 'more')),
    menu     : prep(clientType == 'pc' ? asItems(data['personal_center_menu']) : asItems(data['me_menu'])),
    mainFrame: prep(clientType == 'pc' ? asItems(data['main_frame_tab_bar']) : [])
]

// 与 tab_bar.go:206-224 的数量上限一致
def caps = (clientType == 'pc') ?
    [primary: 10, more: 18, menu: 5, mainFrame: 1] :
    [primary: 10, more: 20, menu: 10, mainFrame: 0]

def areaAllows = { String area, def it ->
    if (kOf(it) == 'shortcut' && area != 'primary') return false   // 捷径只能在 primary
    if (area == 'menu' && tOf(it) == 'app') return false           // 个人中心/me_menu 不能放 app
    if (area == 'mainFrame' && tOf(it) == 'app') return false
    return true
}

/* ---------------- 3. 不可移除入口（operation_setting 掩码） ---------------- */
long mask = (clientType == 'pc') ? 4L : 8L
def mandatory = new LinkedHashSet()
['primary', 'more', 'menu', 'mainFrame'].each { area ->
    pool[area].each {
        if (((it['operation_setting'] == null ? 0L : (it['operation_setting'] as long)) & mask) != 0L) {
            mandatory << keyOf(it)
        }
    }
}
if (mandatory.isEmpty()) log.warn('[tabbar] 未发现不可移除标记入口，仅按候选顺序构造')

def toReq = { it ->
    def m = [id: (it['id'] ?: '').toString(), type: tOf(it), item_key: kOf(it), is_fixed: it['is_fixed'] == true]
    if (m.id.length() == 0) m.remove('id')
    if ((vars.get('include_name_icon') ?: 'false').toBoolean()) {
        if (it['name']) m.name = it['name'].toString()
        if (it['icon']) m.icon = it['icon'].toString()
    }
    return m
}

/* ---------------- 4. 选装 ---------------- */
def buildSel = { boolean reverse, Set exclude, int tp, int tm, int tmenu ->
    def sel = [primary: [], more: [], menu: [], mainFrame: []]
    def placed = new LinkedHashSet()

    // 4.1 先落必放入口
    def missing = []
    mandatory.each { k ->
        boolean ok = false
        ['primary', 'more', 'menu', 'mainFrame'].each { area ->
            if (ok || sel[area].size() >= caps[area]) return
            def hit = pool[area].find { keyOf(it) == k && areaAllows(area, it) }
            if (hit != null) { sel[area] << toReq(hit); placed << k; ok = true }
        }
        if (!ok) missing << k
    }
    if (!missing.isEmpty()) die('不可移除入口找不到可放区域: ' + missing.join(','))

    // 4.2 再按目标数量补足（第一轮跳过 exclude，第二轮才允许复用）
    def fillArea = { String area, int target ->
        target = Math.min(target, caps[area])
        def src = reverse ? new ArrayList(pool[area]).reverse() : pool[area]
        [exclude, new LinkedHashSet()].each { Set ex ->
            src.each {
                if (sel[area].size() >= target) return
                def k = keyOf(it)
                if (placed.contains(k) || !areaAllows(area, it) || ex.contains(k)) return
                sel[area] << toReq(it)
                placed << k
            }
        }
    }

    if (clientType == 'pc') {
        fillArea('mainFrame', 1)                    // pc 必须恰好 1 个
        fillArea('primary', tp)
        fillArea('more', tm)
        fillArea('menu', tmenu)
    } else {
        fillArea('primary', tp)
        fillArea('menu', tmenu)
        if (tm > 0 && sel.primary.any { it.item_key == 'shortcut' }) {
            fillArea('more', tm)                    // more 非空 ⇒ primary 必含捷径
        } else if (tm > 0) {
            log.warn('[tabbar] primary 无捷径，mobile more 置空')
        }
        if (sel.primary.size() > 1 && sel.primary[0].item_key == 'shortcut') {
            sel.primary << sel.primary.remove(0)    // mobile primary 首个不能是捷径
        }
    }
    return sel
}

def check = { String tag, Map sel ->
    def keys = []
    sel.each { area, list -> list.each { keys << (it.type + '|' + it.item_key) } }
    if (keys.size() != new LinkedHashSet(keys).size()) die(tag + ' 存在重复入口: ' + keys)
    mandatory.each { if (!keys.contains(it)) die(tag + ' 缺少不可移除入口: ' + it) }
    if (sel.primary.size() < 1) die(tag + ' primary 为空')
    if (clientType == 'pc' && sel.mainFrame.size() != 1) die(tag + ' pc main_frame_tab_bar 必须恰好 1 个')
    if (clientType == 'mobile' && sel.more.size() > 0 && !sel.primary.any { it.item_key == 'shortcut' }) {
        die(tag + ' mobile more 非空但 primary 无捷径')
    }
}

def packBars = { Map sel ->
    def bars = [:]
    if (clientType == 'pc') {
        bars['main_frame_tab_bar']   = [items: sel.mainFrame]
        bars['main_tab_bar']         = [primary: sel.primary, more: sel.more]
        bars['personal_center_menu'] = [items: sel.menu]
    } else {
        bars['main_tab_bar'] = [primary: sel.primary, more: sel.more]
        bars['me_menu']      = [items: sel.menu]
    }
    return bars
}

/* ---------------- 5. 按区域 + 索引落变量 ---------------- */
def putAreaVars = { String p, String area, List list ->
    vars.put(p + '_' + area + '_count', String.valueOf(list.size()))
    list.eachWithIndex { it, i ->
        vars.put(p + '_' + area + '_' + i + '_item_key', kOf(it))
    }
    vars.put(p + '_' + area + '_first_item_key', list.isEmpty() ? '' : kOf(list[0]))
    vars.put(p + '_' + area + '_keys', list.collect { kOf(it) }.join(','))
    vars.put(p + '_' + area + '_ids',  list.collect { (it['id'] ?: '').toString() }.join(','))
}
def putKeys = { String p, Map sel ->
    if (clientType == 'pc') {
        putAreaVars(p, 'main_frame_tab_bar',    sel.mainFrame)
        putAreaVars(p, 'main_tab_bar_primary',  sel.primary)
        putAreaVars(p, 'main_tab_bar_more',     sel.more)
        putAreaVars(p, 'personal_center_menu',  sel.menu)
    } else {
        putAreaVars(p, 'main_tab_bar_primary',  sel.primary)
        putAreaVars(p, 'main_tab_bar_more',     sel.more)
        putAreaVars(p, 'me_menu',               sel.menu)
    }
}

int tgtPrimary = ((vars.get('primary_count') ?: '4') as int)
int tgtMore    = ((vars.get('more_count') ?: (clientType == 'pc' ? '3' : '0')) as int)
int tgtMenu    = ((vars.get('menu_count') ?: '2') as int)

/* ---------------- 6. create 数据 ---------------- */
def selCreate = buildSel(false, new LinkedHashSet(), tgtPrimary, tgtMore, tgtMenu)
check('create', selCreate)
vars.put('tab_bars', JsonOutput.toJson(packBars(selCreate)))
putKeys('create', selCreate)

/* ---------------- 7. update 数据（另一份：反序 + 避开 create 用过的入口） ---------------- */
def createKeys = new LinkedHashSet()
selCreate.each { area, list -> list.each { createKeys << (it.type + '|' + it.item_key) } }

def selUpdate = buildSel(true, createKeys, Math.max(1, tgtPrimary - 1), tgtMore + 1, tgtMenu)
check('update', selUpdate)
vars.put('tab_bars_update', JsonOutput.toJson(packBars(selUpdate)))
putKeys('update', selUpdate)

/* ---------------- 8. 收尾 ---------------- */
vars.put('tabbar_build_error', '')
log.info('[tabbar] client=' + clientType)
log.info('[tabbar-create] mainFrame=' + vars.get('create_main_frame_tab_bar_keys') +
         ' primary=' + vars.get('create_main_tab_bar_primary_keys') +
         ' more=' + vars.get('create_main_tab_bar_more_keys') +
         ' menu=' + vars.get('create_menu_keys'))
log.info('[tabbar-update] mainFrame=' + vars.get('update_main_frame_tab_bar_keys') +
         ' primary=' + vars.get('update_main_tab_bar_primary_keys') +
         ' more=' + vars.get('update_main_tab_bar_more_keys') +
         ' menu=' + vars.get('update_menu_keys'))
```

```javascript
// 提取兜底(is_default)策略 id
import groovy.json.JsonOutput
import groovy.json.JsonSlurper

def json  = new JsonSlurper().parseText(prev.getResponseDataAsString())
def data  = (json instanceof Map) ? json.data : json
def items = (data instanceof Map) ? data.config_items : data
def list = (items ?: []).findAll { it != null && it.id != null }
def defaultIds = list.findAll { it.is_default == true }.collect { it.id as long }
vars.put('default_id',      defaultIds ? defaultIds[0].toString() : '')   // 24
```

```javascript
// 移动到首位id
import groovy.json.JsonOutput
import groovy.json.JsonSlurper

// 兼容 JSON 数字(Integer/Long) 和字符串
def toLong = { v -> (v instanceof Number) ? (v as Number).longValue() : (v as BigDecimal).longValue() }

// ---------- 输入：sort_ids + id_l ----------
def rawIds = vars.get('sort_ids')?.trim()
if (!rawIds) { log.error("sort_ids 为空"); return }
def rawIdL = vars.get('id_l')?.trim()
if (!rawIdL) { log.error("id_l 为空"); return }
long targetId = toLong(rawIdL)

List ids = rawIds.startsWith('[')
    ? new JsonSlurper().parseText(rawIds).collect(toLong)
    : rawIds.split(',').collect { it?.trim() }.findAll { it }.collect(toLong)

// ---------- version 映射：优先 cfg_versions；没有就用当前 version_ids 按原顺序 zip ----------
Map verMap = [:]
def cvRaw = vars.get('cfg_versions')?.trim()
if (cvRaw?.startsWith('{')) {
    new JsonSlurper().parseText(cvRaw).each { k, v -> verMap[k.toString()] = toLong(v) }
} else {
    def vidRaw = vars.get('version_ids')?.trim()
    if (vidRaw?.startsWith('[')) {
        List vids = new JsonSlurper().parseText(vidRaw).collect(toLong)
        if (vids.size() == ids.size()) {
            ids.eachWithIndex { id, i -> verMap[id.toString()] = vids[i] }
        } else {
            log.warn("version_ids(${vids.size()}) 与 sort_ids(${ids.size()}) 长度不一致，按 1 兜底")
        }
    }
}

// ---------- 置顶：删原位置，插到 0 ----------
int oldIdx = ids.findIndexOf { it == targetId }
if (oldIdx < 0) {
    log.warn("id_l=${targetId} 不在 sort_ids 中，已插入首位")
    ids.add(0, targetId)
} else if (oldIdx > 0) {
    ids.remove(oldIdx)
    ids.add(0, targetId)
}

// ---------- 按最终顺序回填 version_ids（元素 = 列表返回的 version + 1）----------
def versionIds = ids.collect { id ->
    def ver = verMap[id.toString()]
    if (ver == null) { log.warn("id=${id} 无 version 记录，按 1 提交"); return 1L }
    ver
}

// ---------- 写回 ----------
vars.put('sort_ids',    JsonOutput.toJson(ids))
vars.put('version_ids', JsonOutput.toJson(versionIds))
vars.put('sort_body',   JsonOutput.toJson([sort_ids: ids, version_ids: versionIds]))
log.info("id_l=${targetId}: index ${oldIdx} -> 0, sort_ids(${ids.size()}): ${vars.get('sort_ids')}")
log.info("version_ids(${ids.size()}): ${vars.get('version_ids')}")

```

```javascript
// 替换到首位id
import groovy.json.JsonOutput
import groovy.json.JsonSlurper
vars.put("client_type", """pc""")
def toLong = { v -> (v as BigDecimal).longValue() }

def rawIds = vars.get('sort_pc_ids')?.trim()
if (!rawIds) { log.error("sort_ids 为空"); return }

def rawMbB = vars.get('mb_b')?.trim()
if (!rawMbB) { log.warn("mb_b 为空，sort_ids 保持原样"); return }
long newFirst = toLong(rawMbB)

List ids = rawIds.startsWith('[')
    ? new JsonSlurper().parseText(rawIds).collect(toLong)
    : rawIds.split(',').collect { it?.trim() }.findAll { it }.collect(toLong)

if (ids.isEmpty()) { log.error("sort_ids 是空数组"); return }

long oldFirst = ids[0]
ids[0] = newFirst          // 只替换第 0 位，长度、其余位置都不变

vars.put('sort_ids',  JsonOutput.toJson(ids))
vars.put('sort_body', JsonOutput.toJson([sort_ids: ids]))
log.info("首位替换: ${oldFirst} -> ${newFirst}, sort_ids(${ids.size()}): ${vars.get('sort_ids')}")
```

```javascript

// 提取sort_ids和versionid
import groovy.json.JsonOutput
import groovy.json.JsonSlurper

def json  = new JsonSlurper().parseText(prev.getResponseDataAsString())
def data  = (json instanceof Map) ? json.data : json
def items = (data instanceof Map) ? data.config_items : data

def list = (items ?: []).findAll { it != null && it.id != null }

def ids = list.collect { it.id as long }

// id -> version + 1（字符串 key，方便全流程按 id 查）
def versions = [:]
list.each { versions.put((it.id as long).toString(), ((it.version ?: 0) as long) + 1L) }

def defaultIds = list.findAll { it.is_default == true }.collect { it.id as long }

vars.put('sort_ids',        JsonOutput.toJson(ids))
vars.put('cfg_versions',    JsonOutput.toJson(versions))          // {"3601":3,"3600":5,...}
vars.put('cfg_ids_default', JsonOutput.toJson(defaultIds))
vars.put('default_id',      defaultIds ? defaultIds[0].toString() : '')
vars.put('version_ids',     JsonOutput.toJson(ids.collect { versions[it.toString()] }))
vars.put('sort_body',       JsonOutput.toJson([sort_ids: ids,
                                               version_ids: ids.collect { versions[it.toString()] }]))

log.info("sort_ids(${ids.size()}): ${vars.get('sort_ids')}")
log.info("version_ids(${ids.size()}): ${vars.get('version_ids')}")

```

### 创建配置

| 案例                     |     |
| ---------------------- | --- |
| 正常创建                   | 成功  |
| 格式校验测试                 |     |
| \|-重名                  |     |
| \|-不支持字符/支持字符          |     |
| \|-字符限制                |     |
| \|-可见范围校验              |     |
| \|-tabbar必填校验          |     |
| 创建之后优先级最高              |     |
| 创建越权：无tabbar权限/可见范围无权限 |     |
| 日志上报                   |     |

### 获取配置

| 案例                         |     |
| -------------------------- | --- |
| 获取带有configid的              |     |
| 默认获取可见范围内/status为启用/优先级最高的 |     |
|                            |     |

### 更新配置和导航栏

| 案例              |     |
| --------------- | --- |
| 正常更新            |     |
| 兜底更新：仅名字+tabbar |     |

### 删除配置

| 案例   |     |
| ---- | --- |
| 正常删除 |     |
| 删除越权 |     |
| 日志上报 |     |

### 配置列表

| 案例          |               |
| ----------- | ------------- |
| 正常列表        | 耗时过长，已优化rpc调用 |
| 测试keyword   |               |
| 测试status    |               |
| 测试withtotal |               |
| 测试分页        |               |
| 可编辑符号       |               |

### 排序配置

| 案例   |               |
| ---- | ------------- |
| 列表排序 | 耗时过长，逻辑更改，已适配 |

## 脚本校验

```sql
select distinct t.comp_id,t.client_type from kim_main_tab_bar t 
join kim_main_tab_bar_config c 
on c.comp_id=t.comp_id 
and c.client_type=t.client_type 
where t.user_id=0 and t.comp_id>0 and t.config_id=0
```

# 影响面&测试关注点

> 👬
>
> 需求的改动点对系统的影响，以及测试同学需要关注哪些点？比如，涉及到的接口新增、变更？涉及到的功能点变更及预期等等。尽量要给出功能需求之外的影响点。
>

> **【建议】**  
> 一般可以从这些方面给出影响面评估：  
> 1. 影响哪些模块？哪些功能点？哪些人群？哪些企业？哪些数据？  
> 2.测试尤其关注哪些交互流程？是否需要性能测试？是否需要造更多的数据来压测？  
> 3. 是否有特殊的用例，比如开关项开闭后的功能差异，黑白名单的不同表现等？

性能测试评估报告：[客户端导航栏配置优化_支持Pad单独配置_支持按用户_部门_用户组配置_20261116_1449_性能测试评估报告.md](https://www.kdocs.cn/view/l/ciLqVCiyMMyZ)

# 发布计划

> ✍️
>
> 如何上线自己的需求，尤其是要包含涉及到的工单、脚本等处理时间、顺序、预估耗时等。
>

> **【建议】**  
> 需求上线时，一般都需要制定具体的发布计划，参考如下：  
> 1. 发布计划，包括但不限于以下内容：  
>  - 哪些应用  
>  - 配置清单  
>  - 中间件工单执行确认：kfk、redis、db等  
>  - 发布顺序，是否有关联影响  
>  - 影响面  
> 2. 回滚计划，包括但不限于以下内容：  
>  - 回滚顺序  
>  - 配置还原顺序  
>  - 影响面

1. **DDL**
2. idl
3. admin
4. panel
5. initjob

涛哥，这里申请合入一下灰度

**【协作侧】【灰度已封版，需求合入申请】 **

**变更背景**：目前，据华润数科、农发行、湖南财信等客户反馈，现有客户端导航栏的“一刀切”静态配置模式，**无法按用户身份、角色或部门进行动态调整，难以满足实际的权限管理与业务需求**

**计划变更时间**：2026-11-26 14:00后

**变更内容**：导航栏配置策略化

**变更流程**：发布 admin，portal-main，identity，portal-panel服务

**影响&依赖**

**影响功能**：无影响

**依赖**：无新增外部依赖

**观测手段**：测试手工验证，监控日志

**功能&兼容性**：手工验证功能正常

**回滚方案**：回滚镜像

**发版登记**：https://woa-dev.kso.net/release/registry/detail?registry_id=5572

**操作人**： ﻿余泽 ﻿

**四级组长审批结果：**贴图片

cc： ﻿黄露洋 ﻿ ﻿张涛 ﻿

# 监控方案

> 🧭
>
> 上线后如何维护该需求，需要观察哪些指标，是否有告警，如何验证需求是否符合预期等。
>

> 【建议】  
> 需求上线后，作为需求的第一负责人（研发）需要及时关注各项指标是否正常，所以在方案时要尽可能给出与功能相关的监控指标，必要时要增加告警：  
> 1. 相关业务功能是否正常？  
>  - 产品表现；  
>  - 产生的数据或者监控项、异常日志等；  
> 2. 大盘（一般业务都有类似的监控手段）

# 预估开发时间

> ⏳
>
> 要充分考虑方案实现、自测、代码审核等耗时，一般需要给一个提测时间。
>

**10.20 撰写技术方案****→10.21完成评审→11.10完成开发+自测→11.12提测**

# 总结

1. 兜底实现上还是有点问题，兜底策略初始化的时候，初始化名称不应该写入任何字符串，这样方便适配多语言，而目前初始化兜底策略，写入的名字是Effective for all members，这样如果非英文区的用户将名字修改未（Effective for all members）之后，由于多语言转换判断，会导致用户发现兜底策略的名称没有变化，
2. 已经发布了不好回退，只能保留这个小bug，或者根据创建时间来区分存量和之后的数据，做不同的处理

# 数据修复【可选】

> 🩹
>
> 如果产生了数据修复，一般需要给出修复的影响面和修复的预估时长。
>

> **【建议】**  
> 发生数据修复时，一般可以从如下方面考虑：  
> 1. 数据不修复带来的影响面？即修复的必要性是？  
> 2. 预估修复的数据量级？  
> 3. 预估修复的时长？  
> 4. 如何回滚？  
> 5. 暂停后能否重入？

# 成本和收益

| 成本 定义：要求至少要包括人力成本（粗估）、以及在涉及IDC、对象存储、模型调用等其他相关成本时的也需要包含在内。 | 评估点： 人力成本：人天 模型成本(如有)：外部API调用预算&GPU推理预算(根据业务的收入和用户数目标预估) 存储成本(如有)：业务全量上线后日净增多少存储,1年、3年的存储规模有怎样的预测,考虑合理的存储类型 IDC成本(如有) |
| --------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| 收益 定义：用户数、收入、对公司长期价值、解决用户的关键痛点等                           | 评估点： 用户价值阐述 痛点阐述 用户数增加预估 收入增加预估 长期价值阐述                                                                                |

---

此模板文档评审记录：

Q1：是否试用服务端、前端、客户端（薛丰）

A1：是的（国庆）

Q2：2.4.1 DB表结构，是否需要补充E-R图、逻辑图等（俊龙）

A1：按需补充（国庆）

其他参见评论
