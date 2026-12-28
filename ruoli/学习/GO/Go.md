# 知识
## 基础类型
### 结构

```go
package main//指明文件属于哪个包
import "fmt"//import表明程序使用的包
func main() {//执行函数，main是每个可执行程序必须的
   fmt.Println("Hello, World!")
}
```
### 数据类型
#### 整数类型
- 有符号整数
	- int：根据系统架构，在32位是32，在64位是64
	- int8
	- int16
	- int32
	- int64
- 无符号整数
	- uint：根据系统架构，在32位是32，在64位是64
	- uint8
	- uint16
	- uint32
	- uint64
- 特殊整形
	- byte：uint8的别名，用于表示字节
	- rune：int32的别名，用于表示Unicode码点（所有字符），rune类型在处理中文字符串时不会乱码，因为rune是认准的字符，byte是认准字节
#### 浮点型
- float32：32位浮点数
- float64：64位浮点数（默认，精度更高）
#### 布尔类型
- bool：go中不能与整数转换，不能用于算术运算
#### 字符串
- 不可变字节序列，使用UTF-8编码
- 使用反引号可以创建原始字符串，不处理转义
	```go
	path:=`C:\Program Files\Go`
	```
####  复合数据类型
- 数组
```go
var numbers[5]int=[5]int{1,2,3}
```
- 切片：可变大小的数据结构，可动态添加或删除元素
```go
var scores[]int=[]int{1,2,3} 
```
- 映射：类似哈希表
```go
var ages map[string]int=map[string]int{
"ALice":30,
"Bob":30,
}
```
- 结构体
```go
type Person struct{
Name string
Age int
}
```
- 接口：定义了一组方法签名，用于描述类型的行为。通过实现接口，类型可以具有相同的行为
```go
type Shape interface{
Area()float64
}
```

#### 类型转换
- go不支持隐式转换，必须使用显式转换
	```go
	var i int=42
	var f float64=float64(i)
	var u uint=uint(f)
	
	//整数转字符串
	s1:=strconv.Itoa(i)
	//字符串转整数
	i2,err:=strconv.Atoi("42")
	//浮点数与字符串转换
	s2:=strconv.FormatFloat(3.1412,'f',2,64)
	f2,err:=strconv.ParseFloat("3.14",64)
	```

### 变量
#### 声明变量
```go
//关键字var
var name type//声明单个变量
var name1,name2 type//声明多个变量
var a *int//指针
var a []int//切片
var a map[string] int//映射
var a chan int//通道
var a func(string) int//函数变量
var a error // error 是接口

// 自行判断类型
var name =value

// 无需关键字
name:=value
name1,name2:=value1,value2

// 变量块
var(
name1 type1
name2 type2
)
```
#### 变量默认值
- int, float——>0
- bool——>false
- string——>""
- 指针，函数，接口，切片，通道，映射：nil
### 常量
#### 特性
- 编译确定，执行不修改
#### 声明
```go
//标准声明
const name type=value

//省略类型
const name=value

//定义多个参数
const name1,name2=value1,value2

//变量块
const{
name1=value1
name2=value2
}
```
#### iota常量生成器
##### 定义
- 只能用于常量中的计数器
##### 声明
```go
const(
Sunday = iota // 0 
Monday // 1 
Tuesday // 2 
Wednesday // 3
)
```
- iota在每个const关键字出现时重置为0，且每个常量声明后加1
### error类型
#### 接口
- error是一个接口类型
	```go
	type error interface{
	Error() string
	}
	```
#### 语法
##### 创建和使用
```go
//创建
err:=errors.News("this is a test")//创建错误
if err!=nil{
fmt.Println(err)
}
//创建格式化错误
name:="文件"
err:=fmt.Error("%s不存在"，name)
if err!=nil{
fmt.Println(err)
}
//判断错误是否位特定错误
errors.Is(err,os.ErrNotExist)
//包装错误
fmt.Errorf("读取文件内容失败: %w", err)
//判断并获取错误链中的特定类型错误
errors.As(err,&pathError)
```
##### 自定义错误
![](assets/Pasted_image_20250707102834.png)
```go
// 自定义错误类型 
type MyError struct {
Code int Message string
} 
// 实现 error 接口 
func (e *MyError) Error() string { 
return fmt.Sprintf("错误码：%d，错误信息：%s", e.Code, e.Message) 
} 
// 使用自定义错误 
func doSomething() error { 
return &MyError{ 
Code: 404, 
Message: "资源未找到", 
} 
} 
func main() { 
if err := doSomething(); err != nil { 
fmt.Println(err) // 输出: 错误码：404，错误信息：资源未找到 
// 类型断言获取详细错误信息 
if myErr, ok := err.(*MyError); ok { 
fmt.Printf("错误码：%d\n", myErr.Code) 
} 
} 
}
```
##### 错误处理注意
- 总是检查错误
- 错误要包含足够的上下文
- 使用errors.Is()和errors.As()

