# 网络
## HTTP
### HTTP协议
#### 概念
- HTTP是一种用于网络传输超文本到本地浏览器的传输协议，是互联网上应用最为广泛的协议之一，定义了客户端与服务器之间请求和响应的格式
- ![](assets/Pasted_image_20250716224415.png)
#### 主要特点
- 简单性：协议格式简单，易于实现和理解
- 无状态性：每个请求都是独立的，服务器不会保存光宇客户端请求的任何信息
- 可扩展性：通过定义新的HTTP方法和头部，可以不断扩展协议的功能
- 应用层协议：HTTP运行在TCP/IP协议栈的应用层，使用明文传输数据，因此易于调试
#### 请求方法method
- GET：请求获取资源
- POST：提交数据到服务器，常用于表单提交
- PUT：更新服务器上的资源
- DELETE：删除服务器上的资源
- HEAD：请求获取资源的元数据
- OPTIONS：查询服务器支持的HTTP方法
### HTTP消息格式
#### http url的组成
- http://www.example.com:80/index.html?name=gopher#section1
	- 协议：http
	- 域名： www.example.com
	- 端口：80
	- 路径：/index.html，会发送到服务器，是用来访问服务器资源的
	- 查询参数：name=gopher，会发送到服务端，服务器会解析，并根据参数值进行相应的处理
	- 描点： #section1 ,锚点不会发送到服务端，他用于标记页面特定位置，会留在客户端
#### 请求消息
- 客户端发送给服务器的HTTP信息，包含以下部分
	- 请求行：包含HTTP方法、请求的资源路径和HTTP版本。例如：`GET/index.html HTTP/1.1`
	- 请求头部：请求的附加信息，如Host、User-Agent、Accept等字段
		- Host：请求的服务器地址，如 `www.example.com`
		- User-Agent：发起请求的浏览器或者客户端信息
		- Accept：客户端能够接收的媒体类型
		- Content-Length：请求体的长度
		- Content-Type：请求体的数据类型
	- 空行：请求头部和请求体之间的分隔符，通常是一个回车符和一个换行符
	- 请求体：可选部分（GET请求没有请求体），包含发送给服务器的数据，如表单提交的数据。body在传到对应端是二进制数据，服务端需要根据content-type进行解析。
- 例，发送消息
```shell
POST /api/user HTTP/1.1
Host: www.example.com
User-Agent: Mozilla/5.0
Content-Type: application/json

{
  "name": "张三",
  "age": 18
}
```
- 使用curl发送http请求
```shell
### -X 指定请求方法
curl -X GET http://www.baidu.com

### -d 指定请求体
curl -X POST http://www.baidu.com -d "name=gopher"

### -I 只显示响应头
curl -I http://www.baidu.com

### -v 显示详细信息
curl -v http://www.baidu.com

### -H 指定请求头
curl -H "Content-Type: application/json" http://www.baidu.com -d '{"name": "gopher"}'
```
#### 响应消息
- 服务器返回给客户端的HTTP消息，他由状态行，响应头部，空行和响应体四个部分组成
	- 状态行：包含HTTP版本、状态码和状态信息。例如：`HTTP/1.1 200 OK`
	- 响应头部：包含响应的附加信息，如Content-Type、Content-Length、Set-Cookie
		- Content-Type：响应体的媒体类型，如text/html
		- Content-Length：响应体的长度
		- Set-Cookie：设置客户端的Cookie
	- 空行：响应头部和响应体之间的分隔符
	- 响应体：服务器返回的数据，如HTML页面、图片、JSON数据
### 状态码
- HTTP状态码用于表示服务器对请求的处理结果：
	- 1xx：信息性状态码，表示请求已接收，继续处理
	- 2xx：成功状态码，表示请求已成功处理
	- 3xx：重定向状态码，表示需要进一步操作以完成请求，301（永久重定向），302（临时重定向）
	- 4xx：客户端错误状态码，表示请求包含错误
	- 5xx：服务器错误状态码，表示服务器处理请求出错
### HTTP缓存
- HTTP缓存通过减少服务器请求次数来加快页面加载速度，基于HTTP协议的头部信息来控制数据的存储和验证，分为强制缓存和协商缓存
#### 强制缓存
- Expires：HTTP/1.0使用，设置资源的过期时间，如果时间未到，直接使用缓存，不予服务器通信
	- 浏览器第一次请求资源，服务器在响应头中添加缓存规则（告诉浏览器资源可以存多久）
	- 浏览器将资源和缓存规则一起保存在本地
	- 当浏览器再次请求相同资源，先检查本地缓存，如果没过期就使用本地资源，不发送请求到服务器，如果过期在进行发送
	- 响应头字段：

