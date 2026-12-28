# 1. 发展
## c++问题
- 代码效率低
- 并发编程复杂
- 语言特性冗余
- 工程化能力差
## 设计
- 快
- 简洁
- 安全
- 并发友好
- 工具齐全
# 2. 设计哲学
## 设计哲学
- ![](assets/Pasted_image_20250707111914.png)
- 不是能做多少事，而是把常见的事做得简单、稳定、易维护 
## 生态
![](assets/Pasted_image_20250707112936.png)
# 3. 基础
## 示例：HelloWorld
```go
package main //包声明
import "fmt" //引入包
func main(){ //函数
fmt.Println("Hello, World!") //语句&变量
}
```
## 变量声明
- 变量=名称+类型 + 初始值
```go
var i int
var j int = 1

var isprime = false

var a,b,c int = 3,4,5

k:=2
x,y:= 320,240
```
## 关键字和预定义名称
### 关键字
- break，default，func，interface，select
- case，defer，go，map，struct
- chan，else，goto，package，switch
- const，fallthrough，if，range，type
- continue，for，import，return，var
### 预定义名称
- Constants(常量)
	true，false，iota，nil
- Types(类型)
	int，int8，int16，int32，int64
	uint，uint8，uint16，uint32，uint64，uintptr
	float32，float64，complex128，complex64
	bool，byte，rune，string，error
- Functions(函数)
	make，len，cap，new，append，copy，close，delete
	complex，real，imag
	panic，recover
## 数据类型
- 数值类型
### 布尔类型
- bool，true，false
### 字符串
- string
- UTF-8
### 常量
- const
### 指针
- 取地址：&
- 操作成员（.)，自动解引用，无解引用操作符（\*和->）
### 数值类型
- 整型
	int，int8，int16，int32，int64
	uint，uint8，uint16，uint32，uint64
- 浮点型
	float32，float64
- 复数
	- comlex64(两个float32)
	- complex128(两个float64)
	- complex(同上)


## 流程控制
- for
	- 没有while
	- 存在break/continue
- if/else
	- 条件表达式前可以定义变量，作用域等同if/else
- switch/case
	- 变量在case上
	- 字符串在case上
	- 多个值在一个case上
	- type switch（通过类型来判断是否进入当前的case）
```go
switch x.(type){
	case Type1:
	case Type2:
	default:
}
```
### 函数 func
- 支持变参
- 支持多返回值
- 第一类值
	- 赋给变量
	- 作函数的参数返回值
- 匿名函数
	- 允许直接调用
	- 允许嵌套定义（有闭包问题）
- 延后调用defer/recover
- 内置函数
	- make/new/len/cap/append/copy/close/delete
	- complex/real/imag|panic/recover
### 复合数据类型
- array 数组
- slice 切片
- map 映射
- struct 结构
- JSON json字符串
# 4. 练习
![](assets/Pasted_image_20250707113734.png)![](assets/xiezuo20250707-120742.png)