## 函数
### 声明
```go
func name(parameters)type/*返回值类型*/{
return value
}
```
#### 调用
```go
functionname(parameters)
```
### 参数
#### 注意
- go中的参数是值传递，函数接收到的是参数的副本
- 需要修改原值传递指针（引用类型不需要传指针也是修改原本的）
#### 可变参数
```go
func 函数名(参数名，参数名 ...类型) 返回值类型 { 
// 参数名在函数内部是一个切片 
// 函数体 
}
```
- 可变参数必须为最后一个参数，且可将切片自动展开传递
### 返回值
- go中的函数可以返回多个值，不需要返回某个值时，可以用下划线忽略
## 匿名函数
### 语法
```go
add := func(a, b int) int { return a + b } // 调用匿名函数 
fmt.Println(add(3, 4)) // 输出: 7 
// 定义并立即调用匿名函数 
result := func(a, b int) int { return a * b }(3, 4) 
fmt.Println(result) // 输出: 12 
}
```
### 闭包
- 引入了外部变量的匿名函数
### 函数作为值
- 函数为一等公民，可以有以下操作：
	- 赋值给变量
	- 作为参数传递
	- 作为返回值
## 数组和切片
### 数组
```go
var arr1[5]int//声明长度为5的数组
arr2:=[3]int{1,2,3}//声明并初始化
arr3:=[...]int{1,2,3,4}//让编译器计算长度
arr4:=[5]int{1:10,3:50}//根据索引初始化，其中1:10也就是位置1的地方是10，没有给出索引的地方为0
```
### 切片
#### 语法
```go
var slice1 []int//声明空切片
slice2:=[]int{1,2,3}//声明并初始化
slice3:=make([]int,5)//使用make创建长度为5的切片
slice4:=make([]int,3,5)//使用make创建长度为3，容量为5的切片
```
- 特性
	- 长度固定
	- 值类型：传递会复制整个数组
	- 长度是类型的一部分
