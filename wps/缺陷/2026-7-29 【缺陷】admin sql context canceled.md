# 2026-7-29 【缺陷】admin sql context canceled

# **基本信息**

- **Bug ID**：关联缺陷跟踪系统的编号
    - #2402492 admin sql context canceled优化https://ones.dig.kso.net/project/#/team/MuZLKcYe/task/L1jvfdfvWvCrjiM1
- **严重等级**：P0/P1/P2/P3（或 Critical/Major/Minor/Trivial）
    - 普通
- **影响范围**：涉及的模块、用户群体、环境
    - 应用后处理（异步）
- **修复人 / 审核人：**@胡瀚引** **

# **2. 问题描述**

- **现象**：用户或测试看到的错误表现
    - [koa-admin context canceled 日志分析报告.otl](https://365.kdocs.cn/l/ceJUHyjHfutA)
- **复现步骤**：能稳定复现的操作路径
- **预期行为 vs 实际行为**
- **影响面评估**：影响多少用户、哪些业务流程受阻

# **3. 根因分析（Root Cause）**

- 导致 bug 的代码逻辑 / 配置 / 数据问题
    - 上游的ctx继续在异步中使用，并且查询Redis/SQL，并且底层走的是WithContext，导致上游服务cancel或者deadline，会导致SQL或者Redis执行报错
- 为什么之前没有发现（测试覆盖不足？边界情况？）
- 关联的代码位置（文件、函数、行号）
    - internal\service\member\service.go:6219
    - DoJobsAfterAppInfoUpdate

# **4. 修复方案**

- **修改内容**：具体改了哪些文件、哪些逻辑
    - 将原本的SafeGo变为SafeGoV2（v2中是创建新的ctx，并且已确认lib库会自动注入超时时间）

![](assets/image_1797563484457.png)

![](assets/image_1797563484556.png)

- **方案选型**：如果有多种修复思路，为什么选当前方案
- **代码 diff / MR 链接**
    - ID:393030详情
    - private_sql:保持公私网表结构一致

# **5. 测试验证**

- 修复后的验证步骤
    - 修复前beta日志，出现上下文超时错误

![](assets/image_1797563484218.png)

    - 10:15合入代码后，该类日志消失
- 是否补充了单元测试 / 集成测试
- 回归测试结果（是否引入新问题）

# **6. 上线计划**

- 发布方式（热修复 / 常规发版）
- 是否需要灰度 / 回滚方案
- 数据修复（如有脏数据需清理）

# **7. 经验总结（可选但推荐）**

- 这次 bug 暴露了什么流程 / 架构问题
- 后续改进措施（加监控、加校验、补测试等）
- 类似风险点排查
