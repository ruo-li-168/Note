# RedisInsight ：Redis 官方可视化工具来啦

[blog.csdn.net](https://blog.csdn.net/yangbindxj/article/details/123184787) 成就一亿技术人!

> 最近逛了一下Redis官方网站，发现Redis不仅推出了很多新特性，而且还发布了一款可视化工具`RedisInsight`。试用了一下感觉非常不错，最关键的是能支持RedisJSON之类的新特性，这是第三方工具无法比拟的。今天带大家体验一下`RedisInsight`，确实非常好用！

### {#t0}RedisInsight简介

RedisInsight是Redis官方出品的可视化管理工具，可用于设计、开发、优化你的Redis应用。支持深色和浅色两种主题，界面非常炫酷！可支持String、Hash、Set、List、JSON等多种数据类型的管理，同时支持远程使用CLI功能，功能非常强大！

下面是RedisInsight的一张使用效果图，颜值不错！

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2F9e8010282305ec3fd3054246f8380063.png&valid=false)

### {#t1}RedisMod简介

Redis经过多年发展，早已不仅仅是一个内存数据库了。有了RedisMod的支持，Redis的功能将变得非常强大。RedisMod中包含了如下增强模块：

* RediSearch：一个功能齐全的[搜索引擎](https://so.csdn.net/so/search?q=%E6%90%9C%E7%B4%A2%E5%BC%95%E6%93%8E&spm=1001.2101.3001.7020)；

* RedisJSON：对JSON类型的原生支持；

* RedisTimeSeries：[时序数据库](https://so.csdn.net/so/search?q=%E6%97%B6%E5%BA%8F%E6%95%B0%E6%8D%AE%E5%BA%93&spm=1001.2101.3001.7020)支持；

* RedisGraph：[图数据库](https://so.csdn.net/so/search?q=%E5%9B%BE%E6%95%B0%E6%8D%AE%E5%BA%93&spm=1001.2101.3001.7020)支持；

* RedisBloom：概率性数据的原生支持；

* RedisGears：可编程的数据处理；

* RedisAI：机器学习的实时模型管理和部署。

### {#t2}安装

> 首先我们将使用Docker来安装Redis，注意下载Redis的完全体版本RedisMod，它是内置了所有模块的增强版Redis！

* 使用如下命令下载RedisMod的镜像；

    docker pull redislabs/redismod:preview

{#code}

* 在容器中运行RedisMod服务。


            
           
             
            
    1. 
                 
                
                  
                 docker run -p 6379:6379 --name redismod \\

                 
                

             
            
    2. 
                 
                
                  
                 -v /mydata/redismod/data:/data \\

                 
                

             
            
    3. 
                 
                
                  
                 -d redislabs/redismod:preview

                 
                

            
           
{#code}

#### {#t3}使用

> Redis服务安装完毕，接下来我们就使用RedisInsight来管理下它试试！

#### {#t4}基本使用

* 首先下载RedisInsight的安装包，下载地址：https://redis.com/redis-enterprise/redis-insight/

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2Ffe72d759d915d60fbf74e695aa4aed03.png&valid=false)

* 下载完成后直接安装即可，安装完成后在主界面选择`添加Redis数据库`；

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2F1c18b6ea369ad5614a619f4e75c57450.png&valid=false)

* 选择`手动添加数据库`，输入Redis服务连接信息即可；

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2Facd7b2887699afad359abd567744ca9e.png&valid=false)

* 打开连接后即可管理Redis，右上角会显示已经安装的Redis增强模块；

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2Fc1fab419fcf6783e81c4a9eb78ac5a82.png&valid=false)

* 接下来我们就可以通过RedisInsight在Redis中添加键值对数据了，比如添加`String`类型键值对；

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2F658c3715d9f64f2fef30e3989306d150.png&valid=false)

* 添加Hash类型，编辑的时候可以单个属性编辑，还是挺方便的；

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2Fec58a9224f92831a999c2ffa86a58ae3.png&valid=false)

* 添加List类型，编辑的时候可以直接Push元素进去；

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2F75c1eba2346da34ec816e6c9e2bf9c8d.png&valid=false)

* 添加JSON类型，安装RedisJSON模块后可支持；

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2F63054bb5ff1e914d1fba02f2b6fdbd14.png&valid=false)

* 对原生JSON类型，不仅支持高亮预览，还能支持新增、编辑和删除单个属性，够方便！

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2Fbe2e7d434f5d7a3e5da799fbc59c2077.png&valid=false)

* 另外RedisInsight还支持深色和浅色两种主题切换，在设置中即可更改。

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2F034707b9a2dd96f836ae77944f858fa5.png&valid=false)

#### {#t5}CLI

