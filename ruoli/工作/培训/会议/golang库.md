# Cobra
- 命令行开发工具
- commands：定义程序操作
- args：命令参数
- Flags：修改命令行为
# context
- 他只有一个
- 线程通信，并发，请求上下文，传播信号取消
- 不可变
- 树形结构，取消操作向下传播
- 线程安全
- 显示传递，通常第一个
## 结构
- Deadlin（）：返回context截止时间
- Done()：返回一个channel，取消通知通道
- err()：返回context取消原因
- value()：获取context中的键值对数据
## 函数
### withcancel返回上下文和一个取消函数
![](assets/Pasted_image_20250710095942.png)
### withdeadline
![](assets/Pasted_image_20250710100205.png)
### whithtimeout
![](assets/Pasted_image_20250710100234.png)
### withvalue 跨线程交流
![](assets/Pasted_image_20250710100301.png)

# 最佳实践
![](assets/Pasted_image_20250710100410.png)