|               | 作用                           | 示例                                                 |
| :------------ | :--------------------------- | :------------------------------------------------- |
| Expires       | 用绝对时间指定缓存过期时间                | Expires：Wed，26 Jul 2025 12:00:00 GMT（2025年7月26日过期） |
| Cache-Control | 用相对时间（秒）指定缓存有效期，优先级高于Expires | Cache-Control：max-age=86400（缓存24小时，86400秒）         |
#### 协商缓存
- 允许浏览器和服务器”商量“一下资源是否发生了变化，没变化就使用本地缓存
	- 浏览器发起请求，携带上次响应中的某些特殊头部信息
	- 服务器根据这些信息判断资源是否有变化
	- 如果资源没有变化，返回 304 状态码，不返回资源内容
	- 如果资源有变化，返回 200 状态码和完整的资源内容
	- 响应头字段：
		- `Last-Modified/If-Modified-Since ` 这对头部基于资源的最后修改时间进行协商 
		- `ETag/If-None-Match` 这对头部基于资源内容的唯一标识符进行协商，优先使用更加精准

|                   | 作用                                | 示例                                                        |
| :---------------- | :-------------------------------- | :-------------------------------------------------------- |
| Last-Modifed      | 服务器在响应中添加，表示资源的最后修改时间             | Last-Modified: Wed, 21 Oct 2023 07:28:00 GMT              |
| If-Modified-Since | 客户端在后续请求中携带，值为上次收到的Last-Modified值 | If-Modified-Since: Wed, 21 Oct 2023 07:28:00 GMT          |
| ETag              | 服务器在响应中添加，是资源内容的唯一标识（通常是内容的哈希值）   | ETag: "33a64df551425fcc55e4d42a148795d9f25f89d4"          |
| If-None-Match     | 客户端在后续请求中携带，值为上次收到的 ETag 值        | If-None-Match: "33a64df551425fcc55e4d42a148795d9f25f89d4" |
#### 304
- 服务器收到有条件请求头的请求，资源没有发生变化时，会返回304 Not Modified状态码
## Cookie和Session
### Cookie
#### Cookie
- Cookie是服务器发送到用户浏览器并保存在本地的一小块数据，会在浏览器下次向同一服务器再发起请求时被携带并发送到服务器上
- Cookie的特点
	- 客户端储存
	- 大小通常不超过4kB
	- 每个域名下的Cookie数量通常有限制为20~50个
	- 可以设置过期时间，也可以是会话期的Cookie（关闭浏览器失效）
	- 只能被特定域名的页面访问
- 属性：
	- name/value：Cookie的名称和值
	- domain：指定Cookie对于哪个域是有效的
	- path：指定Cookie在哪个路径下有效
	- expires/max-age：设置Cookie的过期时间
	- secure：只在HTTPS连接中传输Cookie
	- httpOnly：防止JavaScript访问Cookie，只能通过HTTP请求携带
	- sameSite：控制Cookie在跨站请求时是否被发送
- 例
- 服务端设置Cookie
```http
HTTP/1.1 200 OK
Content-Type: text/html
Set-Cookie: username=张三; expires=Wed, 21 Oct 2023 07:28:00 GMT; path=/; domain=example.com
Set-Cookie: sessionId=abc123; HttpOnly; Secure
```
- 浏览器发送请求，自动携带Cookie
```http
GET /index.html HTTP/1.1
Host: www.example.com
Cookie: username=张三; sessionId=abc123
```
#### Cookie的应用
- 用户认证
- 个性化设置
- 追踪与分析
- 广告定向投放
### Session
#### Session
- 是在服务端保持的一个状态，用来跟踪用户状态的机制，可以理解为服务端的”会话“
#### Session的工作原理
- 用户首次访问服务器的时候，服务器创建一个Session并生成一个唯一的SessionID
- 服务器将SessionID通过Cookie发送给浏览器
- 浏览器后续的请求会携带这个SessionID
- 服务器通过SessionID识别用户并检索对于的Session数据（一般id放在浏览器的Cookie里）
#### 特点
- 服务端储存
- 有效期
- 依赖Cookie中的SessionID来识别
## 长连接
- 只用连接一次，后续不需要链接
# Go语言http编程
## 服务器创建