* 如果RedisInsight的图形化界面功能满足不了你的话，还可以试试它的`CLI`功能，点击左下角CLI标签即可打开；

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2Ff6827e0c92b661e2f4e5149ac8231e6b.png&valid=false)

* 贴心的Redis官方怕你记不住命令，还添加了`Command Helper`这个查找命令文档的功能，比如我们可以搜索下`hget`这个命令的用法。

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2F6a2af084e7e880ddb6e1fcc83769fcfb.png&valid=false)

#### {#t6}Profiler

通过Profiler功能，我们可以查看Redis的命令执行日志，比如我们使用RedisInsight添加一个叫`testKey`的键值对，Profiler将显示如下日志。

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2F498b8863def55c6c487920eca1831fa8.png&valid=false)

### {#t7}可视化监控

> RedisInsight的Redis监控功能比较简单，个人比较喜欢使用Grafana来监控Redis，Grafana的具体使用可以参考[Grafana使用教程](https://mp.weixin.qq.com/s?__biz=MzU1Nzg4NjgyMw==&mid=2247492138&idx=1&sn=72102b5c2102dab1387daf454ab72a25&scene=21#wechat_redirect "Grafana使用教程") 。

### {#t8}安装Grafana

* 首先下载Grafana的Docker镜像；

    docker pull grafana/grafana

{#code}

* 下载完成后运行Grafana；


            
           
             
            
    1. 
                 
                
                  
                 docker run -p 3000:3000 --name grafana \\

                 
                

             
            
    2. 
                 
                
                  
                 -d grafana/grafana

                 
                

            
           
{#code}

* 接下来下载Prometheus的Docker镜像；

    docker pull prom/prometheus

{#code}

* 在`/mydata/prometheus/`目录下创建Prometheus的配置文件`prometheus.yml`：


            
           
             
            
    1. 
                 
                
                  
                 global:

                 
                

             
            
    2. 
                 
                
                  
                   scrape_interval: 5s

                 
                

            
           
{#code}

* 运行Prometheus，把宿主机中的配置文件`prometheus.yml`挂载到容器中去；


            
           
             
            
    1. 
                 
                
                  
                 docker run -p 9090:9090 --name prometheus \\

                 
                

             
            
    2. 
                 
                
                  
                 -v /mydata/prometheus/prometheus.yml:/etc/prometheus/prometheus.yml \\

                 
                

             
            
    3. 
                 
                
                  
                 -d prom/prometheus

                 
                

            
           
{#code}

* 进入grafana容器并安装`redis-datasource`插件，安装完成后需要重启grafana服务。


            
           
             
            
    1. 
                 
                
                  
                 docker exec -it grafana /bin/bash

                 
                

             
            
    2. 
                 
                
                  
                 grafana-cli plugins install redis-datasource

                 
                

            
           
{#code}

#### {#t9}使用

* 连接到redismod需要使用到它的容器IP地址，使用如下命令查看redismod容器的IP地址；

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2Fe82fdc4a99272bc9b2a70f1ca074987b.png&valid=false)

* 在Grafana中配置好Redis数据源，使用`admin:admin`账户登录，访问地址；http://192.168.3.105:3000/

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2Fc2b9435c7f580b667aa435ea1d809612.png&valid=false)

* 配置Redis地址信息，注意使用redismod的容器IP地址；

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2F660fad23a1fbebff06406cf46c1b829b.png&valid=false)

* 打开Dashboard选择Redis；

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2F14ab7ce3bc5e2fbfb5c65167c23b1d64.png&valid=false)

* 接下来就可以看到一个非常完善的Redis监控仪表盘了，基本能满足Redis的监控需求。

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2Fc98882570fcd5a9f3f04fb6563bf14e1.png&valid=false)

### {#t10}总结

RedisInsight不愧是官方出品的可视化工具，感觉是目前用起来体验最好的Redis工具了！特别是对Redis新特性的支持，其他工具是无法比拟的！不过对Redis的监控功能确实有点简单，还是得用专业的监控工具Grafana来监控Redis！

### {#t11}参考资料

> 感觉Redis的官方文档做的特别良心，强烈建议大家看下！

![](https://cubox.pro/c/filters:no_upscale()?imageUrl=https%3A%2F%2Fi-blog.csdnimg.cn%2Fblog_migrate%2Fdf6d190bd30c0e865dc9b2a0d8d07491.png&valid=false)

官方文档：https://developer.redis.com/explore/redisinsightv2

转载：[颜值爆表！Redis 官方可视化工具来啦，功能真心强大！](https://mp.weixin.qq.com/s/H7dQk_8kno-GKsR_nXtbsQ "颜值爆表！Redis 官方可视化工具来啦，功能真心强大！")

[Read in Cubox](https://cubox.pro/my/card?id=7347110111640290521)
