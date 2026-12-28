# 2026-4-17【缺陷】【KAQ-SRC-23957】修复消息 Highlights URL 存储型 XSS 漏洞 — 技术方案

## 1. 需求理解

#2341674 【服务端】【KAQ安全问题】【存储xss漏洞】WPS开放平台-WPS协作机器人-群发消息可造成woa.wps.cn的存储xss漏洞

https://ones.dig.kso.net/project/#/team/MuZLKcYe/task/CynW2HPhZ1DZZEUH

### 1.1 漏洞背景

KAQ-SRC-23957 报告了一个 **存储型 XSS** 漏洞（中危），影响 WPS 开放平台的 WPS 协作机器人群发消息功能。

### 1.2 攻击路径

1. 攻击者在开放平台创建应用，开启 WPS 协作机器人
2. 通过群发消息 API（`/admin/api/v1/open/apps/{app_id}/messages?type=18`）发送卡片消息
3. 使用 Burpsuite 拦截请求，将 `ext.highlights[].data.url` 的值改为 `javascript:alert(document.cookie);//`
4. 受害者在 woa.wps.cn 点击该链接时触发 XSS，cookie 被窃取

### 1.3 根因分析

消息 `ext.highlights` 的 `ExtData.Url` 字段缺少 URL 协议白名单校验。现有校验正则 `RegLinkXz`（`^(http|https|woa|ksoxz)`）仅用于 type=14 外链图文消息的 `LinkObject.Verify()`，type=18 卡片消息的 highlights URL 完全未做校验。

### 1.4 影响面

- **群发消息 API**（`messageProcessce`）和**分发消息 API**（`createAssignMsg`）均受影响
- 所有使用 WPS 协作机器人群发消息的企业均可被利用

## 2. 实现方案

### 2.1 接口定义

无新增接口。本次修复仅在现有 API 的入参校验逻辑中增加 URL 协议白名单检查。

受影响的 API：

- `POST /api/v1/open/apps/:appid/messages`（群发）
- `POST /api/v1/open/apps/:appid/assign/messages`（分发）

### 2.2 业务流程图

修复逻辑流程：

```
请求进入 → 参数绑定（BindJSON）
               │
               ▼
         ext.Highlights 校验
               │
        ┌──────┴──────┐
        │             │
    type=5(链接)   其他类型
        │             │
   校验 Data.Url   跳过校验
        │             │
   ┌────┴────┐        │
   │         │        │
 匹配白名单  不匹配    │
   │         │        │
   ▼         ▼        ▼
 继续处理  返回400   继续处理
```

### 2.3 配置变动表

无配置变动。复用现有 `RegLinkXz` 正则（`^(http|https|woa|ksoxz)`）。

### 2.4 数据模型

无数据模型变动。修复发生在入参校验层，不涉及 DB/Redis/ES 变更。

### 2.5 兼容性处理

- **正常消息无影响**：所有合法链接（http/https/woa/ksoxz 协议）均可通过校验
- **非法消息被拦截**：`javascript:`、`data:` 等危险协议的 URL 将被拒绝
- **客户端无需改动**：校验完全在服务端完成

### 2.6 灰度放量设计

安全漏洞修复，无需灰度，直接全量发布。

### 2.7 代码 MR

分支：`bugfix_fix-highlights-xss`

**核心改动（3 个文件）**：

1. `internal/model/message/appmessage_type_model.go`：新增 `MsgExt.ValidateHighlights()` 方法
2. `internal/http/app_message.go`：群发入口 `msgProcessBindJSONV2` 添加校验调用
3. `internal/http/app_assign_message.go`：分发入口 `assignMsgProcessBindJSON` 添加校验调用

## 3. 可靠性评估

| 评估项   | 结论                               |
| ----- | -------------------------------- |
| 延迟影响  | 无。正则匹配为 O(1) 操作，耗时可忽略            |
| 失败处理  | URL 不合法时返回 400 错误码，不影响正常消息       |
| 降级策略  | 不需要。校验逻辑极简，不依赖外部服务               |
| 并发性   | 无影响。`RegLinkXz` 为编译后的全局只读正则，线程安全 |
| 数据一致性 | 无影响。校验在写入前拦截，不产生脏数据              |

**风险结论**：无风险。

## 4. 安全性评估

| 评估项    | 结论                                             |
| ------ | ---------------------------------------------- |
| XSS 注入 | **本次修复的目标**。通过 URL 协议白名单阻断 `javascript:` 等危险协议 |
| 鉴权     | 已有 `authAppAdminMiddleware` 中间件，无需额外处理         |
| 敏感信息   | 不涉及                                            |
| 数据隐私   | 不涉及                                            |

## 5. 容量预估

无额外资源消耗。本次修复仅在现有请求处理流程中增加一次正则匹配校验，不增加 DB/Redis/网络调用。

## 6. 自测方案

### 6.1 单元测试

- 测试 `ValidateHighlights()` 方法：
- 合法 URL（http/https/woa/ksoxz）→ 通过
- 非法 URL（javascript:/data:/vbscript:）→ 拒绝
- 空 URL → 通过
- nil ext → 通过
- 非链接类型 highlights → 跳过校验

### 6.2 接口自测

- 正常发送 type=18 卡片消息（含合法 http 链接）→ 成功
- 发送含 `javascript:` URL 的消息 → 返回 400
- 发送不含 highlights 的消息 → 不受影响

## 7. 影响面 & 测试关注点

### 7.1 影响模块

- 群发消息（`messageProcessce`）
- 分发消息（`createAssignMsg`）

### 7.2 影响人群

- 使用 WPS 协作机器人的应用管理员（发消息方）

### 7.3 测试关注点

1. 验证 `javascript:` 协议 URL 被正确拦截
2. 验证正常 http/https 链接消息不受影响
3. 验证不含 highlights 的消息不受影响
4. 验证 @人（type=1）等非链接类型 highlights 不受影响

## 8. 发布计划

### 发布计划

- 应用：chat-admin ID:190322详情
- 配置清单：无配置变更
- 发布顺序：直接发布，无依赖
- 影响面：仅影响含非法 URL 的消息发送（被拦截），正常业务无影响

### 回滚计划

- 直接回滚代码即可
- 无配置/数据变更需要还原

## 9. 监控方案

- 关注发布后 `/api/v1/open/apps/:appid/messages` 接口的 400 错误率变化
- 关注是否有正常业务被误拦截（排查日志中 `invalid highlight url scheme` 错误信息）

## 10. 预估开发时间

- 开发：0.5 人天
- 测试：0.5 人天
- 总计：1 人天

## 11. 数据修复【可选】

不适用。本次修复为入参校验加固，不涉及历史数据修复。

已入库的含恶意 URL 的消息需由前端/客户端侧做 URL 渲染安全处理（建议后续跟进）。

## 12. 成本和收益

| 成本   | 评估点  |
| ---- | ---- |
| 人力成本 | 1 人天 |
| 其他成本 | 无    |

| 收益   | 评估点                          |
| ---- | ---------------------------- |
| 安全价值 | 消除存储型 XSS 漏洞，防止 cookie 窃取等攻击 |
| 合规价值 | 响应 KAQ-SRC 安全漏洞修复要求          |