#### append：往切片添加元素
- [[Go#append]]

## 结构体
### 结构体和json
#### 定义
- 封装多个数据类型，用其来实现面向对象
#### 语法
```go
type person struct{
Name string
 Age int 
 City string
}//定义
point:=struct{
x,y int}{
x:10,
y:20
}//匿名结构体，临时使用的结构体
```
#### 标签
```go
type User struct { ID int `json:"id" validate:"required"` 
 Username string `json:"username" validate:"required,min=4,max=20"`
 Email string `json:"email" validate:"required,email"` 
 CreatedAt time.Time `json:"created_at,omitempty"` }//标签用于序列化和验证
```
#### 空结构体
- 没有任何字段的结构体，在编程中有很多用途
- 节省内存
```go
uniqueIDs[id1] = struct{}{} 
uniqueIDs[id2] = struct{}{} // 检查ID是否存在 
if _, exists := uniqueIDs["123"]; exists { fmt.Println("ID 123 exists in the set.")
//判断一个组中唯一标识符是否存在的场景
```
- 信号传递
```go
done<-struct{}{}//通知工作完成，仅作为信号标识，不需要携带任何数据
```
- 接口实现
```go
type Notifier interface { 
Notify() 
} // 使用空结构体实现Notifier接口，这样不需要存储任何数据就可以实现接口功能
type EmptyNotifier struct{} 
func (e EmptyNotifier) Notify() { 
fmt.Println("Notification sent.")
}
```
#### 初始化
```go
p:=person{
Name:"张三",
Age:18,
}
```
#### 打印结构体
```go
fmt.Printf("%+v\n",p1)//打印结构体内容
fmt.Printf("%#v\n",p1)//打印结构体类型和内容
```
```go

```
### 结构体与指针
#### 创建
```go
//1.new
p1:=new(person)
p1.Name="张三"//go中的指针和实例都是用点来访问
//2.取地址
p2:=&person{}
p2.Name="李四"
//创建时指定字段
p3 := &Person{ 
Name: "王五", 
Age: 25, 
City: "上海", 
}
```
#### 结构体指针传递
```go
p：=&person{Name:"旧名字"}//修改结构体的值，需要使用结构体的指针
```
#### 注意
- 1. 空指针
- 2.指针数组
- 3.结构体指针比较
```go
p1:=&Person{Name:"张三"}
p2:=&Person{Name:"张三"}
p1==p2//比较指针地址
*p1==*p2//比较值
```
- 4.使用时机
	需要修改结构体的值，结构体较大，实现接口
- 注意深拷贝和浅拷贝
```go
type Person struct { 
Name string Age 
int Friends []string // 切片是引用类型 
} // 浅拷贝 
p1 := Person{Name: "Alice", Age: 30, Friends: []string{"Bob"}} 
p2 := p1 // p2和p1共享Friends切片 
// 深拷贝 
p3 := Person{ 
Name: p1.Name, 
Age: p1.Age, 
Friends: make([]string, len(p1.Friends)), 
} 

copy(p3.Friends, p1.Friends)
```

### 构造函数
```go
type Person struct { 
name string 
age int 
} // 构造函数命名通常以New开头 
func NewPerson(name string, age int) *Person { 
return &Person{ 
name: name, 
age: age, 
} 
}
```
## 接口
### 定义
- 接口定义了一组方法的集合，但不包含具体实现，由具体的对象来实现规范的细节
- Go语言通过接口实现多态，接口定义了一组方法签名，任何类型只要实现了这些方法，就可以被认为实现了该接口
### 接口类型
```go
type Demo interface{
	~string//必须是string
	Demomethod() string
}
type Demo interface{
	*string//指针
	Demomethod() string
}
```
- 要实现这个接口，方法对应的类型必须为string，这里的~表示底层类型必须为string（如果是指针就不需要加~，因为指针的底层类型都一样）
## 方法
### 定义
- 为特定类型（通常是结构体）写函数
```go
// 为Person结构体定义一个方法 
func (p Person) Introduce() { 
fmt.Printf("大家好，我叫 %s，今年 %d 岁，住在 %s。\n", p.Name, p.Age, p.City) 
}//p为receiver（接收器）
```
### 指针接收者
- 修改接收者的值
- 接收者的结构体较大，使用指针可以避免值拷贝
- 保持一致性：如果有某个方法使用了指针接收者，那么其他的方法也都应该使用指针接收者
### 注意
- 1.go会自动处理指针和值的转换：在使用方法时，不管接收者时指针还是值都可以用点使用。但是函数的话就不存在这种转换（当然他也没有接收者）
- 2. 空指针也可以调用方法
```go
var p *Person 
fmt.Println(p.GetName()) 
```
- 3.
	- 类型T的方法集包含所有接收者为T的方法（但因为有语法糖，其实也可以用指针的）
	- 类型\*T的方法集包含所有接收者为T和\*T的方法
### 高级特性
#### 继承
```go
type Animal struct {
Name string 
} 

func (a Animal) Speak() string {
return fmt.Sprintf("我是%s", a.Name) 
} 

type Dog struct { 
Animal // 继承Animal的方法 
Breed string 
} // Dog可以重写继承的方法 

func (d Dog) Speak() string { 
return fmt.Sprintf("汪汪，%s", d.Animal.Speak()) 
}
```
#### 方法表达式和方法值
```go
type Rectangle struct { 
Width, Height float64 
}
func (r Rectangle) Area() float64 {
return r.Width * r.Height 
} 
func main() { 
r := Rectangle{Width: 10, Height: 5} // 方法值 
area := r.Area 
fmt.Println(area()) // 50 // 方法表达式 
areaFn := Rectangle.Area 
fmt.Println(areaFn(r)) // 50 
}
```
- 相当于把函数赋给一个值，你需要传入接收者（需要为第一个参数）
## JSON处理
### JSON基本概念
#### 定义
- 轻量级的数据交换格式，易于阅读和编写，同时也易于机器解析和生成，其由键值对组成，其中键是字符串，值可以是多种类型：
	- 字符串（String）
	- 数字（Number）
	- 布尔值（Boolean）
	- 数组（Array）
	- 对象（Object）
	- null
#### 实例
```json
{ 
"name": "John Doe", 
"age": 30, 
"isStudent": false, 
"hobbies": ["reading", "writing", "coding"], 
"address": { 
	"street": "123 Main St", 
	"city": "Anytown", 
	"state": "CA", 
	"zip": "12345" 
	} 
}
```
### 处理
#### 包
- encoding/json包
#### 结构体转换JSON格式
- 主要函数json.Marshal（结构体转换为json）、json.Unmarshal（json转换为结构体）
```go
jsonData, err := json.Marshal(person)
//jsonData转换后的json，person结构体

err := json.Unmarshal([]byte(jsonData), &person)
//person解析json后绑定的结构体，err返回错误

// JSON数组数据 
jsonData := `[{"name":"John Doe","age":30,"hobbies":["reading","writing","coding"]},{"name":"Jane Doe","age":25,"hobbies":["drawing","painting"]}]` 
// 将JSON格式的字节切片转换为Person结构体切片 
var people []Person err := json.Unmarshal([]byte(jsonData), &people)

jsonData, err := json.MarshalIndent(person, "", " ")
//格式化输出，参数1是转换的结构体，参数2是前缀，参数3是缩进
```
### 高级特性
#### 自定义JSON序列化
- 实现json.Marshaler的接口来实现
```go
type Person struct { 
Name string 
Age int 
City string 
} 
func (p Person) MarshalJSON() ([]byte, error) { // 自定义格式：将名称转为大写，年龄增加10岁，添加问候语 
return json.Marshal(map[string]interface{}{ 
"NAME": strings.ToUpper(p.Name), 
"AGE_PLUS10": p.Age + 10, 
"GREETING": fmt.Sprintf("Hello from %s", p.City), 
}) 
}
```
#### JSON的字段控制
- 通过打标签来实现控制
```go
type User struct { 
ID int `json:"id"` 
Username string `json:"username"` 
Password string `json:"-"` // 永远不会被序列化，就是转换json时被忽略
Email string `json:"email,omitempty"` // 为空时省略 
CreatedAt time.Time `json:"created_at,string"` // 序列化为字符串 
UpdatedAt time.Time `json:"updated_at,omitempty"` // 为空时省略 
Address *string `json:"address,omitempty"` // 指针类型，为nil时省略 
}
```
#### 动态解析和延迟解析
#### 处理文件
- decoder，encoder
```go
// 使用json.Decoder处理大型JSON文件 
file, _ := os.Open("large.json") 
defer file.Close() 
decoder := json.NewDecoder(file) 
for decoder.More() { //more保证循环解析，直到没有json数据
var user User 
if err := decoder.Decode(&user); err != nil { log.Fatal(err) 
} // 处理user... } // 使用json.Encoder流式写入 
encoder := json.NewEncoder(os.Stdout) 
encoder.SetIndent("", " ") 
encoder.Encode(data)
```
## 文件操作错误类型
```go
//文件不存在
os.IsNotExist(err)
//权限不足
os.IsPermission(err)
//文件已存在
os.IsExist(err)
//路径错误
_, err := os.Open("/不存在的目录/test.txt") 
if err != nil { 
fmt.Println("路径错误:", err) 
}
```
## 异常处理机制（defer，panic，recover）
### defer关键字
- [[Go#defer]]
### panic，recover关键字
-  [[Go#Panic]]，[[Go#Recover]]
## 并发编程
### Goroutine
#### 并发和并行
##### 并发
- CPU执行一会任务A，执行一会任务B，在整个时间上，CPU执行任务还是顺序执行，只是切换速度太快，导致体会不到。
##### 并行
- 如果有多个CPU，多个任务可以在不同的CPU下执行，多个任务可以在同一时间运行
#### 基本知识
##### 定义
- GO语言中的最基本的并发执行单元，相比传统线程更轻量，可以创建成千上万的Goroutine
- main也是goroutine，main执行结束，程序就结束了
##### 特点
- 轻量级（2KB）
- go关键字使用，且不用手动管理线程池
- 自动调度，内置垃圾回收机制
#### 闭包陷阱
- goroutine捕获的是引用，而不是值，所以在循环中，有可能i已经变化但你才使用，需要使用一个i=i就可以解决了

## 通道与阻塞
### Channel
#### 定义
- 实现不同goroutine之间的通信
- 不通过共享内存来通信，而通过通信来共享内存
#### 语法
```go
var ch chan int//声明类型为int的通道
ch:=make(chan int,3)//初始化缓冲为3的通道
ch<-10//往通道里放数据
<-ch//往通道里拿数据
close(ch)//关闭通道
```
#### 类型
- 双向Channel：最常见的类，允许在channel上进行数据发送和接收
- 单项：限制了数据流动方向的通道，只能接或者发数据，增强代码可读性
	- `ch chan<-int`，`ch <-chan int`
### 两种通道概念
#### 无缓冲
- 又称阻塞的通道
- 必须有接收才能发送，如果没有接收的话，就会阻塞，使用该通道会导致发送和接收同步化，因此，无缓冲也称同步通道。
#### 有缓存
- 有缓冲区
- 当缓存区满了之后，发送会被阻塞，知道接受放拿了后，缓冲区还有空间
### 两种阻塞
- 发送阻塞
	- 就通道中没有空间能放下数据，发送就会阻塞，在代码上表现为一直卡在那个地方
- 接收阻塞
	- 当通道中没有数据能够区的话，接收操作就会阻塞，在代码上表现为一直卡在那个地方
### 关闭通道
#### 通道关闭基本概念
- 发送方发送完毕，可以关闭通道
- 接收方接收完毕，可以关闭通道
- 关闭后，不能继续发送数据，可以继续接收数据（读通道中剩余的数据）
- 关闭后，继续接收操作不会阻塞，而是返回0值
```go
val1, ok1 := <-ch // 第一次接收
//ok1如果是false那么就是通道已经关闭
```
#### 使用range遍历Channel
```go
for num := range ch { f
mt.Printf("接收到数据: %d\n", num) 
}
//通道关闭会自行退出for循环
```
#### 必须关闭Channel的情况
- 生产者完成生产任务时
- 防止goroutine泄露
	- 如果channel没有关闭，接收方会一直等待，导致goroutine无法退出
	- 任务分发系统中，当所有任务完成后关闭channel
- 需要通知多个接收者
	- 关闭channel可以向所有接收者广播“结束”信号
	- 事件系统通知，事件处理完成时关闭channe
- range遍历channel时
	- 数据处理流水线中，当数据处理完成时关闭channel
	- 重复关闭channel会导致panic，要确保channel只能被关闭一次
#### 注意
- 必须关闭channel
	- 只有关闭，range循环才会结束
	- 会导致goroutine泄露
- 发送的一方负责关闭
- 处理错误（select可以实现控制）
### 无缓冲和有缓冲区别
|     | 无缓冲                                    | 有缓冲                                       |
| :-- | :------------------------------------- | :---------------------------------------- |
|     | 无缓冲                                    | 有缓冲                                       |
| 优势  | 通信双方严格同步，防止数据丢失或者重复处理，实现精确的goroutine协调 | 提高系统吞吐量，缓解生产者和消费速度不匹配的为题，减少goroutine的阻塞时间 |
| 使用  | 精确控制                                   | 提高效率                                      |
- 不确定时，先使用无缓冲
- 提高性能时，考虑有缓冲

### 多路复用
- [[Go#select]]
- 多路复用使用select关键字，可以同时等待多个通道，等到了谁就执行谁，如果一个没等到那就执行default（注意select是一条语句，像switch一样，指挥执行一次）
## 并发控制
### goroutine时间控制
#### sync.WaitGroup工具
- [[Go#sync.WaitGroup]]
### 互斥锁和读写锁
```go
package main

import (
    "fmt"
    "sync"
)

func main() {
  var count int
  var wg sync.WaitGroup

  for i := 0; i < 1000; i++ {
    wg.Add(1)
    go func() {
      defer wg.Done()
      count++
    }()
  }
  wg.Wait()
  fmt.Println(count)
}
```
- 运行这个程序结果并不是1，有可能是1~1000的任何数，因为count++并非原子操作，而是由：
	- 读取count的值
	- 将count的值+1
	- 将count写回内存
- 多个goroutine同时执行，可能先执行一个+1，然后后面的goroutine读到count是1，将其+1....，再写回内存
- 锁用于保护共享资源，当一个goroutine获得了锁，其他goroutine必须等到锁释放才能访问被保护的资源
### sync.Mutex和 sync.RMutex
- [[Go#sync.Mutex]], [[Go#sync.RWMutex]]
- 注意：
	- 不要重复加锁，确保正确释放，推荐使用defer
	- 避免长时间持有锁
	- 写锁的优先级高于读锁，写锁会阻塞读和写锁，读锁只会阻塞写锁
### 原子操作
#### 定义
- 不可中断的操作，要么完全执行，要么完全不执行
#### 使用原因
- 原子操作在用户态即可完成，而加锁操作因为涉及到内核态的上下文切换会比较耗时，代价比较高，因此，使用原子操作来保证并发性能比加锁要好
#### atomic包
- [[Go#atomic]]
- 只需要对基本类型进行简单操作，优先使用原子操作而不是互斥锁
- 需要保护复杂的数据或者多个操作的时候使用互斥锁
### sync.Once：执行一次
- [[Go#sync.Once]]
- 特点
	- 只执行一次
	- 线程安全的
	- 延迟初始化：直到第一次调用Do方法时才会执行初始化
	- 不可重置：一旦执行，就无法重置为未执行的状态
### sync.Map：安全的Map
- [[Go#sync.Map]]
- 特点：
	- 并发安全的Map，相比go内置的Map
	- 无需初始化，不需要make，声明就可以使用
	- 底层结构较复杂，因此在写多读少的场景下性能较差，但在读多写少的场景下高性能
### Context包
- 用途：
	- 取消
	- 设置超时
	- 传递信息
- 层级机制：
	- 子上下文会由于父上下文的取消而取消
```go
// 父上下文 10 秒超时
parent, _ := context.WithTimeout(context.Background(), 10*time.Second)

// 子上下文 5 秒超时（实际截止时间为 5 秒后）
child, _ := context.WithTimeout(parent, 5*time.Second)

// 子上下文 20 秒超时（实际截止时间仍为 10 秒后，受父上下文限制）
grandchild, _ := context.WithTimeout(parent, 20*time.Second)
```
- 最佳实践
	- 超时控制
	- 取消传播
	- 值传递：context的值应该不变
	- 错误处理
### 泛型
```go
//普通
func 函数名[T 类型约束](参数列表) 返回值 {
    // 函数体（可使用类型参数 T）
}
//带约束的泛型函数
type Comparable interface {
    comparable
}

// 查找元素在切片中的索引（仅支持可比较类型）
func Index[T Comparable](s []T, v T) int {}

//chat-min
// 1. Main 是一个空接口（标记接口）
type Main interface{}

// 2. InstanceOf[T] 接口要求实现 implements(T) 方法
type InstanceOf[T any] interface {
    implements(T)  // 小写，包私有方法
}

// 3. Implements[T] 结构体实现了 implements 方法
type Implements[T any] struct {}

func (Implements[T]) implements(T) {}  // ← 实现了 InstanceOf[T] 接口

// 4. PointerToMain 组合了两个约束
type PointerToMain[T any] interface {
    *T                // 必须是 *T 指针类型
    InstanceOf[Main]  // 必须实现 InstanceOf[Main] 接口
}
```
# 语法
## defer
- 延迟调用：defer会在函数返回前，panic发生后执行
- 应用：
	- 常用于资源清理，确保资源被正确释放
	- 解锁互斥锁
- 注意：
	- 多个defer语句将按照后进先出的顺序执行
	- defer 的参数在 defer 语句所在位置时求值，而不是在实际执行时求值
```go
package main 
import "fmt" 
func wrong() { 
for i := 0; i < 3; i++ { 
defer fmt.Println(i) // 不推荐在循环中直接使用defer ，因为会等到其他语句执行完才会
//执行，意思就是只会打印2的值3次
} 
} 
func right() { 
for i := 0; i < 3; i++ { 
i := i // 创建新的变量 
defer func() { 
fmt.Println(i) //通过创建新的变量，让其可以引用到func()内部，这样就算语句相同执行起来得到的i也是不同的
}() 
} 
}
```
## Panic
- 用于触发一个运行时的错误，能立刻停止当前函数的执行，并开始回溯调用栈，在go中，panic主要用于处理真正的异常情况，而不是普通的错误
### 定义
```go
func f() { 
panic("发生了一个panic") 
}
```
### 使用场景
#### 初始化失败
- 初始化失败导致系统无法启动，使用panic来立即停止程序
#### 不可恢复的错误
- 服务器启动错误
#### 区分错误和异常
- 错误是：比如说数据不存在之类的
- 异常是：比如指针为空之类的
## Recover
### 定义
- recover函数用于捕获和处理panic，从而阻止panic继续传播，使程序可以继续正常执行，只能在defer函数中使用
```go
package main 
import "fmt" f
unc divide(a, b int) int { 
if b == 0 { 
panic("除数不能为零") 
} 
return a / b 
} 
func main() { 
defer func() { 
if err := recover(); err != nil { 
fmt.Println("发生异常:", err) 
} 
}() 
result := divide(10, 0)
fmt.Println("结果:", result) 
result = divide(10, 2) 
fmt.Println("结果:", result) 
}
```
- recover可以捕获并处理异常，但并不能让函数从发生panic的地方继续执行：
	- 当前函数立即停止正常执行
	- defer函数被执行
	- defer函数中使用recover可以捕获panic信息，意思就是第二个函数不会执行
## if-else
```go
if [condition expression]{
}else{
}
//初始化语句
if [initialization statement];[condition expression]{//适合只在条件变量中使用的变量
}
```
- 条件表达式不需要括号
- 大括号必须
- else if和else可选
## for
```go
for 初始化语句; 条件表达式; 后续操作 { 
// 循环体
 }
for 条件表达式 { 
 // 循环体
}
for { 
// 无限循环，需要内部有 break 等方式退出 
}
for _,_:=range 容器{
//遍历数组切片等集合
}
```
## switch
```go
switch 表达式 { 
case 值1: 
// 代码
fallthrough//如果要执行下一个case可以使用该关键字 
case 值2, 值3: // 多个值匹配 
// 代码 
default: // 默认情况的代码 
}
```
- 自动break
- case可以为表达式和多个值
- case可以没有表达式，直接在case中使用条件判断
- fallthrough关键字，匹配到case后，后续的一个（只有一个会执行）case都会执行
## break，continue
- 与c++中一致
## append 
```go
//append是返回一个新切片
slice=append(slice,3)//添加单个元素
slice=append(slice,1,2,3)//添加多个元素
slice=append(slice[:index],append([]int{3,4},slice[index:]...)...)//往index处插入元素,注意slice[:,index]的元素包括下标{0，1，...，index-1}处的元素
slice=append(slice[:index],slice[index+1:])//前一个切片index处的元素不包括，后一个也是，所以直接删除了
```
- 扩容，容量，长度之类的性质参考vector
- 切片的底层
	```go
	type slice struct {
	 array unsafe.Pointer // 指向底层数组的指针 
	 len int // 切片的长度 
	 cap int // 切片的容量 
	}
	len(slice)//查看切片长度
	cap(slice)//查看切片容量
	```
	- unsafe.Pointer是一个可以指向任何类型的指针，该指针会指向底层数组
	- 使用append添加元素时，如果容量不足：
		1. 分配一个新数组
		2. 将原数组的内容复制到新数组
		3. 创建新的切片结构体，指向新数组
		4. 返回新切片
## sort
```go
sort.Ints(numslice)//对整数切片排序
sort.Strings(stringslice)//对字符串进行排序
```
### 自定义类型切片排序
- 需要实现sort.Interface接口
```
type Interface Interface{
Len()int
Less(i,j int)bool
Swap(i,j int)
}
```
- 示例
```go
type Person struct{
Name string
Age int
}
type ByAge []Person
func (a ByAge)Len()int{return len(a)}
func (a ByAge)Less(i, j int)bool{return a[i].Age<a[j].Age}
func (a ByAge)Swap(i, j int){return a[i],a[j]=a[j],a[i]}

//使用
people=[]Person={...}
sort.Sort(ByAge(people))
```
### sort.Slice
- 可快速的完成上述对接口的处理
```go
sort.Slice(floats, func(i, j int) bool { 
return floats[i] < floats[j] 
})//对浮点数进行排序
```
## Map
### 声明
```go
var name map[string]int//声明key为string，value为int的map
```
### 初始化
```go
//使用make初始化
name=make(map[string]int)
//声明的同时初始化 
var scores = map[string]int{ 
"张三": 80, 
"李四": 90, 
"王五": 85, 
} 
//短变量声明 
scores := map[string]int{ 
"张三": 80, 
"李四": 90, 
"王五": 85, 
}
```
### 判断存在
```go
score,exists:=scores["张三"]
if exists{//判断存不存在

}
```
### 删除文件
```go
delete(scores,"张三")//使用内置的delete函数
//注：键不存在不会报错，不会有任何效果
```
### 遍历
```go
for key,value:=range scores{//key是键，value是值
}
//注意：遍历顺序是不确定的，每次遍历顺序可能不同
```
### Map常见问题
#### 1. 并发安全 
- go的map不是并发安全，因此多个协程同时对一个map进行写操作，会导致数据竞争
- 解决方案：
	- 互斥锁
	- sync.Map(GO,1.9引入，并发安全
#### 2. map容量
- map是动态容量会自动增长
#### 3. 不能对map取地址
- 原因：增长时会重新分配内存，会让之前的地址无效
## select
- 用于处理多路复用
 -  ![](assets/Pasted_image_20250714102448.png)
```go
select {
case <-ch1:
    // 当 ch1 有数据可读时执行
case ch2 <- data:
    // 当 ch2 可写入数据时执行
case <-time.After(time.Second):
    // 当超时发生时执行（可选）
default:
    // 当 `select` 语句包含 `default` 分支时，无论通道是否就绪，`select` 都会立即执行
}
```

## sync.WaitGroup
- 用于等待一组goroutine执行完毕的工具（有点像条件变量，设置1次就+1，触发一次就-1，到0说明你开的线程搞完了）
	- `Add(int)`：增加计数器
	- `Done()`：减少计算器
	- `Wait()`：等待计数器为0，如果不为0,wait会阻塞
- 异常注：
	- 忘记调用ADD
	- 调用ADD的时间不对，如：goroutine启动后才调用add
	- 重复调用Done
	- Wait使用不正确
## sync.Mutex
- 互斥锁
- `Lock()`，`ULock()`
## sync.RWMutex
- 读写锁：允许多个读操作同时进行，但写操作互斥。在读多写少的场景下的性能更好
- `RLock()`，`RUnlock()` 读锁和 `Lock()`，`Unlock()` 写锁
## 指针
### 创建
```go
//已有的变量取地址
age:=25
agePtr:=&age
//new函数
scorePtr：=new(int)
*scorePtr=100
//声明后赋值
var namePtr *string
name:="ABC"
namePtr=&name
```
### make/new
#### 使用类型
- make：slice、map、channel
- new：可以为任何类型分配内存空间，返回指向该类型的指针
#### 返回值
- make：返回类型本身
- new：返回指向已分配内存的指针
## atomic
```go
atomic.AddInt64(&count, 1) // 原子地将count加1
// 原子地存储值
atomic.StoreInt64(&value, 100)
// 原子地加载值
v := atomic.LoadInt64(&value)
```
## sync.Once
- 在并发编程中，有些操作只会执行一次，如：
	- 初始化配置
	- 建立数据库链接
	- 加载资源文件
	- 创建单例对象
- sync.Once 可以保证多个goroutine并发的情况下，某些操作只会执行一次
```go
nce.Do(func() {//只有这一个方法，通过接收一个无参数的函数作为参数，并且确保该函数只会执行一次
    })
```
## sync.Map
```go
Store(key,value interface{})
//存储键值对，如果key存在，则更新value
Load(key interface{})(value interface{},ok bool)
//获取key对应的value，如果key不存在会返回nil和false
Delete(key interface{})
//删除指定的key及其对应的value，如果key不存在，不会报错
LoadOrStore(key,value interface{})(actual interface{},loaded bool)
//如果key存在，返回已存在的value和true；不存在则存储并返回value和false
LoadOrDelete(key interface{})(value interface{},loaded bool)
//如果获取key对应的value并删除该键值对，如果存在返回value和true，如果不存在，返回nil和false
Range(f func(key,value interface{})bool)
//遍历所有键值对，对每个键值对调用函数f，返回false就停止遍历，返回true就一直遍历
CompareAndSwap(key,old,new interface{})bool
//比较和交换操作，如果key的value等于old则用new替换并返回true，否则返回false
Swap(key,value interface{})(previous interface{},loaded bool)
//存储value并返回key之前的值，如果key存在，返回之前的value和true，不存在就返回nil和false
```
## Context
### context
[[Go#Context包]]
### 创建无冲突的带值上下文
```go
var contextKey string

var multiAppkey=contextKey("woa.multiApp")

context.WithValue(ctx,multAppkey,app)
```
## reflect
### 方法
#### .TypeOf(fn)
- 返回一个reflect.Type类型的对象，包含了该对象的静态类型信息
#### .Kind()
- 如果输入的fn是函数会返回reflect.Func，表示fn是函数类型
#### .NumIn()
- 会返回函数的参数数目
#### .NumOut()
- 会返回函数的返回值的数目
#### t.In(0).Kind,t.Out(0).Kind ...
- 查看第一个参数的类型，返回值的类型
#### .ELem()
- 获取“指针、切片、数值、通道”等复合类型的底层元素类型
#### .Name()
- 返回名称的字符串
### 判断context
```go
t.In(0)!=reflect.TypeOf((*context.Context)(nil)).Elem()
```
- 这里的context.Context是一个接口类型，使用指针间接法获取其类型
- 首先创建了一个\*context.Context的空指针，然后通过.Elem()，就能得到底层的接口类型
# Go语言包管理
## go get
- 安装包，在项目中使用
## 模块Module
- 相关Go包的集合，是Go语言中基本的依赖管理单位
## 初始化模块
- go mod init
```go
module user-manage

go 1.23.2

require (
github.com/google/uuid v1.6.0
github.com/mattn/go-sqlite3 v1.14.24

# 其它git项目(例如内网gitlab)
gitlab.com/your/project v1.0.0

# 本地项目，不能被外部项目依赖(除非使用replace)
/path/to/your/project

)
```
- user-name模块路径
- github.com/google/uuid v1.6.0 依赖项
## go get -u
- 升级所有依赖
- go get -u 依赖路径
	- 升级指定依赖
## go mod tidy
- 删除未使用的依赖，并更新go.mod文件
## go list -m -json all 
- 查看依赖的详细信息
## replace指令
```go
module example.com/myproject


replace example.com/oldmodule v1.0.0 => ../oldmodule//将远程仓库中的模块替换为本地路径的oldmodule
```
## exclude指令
```go
module example.com/myproject

exclude example.com/oldmodule v1.2.3//排除某个版本的依赖
```

## 包的初始化
- init：每个包在首次被导入时都会初始化，Go语言提供了特殊的init函数来处理包级别的初始化工作
	- 每个包可以有多个init函数，
	- 无法显示调用，
	- init没有参数和返回值，
	- 初始化顺序：全局变量初始化->init函数
- 导入包的时候自动初始化
# Go语言项目目录结构
```js
project-root/
├── cmd/                    # 主要的应用程序入口
│   ├── myapp/             # 应用程序1
│   │   └── main.go
│   └── tools/             # 工具类应用
│       └── main.go
├── internal/              # 私有应用程序代码
│   ├── auth/             # 认证包
│   └── db/               # 数据库包
├── pkg/                   # 可以被外部应用程序使用的库代码
│   ├── models/           # 数据模型
│   └── utils/            # 工具函数
├── api/                   # API 协议定义、OpenAPI/Swagger 等
├── configs/               # 配置文件模板或默认配置
├── docs/                  # 设计和用户文档
├── examples/              # 应用程序或公共包的示例
├── scripts/              # 构建、安装、分析等脚本
├── test/                 # 额外的外部测试应用程序和测试数据
├── go.mod                # 依赖管理
└── go.sum                # 依赖版本锁定
```
## cmd目录
- 存放项目的主要应用程序
- 每个应用程序对应一个子目录
- 目录名与可执行文件的名字相匹配
## internal 目录
- 存放不希望被外部导入的代码
- Go 编译器会强制禁止导入 internal 目录之外的包
- 适合放置私有的业务逻辑代码
## pkg 目录
- 存放可以被外部应用程序使用的库代码
- 其他项目可以安全地使用这些包
- 需要认真考虑 API 的向后兼容性
# 问题
## go中的值传递与引用类型
- go中的参数传递都是值传递，不过这个参数有可能是值有可能是指针，因此你可以修改原数据
- 值类型：
	- int，float，bool，string
- 引用类型
	- slice，map，channel，interface
## make和new
### make
- 专门用于初始化以下 3 种内建的引用类型**（slice、map、channel），并返回已初始化的（非零值）对象：
    - 切片（slice）
    - 映射（map）
    - 通道（channel）
### new
- 用于分配内存，返回指向该类型的零值的指针（`*T`）。
- 适用于任何类型（包括基本类型、结构体、自定义类型等）。