![](assets/Pasted_image_20250801142514.png)
我的数据库： docker run -d --name mysql-prod --restart=always -p 3306:3306 -v /data/mysql/data:/var/lib/mysql -v /data/mysql/conf:/etc/mysql/conf.d -v /data/mysql/logs:/var/log/mysql -e MYSQL_ROOT_PASSWORD=123456 -e TZ=Asia/Shanghai mysql:8.0.41 

进入docker exec -it mysql-prod env LANG=C.UTF-8 /bin/bash


![](assets/Pasted_image_20250801153142.png)
# 数据库规范
![](assets/Pasted_image_20250804092343.png)
![](assets/Pasted_image_20250804093415.png) ![](assets/Pasted_image_20250804093656.png)
![](assets/Pasted_image_20250804093942.png)
![](assets/Pasted_image_20250804094552.png) ![](assets/Pasted_image_20250804100243.png)
![](assets/Pasted_image_20250804100628.png) ![](assets/Pasted_image_20250804100837.png)
![](assets/Pasted_image_20250804104204.png)
## 子查询
![](assets/Pasted_image_20250804105713.png)
![](assets/Pasted_image_20250804105902.png)
# 锁分析
## MVCC
![](assets/Pasted_image_20250804110131.png)
![](assets/Pasted_image_20250804110236.png)
![](assets/Pasted_image_20250804110358.png)
![](assets/Pasted_image_20250804110622.png)
查看隔离级别，例中为可重复读
![](assets/Pasted_image_20250804112750.png)
间隙锁在唯一锁下面会自动降级，因为只会返回一行（=条件），所以降级成立行锁
### 隔离级别
读未提交  脏读+幻读
读已提交RC  幻读
可重复读RR  解决了但不绝对
串行化  低并发，但绝对不会出现脏幻读
### 读
不可重复读
脏读
幻读
## 2PL
![](assets/Pasted_image_20250804141213.png)
加锁只加锁，解锁不加锁
![](assets/Pasted_image_20250804142102.png)
1. 加X锁
2. 唯一索引要加一个，还有主键上要加一个 ![](assets/Pasted_image_20250804142544.png)
3. 无间隙锁，多行的X锁 ![](assets/Pasted_image_20250804142700.png)
4. 没有任何索引，所有行都会加上X锁
5. ![](assets/Pasted_image_20250804143059.png)
6. ![](assets/Pasted_image_20250804143109.png)
7. 间隙锁，包括11，有7把锁 ![](assets/Pasted_image_20250804143141.png)
8. 锁所有表，插入任何值都不行，全表阻塞 ![](assets/Pasted_image_20250804143410.png)
9. 加读锁 ![](assets/Pasted_image_20250804143632.png)
### 例
![](assets/Pasted_image_20250804144453.png)
![](assets/Pasted_image_20250804144638.png)
![](assets/Pasted_image_20250804150620.png)