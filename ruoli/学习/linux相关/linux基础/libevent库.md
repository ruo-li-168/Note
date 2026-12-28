开源、精简、跨平台、专注于网络通信
## 安装
1. 从官网上下载 [libevent](https://libevent.org/)
2. 解压安装 [[linux 系统编程#安装]]
## 使用
- gcc hello-world.c -o hello -levent
## 头文件
- include\<event2/event.h>
## 框架
### 通常
1. 创建 event_base
	 struct event_base \*event_base_new(void)
	 struct event_base \*base=event_base_new();
2. 创建事件event
	 常规事件 event-->event_new()
	 bufferevent-->bufferevent_socket_new()
3. 将事件添加到base上
	 int event_add(struct event \*ev, const struct timeval \*tv)
4. 循环监听事件满足
	 int event_base_dispatch(struct event_base \*base)
	 event_base_dispatch(base)
5. 释放event_base
	 event_base_free(base)
### socket连接
#### 服务器
1. 创建底座
	 event_base()
2. 创建事件对象
	bufferevent_new()
3. 设置回调read,write,event
	bufferevent_setcb()
		当监听事件满足read_cb被调用，在其内部bufferevent_read()；读
4. 设置bufferevent的读写缓冲区enable/disable
5. 创建监听服务器
	bufferevent_evconnlistener_new_bind()，设置回调函数，当有客户端连接成功时，这个回调函数会被调用
6. 封装listener_cb()，完成与客户端通信
7. 启动循环event_base_dispath()
### 客户端
1. 创建event_base
2. 使用bufferevent_socket_new()创建一个用跟服务器通信的事件
3. 使用bufferevent_socket_connct()连接
4. 使用bufferevent_setcb()设置读写和event回调
5. 设置bufferevent对象的读写缓冲区enable/disable
6. 接收发送数据bufferevent_read()和bufferevent_write()
7. 释放资源
## 知识点
### 用于管道
- 只要管道中有空间，就会触发写事件，只要管道中有数据，就会触发读事件
### 未决和非未决
![](assets/Screenshot_20240515_191151.jpg)
- 未决：有资格被处理，但没有处理
- 非未决：没有资格被处理
## 函数
### 创建base
```cpp
struct event_base *event_base_new(void);
```
- 作用：创建一个base，base是libevent的基底，在其上插入事件
- 头文件：\<event2/event.h>
- 参数：
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：
	 struct event_base \*event_base_new(void)
	 struct event_base \*base=event_base_new();
### 常规事件
#### 创建
```cpp
struct event *event_new(struct event_base *base,evutil_socket_t fd, short what, event_callback_fn cb, void *arg)
```
- 作用：创建一个常规事件
- 头文件：\<event2/event.h>
- 参数：
	 base：创建的base
	 fd：event绑定的文件描述符
	 what：要监听什么事件（r，w，e）
		 EV_READ、EV_WRITE、EV_PERSIST(持续触发，结合event_base_dispatch使用、生效)
	 cb、arg：回调函数及其参数
		 typedef void(\*event_callback_fn)(evutil_socket_t fd, short, void \*)
- 返回值：
	- 成功：创建的event
- 注意：
- 范例：`myfiforead.cpp`, `myfifowrite.cpp`
#### 添加到base
```cpp
int event_add(struct event *ev, const struct timeval *tv)
```
- 作用：往base上添加一个常规事件
- 头文件：\<event2/event.h>
- 参数：
	 ev：事件对象，event_new的返回值。
	 tv：
		 时间，NULL，不超时，一直等到事件被触发，回调函数被调用
		 非0，等待期间，检查事件没有被触发，时间到，回调函数依旧会被调用
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：`myfiforead.cpp`, `myfifowrite.cpp`
#### 从base上拿下
```cpp
int event_del(struct event *ev)
```
- 作用：从base上摘下事件
- 头文件：\<event2/event.h>
- 参数：
	 ev：事件结构体
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：`myfiforead.cpp`, `myfifowrite.cpp`
#### 释放事件
```cpp
int event_free(struct event *ev)
```
- 作用：释放事件
- 头文件：\<event2/event.h>
- 参数：
	 ev：事件结构体
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：`myfiforead.cpp`,`myfifowrite.cpp`

### 带缓冲区的事件
#### bufferevent
- 主要用于socket
- 原理：bufferevent有两个缓冲区，也是在队列中实现，读一次就没了，先进先出
	- 读：有数据-->读回调函数被调用-->使用bufferevent_read()-->读数据
	- 写：使用bufferevent_write()-->向写缓冲中写数据-->该缓冲区有数据自动写出-->写完，回调函数会被调用
#### 创建
```cpp
struct bufferevent *bufferevent_socket_new(struct event_base *base, evutil_socket_t fd, enum bufferevent_options options)
```
- 作用：创建事件
- 头文件：\<event2/bufferevent.h>
- 参数：
	 base：event_base_new函数的返回值
	 fd：跟bufferevent绑定的文件描述符，类比event_new()
	 options：BEV_OPT_CLOSE_ON_FREE只用这一个即可
- 返回值：创建的bufferevent事件对象
- 注意：
- 范例：
#### 设置回调
```cpp
void bufferevent_setcb(struct bufferevent *bufev, bufferevent_data_cb readcb, bufferevent_data_cb writecb, bufferevent_event_cv eventcb, void *cbarg)
```
- 作用：设置回调函数
- 头文件：\<event2/bufferevent.h>
- 参数：
	- readcb：给读缓冲设置回调，read_cb{bufferevent_read()//读数据}
		 typedef void(\* bufferevent_data_cb)(struct buffevent \*bev, void \*ctx);
			 1. bev：就是事件
			 2. ctx：相当于cbarg
			 3. **size_t bufferevent_read(struct bufferevent \*bufev, void \*data, size_t size);通常在readcb中代替read()**
			 4. **int bufferevent_write(struct buffervent \*bufev, const void \* data, size_t size)；常用在bufferevent_read之后，来代替write**
	- writecb：给写缓冲设置回调（NULL），写完成后才会触发的回调，给调用者发送写成功通知
		 
	- eventcb：事件的回调（NULL），处理异常
		 typedef void(\*bufferevent_event_cb)(struct bufferevent \*bev, short events, void \*ctx)
			 1. events：不同标志位，代表不同的事件：BEV_EVENT_CONNECTED：连接成功，实现客户端时可用
	- cbarg：上述回调函数使用的参数，这三个回调都传同一个
- 返回值：
- 注意：
- 范例：
#### 禁用、启用缓冲区
```cpp
void bufferevent_enable(struct bufferevent *bufev,short events)
void bufferevent_disable(struct bufferevent *bufev,short events)
short bufferevent_get_enabled(struct bufferevent *bufev)
```
- 作用：
	函数1：启用缓冲区，通常用来启用bufferevent的read缓冲（**默认状态下bufferevent的写缓冲是打开的，读缓冲是关闭的**）
	函数2：禁用缓冲区
	函数3：获取当前缓冲区禁用状态，需要通过&得到
- 头文件：\<event2/bufferevent.h>
- 参数：
	 events：EV_READ、EV_WRITE、EV_READ|EV_WRITE
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：
#### 客户端连接服务器
```cpp
int bufferevent_socket_connect(struct bufferevent *bev, struct sockaddr *address, int addrlen)
```
- 作用：
- 头文件：\<event2/bufferevent.h>
- 参数：
	 bev：bufferevent事件对象
	 address、len：等同于connect函数的参数 [[linux 网络编程#connect()：客户端与服务器建立连接]]
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：
#### 服务器创建监听器
```cpp
struct evconnlistener *evconnlistener_new_bind(struct event_base *base, evconnlistener_cb cb, void *ptr, unsigned flags, int backlog, const struct sockaddr *sa, int socklen);
```
- 作用：socket(), listen(), bind(), accept()
- 头文件：\<event2/listener.h>
- 参数：
	1. cb：监听回调函数,一旦被回调，说明在其内部应该与客户端完成数据读写操作，进行通信
		typedef void(\*evconnlistener_cb)(struct evconnlistener \*listener, evutil_socket_t sock, struct sockaddr \*addr, int len, void \*ptr)
			1. listener：new_bind的返回值
			2. sock：用于通信的文件描述符
			3. addr：客户端的IP和端口
			4. len：addr的len
			5. ptr：外部ptr传递进来值
	1. flags：可识别的标志：
		LEV_OPT_CLOSE_ON_FREE：释放bufferevent时关闭底层传输端口。这将关闭底层套接字，释放底层bufferevent等
		LEV_OPT_REUSEABLE：端口复用，可以“|”
	3. backlog：listen的参数，传-1表示使用默认最大值
	4. sa：服务器IP+port
	5. socklen：sa的大小
- 返回值：成功创建的监听器
- 注意：
- 范例：
#### 销毁
```cpp
void bufferevent_free(struct bufferevent *bev)
```
- 作用：销毁
- 头文件：\<event2/bufferevent.h>
- 参数：bev：bufferevent_socket_new的返回值
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：
### 其他函数
- const char** event_get_supported_methods(void)——查看支持哪些多路IO
- const char* event_base_get_method(const struct event_base \*base)——查看当前用的多路IO
- int event_reinit(struct event_base \*base)——查看fork后子进程使用的event_base，使用该函数后，父创建的base才能在子进程中生效