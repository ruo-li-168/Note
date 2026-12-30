# MySQL 索引：联合索引顺序（等值 > 范围/排序）

> 日期：2026-12-30
> 来源：6 周补强计划第 1 周 Day 5
> 关联计划：[[后端6周补强计划]]
> 前置笔记：[[MySQL-EXPLAIN逐字段实操]]、[[MySQL索引-覆盖索引与失效场景]]

## 一、核心规则：先等值缩小段落，再在段落里用范围或排序

计划简写为「等值列 > 范围列 > 排序列」，展开后的准确规则是：

1. **等值列（=）打头**：所有等值条件列放最前，能一下子跳到一个小段落，后面的列在这段里才有连续有序的意义
2. **排序列紧跟等值列**（查询带 `ORDER BY` 且想免排序时）：索引本身有序，等值段落内按排序列顺读即可，不触发 filesort；排序列若被范围列隔在后面，就保不住顺序了。一个例外：排序列本身就是范围列时，范围遍历天然有序，也能免排序
3. **范围列（>, <, BETWEEN, LIKE 前缀等）跟在等值列之后**：范围列之后的列不能再用来定位（只能当过滤条件），因为范围值有多个，后面的列在每个范围值下重新分组，不再全局连续——与最左前缀失效是同一个字典序原理

## 二、字典序图景

复合索引 `(user_id, status, created_at)` 的叶子按字典序排列：

```text
(123,3,2026-01-01), (123,3,2026-01-05), (123,3,2026-02-01) ...
└─ user/status 都相等时，这一段里 created_at 是有序的 ─┘
```

等值条件把范围缩到 `(123, 3)` 这一段，段内第三列的范围查找和排序都成立；跳过前导等值列，后面的列在每个分组里各自有序、全局散落，无法定位（见失效场景笔记的最左前缀）。

## 三、实验环境

沿用 Day 4 的 `t_orders`（10 万行，Docker MySQL `study` 库，已有单列索引 `idx_user(user_id)`）。数据生成方式 `user_id=n%1000`、`status=n%5` 决定了同一 user_id 的行 status 恒定（如 user_id=123 的行 status 恒为 3，每 user 约 100 行），做复合索引实验时取对应组合。

建复合索引：

```sql
CREATE INDEX idx_user_status_created ON t_orders(user_id, status, created_at);
```

## 四、实验 A：等值 + 范围

```sql
EXPLAIN SELECT * FROM t_orders
WHERE user_id = 123 AND status = 3
  AND created_at >= NOW() - INTERVAL 90 DAY;
```

结果关键列：`type=range`，`possible_keys=idx_user, idx_user_status_created`，`key=idx_user_status_created`，`key_len=10`，`ref=NULL`，`rows=23`，`filtered=100.00`，`Extra=Using index condition`。

解读：

- **type=range**：前两列等值定位段落、第三列范围搜索，整体是“索引范围访问”，优于 ref 的表述在这里被范围成分主导
- **key_len=10**：实际参与搜索定位的键长 = user_id（INT，4）+ status（TINYINT，1）+ created_at（DATETIME(0) 在索引中 5 字节）= 10；对照 Day 4 单列索引的 4，可以一眼看出索引用到了前三列
- **rows=23**：估算满足全部条件的行数（该 user/status 组合约 100 行里近 90 天内的部分）
- **possible_keys 有两个候选**（单列 idx_user 也能用），优化器选了复合索引，因为它把三个条件都纳入搜索
- **Extra=Using index condition（索引条件下推）**：能在索引层完成的过滤先做完，落选条目不用回表；注意它和 Day 3 覆盖索引的 `Using index` 不是一回事——本条查 `*` 仍需回表取整行，只是回表前先用索引过滤缩减了条目

## 五、实验 B：等值 + 排序

```sql
EXPLAIN SELECT * FROM t_orders
WHERE user_id = 123 AND status = 3
ORDER BY created_at;
```

结果关键列：`type=range`，`key=idx_user_status_created`，`key_len=5`，`ref=NULL`，`rows=100`，`Extra=Using index condition`，**无 `Using filesort`**。

解读：

- **无 Using filesort 就是目的达成**：`(123,3)` 段落内 created_at 本来就有序，顺索引读出即满足 ORDER BY，不需要额外排序
- **type=range 看着意外**：本条 WHERE 没有范围条件，但优化器是按“在 user/status 等值段落内扫描 created_at 这一维来保证顺序”执行的，访问形态归入 range；分类看的是怎么扫索引，不只看 WHERE 写没写范围
- **key_len=5**：只有 user_id（4）+ status（1）参与“搜索定位”，created_at 只负责被有序扫描、不参与定位，所以不计入搜索键长——和 A 的 10 对比正好印证了 key_len 只算实际用于定位的部分
- **rows=100**：该组合的全部行都要读出（排序需要全段），符合预期
- Extra 同样是 Using index condition，但没有出现 Using filesort，说明排序由索引顺序免费得到

## 六、一句话卡片

复合索引按字典序组织：等值列打头缩小段落，范围列在段落内定位（范围之后的列只能过滤），排序列紧跟等值列就能借索引有序免 filesort；看计划认三件事——type 是什么访问形态、key_len 算了哪几列进搜索、Extra 有没有 Using filesort / Using index（覆盖） / Using index condition（条件先在索引层过滤）。

## 七、下一步

Day 6：给 3 条慢 SQL 设计索引并验证——把今天的列序规则用到真实查询上，建索引前后各跑一次 EXPLAIN 对比，见 [[后端6周补强计划]]。
