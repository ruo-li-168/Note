# 2026-9-23【缺陷】【WPS协作助手】koa-admin AppUsageCache Flush 批量 upsert 死锁

# **基本信息**

- **Bug ID**：关联缺陷跟踪系统的编号
    - #2458494 【WPS协作助手】koa-admin AppUsageCache Flush 批量 upsert 死锁https://ones.dig.kso.net/project/#/team/MuZLKcYe/task/PZJqPTP9DIu4tR4D  
- **严重等级**：P0/P1/P2/P3（或 Critical/Major/Minor/Trivial）
    - 普通
- **影响范围**：涉及的模块、用户群体、环境
- **修复人 / 审核人：**@胡瀚引** **

# **2. 问题描述**

- **现象**：用户或测试看到的错误表现

![](assets/image_1797563513595.png)

日志："Deadlock found when trying to get lock" AND !kubernetes.labels.app:"koa-pprof-svg" AND kubernetes.labels.app:"koa-admin" AND cluster_key:"k8s_yxy_gray"

- **复现步骤**：能稳定复现的操作路径
- **预期行为 vs 实际行为**
- **影响面评估**：影响多少用户、哪些业务流程受阻

# **3. 根因分析（Root Cause）**

- 导致 bug 的代码逻辑 / 配置 / 数据问题
    - 结论：**多个事务以不同顺序获取同一组资源的锁，互相等待锁释放，形成环，导致死锁**
    - 分析：
        - flush会从两个地方执行
            1. 缓冲区满了，执行Add
            2. 时间达到flushInterval制动执行Flush

![](assets/image_1797563513776.png)

        - Flush会执行BatchInsertOrUpdateAppRecentUsage

![](assets/image_1797563514066.png)

        - BatchInsertOrUpdateAppRecentUsage函数如下，批量执行传进来的记录，record仅进行的重复消除，未进行排序，导致循环加锁的问题

![](assets/image_1797563513982.png)

![](assets/image_1797563513872.png)

- 为什么之前没有发现（测试覆盖不足？边界情况？）
    - 并非必然发生
- 关联的代码位置（文件、函数、行号）
    - func (a *AppGroupUsageDaoImpl) BatchInsertOrUpdateAppRecentUsage(ctx context.Context, records []*app_model.UsageRecord) error {

# **4. 修复方案**

- **修改内容**：具体改了哪些文件、哪些逻辑
    - admin
- **方案选型**：如果有多种修复思路，为什么选当前方案
    - 方案：**对需要插入的record进行user_id+app_id的排序，顺序执行保证UPSERT时不会出现循环等待释放锁的问题，并添加死锁重试（防gap锁冲突）**
    - 表结构

```go
const (
    recentUsageTable  = "kim_app_recent_usage"
    recentUsageSchema = `CREATE TABLE IF NOT EXISTS kim_app_recent_usage (
  id bigint(20) NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  comp_id bigint(20) NOT NULL DEFAULT 0 COMMENT '企业ID',
  user_id bigint(20) NOT NULL DEFAULT 0 COMMENT '用户ID',
  app_id varchar(24) NOT NULL DEFAULT '' COMMENT 'APP ak',
  last_used_time bigint(20) NOT NULL DEFAULT '0' COMMENT '最后使用时间戳',
  PRIMARY KEY (id) USING BTREE,
  UNIQUE KEY idx_uk_user_id_app_id (user_id, app_id) USING BTREE,
  KEY idx_comp_id_user_id_last_used_time (comp_id, user_id, last_used_time) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='应用最近使用记录表';`
)
```

        - 包含唯一键idx_uk_user_id_app_id
        - 按照user_id+app_id排序
- **代码 diff / MR 链接**
    - bugfix_kim_app_recent_usage_deadlock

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
    - UPSERT，UPDATE是天然的锁冲突点，在批量进行这两种操作时需要分析死锁的情况
    - 处理方式：加分布式锁，批量插入记录排序，死锁重试
- 后续改进措施（加监控、加校验、补测试等）
- 类似风险点排查
