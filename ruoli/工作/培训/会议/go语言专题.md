# 方法
- go语言没有类，但是可以在类型上定义方法
- 方法是个定义在类型上的函数
- 方法实现接口，封装数据和行为，实现多态
- 指针接收者更常用
- 方法的接收者值和指针都可以，但函数必须匹配
# 接口
- 一种类型，定义了一组方法
- 空接口可以存储任意类型的值
- 类型断言
## 多态
- 一个接口可以被不同类型实现，使不同类型统一处理
## 设计模式
- 策略
- 适配器
# go的工程
## go tool
- go mod：管理包
- go install：下载并编译包
- go get：下载包
- go list
## go test
test：验证代码能不能运行
debug：加断点逐步调式
基准测试：必须以benchmark开头
![](assets/Pasted_image_20250708101630.png)
名字次数每次时间内存
## go tool pprof

## go mod
replace
## 文件组织
![](assets/Pasted_image_20250708104419.png)
![](assets/Pasted_image_20250708103926.png)