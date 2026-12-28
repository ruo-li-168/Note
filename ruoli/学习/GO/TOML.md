简洁，面向配置的文件
# 基本键值对
```toml
# 字符串（单引号/双引号均可，双引号支持转义）
name = "My TOML Config"
desc = 'No escape here: \n \t'  # 单引号内不转义

# 数字（整数、浮点数、科学计数法）
port = 8080          # 整数
timeout = 3.5        # 浮点数
max_size = 1e6       # 科学计数法（1000000）

# 布尔值（全小写 true/false）
debug = true
enable_ssl = false

# 日期时间（RFC 3339 格式，支持日期、时间、日期时间）
start_date = 2024-05-20          # 日期
start_time = 14:30:00            # 时间
deploy_at = 2024-05-20T14:30:00Z # 日期时间（带时区）
```
# 数组
```toml
# 普通数组
allowed_ips = ["192.168.1.1", "10.0.0.1"]
max_retries = [1, 3, 5]

# 嵌套数组（二维数组）
matrix = [[1, 2], [3, 4], [5, 6]]
```
# 表
## 普通表
```toml
# 定义一个名为 "server" 的表
[server]
host = "localhost"
port = 8080
timeout = 30

# 定义另一个名为 "database" 的表
[database]
name = "mydb"
user = "root"
password = "123456"
```
等效于
```json
{
  "server": { "host": "localhost", "port": 8080, "timeout": 30 },
  "database": { "name": "mydb", "user": "root", "password": "123456" }
}
```
## 嵌套表
```toml
# 方式1：用 . 直接定义多层表
[server.ssl]
enable = true
cert_path = "/etc/ssl/cert.pem"

# 方式2：先定义父表，再定义子表（效果同上）
[server.log]
level = "info"
path = "/var/log/server.log"
```
等效于
```json
{
  "server": {
    "ssl": { "enable": true, "cert_path": "/etc/ssl/cert.pem" },
    "log": { "level": "info", "path": "/var/log/server.log" }
  }
}
```
## 数组表
```toml
# 第一个数据库配置（数组第 0 项）
[[databases]]
name = "db1"
user = "root1"
port = 3306

# 第二个数据库配置（数组第 1 项）
[[databases]]
name = "db2"
user = "root2"
port = 3307
```
等效于
```json
{
  "databases": [
    { "name": "db1", "user": "root1", "port": 3306 },
    { "name": "db2", "user": "root2", "port": 3307 }
  ]
}
```
# go语言调用
## DecodeFile
```go
//解析toml文件到data
var data toml.Primitive
md, err := toml.DecodeFile(filename, &data)
if err != nil {
	return nil, err
}
```
- md是toml.MetaData类型
## PrimitiveDecode
```go
//这是属于toml.MetaData的方法，其中dest必须为指针（如果为结构体），会绑定到对应的字段上去
if err := c.md.PrimitiveDecode(c.data, dest); err != nil {
	return err
}
return nil
```