```go
package main

import (
    "fmt"
    "net/http"
)

func main() {
    // 处理/hello路径的请求
    http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "你好，Gopher！")
    })

    // 启动服务器在8080端口
    fmt.Println("服务器启动在 :8080...")
    http.ListenAndServe(":8080", nil)
}
```
## 客户端编程
### get请求
```go
package main

import (
    "fmt"
    "io/ioutil"
    "net/http"
)

func main() {
    // 发送GET请求
    resp, err := http.Get("http://example.com")
    if err != nil {
        fmt.Println("请求失败:", err)
        return
    }
    defer resp.Body.Close()

    // 读取响应内容
    body, err := ioutil.ReadAll(resp.Body)
    if err != nil {
        fmt.Println("读取响应失败:", err)
        return
    }

    fmt.Printf("状态码: %d\n", resp.StatusCode)
    fmt.Printf("响应内容: %s\n", body)
}
```
### post请求
```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
)

func main() {
    // 准备要发送的数据
    data := map[string]string{
        "name": "小明",
        "age":  "18",
    }

    jsonData, err := json.Marshal(data)
    if err != nil {
        fmt.Println("JSON编码失败:", err)
        return
    }

    // 发送POST请求
    resp, err := http.Post("http://example.com/api",
        "application/json",
        bytes.NewBuffer(jsonData))
    if err != nil {
        fmt.Println("请求失败:", err)
        return
    }
    defer resp.Body.Close()

    fmt.Printf("状态码: %d\n", resp.StatusCode)
}
```

