# 正则
^：从字符串开头开始匹配
|：或匹配
\w+：匹配字母和数字
```
^(av|BV|ep)\w+
```
从开头匹配av，BV，ep。后面则是字母或者数字
# 函数
## errors.WithStack(err)
当错误发生时，不仅保留原始错误信息，还会记录错误产生的调用栈（即函数调用链路），这在调试时非常有用，可以快速定位错误发生的位置。
## url.ParseRequestURI(url)
解析url
## e .SetIndent("","\t")
设置json的输出格式，也就是带换行和缩进
## e .SetEscapeHTML(false)
关闭html转义
```
默认（转义 HTML 字符）：
{"content":"\u003cp\u003eHello \u0026 Welcome\u003c/p\u003e"}

关闭转义：
{"content":"<p>Hello & Welcome</p>"}
```
## replace
```go
strings.NewReplacer()//创建新的替换器，其中的参数要为偶数，第一个是要替换的，第二个是替换成的
```

## regexp
### regexp.Compile
在 Go 语言中，regexp.Compile 是正则表达式包 regexp 提供的一个函数，用于将正则表达式字符串编译为一个 regexp.Regexp 对象。其主要作用是对正则表达式进行语法解析和预编译，返回的正则对象可以高效地执行匹配、查找、替换等操作。可以执行matchstring
### regexp .QuoteMeta
转义，保证将如 `.、*、+、?、(、)、[、]、{、}、\、^、$` 等视为普通的字符进行匹配
### groups := pattern.FindSubmatch(html)
- 是正则对象的方法，用于在 ` html ` 字符串中查找第一个匹配的内容
- `:=` 是短变量声明，自动推断`groups`的类型（这里会是`[][]byte`，即字节切片的切片）
- `groups` 变量存储匹配结果：
    - `groups[0]` 是整个匹配到的完整文本
    - `groups[1]、groups[2]...` 依次对应正则表达式中定义的各个子分组（括号内的部分）

  

如果没有找到匹配项，`groups`会是`nil`。这行代码通常用于从 HTML 等文本中提取特定结构的信息，如标签内容、属性值等。
## http.Transport
处理客户端与服务器之间的通信细节，如建立连接，管理连接池，处理tls握手等
```go
Transport: &http.Transport{
	// 设置代理
	Proxy: http.ProxyURL(proxyURL),
	Proxy: http.ProxyFromEnvironment,//设置代理从环境中
	DisableCompression:  true,                                  //禁用压缩响应，不会自动解压gzip等压缩格式的响应内容
	TLSHandshakeTimeout: 10 * time.Second,                      //TLS握手的超时时间为10秒
	TLSClientConfig:     &tls.Config{InsecureSkipVerify: true}, //跳过服务器TLS证书的验证
},
```
## flate
```go
case "deflate":
	reader = flate.NewReader(res.Body)//处理flate压缩
```
## filepath
### filepath.Join
```go
outputPath := "/home/user/documents"
fileName := "report.txt"

fullPath := filepath.Join(outputPath, fileName)
fmt.Println(fullPath) // 输出: /home/user/documents/report.txt
```
### filepath.Glob
- 根据通配符模式匹配文件路径
```go
func Glob(pattern string) ([]string, error)
```
## binary
### binary.Size
计算对应的变量的byte值
### binary.Read(bytes.NewBuffer(buf[:size]), binary.LittleEndian, meta)
buf要读的数据，littleendian小端序，meta放到对应的变量中去
## file.Seek(num, 0)
第一个参数为偏移量，第二个为起始偏移位置
## url
当使用 `url.Parse()` 解析 URL 后，如果你看到类似 `base.ResolveReference(u).String()` 的代码，通常是在处理 URL 引用的解析和拼接。
```go
package main

import (
	"fmt"
	"net/url"
)

func main() {
	base, _ := url.Parse("https://example.com/path/")
	u, _ := url.Parse("../newpage?query=1")
	
	// 解析相对引用
	resolved := base.ResolveReference(u)
	fmt.Println(resolved.String()) // 输出: https://example.com/newpage?query=1
}
```
## goquery .Document 
是 Go 语言中 goquery 库的核心类型，用于解析和操作 HTML 文档，其设计灵感来自 jQuery。
它提供了类似 jQuery 的链式操作 API，可方便地进行 DOM 元素选择（如通过 CSS 选择器查找元素）、遍历、属性修改等操作。
通常通过 goquery.NewDocument 或 goquery.NewDocumentFromReader 等函数从 URL、文件或数据流中加载 HTML 内容来创建其实例，之后便可利用其 Find()、Each()、Attr() 等方法处理文档结构。
该类型在网页爬虫、HTML 解析和数据提取场景中非常常用。
### h1Elem :=doc.Find("h1").First()
这行代码看起来是使用 Go 语言中的某个 HTML 解析库（如 goquery）来操作 HTML 文档：
- `doc` 表示已解析的 HTML 文档对象
- `Find("h1")` 是在文档中查找所有`<h1>`标签元素
- `.First()` 是从查找结果中获取第一个匹配的元素
# 库
## "github.com/cheggaaa/pb/v3"
显示进度条的库
## "github.com/fatih/color" //颜色封装ANSI转义字符
```go
fmt.Fprintf(
	color.Output, //定义有颜色的输出，默认是终端，定义颜色输出的目标位置
	"Run %s failed:%s\n",
	color.CyanString("%s", app.Name), color.RedString("%v", err),
) //打印到指定的io.writer，将字符串打印到color.output指定的writer
blue := color.New(color.BgBlue)
blue.Add(color.FgBlack).Println("red")
color.Red("red")
```
## cookiemonster "github.com/MercuryEngineering/CookieMonster"
```go
cookies, _ := cookiemonster.ParseString(rawCookie)//解析cookie的方法
```
##     "github.com/pkg/errors"
```go
errors.WithStack(err)//错误，会记录下栈信息
errors.Errorf("%s\n%s", err, stderr.String()) // 第一个参数 `"%s\n%s"` 是格式化字符串，表示要将两个字符串用换行符连接
```
## "github.com/davecgh/go-spew/pretty"
```go
pretty.Printf("%# v\n", req.Header)
```
# 知识点
- ffmpeg 视频编解码工具