# MySQL EXPLAIN 逐字段实操：加索引前后对比

> 日期：2026-12-28
> 来源：6 周补强计划第 1 周 Day 4
> 关联计划：[[后端6周补强计划]]
> 前置笔记：[[MySQL索引-聚集与二级索引]]、[[MySQL索引-覆盖索引与失效场景]]

## 一、实验环境与建表

环境：Docker 中的 MySQL，`study` 库。测试表 `t_orders` 共 100000 行，`user_id` 取值 0~999（每个约 100 行）、`status` 取值 0~4：

```sql
CREATE TABLE t_orders (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  user_id INT NOT NULL,
  status TINYINT NOT NULL,
  amount DECIMAL(10,2) NOT NULL,
  created_at DATETIME NOT NULL
) ENGINE=InnoDB;

INSERT INTO t_orders(user_id, status, amount, created_at)
WITH RECURSIVE seq(n) AS (
  SELECT 1 UNION ALL SELECT n+1 FROM seq WHERE n < 100000
)
SELECT n % 1000, n % 5, (n % 1000) / 100, NOW() - INTERVAL (n % 365) DAY
FROM seq;
```

踩坑记录：首次插入报 `ERROR 3636 Recursive query aborted after 1001 iterations`。原因是会话默认 `cte_max_recursion_depth=1000`，递归生成不够。解法是先在当前会话提高上限再重跑（语句中断未产生脏数据）：

```sql
SET SESSION cte_max_recursion_depth = 200000;
```

## 二、无索引时的执行计划

`EXPLAIN SELECT * FROM t_orders WHERE user_id = 123`：

| 列 | 值 | 含义 |
| --- | --- | --- |
| type | ALL | 全表扫描：顺聚集叶子读全部行再逐行过滤，最差一档 |
| possible_keys / key | NULL / NULL | 没有候选索引，也没有实际用索引（主键在但查询条件不是 id） |
| key_len / ref | NULL / NULL | 没走索引，无键长、无引用值 |
| rows | 100010 | 优化器估算要读的行数，约等于整表（统计估算） |
| filtered | 10.00 | 估算能通过 WHERE 的比例 10%；无该列分布统计时瞎猜，真实值只有 0.1%（约 100 行） |
| Extra | Using where | WHERE 在读出行之后才过滤 |

其余列 `id=1`、`select_type=SIMPLE`、`partitions=NULL` 表示这是最简单的单表查询、无分区，本次不用关注。

## 三、加索引后的执行计划

```sql
CREATE INDEX idx_user ON t_orders(user_id);
EXPLAIN SELECT * FROM t_orders WHERE user_id = 123;
```

| 列 | 值 | 含义 |
| --- | --- | --- |
| type | ref | 普通（非唯一）索引等值查找 |
| possible_keys / key | idx_user / idx_user | 候选与实际使用的都是 idx_user |
| key_len | 4 | user_id 是 INT，索引键长 4 字节 |
| ref | const | 查找值来自常量 123，不是另一张表的列 |
| rows | 100 | 估算要读的索引行数；得益于索引统计（约 1000 个不同 user_id），估算正好约等于真实匹配行数 |
| filtered | 100.00 | 读到的索引行已经全部满足条件（等值条件已在索引查找中精确命中） |
| Extra | NULL | 没有额外动作（无排序、无临时表、非覆盖） |

## 四、前后对比：一个索引改了哪几列

| 列 | 无索引 | 加 idx_user 后 |
| --- | --- | --- |
| type | ALL | ref |
| key | NULL | idx_user |
| key_len | NULL | 4 |
| ref | NULL | const |
| rows | 100010 | 100 |
| filtered | 10.00 | 100.00 |
| Extra | Using where | NULL |

## 五、逐字段词典（常用列）

- **id**：查询块编号，子查询/UNION 时区分层级，SIMPLE 查询恒为 1
- **select_type**：查询类型，如 SIMPLE（简单查询）、SUBQUERY、UNION
- **table**：这一行访问的表
- **partitions**：命中的分区，无分区为 NULL
- **type**：访问类型优劣排序（从差到好）：ALL（全表扫）> index（扫整棵索引）> range（范围）> ref（普通索引等值）> eq_ref（唯一索引等值）> const（主键等值，最佳）。注：这里的 `>` 表示排序位置从差到好递进，不是数值大小。
- **possible_keys**：可能用上的候选索引列表
- **key**：实际用上的索引，NULL 表示没用索引
- **key_len**：实际使用索引的键长（字节），可反推索引用了几列、每列多宽（如复合索引前导列）
- **ref**：索引查找值来源，常量显示 const，来自其他表列时为字段引用
- **rows**：优化器估算要扫描的行数，是估计不是实测；有索引统计时更准
- **filtered**：扫描行中预计能通过 WHERE 留下的百分比；无统计时常不准
- **Extra**：额外动作，常见值：`Using where`（读出行后过滤）、`Using index`（覆盖索引、不回表）、`Using temporary`（临时表，多与分组/排序有关）、`Using filesort`（额外排序）

## 六、两个关键易错点

1. **回表 EXPLAIN 不写**：第二张计划 `SELECT *` 走二级索引后必然回表取整行，但 Extra 仍是 NULL。回表是这种路径的必然步骤、不属于“额外动作”；要证明没回表看的是 `Using index` 的出现，它是反证
2. **rows/filtered 是估算**：无索引时 filtered 估 10% 与真实 0.1% 差百倍，但 type=ALL 的结论不受影响——先看 type 和 key 判断走没走索引，再用 rows 粗看扫描量，不要拿 filtered 当真值

## 七、一句话卡片

看 EXPLAIN 先看 type 与 key 判断有没有走索引，再看 key_len/rows/ref 判断走得多不多、准不准，最后看 Extra（Using index = 覆盖免回表、Using where = 读出行后过滤）；rows 与 filtered 都是优化器估算，回表这种必然步骤不会写在计划里。

## 八、下一步

Day 5：联合索引设计顺序——等值列 > 范围列 > 排序列，用今天的 t_orders 与复合索引验证顺序对执行计划的影响，见 [[后端6周补强计划]]。
