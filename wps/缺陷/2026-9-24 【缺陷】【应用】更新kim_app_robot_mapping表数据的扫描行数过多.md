# 2026-9-24 【缺陷】【应用】更新kim_app_robot_mapping表数据的扫描行数过多

# **基本信息**

- **Bug ID**：关联缺陷跟踪系统的编号
    - #2319282 【应用】更新kim_app_robot_mapping表数据的扫描行数过多https://ones.dig.kso.net/project/#/team/MuZLKcYe/task/GcvJmy4C7d4yd2bX
- **严重等级**：P0/P1/P2/P3（或 Critical/Major/Minor/Trivial）
    - 普通
- **影响范围**：涉及的模块、用户群体、环境
- **修复人 / 审核人：**@胡瀚引** **

# **2. 问题描述**

- **现象**：用户或测试看到的错误表现

![](assets/image_1797563517494.png)

SQL:

```go
UPDATE kim_app_robot_mapping SET ak = CASE WHEN user_id = -98869 THEN 'WPS365_asst' ELSE ak END where (comp_id,user_id) in ((669521095,-98869));
```

- **复现步骤**：能稳定复现的操作路径
    - 已无法复现，当前使用类似的DDL执行，均走idx_comp_id_user_id索引，耗时<1ms

```go
SELECT
    id,
    app_id,
    comp_id,
    user_id,
    sp_id,
    ak                                        AS ak_before,  -- 更新前的 ak
    CASE
        WHEN user_id = -98869 THEN 'WPS365_asst'
        ELSE ak
    END                                       AS ak_after    -- 更新后的 ak
FROM kim_app_robot_mapping
WHERE (comp_id, user_id) IN ((669521095, -98869));
```

- **预期行为 vs 实际行为**
- **影响面评估**：影响多少用户、哪些业务流程受阻

# **3. 根因分析（Root Cause）**

- 导致 bug 的代码逻辑 / 配置 / 数据问题，先给结论
    - **结论：预计是SQL语句走了idx_user_id(user_id)索引，而不是idx_comp_id_user_id(comp_id,user_id)导致扫描行数过多**
    - 原DDL的EXPLAIN如下，可以看到该语句可能会走两个索引，即idx_user_id(user_id),idx_comp_id_user_id(comp_id,user_id)

![](assets/image_1797563517772.png)

    - 加上FORCE INDEX之后，可以看到，EXPLAIN的扫描行数差距相当大，因此可以判断，慢请求可能是走了idx_user_id(user_id)索引进行UPDATE

![](assets/image_1797563517675.png)

![](assets/image_1797563517876.png)

- 为什么之前没有发现（测试覆盖不足？边界情况？）
- 关联的代码位置（文件、函数、行号）
    - func (r *MappingDaoImpl) BatchUpdateSpIdsByRobotIdsAndCompId(ctx context.Context, robotIdSpIdMap map[int64]string, compId int64) (err error) {

# **4. 修复方案**

- **修改内容**：具体改了哪些文件、哪些逻辑
    - chat-identity
- **方案选型**：如果有多种修复思路，为什么选当前方案
    - **方案：执行语句加上FORCE INDEX，公网强制走索引（附带配置中心开关，方便回滚），私网还是不带上FORCE INDEX**
- **代码 diff / MR 链接**
    - bugfix_update_kim_app_robot_mapping_scan_raw_too_much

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
    - 本次bug与去年的慢查原因一致，修复方式也一致[2025-12-30 【缺陷】可见性慢查询问题.otl](https://www.kdocs.cn/l/cgEH9h9QlPHy)
- 后续改进措施（加监控、加校验、补测试等）
- 类似风险点排查