# gin框架
## 特点
- 高性能
- 轻量级
- 中间件支持
- 优雅的API
- JSON验证
- 路由分组
- 错误管理
- 内置渲染
## 示例
### 创建
```go
package main

import "github.com/gin-gonic/gin"

func main() {
    // 创建默认的路由引擎
    r := gin.Default()
    
    // 定义一个GET请求处理
    r.GET("/", func(c *gin.Context) {
        c.String(200, "Hello, Gin!")
    })
    
    // 启动服务器
    r.Run(":8080") // 监听并在0.0.0.0:8080上启动服务
}
```
### 路由
```go
// GET方法
r.GET("/hello", func(c *gin.Context) {
    c.String(200, "Hello GET")
})

// POST方法
r.POST("/submit", func(c *gin.Context) {
    c.String(200, "Hello POST")
})

// PUT方法
r.PUT("/update", func(c *gin.Context) {
    c.String(200, "Hello PUT")
})

// DELETE方法
r.DELETE("/remove", func(c *gin.Context) {
    c.String(200, "Hello DELETE")
})

// 匹配所有HTTP方法
r.Any("/anything", func(c *gin.Context) {
    c.String(200, "Hello Any Method")
})
```
#### 路径参数
```go
// 获取路径参数
r.GET("/user/:name", func(c *gin.Context) {
    name := c.Param("name")
    c.String(200, "Hello %s", name)
})

// 使用*通配符
r.GET("/file/*filepath", func(c *gin.Context) {
    filepath := c.Param("filepath")
    c.String(200, "File path: %s", filepath)
})
```
#### 查询参数
```go
// 获取查询参数
r.GET("/search", func(c *gin.Context) {
    query := c.Query("q")              // 获取参数，没有则返回空字符串
    page := c.DefaultQuery("page", "1") // 获取参数，没有则使用默认值
    
    c.JSON(200, gin.H{
        "query": query,
        "page": page,
    })
})
```
#### 路由分组
```go
// 创建v1版本的API组
v1 := r.Group("/v1")
{
    v1.GET("/users", getUsers)
    v1.POST("/users", createUser)
    v1.GET("/users/:id", getUserByID)
}

// 创建v2版本的API组
v2 := r.Group("/v2")
{
    v2.GET("/users", getUsersV2)
    v2.POST("/users", createUserV2)
}
```
### 中间件
#### 内置中间件
```go
// 默认使用Logger和Recovery中间件
r := gin.Default()

// 不使用任何中间件
r := gin.New()

// 手动添加Logger中间件
r.Use(gin.Logger())

// 手动添加Recovery中间件（从任何panic恢复）
r.Use(gin.Recovery())

```
#### 自定义中间件
```go
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 中间件逻辑（请求前）
        token := c.GetHeader("Authorization")
        if token != "valid-token" {
            c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})
            return
        }
        
        // 处理请求
        c.Next()
        
        // 中间件逻辑（请求后）
        // 可以访问响应状态等
    }
}

// 全局使用中间件
r.Use(AuthMiddleware())

// 对特定路由组使用中间件
authorized := r.Group("/admin")
authorized.Use(AuthMiddleware())
{
    authorized.GET("/secrets", getSecrets)
}

// 对单个路由使用中间件
r.GET("/sensitive", AuthMiddleware(), getSensitiveData)
```
#### 中间件的数据传递
```go
func DataMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 在中间件中设置值
        c.Set("userId", 1001)
        c.Set("username", "张三")
        
        // 继续处理请求
        c.Next()
        
        // 请求完成后的处理
        // 可以在这里记录响应时间等信息
    }
}

func AuthRequired() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 从上一个中间件获取值
        userId, exists := c.Get("userId")
        if !exists {
            c.AbortWithStatusJSON(401, gin.H{"error": "未授权访问"})
            return
        }
        
        // 可以根据userId进行进一步的权限检查
        c.Set("role", "admin") // 设置新的值供后续中间件或处理函数使用
        c.Next()
    }
}

// 在路由处理函数中使用
r.GET("/user/profile", DataMiddleware(), AuthRequired(), func(c *gin.Context) {
    // 获取中间件设置的值
    userId := c.GetInt("userId")
    username := c.GetString("username")
    role := c.GetString("role")
    
    // 获取特定类型的值，并进行类型断言
    userIdInt, ok := userId.(int)
    if !ok {
        c.JSON(500, gin.H{"error": "类型断言失败"})
        return
    }
    
    // 使用MustGet，如果值不存在会panic
    // 在确定值一定存在的情况下使用
    role := c.MustGet("role").(string)
    
    c.JSON(200, gin.H{
        "userId": userIdInt,
        "username": username,
        "role": role,
    })
})


```
## 主要方法
```go
c.Set(key string, value interface{})//设置键值对到上下文
c.Get(key string)(value interface{},exists bool)//获得请求的上下文，返回值和是否存在的标志
c.MustGet(key string)interface{}//必须获得值，否则触发panic
c.GetString(key string)(s string)//从上下文获得字符串值，如果只不存在或者不是字符串类型，返回空字符串
c.GetBool(key string) (b bool)//从上下文中获取布尔值,如果值不存在或不是布尔类型，返回false
c.GetInt(key string) (i int)//从上下文中获取整数值,如果值不存在或不是整数类型，返回0
c.GetInt64(key string) (i64 int64)//从上下文中获取64位整数值,如果值不存在或不是64位整数类型，返回0
c.GetFloat64(key string) (f64 float64)//从上下文中获取64位浮点数值,如果值不存在或不是64位浮点数类型，返回0
c.GetTime(key string) (t time.Time)//从上下文中获取时间值,如果值不存在或不是时间类型，返回零值时间
c.GetDuration(key string) (d time.Duration)//从上下文中获取时间间隔值,如果值不存在或不是时间间隔类型，返回0
c.GetStringSlice(key string) (ss []string)//从上下文中获取字符串切片,如果值不存在或不是字符串切片类型，返回nil
c.GetStringMap(key string) (sm map[string]interface{})//从上下文中获取字符串映射,如果值不存在或不是字符串映射类型，返回nil
c.GetStringMapString(key string) (sms map[string]string)//从上下文中获取字符串到字符串的映射，如果不存在或者不是返回nil
```
## 请求数据处理
- 表单数据
```go
r.POST("/form", func(c *gin.Context) {
    // 获取表单参数
    username := c.PostForm("username")
    password := c.DefaultPostForm("password", "default_password")
    
    c.JSON(200, gin.H{
        "username": username,
        "password": password,
    })
})
```
- json数据
```go
type LoginForm struct {
    Username string `json:"username" binding:"required"`
    Password string `json:"password" binding:"required"`
}

r.POST("/login", func(c *gin.Context) {
    var form LoginForm
    
    // 绑定JSON数据到结构体
    if err := c.ShouldBindJSON(&form); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    
    // 处理登录逻辑...
    
    c.JSON(200, gin.H{
        "message": "登录成功",
        "username": form.Username,
    })
})
```
- 文件上传
```go
r.POST("/upload", func(c *gin.Context) {
    // 单文件上传
    file, err := c.FormFile("file")
    if err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    
    // 保存文件
    dst := "./uploads/" + file.Filename
    if err := c.SaveUploadedFile(file, dst); err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(200, gin.H{
        "message": "文件上传成功",
        "filename": file.Filename,
    })
})

r.POST("/multi-upload", func(c *gin.Context) {
    // 多文件上传
    form, err := c.MultipartForm()
    if err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    
    files := form.File["files"]
    filenames := []string{}
    
    for _, file := range files {
        dst := "./uploads/" + file.Filename
        if err := c.SaveUploadedFile(file, dst); err != nil {
            c.JSON(500, gin.H{"error": err.Error()})
            return
        }
        filenames = append(filenames, file.Filename)
    }
    
    c.JSON(200, gin.H{
        "message": "多文件上传成功",
        "filenames": filenames,
    })
})
```