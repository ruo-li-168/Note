# 网络基础
## 协议的概念
### 什么是协议
- 访问、传递、存储数据的一组规则。（PCT，IP，FTP.....）
- ![](assets/Screenshot_20240109_195426.jpg)
### 典型协议
- 传输层：TCP/UDP
- 应用层：HTTP/FTP/NFS/SSH/TELNET
- 网络层：IP/ICMP/IGMP
- 网络接口层：ARP/RARP/以太网帧协议
- ![](assets/Screenshot_20240109_195406.jpg)
## 分层模型结构
### 模型
- OSI七层模型：物、数、网、传、会、表、应
- TCP/IP 4层模型：网、网、传、应 ![](assets/Screenshot_20240112_193946.jpg)
### 层
- **物理层**：主要定义物理设备标准，如网线的接口类型、光纤的借口类型，各种传输介质的传输速率等。他的主要作用是传输比特流（就是由1、0转化为电流强弱来进行传输，到达目的地后再转化为1、0。也就是我们常说的数模转换与模数转换）。这一层的数据叫做比特。
- **数据链路层**：定义了如何让格式化数据以帧为单位进行传输，以及如何让控制对物理介质的访问。这一层通常还提供错误检测和纠错，以确保数据的可靠传输。如：串口通信中使用的115200、8、N、1
- **网络层**：在位于不同地理位置的网络的两个主机系统之间提供连接和路径选择。Internet的发展使得从世界各地访问信息的用户数大大增加，而网络层正是管理这种连接的层
- **传输层**：定义了一些传输数据的协议和端口号（WWW端口80等），如：TCP（传输控制协议，传输效率低，可靠性强，用于传输可靠性要求高，数据量大的数据），UDP（用户数据报协议，与TCP特性恰恰相反，用于传输可靠性要求不高，数据量小的数据。如QQ聊天数据就是通过这种方式传输的）。主要是将从下层接收的数据进行分段和传输，到达目的地址后再进行重组。常常把这一层的数据叫做段
- **会话层**：通过传输层（端口号：传输端口和接收端口）建立数据传输的通路。主要在你的系统之间发起会话或者接受会话请求（设备之间需要互相认识可以是IP也可以是MAC或者是主机名）。
- **表示层**：可确保一个系统的应用层所发送的信息可以被另一个系统的应用层读取。例如，PC程序与另一台计算机进行通信，其中一台计算机使用扩展二一十进制交换码（EBCDIC），而另一台则使用美国信息交换标准码（ASCII）来表示相同的字符。如有必要，表示层会通过使用一种通格式来实现多种数据格式之间的转换。
- **应用层**：是最靠近用户的OSI层，这一层为用户的应用程序（例如电子邮件、文件传输和终端仿真）提供网络服务。
## 通信过程\*
### 封装
- 封装顺序：应用层——>传输层——>网络层——>链路层
- 数据没有封装之前，是不能在网络中传递的 
- 封装与解封装，其中：应用层是需要在代码中表现的，内核层是系统来解决的（网卡） ![](assets/Screenshot_20240122_191226_1.jpg)
- ![](assets/Screenshot_20240122_191248_1.jpg)
- ![](assets/Screenshot_20240122_193238.jpg)
- 注：不同的协议层对数据包的称谓是不同的，在传输层叫做段（segment），在网络层叫做数据报（datagram），在链路层叫做帧（frame）。数据封装成帧后发到传输介质上，到达目的主机后每层协议再剥掉相应的首部，最后将应用层数据交给应用程序处理。
## 协议格式
### 以太网帧协议（链路层）
#### ARP协议
- 根据IP地址来获取MAC地址
- 当源地址发送ARP请求时，会向所有的路由器（有路由表，记录下所有路由器的地址）进行广播，当IP地址能对应时，就会应答，请求与应答格式如下，注：如果为ARP协议，帧类型固定为0806
	![](assets/Screenshot_20240125_194720.jpg)
	
	![](assets/Screenshot_20240122_194921.jpg)
