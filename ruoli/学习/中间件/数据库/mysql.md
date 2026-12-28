# SQL基础语法
## 插入
```sql
INSERT INTO tbl_name(a,b,c)VALUES(1,2,3,4,5,6); #多个值对应多个列
INSERT INTO tbl_name(a,b,c)VALUES(1,2,3),(4,5,6),(7,8,9);
INSERT INTO t1(a,b,c)VALUES(1,2,3)ON DUPLICATE KEY UPDATE c=c+1; #存在更新不存在插入，必须为唯一键能使用
```
## 更新
```sql
UPDATE t1 SET col1=col1+1
UPDATE t1 SET col1=col1+1,col2=col1 #多列更新
UPDATE items,month SET items.price=month.price WHERE items.id=month.id; #多表更新，用表month中的price列更新items中的price
```
## 删除
```sql
DELETE FROM somelog WHERE user=`jcole` limit 1 #删除somelog表中jcole的数据，且只删除一行
DELETE FROM somelog
DELETE FROM t1,t2 USING t1 INNER JOIN t2 INNER JOIN t3 WHERE t1.id=t2.id AND t2.id=t3.id #明确指定要删除数据的表是t1和t2（t3仅用于关联筛选，不会被删除）通过INNER JOIN关联t1、t2、t3三个表（`USING` 子句用于指定参与关联的表）。WHERE t1.id = t2.id AND t2.id = t3.id：关联条件 —— 只处理三个表中 `id` 完全匹配的记录（即 `t1.id = t2.id = t3.id`）。
```
## 查询
```sql
SELECT * FROM t1 INNER JOIN t2 ... #select选择你要获得的列，星号就是多有列都显示
SELECT t1.*,t2.* FROM t1 INNER JOIN t2 ... # 查询多表

SELECT college, region, seed FROM tournament ORDER BY region, seed; 
SELECT college, region AS r, seed AS s FROM tournament ORDER BY r, s; 
SELECT college, region, seed FROM tournament ORDER BY 2, 3;#查询排序使用列名`region`和`seed`作为排序依据，先按`region`升序排列（默认升序），同一`region`内再按`seed`升序排列。

SELECT a,COUNT(b) FROM test_table GROUP BY a ORDER BY NULL # 从表test_table表中，按列a分组，统计每一组中列b的非空记录数目
SELECT COUNT(col1) AS col2 FROM t GROUP BY col2 HAVING col2=2;
```
## 多表联合
![](assets/Pasted_image_20250803144306.png)
## 主键索引和二级索引
**1、一级索引** 索引和数据存储在一起，都存储在同一个B+tree中的叶子节点。一般主键索引都是一级索引。

**2、二级索引** 二级索引树的叶子节点存储的是主键而不是数据。也就是说，在找到索引后，得到对应的主键，再回到一级索引中找主键对应的数据记录。

## 查询
- 在查询语句最后结尾的order by中，常常会使用主键进行排序，因为主键是天然有序的形式在索引结构中排列，MySQL基于成本的优化，会优先使用主键索引，但实际上查询效率非常低
- 人为在代码层加入 use index （index_name）形式让MySQL走指定索引