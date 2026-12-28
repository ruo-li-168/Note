## 概念
将所有的依赖打包为一个容器，完成操作系统层面的适配，加快软件交付和部署
## 成员
![](assets/Pasted_image_20250731062047.png)
DockerFile 设计模板
Docker Image 系统代码
Docker Container 应用
## 架构
客户端+服务器的架构，启动命令其实是发送给了后台的守护进程，守护进程一直在等待命令
## 指令
### run
![](assets/Pasted_image_20250731062456.png)
启动ubuntu，run启动容器，-it以交互的方式启动，ubuntu容器名字，latest最新，/bin
/bash启动容器后打开命令行
注：如果没有镜像会自动执行docker pull
### images，ps
![](assets/Pasted_image_20250731062722.png)
images，查看镜像，ps查看运行的容器
### exit
exit 退出容器
### ps -all
查看所有状态的容器
![](assets/Pasted_image_20250731063009.png)
容器有三种状态：pause 休眠，running运行，exit退出
### rm
删除容器，注无法三处runing状态容器（加上-f可以强制删除）
### 运行参数
docker run --rm  退出后自动删除
![](assets/Pasted_image_20250731063304.png) docker run --d 后台运行镜像，sleep 1800运行1800秒
![](assets/Pasted_image_20250731063403.png)
进入后台运行的容器里
### 利用容器构建镜像
![](assets/Pasted_image_20250731063549.png)
案例，在unbuntu中安装了一个git，然后使用commit构建了一个镜像，unbuntu镜像名称，git镜像标签
![](assets/Pasted_image_20250731063705.png)
此时这个标签为git的Ubuntu就是默认安装了git的
### docker rmi 镜像id
删除没使用的镜像

## 项目封装为项目
### 1
在项目目录下写一个dockerfile，指定构建的config
![](assets/Pasted_image_20250731064458.png)
form：指定基础镜像。
copy复制代码到容器，点就是设置的workdir
cmd启动后自动运行的服务
![](assets/Pasted_image_20250731064854.png)
构建镜像，-t后镜像名称：标签，点是在当前目录找dockerfile

### 2
![](assets/Pasted_image_20250731065509.png)
volune 数据卷相关
启动参数，-p映射主机端口到容器
-e设置环境变量
-v 映射容器下的home到主机的home
-v 映射数据卷到项目，实现项目数据的持久化（保存容器运行的数据），还可通过桌面版导出数据卷压缩包，其他主机人使用的时候导入压缩包即可得到

### 3
上传
![](assets/Pasted_image_20250731065926.png)
tag打标签
![](assets/Pasted_image_20250731070006.png)
push上传镜像
## 桌面版
![](assets/Pasted_image_20250731070331.png)
logs日志
inspect详细信息
bind mounts挂载路径
exec容器内部
files容器内文件
stats容器监控

## docker compose
同时运行多个容器
![](assets/Pasted_image_20250731070732.png)
只要有这个yml文件就可以一键启动
![](assets/Pasted_image_20250731070824.png) docker compose up启动
docker compose down关闭
## Dockerfile
![](assets/Pasted_image_20250731145815.png)
### docker logs [容器名字]
查看日志