#### 以太网帧格式
- 根据ARP协议请求的MAC地址，完成数据包传输
- ![](assets/Screenshot_20240122_193652.jpg)
- 其中的源地址和目的地址是指网卡的硬件地址（也叫MAC地址：每个id都是独一无二的），是在网卡出厂时固化的可以使用 [[linux 系统编程#ifconfig：查看网卡信息]] 来查看
- 可以与封装格式一一对应：目的地址、源地址、类型对应以太网首部（14字节）；IP首部、TCP首部、数据对应数据（46~1500字节），也就是之前封装好的加上传输数据；CRC对应以太网尾部（4字节）。

### IP协议（网络层）
- 格式 ![](assets/Screenshot_20240122_200825.jpg)
- 包括有IPv4和IPv6的版本（用4位去描述）
- TTL：time to live（8位生存时间）。设置数据包在路由节点中的跳转上限。每经过一个路由节点，该值-1，当减为0的路由，有义务将该数据包丢弃。![](assets/Screenshot_20240122_200740.jpg)
- 
	**IP地址：可以在网络环境中，唯一标识一台主机
	端口号：可以在网络的一台主机上，唯一标识一个进程
	IP地址+端口号：可以在网络环境中，唯一标识一个进程（IP在IP协议里，端口号在UDP协议里）**
- 源IP：32位——4字节 
	如：人类读：192.168.1.108---点分十进制（每个点号间都是一个字节）| 机器读：IP地址（string）——二进制
- 目的IP：32位——4字节  
### 传输层
- 解决传输对应的应用程序的问题，也就是每个应用程序都有一个端口号（PIB）,传输层协议就是为了储存端口
	![](assets/Screenshot_20240123_194700.jpg)
#### UDP
- ![](assets/Screenshot_20240123_192428.jpg)
- 
	 16位（2字节）：源端口号（上限65536）
	 16位（2字节）：目的端口号
#### TCP
- ![](assets/Screenshot_20240123_192409.jpg)
- 
	16位（2字节）：源端口号（上限65536）
	16位（2字节）：目的端口号
	 32位序号：
	 32位确认序号：
	 6个标志位：
	 16位窗口大小：2^16=65536
#### TCP通信和UDP通信各自的优缺点
- TCP：面向连接的，可靠数据包传输。对于不稳定的网络层，采取完全弥补的通信方式。丢包重传
	- 优点：稳定，数据流量稳定、速度稳定、顺序稳定
	- 缺点：传输速度慢。效率低、开销大
	- 使用场景：数据的完整型要求较高，不追求效率，大数据传输，文件传输
- UDP：无连接的，不可靠数据报传递。对于不稳定的网络层，采取完全不弥补的通信方式。
	- 优点：传输速度快，效率高，开销小
	- 缺点：不稳定，数据流量，速度，顺序不稳定
	- 使用场景：对时效性要求较高的场所，稳定性其次，游戏，视频电话，视频会议
## 网络应用程序设计模式
### 优缺点对比
- c/s：
	优点：能缓存大量数据；可以自定义协议，协议选择灵活；速度快；迭代更新方便。
	缺点：安全性低；无法跨平台；开发工作量大。
- b/s：
	优点：安全性好；可以跨平台；开发工作量小。
	缺点：不能缓存大量数据；严格遵守http协议。

### C/S模式
- client-server（客户端服务器模型）
### B/S模式
- browser-server（浏览器服务器模型）
## TCP通信
### 三次握手
![](assets/Pasted_image_20240311202004.png)
- 第一次握手：客户端会包含两个信息，发送SYN数据包到服务器，并且在数据中包含一个随机序列号x
- 第二次握手：服务返回SYN-ACK数据包，包含一个服务器自己的随机序列号y，以及对客户端序列号的确认，通常x+1
- 第三次握手：客户端发送ACK数据包，其序列号为x+1，确认号为y+1
- 将SYN看作发数据，ACK看作确认数据：表示在此序号之前的数据我都收到了
### 数据通信
- ![](assets/Screenshot_20240311_210027.jpg)
- 滑动窗口发送数据可多次发送，然后服务器回复ACK表示多少序号之前的数据包我都收到了，每次发送时会告诉当前缓冲区大小（win），如果发送数据超过这个大小则需要等待应答
### 四次挥手
![](assets/Screenshot_20240311_210249.jpg)
- 之所以关闭需要四次挥手，是因为涉及到半关闭的概念，关闭后不能写，但可以读（socket有两个缓冲区），发送FIN数据包，FIN标志位，以及服务器的最后一步发送回的确认号，以及ACK标志位，客户端最后应答的序列号。发送后，服务器回复一个ACK数据包，其中确认号为客户端发送的序列号+1，此时处于半关闭，客户端无法写，但是能读；同样，服务器序列号发送最后客户端返回的确认号，以及确认号发送最后一步服务器的确认号，最后客户端回复一个ACK数据包，确认号为，服务器发送序列号+1 
### TCP协议的客户端/服务器程序的一般流程
- ![](assets/Screenshot_20240312_193047.jpg)
- 三次握手：
	 1. 主动发起连接请求端，发送SYN标志位，请求建立连接，携带数据包包号，数据字节段（0），滑动窗口大小
	 2. 被动接受连接请求端，发送ACK标志位，同时携带数据包包号，数据字节段（0），滑动窗口大小
	 3. 主动发起连接请求端，发送ACK标志位，应答服务器连接请求，携带确认序号
- 四次挥手：
	 1. 主动关闭连接请求端，发送FIN标志位
	 2. 被动关闭连接请求端，应答ACK标志位--------半关闭
	 3. 被动关闭连接请求端，发送FIN标志位
	 4. 主动关闭连接请求端，应答ACK标志位--------连接全部关闭
- 滑动窗口：
	 发送给连接对端，本端的缓冲区大小（实时），保证数据不会丢失。
### TCP状态转换图
- ![](assets/Pasted_image_20240318204304.png)
#### 时序图
	![](assets/Screenshot_20240318_213646.jpg)
- 
	1. 主动发起连接请求端：CLOSE----发送SYN----SEND_SYN----接受ACK,SYN----SEND_SYN----发送ACK----ESTABLISHED（数据通信状态） 
	2. 主动关闭连接请求端：ESTABLISHED（数据通信状态）----发送FIN----FIN_WAIT_1----接受ACK----FIN_WAIT_2（半关闭）----接受对端发送FIN----FIN_WAIT_2（半关闭）----回发ACK----TIME_WAIT（只有主动关闭连接方才会经历此状态）----等2MSL时间（40秒）----CLOSE
	3. 被动接收连接请求端：CLOSE----LISTEN----接收SYN----LISTEN----发送ACK，SYN----SYN_RCVD----接收ACK----ESTABLISHED
	4. 被动关闭连接请求端：ESTABLISHED----接收FIN----ESTABLISHED----发送ACK----CLOSE_WAIT（说明对端主动关闭连接端处于半关闭）----发送FIN----LAST_ACK----接收ACK----CLOSE
	重点：ESTABLISHED，FIN_WAIT_2，CLOSE_WAIT，TIME_WAIT(2MSL)
#### 2MSL
- 等2MSL的原因：在TIMEWAIT状态下，后续没有通信机会了，因为主动发起端发送了最后一个ACK，但被动端此时不会应答，所以不清楚收没收到，所以在此等待，如果没收到，被动端会重复发送FIN，主动端会再发一次，保证最后一个ACK可以被成功接收。
#### netstat：查看网络状态
- 参数：-apn | grep cilent(也可用端口)
#### 端口复用
- [[linux 网络编程#setsockopt：端口复用]]
#### 半关闭
- 通信双方中，只有一端关闭通信。------FIN_WAIT_2
## 高并发服务器
### 多进程并发服务器
- 原理：因为在套接字进行通信时，accept会新创建一个套接字来进行网络的通信，这是原本的套接字的fd空出来了，又可以再进行accept，所以使用子进程来进行通信，父进程来进行监听即可
- [[linux 系统编程#signal：注册一个信号捕捉函数]] ```
```cpp
	1. socket()：创建监听用的套接字 
	2. bind()：绑定地址结构struct scokaddr_in addr;
	3. listen()：设置监听上限
	4. whlie(1)
		{
			cfd=accept();//接收客户端连接请求
			pid=fork();//给出一个子进程
			if(pid==0)//子进程read(cfd)----小-》大-----write(cfd)
			{
				close(lfd);//子进程不需要监听套接字，所以将他关闭
				read();
				小转大;
				write();
			}
			else if(pid>0)//父进程
			{
			close(cfd);//父进程不需要通信
			continue;
			}
		}
	5. 使用信号回收子进程，注册信号捕捉函数SIGCHID，在回调中完成回收
		while(1){waitpid()}
```
- `multsever.cpp`
### 多线程并发服务器
```cpp
	1. socket()：创建监听用的套接字 
	2. bind()：绑定地址结构struct scokaddr_in addr;
	3. listen()：设置监听上限
	4. whlie(1)
		{
			cfd=accept();//接收客户端连接请求
			pthread_creat(&tid,NULL,tfn,NULL);//给出一个子进程
			pthread_detach(tid);//设置分离，自动回收线程
			//如果使用pthread_join(tid,void **)，可获得返回值创建新线程专门用于回收新线程（兄弟线程之间可以回收，兄弟进程之间无法做到）
		}
	5.子线程：
		void *tfn(void* arg)
		{
			close(lfd);//线程不需要监听套接字，所以将他关闭
			read();
			小转大;
			write();
		}
```
- `mult_thread_sever.cpp`
## 上传服务器
- 
	 scp -r  本地文件地址服务器名@IP地址:服务器文件地址 ![](assets/Screenshot_20240315_202958.jpg)
## 多路IO转接服务器
- `mult_IO_server.cpp`
- 模型： ![](assets/Screenshot_20240320_202716.jpg)
- 设计思路
```cpp
lfd=socket();//创建套接字
bind();//绑定地址结构
listen();//设定监听上限
fd_set rset,allset;//创建r监听集合
FD_ZERO(&allset);//清空r监听集合
FD_SET(lfd, &allset)//将lfd添加至读集合中
while(1)
{
	rset=allset;//rset只用来监听读
	ret=select(lfd+1, &rset, NULL, NULL, NULL);//监听文件描述符集合的事件
	if(ret>0)//有监听的描述符满足对应时间
	{
		if(FD_ISSET(lfd,&rset)){//判断lfd是否在里面，如果在，说明有请求连接
			cfd=accept();//连接
			FD_SET(cfd, &allset)//将cfd添加至所有集合中
		}
		for(i=lfd+1;i<=最大文件描述符;i++)
		{
			if(FD_ISSET(i,&rset))
			{
				read();
				小-->大
				write();
			}	
		}
	}
}
```

```cpp
listenfd=socket();
bind();
listen();
int epfd=epoll_creat(1024);
struct epoll_event tep,ep[1024];//tep用来设置单个fd属性，ep是epoll_wait传出满足监听事件的数组
tep.data.fd=listenfd;
tep.events=EPOLLIN;
epoll_ctl(epfd,EPOLL_CTL_ADD,listenfd,&tep);
while(1)
{
	ret=epoll_wait(epfd, ep,1024,-1);
	for(int i=0;i<ret;i++)
	{
		if(ep[i].data.fd==listenfd);//有客户端发起请求
		{
			connectfd=accept();
			tep.event=EPOLLIN;
			tep.data.fd=connectfd;
			epoll_ctl(epfd,EPOLL_CTL_ADD,connectfd,&tep);
		}
		else
		{
			n=read();
			if(n==0)
			{
				close(ep[i].data.fd);
				epoll_ctl(epfd,EPOLL_CTL_DEL,ep[i].data.fd,NULL);
			}
			else if(n>0)
			{
				小-->大
				write(ep[i].datal.fd,buf,n);
			}
		}
	}
}
```
## epoll的时间模型
![](assets/Pasted_image_20240402164553.png)
- ET模式：边沿触发
	- 缓冲区剩余未读净的数据不会会对导致epoll_wait返回，新的事件满足才会触发
- LT模式：水平触发——默认采用模式
- 区别：
	 当缓冲区中存在数据，是否会触发epoll_wait，当一次未将数据读完时，剩下的数据会不会触发，如果触发则是LT，不触发则是ET
	 ET模式L：高效模式，但只支持非阻塞——忙轮询
	 struct epoll_wait event
	 event.events=EPOLLIN | EPOLLET
	 epoll_ctl(epfd, EPOLL_CTL_ADD, cfd, &event)
	 flag=fcntl(cfd,F_GETFL)
	 flag|=O_NONBLOCK
	 fcnt(cfd,F_SETFL, flag)
## epoll反应堆
### 理解
- 将一系列的操作封装为函数，在epoll_ctl中的events参数中有一个泛型指针可以进行回调
### 比较
- 原本的epoll模型：
	- epoll_creat——>epoll_ctl——>epoll_wait——>有监听fd事件发送——>返回监听满足的数组——>判断返回元素——>
		1. lfd——>accept
		2. cfd——>read,write
- ==反应堆模型：==
	- epoll_creat——>epoll_ctl——>epoll_wait——>有客户端连接——>
		1. lfd调用acceptconn()——>将cfd挂载到红黑树上监听其读事件
		2. epoll_wait()返回cfd——>cfd回调recvdata()——>cfd摘下监听写事件——>epoll_wait()返回cfd——>cfd回调senddata()——>将cfd摘下监听读时间
## 线程池
- ![](assets/Screenshot_20240413_145332.jpg)
- 线程池+epoll：
	 **注意**：需要使用EPOLLONESHOT，否则，同一个socket的文件描述符就会被复数的线程抢夺，导致无法正常运行，另外，每次使用完EPOLLONESHOT，要重置EPOLLONESHOT，使用EPOLL_CTL_MOD重新挂载到epoll红黑树上
## UDP实现C/S模型
### sever
**recv()/send()只能用以TCP通信，替代read，write，所以这里使用recvfrom和sendto来实现UDP通信**
lfd=socket(AF_INET,SOCK_DGRAM(报式协议)，0)；
bind();
while(1){
	read(cfd,buf,)---被替换 ---recvfrom()
	ssize_t recvfrom(int sockfd, void \*buf, size_t len, int flags, struct sockaddr \*src_addr, socklen_t \*addrlen);
		sockfd：lfd
		buf：缓冲地址
		len：缓冲区大小
		flags：0
		src_addr：(struct sockaddr \*)&addr 传出对端地址结构，得到客户端的地址
		addrlen：传入传出
	返回值：成功接收数据字节数
	小---->大
	write()----被替换----sendto()
}
close()
### client
connfd=socket(AF_INET,SOCK_DGRAM(报式协议)，0)；
while(1)
{
	定义含有服务器信息的地址结构sockaddr_in
	sendto("服务器的地质结构","地址结构大小");
	recvfrom();
}
close();
# socket编程
## 套接字\*
### 概念
- 在通信过程中，**套接字是成对出现的**
- 
	 管道的通信过程是一个缓冲区，两个文件描述符；套接字则正好相反，一个文件描述符，两个缓冲区; ![](assets/Screenshot_20240125_192916.jpg)
	一个文件描述符指向一个套接字（该套接字内部由内核借助两个缓冲区实现）
### 网络字节序
- 存储方式
	 计算机内部采用的存储方式为小端法（因特尔）：高位高地址，低位存低地址
	 网络存储方式为大端法（IBM）：高位存低地址，低位存高地址
- 网络字节序和主机字节序转换：
	- 因为数据存储方式不同，为了使代码在大小端都可以编译后正常运行，可以调用一下函数进行转换： [[linux 网络编程#网络字节序和主机字节序转换函数]]
		- htonl：本地——>网络（IP）
		- htons：本地——>网络（port：端口）
		- ntohl：网络——>本地（IP）
		- ntohs：网络——>本地（port）
	![](assets/Screenshot_20240318_200548_1.jpg)
### sockaddr数据结构
- 头文件：\<netinet/in.h>\<netinet/ip.h>
- ![](assets/Screenshot_20240228_195607.jpg)
- man 7 ip：结构体成员在第7卷中查看![](assets/Screenshot_20240228_195539.jpg)
```cpp
struct sockaddr_in addr;
addr.sin_family=AF_INET/AF_INET6//IPv4还是IPv6
addr.sin_port=htons(9527)//端口，网络字节序
int dst;
inet_pton(AF_INET,"192,157,22,45",(void *)&dst);
addr.sin_addr.s_addr=dst;//网络地址，结构体嵌套
【*】addr.sin_addr.s_addr=htonl(INADDR_ANY) //取出系统中有效的任意IP地址。二进制类型
bind(fd, (struct sockaddr *)&addr, size);
```
### socket模型创建
- 例子：`TCP.cpp`
	 测试：[[linux 系统编程#nc：连接服务器测试]]
- TCP通信流程图
	 ![](assets/Screenshot_20240228_200157.jpg)
	- 转换大小写
		- server：
			socket()：创建socket
			bind()：绑定服务器地址结构
			listen()：设置监听上限
			accept：阻塞监听客户端连接
			read()：读socket获取客户端数据
			小写转大写
			write()：写回去
		- client:
			socket()：创建socket
			connect()：与服务器建立连接
			write()：写数据到socket()
			read()：读取转换后的数据
			显示读取结果
			close()
- 在模型中一共有==三个套接字==：其中两个用于通信（客户端和服务器端），第三个用于监听
- 
	- socket()：创建套接字
	- bind()：绑定IP+port
	- listen()：设置监听上限
	- accept()：阻塞监听客户端连接
	- connect()：绑定IP+port
### 错误函数封装
- wrap.h，wrap.cpp封装的函数第一个字母大写，将错误情况封装
- 目的：在编译的过程中突出逻辑，将出错处理与逻辑分开，可以直接跳转man手册
- wrap.cpp
	1. 存放网络通信相关常用自定义函数
	2. 命名方式：系统调用函数首字符大写，方便查看man手册，如Listen()，Accept();
	3. 函数功能：调用系统调用函数，处理出错场景
	4. 在server.c和client.c中调用自定义函数
	5. 联合编译server.c和wrap.c生成server；联合编译clinet.c和wrap.c生成client；
- wrap.h
	- 存放网络通信相关常用自定义函数原型（声明）
### poll和epoll突破1024文件描述符设置
- 查看socket描述符上限
	 cat /proc/sys/fs/file-max---->当前计算机所能打开的最大文件个数，受硬件影响
	 ulimit -a----->当前用户下的进程默认打开的文件描述符的个数。
- 更改
	 sudo vi /etc/security/limits.conf
	 在文件尾部写入以下配置，soft软限制，hard硬限制。如下图所示
	 - soft nofile 65535  //soft可以使用命令来进行修改 [[linux 系统编程#ulimit：查看最大打开文件数目]]，但hard无法用命令修改，只能修改文件（设置默认值）
	 - hard nofile 1000000（命令修改上限）
### 本地套接字
[[linux 系统编程#本地套接字]]
- 网络套接字与本地套接字对比 ![](assets/Screenshot_20240428_204744.jpg) ![](assets/Screenshot_20240428_204934.jpg)
## 函数
### 基础/通用
#### 网络字节序和主机字节序转换函数
```cpp
uint32_t htonl(uint32_t hostlong);
uint32_t htons(uint32_t hostshort);
uint32_t ntohl(uint32_t netlong);
uint32_t ntohs(uint32_t netshort);
```
- 作用：转换网络字节序和主机字节序，如果主机是小端字节序，这些函数将参数做相应的大小端转换然后返回，如果主机是大端字节序，这些函数不会做转换，将参数原封不动返回
	- h——>host
	- n——>network
	- l——>代表32位长整数
	- s——>代表16位短整数
	- 转换流程：192.168.1.11——>string——>int——>htonl——>网络字节序
- 头文件：\<arpa/inet.h>
- 参数：
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：
#### IP地址转换函数
```cpp
int inet_pton(int af, const char *src, void *dst);
const char *inet_ntop(int af, const void *src, char *dst, socklen_t size);
```
- 作用：
	 pton：转换本地字节序的IP地址为网络字节序
	 ntop：转换网络字节序的IP地址为本地字节序
- 头文件：\<arpa/inet.h>
- 参数：
	- af：
		 AF_INET代表IPv4
		 AF_INET6代表IPv6
	- src:
		 传入参数，需要转换的IP地址
	- dst：
		 传出参数，转换后网络字节序的IP地址
	- size：dst的大小（缓冲区）
- 返回值：
	- pton
		- 成功：1
		- 异常：0 src指向的不是一个有效的地址
		- 失败：-1
	- ntop：
		- 成功：dst
		- 失败：NULL
- 注意：
- 范例：
### 套接字通信
#### socket()：创建套接字
```cpp
int socket(int domain, int type, int protocol);
```
- 作用：创建一个套接字
- 头文件：\<sys/types.h> <sys/socket.h>
- 参数：
	- domain：选用的IP协议是什么
		- IPv4： AF_INET
		- IPv6：AF_INET6
		- 本地套接字：AF_UNIX,AF_LOCAL
	- type：数据传输协议
		- 流式协议：SOCK_STREAM
		- 报式协议：SOCK_DGRAM
	- protocol：选用协议中的代表协议是什么，默认传0
- 返回值：
	- 成功：新套接字对应的文件描述符fd
	- 失败：-1 errno
- 注意：
- 范例：
#### bind()：给socket绑定一个地址结构（IP+端口号）
```cpp
int bind(int sockfd, const struct sockaddr *addr, socklen_t addrlen);
```
- 作用：给socket绑定一个地址结构（IP+端口号）
- 头文件：\<sys/types.h> <sys/socket.h>
- 参数：
	 - sockfd：socket函数的返回值
	 - addr：传入参数，地址结构 [[linux 网络编程#sockaddr数据结构]]，其中数据结构中的IP协议和套接字的IP协议要一致
	 - addrlen：addr地址结构的大小
- 返回值：
	- 成功：0
	- 失败：-1 errno
- 注意：
- 范例：
#### listen()：设置监听上限
```cpp
int listen(int sockfd, int backlog);
```
- 作用：设置同时与服务器建立连接的上限数（同时进行3次握手的客户端数量）
- 头文件：\<sys/types.h> <sys/socket.h>
- 参数：
	- sockfd：socket函数的返回值
	- backlog：上限数值。最大为128
- 返回值：
	- 成功：0
	- 失败：-1 errno
- 注意：
- 范例：
#### accept()：监听
```cpp
int accept(int sockfd, struct sockaddr *addr, socklen_t *addrlen);
```
- 作用：阻塞等待客户端建立连接，成功的话，返回一个与客户端成功连接的socket文件描述符，见流程图，服务器中与客户端建立连接的socket就是由该函数创立出来的。
- 头文件：\<sys/types.h> <sys/socket.h>
- 参数：
	- sockfd：socket函数的返回值
	- addr：传出参数，成功与服务器建立连接的那个==客户端==的地址结构（IP+port）
	- addrlen：
		定义一个：socklen_t clit_addr_len=sizeof(addr);
		传入时：&clit_addr_len
		传入传出参数。入：addr的大小，出：客户端addr的实际大小
- 返回值：
	- 成功：能与服务器进行数据通信的socket对应的文件描述符
	- 失败：-1 errno
- 注意：
- 范例：
#### connect()：客户端与服务器建立连接
```cpp
int connect(int sockfd, const struct sockaddr *addr, socklen_t addrlen);
```
- 作用：使用现有的socket与服务器建立连接
- 头文件：\<sys/types.h> <sys/socket.h>
- 参数：
	- sockfd：socket函数返回值
	- addr：传入参数。服务器的地址结构
		- inet_pton()
	- addrlen：服务器的地址结构长度
- 返回值：
	- 成功：0
	- 失败：-1 errno
- 注意：如果不使用bind绑定客户端地址结构，采用“隐式绑定”
- 范例：
#### read()：[[linux 系统编程#read：读文件]]
- 补充： read的返回值：
	 1. 0：在网络编程中，==如果read读到的长度等于0，说明已经读到了结尾（对端已经关闭）==
	 2. -1：应进一步判断errno的值：
		errno=EAGAIN or EWOULDBLOCK：设置了非阻塞的方式，读：没有数据到达。
		errno=EINTR：慢速系统调用被中断，需要重启
		errno=“其他情况”异常
		errno=ECONNRESET：说明连接被重置，需要close，移除监听队列
#### setsockopt：端口复用
```cpp
int setsockopt(int sockfd, int level, int optname, const void *optval, socklen_t optlen);
```
- 作用：设置端口复用，在socket()和bind()调用之间插入如下代码
```cpp
int opt=0/1;//只能是0或1,1复用，默认不复用
int setsockopt(lfd, SOL_SOCKET, SO_REUSEADDR, (void *)&opt, sizeof(opt));
```
- 头文件：\<sys/types.h> <sys/socket.h>
- 参数：
	- sockfd：socket函数返回值
	- level：
	- optname：
	- optval：
	- optlen：
- 返回值：
	- 成功：0
	- 失败：-1 errno
- 注意：
- 范例：`mult_thread_server.cpp`
#### shutdown：关闭套接字
```cpp
int shutdown(int sockfd, int how);
```
- 作用：指定关闭
- 头文件： <sys/socket.h>
- 参数：
	- sockfd：socket函数返回值
	- how:
		 SHUT_RD：关闭套接字的读端
		 SHUT_WR：关闭套接字的写端
		 SHUT_RDWR：关闭读写
- 返回值：
	- 成功：0
	- 失败：-1 errno
- 注意：如果一个文件使用dup2(3,4)，让文件描述符4指向3，如果close(3)，文件描述符4还能操作3，但如果使用shutdown，所有重定向的文件都会被关闭。
- 范例：`mult_thread_server.cpp`
### select
#### select：多路IO转接模型的核心函数
```cpp
int select(int nfds, fd_set *readfds, fd_set *writefds, fd_set *exceptfds, struct timeval *timeout);
```
- 头文件： \<sys/select.h>\<sys/time.h>\<sys/types.h>\<unistd.h>
- 参数：
	- nfds：监听的所有文件描述符当中最大的文件描述符+1
	- readfds,writefds,exceptfds：都是传入传出参数
		- 对应三种事件：读写和异常，
		- 是位图要操作位图就要有函数
	- timeout：超时时常
		- NULL：阻塞监听
		- 设置timeval：等待固定时间
		- 设置为0：非阻塞监听，检查描述符后立即返回，轮询
- 返回值：
	- 成功：所有监听集合中满足对应事件的总数
	- 失败：-1 errno
- 注意：
	- 优缺点：
		- 缺点
			1. 监听上限受文件描述符限制
			2. 检测满足条件的fd，自己添加业务逻辑提高小，提高了编码难度
		- 优点
			 1. 跨平台
- 范例：`mult_IO_server2.cpp`
#### fd_set函数
```cpp
void FD_CLR(int fd, fd_set *set);
int FD_ISSET(int fd, fd_set *set);
void FD_SET(int fd, fd_set *set);
void FD_ZERO(fd_set *set);
```
- 作用：设置fd_set类型的值
	- CLR：清除一个
	- ISSET：判断是否存在
	- SET：添加一个
	- ZERO：清空
- 头文件： \<sys/select.h>\<sys/time.h>\<sys/types.h>\<unistd.h>
- 参数：
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：`mult_IO_server2.cpp`
### poll
#### poll
```cpp
int poll(struct pollfd *fds, nfds_t nfds, int timeout);
```
- 作用：多路IO转接
- 头文件： \<poll.h>
- 参数：
	- fds：监听的文件描述符数组
		- ![](assets/Screenshot_20240327_191613.jpg)
			fd：待监听文件描述符
			events：待监听的文件描述符对应的监听事件
				POLLIN、POLLOUT、POLLERR
			revents：传入时，给一个0值，如果满足事件返回非0
	- nfds：监听数组的实际有效个数
	- timeout：超时时长，单位毫秒
		-1：阻塞等
		0：不阻塞
		\>0：等待指定毫秒数，如当前系统时间精度不够毫秒，向上取整
- 返回值：
	- 成功：返回监听事件的个数
	- 失败：-1
- 注意：
	- 优缺点：
		优点：自带数组结构，可以将监听事件集合和返回事件集合分开，可以扩展监听上限1024
		缺点：无法跨平台，只能在linux下用，无法直接定位满足监听事件的文件描述符
- 范例：`mult_IO_sever_poll.cpp`
### epoll
#### epoll_create：打开epoll文件描述符
```cpp
int epoll_create(int size);
```
- 作用：epoll文件描述符是一颗红黑树
- 头文件：\<sys/epoll.h>
- 参数：
	- size：创建红黑树的监听节点数量（仅供内核参考）
- 返回值：
	- 成功：非负的文件描述符，指向新创建的红黑树的根节点
	- 失败：-1
- 注意：
	- 优缺点：
		 高效，但不能跨平台
- 范例：`epoll_creator.cpp`
#### epoll_ctl：控制红黑树
```cpp
int epoll_ctl(int epfd, int op, int fd, struct epoll_event *event);
```
- 作用：控制创建出的红黑树
- 头文件：\<sys/epoll.h>
- 参数：
	- epfd：创建出的epoll文件描述符，epoll_create的返回值
	- op：对该监听红黑树所做的操作
		- EPOLL_CTL_ADD：添加fd到监听红黑树
		- EPOLL_CTL_MOD：修改fd在监听红黑树上的监听事件
		- EPOLL_CTL_DEL：将一个fd从监听红黑树上删除
	- fd：待操作的fd
	- event：本质epoll_event结构体的地址
		![](assets/Screenshot_20240327_212634.jpg)
		events：
			EPOLLIN、EPOLLOUT、EPOLLERR、
			EPOLLET（以ET模式监听 [[linux 网络编程#epoll的时间模型]]），使用方式
			EPOLLIN | EPOLLET
		data：联合体
			void \* ptr：
			int fd：传出参数，对应监听事件的fd
			uint32_t u32：不用
			uint64_t u64：不用
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：
#### epoll_wait
```cpp
int epoll_wait(int epfd, struct epoll_event *events, int maxevents, int timeout);
```
- 作用：阻塞监听
- 头文件：\<sys/epoll.h>
- 参数：
	- epfd：创建出的epoll文件描述符
	- events：==结构体数组==，传出参数，满足监听条件的那些fd结构体
	- maxevents：数组元素的总个数
	- timeout：超时时间
		-1：阻塞等
		0：不阻塞
		\>0：等待指定毫秒数，如当前系统时间精度不够毫秒，向上取整
- 返回值：
	- 成功：满足监听的总个数，可以用作循环上限
	- 失败：-1
- 注意：
- 范例：
### UDP
#### recvfrom：替换read
```cpp
ssize_t recvfrom(int sockfd, void *buf, size_t len, int flags, struct sockaddr*src_addr, socklen_t *addrlen);
```
- 作用：接收数据
- 头文件：\<unistd.h>
- 参数：
	- sockfd：socket的fd
	- buf：缓冲区地址
	- len：缓冲区大小
	- flags：0
	- src_addr：(sturct sockaddr\*)&addr 传出。对端地址结构
	- addrlen：传入传出
- 返回值：
	- 成功：接收数据字节数
	- 失败：-1
	- 对端关闭：0
- 注意：
- 范例：
#### sendto：替换write
```cpp
ssize_t sendto(int sockfd, void *buf, size_t len, int flags, struct sockaddr*src_addr, socklen_t addrlen);
```
- 作用：
- 头文件：\<unistd.h>
- 参数：
	- sockfd：socket的fd
	- buf：存储数据的缓冲区
	- len：数据长度
	- flags：0
	- src_addr：(sturct sockaddr\*)&addr 传入。目标地址结构
	- addrlen：地址结构长度
- 返回值：
	- 成功：写出数据字节数
	- 失败：-1
- 注意：
- 范例：