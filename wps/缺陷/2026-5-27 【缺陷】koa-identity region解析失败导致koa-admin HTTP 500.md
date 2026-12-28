# 2026-5-27 【缺陷】koa-identity region解析失败导致koa-admin HTTP 500

# **基本信息**

- **Bug ID**：关联缺陷跟踪系统的编号
    - #2375645 koa-identity region解析失败导致koa-admin HTTP 500（userId: 1008234588958362112）https://ones.dig.kso.net/project/#/team/MuZLKcYe/task/PZJqPTP9q6hleoex
- **严重等级**：P0/P1/P2/P3（或 Critical/Major/Minor/Trivial）
    - 普通
- **影响范围**：涉及的模块、用户群体、环境
    - 创建工作台
- **修复人 / 审核人：**@胡瀚引** **

# **2. 问题描述**

- **现象**：用户或测试看到的错误表现
    - 传入userid：1008234588958362112，出现500，beta环境同样会出现

![](assets/image_1797563429585.png)

- **复现步骤**：能稳定复现的操作路径
    - 如现象
- **预期行为 vs 实际行为**
- **影响面评估**：影响多少用户、哪些业务流程受阻

# **3. 根因分析（Root Cause）**

- 导致 bug 的代码逻辑 / 配置 / 数据问题
    - 调用identity服务，包装错误的时候，不管是什么错误类型都包装为internalservererror，但是该userid校验返回的是invaildarg
- 为什么之前没有发现（测试覆盖不足？边界情况？）
    - 未传入这个id，普通的id不会返回error，推测应该是因为输入的id长度超出上线
- 关联的代码位置（文件、函数、行号）

```go
    if err := s.verfiyUserBelongToCorp(c, compId, memberIds); err != nil {
        log.ErrorCtx(ctx, "[createCustomWorkbench] verfiyUserBelongToCorp failed, compId=%d, userId=%d, memberIds=%v, err:%v", compId, userId, memberIds, err)
        errorRet(c, err)
        return
    }
```

# **4. 修复方案**

- **修改内容**：具体改了哪些文件、哪些逻辑
    - 直接返回invalidarg错误
- **方案选型**：如果有多种修复思路，为什么选当前方案
- **代码 diff / MR 链接**
    - 改动分支：bugfix_error_wrapf

# **5. 测试验证**

- 修复后的验证步骤

![](assets/image_1797563429356.png)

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
