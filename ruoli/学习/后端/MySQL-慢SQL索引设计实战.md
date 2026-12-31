# MySQL 索引：慢 SQL 索引设计实战（Day 6）

> 日期：2026-12-31
> 来源：6 周补强计划第 1 周 Day 6
> 关联计划：[[后端6周补强计划]]
> 前置笔记：[[MySQL-EXPLAIN逐字段实操]]、[[MySQL索引-联合索引顺序]]、[[MySQL索引-覆盖索引与失效场景]]

## 一、三条慢 SQL 与改动前预测

表 `t_orders` 10 万行，已有索引 `idx_user(user_id)`、`idx_user_status_created(user_id,status,created_at)`。三条查询在改动前都无法有效定位：

| 场景 | 查询要点 | 改动前预测 |
| --- | --- | --- |
| 1 状态+金额 | `status=3 AND amount>=5.00` | 全表扫：status 在现有复合索引第 2 位，前导缺失 |
| 2 按用户排序 | `user_id=123 ORDER BY created_at` | created_at 被中间的 status 分组打断顺序，需 Using filesort |
| 3 只按创建时间 | `created_at>=近7天 ORDER BY created_at`，只查 user_id/amount/created_at | created_at 在现有索引第 3 位，无前导条件无法定位区间 |

## 二、场景 1：等值列打头、范围列紧跟

设计：`CREATE INDEX idx_status_amount ON t_orders(status, amount);`

改动后：`type=range`，`key=idx_status_amount`，`key_len=6`（status TINYINT 1 字节 + amount DECIMAL(10,2) 5 字节），`rows=18332`（估算），`Extra=Using index condition`。

解读：status 等值先缩小段落，amount 范围在段落内定位；到这里 `SELECT *` 的幸存条目仍需回表取整行，`Using index condition` 表示条件先在索引层过滤、落选条目不回表。`rows` 是优化器估算（本表数据由 `user_id=n%1000`、`status=n%5` 生成、两列相关，估算与真实匹配数有偏差），以 `type/key` 为准判断成败。

## 三、场景 2：排序列紧跟等值列

设计：`CREATE INDEX idx_user_created ON t_orders(user_id, created_at);`

改动后：`type=ref`，`key=idx_user_created`（possible_keys 含旧的两个索引，优化器选了新复合索引），`key_len=4`（只有 user_id 参与搜索定位），`ref=const`，`rows=100`，`Extra=NULL`（无 Using filesort）。

解读：等值 user_id 后直接排 created_at，段落内天然有序，排序由索引顺序免费得到。与 Day 5 实验 B（两个等值列后按 created_at 排序、type=range、key_len=5）对比：这里只有一个等值列且排序列紧随其后，访问形态被判为 ref；复合顺序不同会改变归类，但成败标准看 Extra 有没有 filesort、key 是否为新索引。

## 四、场景 3：范围列打头 + 顺带覆盖

设计：`CREATE INDEX idx_created_cover ON t_orders(created_at, user_id, amount);`

改动后：`type=range`，`key=idx_created_cover`，`key_len=5`（只有 created_at 参与范围搜索定位），`ref=NULL`，`rows=1369`（估算），`Extra=Using where; Using index`，无 Using filesort。

解读：查询只按 created_at 过滤，它就必须是索引首列；范围列本身也是排序列，所以范围遍历天然有序、无需排序；后面拼上输出列 user_id、amount 后查询列全在索引内，Extra 出现 `Using index` 表示免回表。Extra 里同时有 `Using where`，说明下限表达式在扫描中还作过滤，整体仍是 range + 覆盖的成功形态。代价是覆盖列让索引变大，宽度取舍见覆盖索引笔记。

## 五、一句话卡片

慢 SQL 设计索引三问：先由 WHERE 找等值列放最前、范围列放等值之后定位、排序列紧跟等值（或本身就是范围列）免 filesort、输出列可拼进索引做覆盖；验证只认改动后 EXPLAIN 的 type/key/key_len/Extra，rows 是估算。

## 六、下一步

Day 7：正式验收——自测 5 题混合抽测 + 向“假装同事”讲清覆盖索引，不达标重刷 Day 4/Day 6，见 [[后端6周补强计划]]。
