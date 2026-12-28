开源，nosql，基于内存，支持多种数据结构
# 使用方式
CLI命令行界面
API应用接口
GUI图形用户界面
# 优点
![](assets/Pasted_image_20250722071331.png)
# 使用
redis-cli redis客户端
redis-sever 启用redis
SET key value 设置数据（redis的键区分大小写，默认使用字符串来存储，且以二进制存储）
DEL 删除
EXiSTS 判断存在
## 类型
string 字符串
list 列表，有点像双向列表 命令以L开头
set 集合，相较于list，元素不能重复 命令以S开头
Zset 有序集合，元素都有一个分数，按分数排序 命令以Z开头
hash 键值对集合命令以H开头
## 持久化存储
RDB+AOF
## 高可用
哨兵
集群+主从复制