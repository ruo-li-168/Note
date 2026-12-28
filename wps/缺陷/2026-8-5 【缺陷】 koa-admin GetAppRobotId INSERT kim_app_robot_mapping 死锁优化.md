# 2026-8-5 【缺陷】 koa-admin GetAppRobotId INSERT kim_app_robot_mapping 死锁优化

# **基本信息**

- **Bug ID**：关联缺陷跟踪系统的编号
    - #2414184 koa-admin GetAppRobotId INSERT kim_app_robot_mapping 死锁优化https://ones.dig.kso.net/project/#/team/MuZLKcYe/task/PZJqPTP9IdU8Lj0r
- **严重等级**：P0/P1/P2/P3（或 Critical/Major/Minor/Trivial）
    - 普通
- **影响范围**：涉及的模块、用户群体、环境
    - 应用
- **修复人 / 审核人：**@胡瀚引** **

# **2. 问题描述**

- **现象**：用户或测试看到的错误表现

![](assets/image_1797563501181.png)

- **复现步骤**：能稳定复现的操作路径
    - 暂无
- **预期行为 vs 实际行为**
- **影响面评估**：影响多少用户、哪些业务流程受阻

# **3. 根因分析（Root Cause）**

- 导致 bug 的代码逻辑 / 配置 / 数据问题
    - 死锁导致的问题
    - getAppsRobotId函数会补足kim_app_robot_mapping 表的数据，kim_app_robot_mapping 中有唯一键(appid, compid)，写入数据时会加锁，函数中补齐kim_app_robot_mapping 表的sql如下

![](assets/image_1797563501378.png)

    - 死锁情况，并发导致
        - 多个请求同时需要BatchInsert多行

```sql
请求 A: 锁 (app1,comp) → 等 (app2,comp)
请求 B: 锁 (app2,comp) → 等 (app1,comp)
```

- 为什么之前没有发现（测试覆盖不足？边界情况？）
- 关联的代码位置（文件、函数、行号）
    - if err := s.kimAppRobotMappingService.BatchInsert(ctx, missMappings); err != nil {

# **4. 修复方案**

- **修改内容**：具体改了哪些文件、哪些逻辑
    - BatchInsert之前先进行排序，防止加锁顺序导致死锁
    - singleflight保证同一进程，补齐的操作只真正跑一次，减少死锁概率
- **方案选型**：如果有多种修复思路，为什么选当前方案
- **代码 diff / MR 链接**
    - bugfix_robotmapping_deadlock
    - https://fs.dig.kso.net/#/wgs/codeReview/0/395403

# **5. 测试验证**

- 修复后的验证步骤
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
