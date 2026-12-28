
==注：file 文件；dir 目录；nulldir 空文件夹；parm参数==

# 命令及 Linux 知识
## Linux 知识点
### 创建 Linux 系统环境
- Linux 系统包含部分
	- Linux 系统内核：调度 CPU，内存等
		- 系统级应用程序，出厂自带程序
		- Linux 系统
		CentOS，Ubuntu
		- 虚拟机：创建 linux 环境
		Vmware
	- 终端
		- 一切输入输出设备总称
		- Linux：虚拟终端，模拟输入输出
			- 内嵌了一个 shell：命令解释器
				- 如：date：显示日期
				- Cat  /etc/shells 查看有哪些 shell
				- Echo  shell 查看当前正在使用的命令解释器
### 快捷键
- Ctrl+p——上
- Ctrl+n——下
- Ctrl+b——左
- Ctrl+f——右
- Ctrl+d——del
- Ctrl+a——home
- Ctrl+e——end
- Backspace——backspace
- Ctrl+c——退出命令
- <font  color="red"  >table 键：补全命令和文件名</font>
- Ctrl+z——停止
- ctrl+l——清屏
- ctrl+shift+t——终端创建页面
	 alt+n——切换页面
- ctrl+shift+n——重新开一个新终端

###  类 Unix 系统根目录下的文件夹
- bin：存放可执行文件（二进制）
	/bin$  ./date 自己执行
	/bin $  date 编译器解析后执行
- boot ：开机引用程序
- dev ：设备
- etc ： 用户文件配置信息——passwd（密码）
- home ：查看所有用户，每个用户是一个文件
- lib：库路径
- root：管理员的家目录
### 常用路径
- ~：代表使用当前用户的文件夹（家目录），即"/home/username/"
- ==相对路径，绝对路径==
	- /: 从 / 目录开始描述的为绝对路径
		e.g.      cd  /home        ls  /user
	- ./: 从当前位置开始描述的路径为相对路径
		.  代表当前目录位置
- ..：上一级目录
###  文件权限及类型
- 文件权限
	- 表示方式
		-rw-rw-r--  1  user  group  size   time  name
		"-" ——文件类型
		"rw-"——文件权限，依次是人，组，其他人权限
		"1"——文件链接次数
		"user"——文件属于的用户
		"group"——文件属于的组
		"size"——文件大小
		"time"——文件创建时间
		"name"——文件名字
	- 创建
		- 421 方式
			=mode&~umask [[linux 系统编程#umask：指定掩码]]
- linux 文件类型
	- 真文件（需要在磁盘上开辟物理空间）
		"-"——普通文件
		"d"——目录文件
		"l" ——连接文件
		"c"——字符设备文件
	- 伪文件（不需要磁盘空间，只需要内存（缓冲区））
		"b"——块设备文件
		"p"——管道文件
		"s"——套接字
	" "——未知文件
### 文件大小
- M——兆
- b——块：磁盘中来的概念，512 个字节，是find的默认单位
- c——字节
- k——千字节
- G——千兆字节
### 软连接，硬连接
- 使用 ln（link）创建软硬链接 [[linux 系统编程#ln ：链接]]
	- 软连接：快捷方式
		1. <font  color="red"  >源文件使用绝对路径</font>创建软连接才能在任何地方使用
		2. 改变软连接权限，不会改变源文件权限
	- 硬链接：文件同步 ^hardlink
		1. 可以在任何地方使用
		2. 改变一个文件，其硬链接文件也会发生变化
		3.  硬链接的实现方式
			![](assets/Pasted_image_20230922204917_2.png) 
			操作系统给每个文件赋予唯一的 Inode，当有相同的 Inode 文件存在，彼此同步，硬链接文件与源文件都有相同的 Inode。 ^Inode
			1. 修改硬链接文件时：会修改所有 Inode 与其相同的文件；
			2. 删除硬链接文件时：将硬链接数减一
### 静态库，共享库
- ==注意：动静态库共存，优先使用动态库==
![](assets/库的理论.jpg)
#### 数据段合并和地址回填
- 地址回填：
	- 内存地址的位置是依据main函数来指定的，得到. o文件时，main函数的地址是 0，其他函数与main函数对应的关系依然存在，链接之后hello. o中的main地址被回填
	- 而动态库函数地址的确定是在发生运行后，只有动态库被加载后，该动态库地址才被确定，通常的方法是获取指令指针的值，加上一个偏移得到全局变量/函数的地址
![](assets/Pasted_image_20231012162814.png)
- 数据段合并：将内存的data段和bss段合并大小为 4k，将rodata段和text段合并大小为 4K 
![](assets/Pasted_image_20231012162829.png)

#### 静态库："\*. a"
- 特性：对空间要求较高，对时间要求较低
		 静态库在编译时，会被直接拷贝一份，复制到目标程序中，编译完成后，库文件就没有作用了，目标文件没有外部依赖，但会让目标程序体积增大
- 静态库制作 
	 步骤：
	 1. 头文件mylib. h：放函数定义，声明静态库所导出的函数
		```cpp
				 #ifndef _MYLIB_H_
				#define _MYLIB_H_
				void helloworld();
				int logtest(int a);
				#endif
		```
	 2源文件mylib. cpp：静态库中代码放.\#\include ". h"和函数内容
		```cpp
					#include<cmath>
					#include <iostream>
					#include <unistd.h>
					#include"mylib.h"
					using namespace std;
					void helloworld()
					{
							cout<<"welcome to the nightcity"<<endl;
					}
					int logtest(int a)
					{
							return (a*4);
					}
		```
		 3编译mylib. cpp生成mylib. o
		 4生成静态库 [[linux 系统编程#ar rcs：ar工具制作静态库]]
		 5编译mian. cpp链接生成静态库 [[linux 系统编程#^5d8a28]] 
		```cpp
					#include<iostream>
					#include"mylib.h"
					using namespace std;
					int main(){
							helloworld();
							std::cout<<logtest(1)<<std::endl;
							return 0;
					}
		```

#### 动态库："\*. so"
- 特性：对时间要求较高，对空间要求较低
		 编译时不会拷贝到目标文件中，只会存储指向动态库的引用，等程序运行时动态库才会被真正加载，不会影响目标程序体积，且同一份库可以给多给程序使用，但会使程序依赖外部环境
- 动态库制作
	步骤：
	 1，2 与静态库相同
	3. 编译mylib. cpp生成mylib. o（要生成与位置无关的代码）
		g++ -c mylib. cpp -o mylib. o -fPIC
	4. 制作动态库 [[linux 系统编程#^5d8a28]] 
	5. 编译可执行程序，指定可用动态库
- 可能出现错误：
	![](assets/Pasted_image_20231012153042.png)
	- 原因：
		链接器：工作于gcc/g++编译的链接阶段，工作时提供-l，-L
		动态链接器：工作于程序运行阶段，工作时要提供动态库所在目录
		（两者并无关系）
	- 解决方法：
		1. 改变环境变量export LD_LIBRARY_PATH=动态库路径 [[linux 系统编程#export：改变环境变量]]
			此方法想永久生效需在文件~/. bashrc中填入上面一行命令，然后重启终端/. .bashrc/source .bashrc
		2. 拷贝文件到自定义动态库/lib（标准c库所在路径）中
		3. 配置文件法
			1. sudo vi /etc/ld. so. conf
			2. 写入动态库绝对路径并保存
			3. 使配置文件生效：sudo ldconfig -v


## 终端命令
### 通常参数的含义
- -r：递归
- -a：all 即全部
-   \*\*\：通配符
	e.g.
	1. \* \*. cpp：文件后缀为 cpp 的所有文件
	2.  test.\*\*：文件名为 test 的所有文件
- 命令+&：后台运行
- -atime-ctime-mtime
	 atime——访问时间
	 ctime——内容改变时间
	 mtime——属性改变时间
- -f：强制执行
- -+\[命令]：出错仍然执行 ^-mean
- >：重定向
- >>：重定向写在文件末尾
- |：管道，将得到的内容执行命令
- 查看进程的具体信息 ^canshuhany
	- PPID：父进程id
	- PID：进程id
	- PGID：进程组id
	- SID：会话id
	- TTY：终端
		- tty：文字终端（无交互按钮，只能使用命令）
		- pts：虚拟终端
		- ？：无终端
### 查看
####  pwd：查看当前目录路径
#### ls ：查看文件
- ls   -l ——查看详细信息
- ls  -a/al ——显示隐藏文件 /详细信息
- ls  -d/dl ——显示目录/详细信息
- ls  -r/rl ——显示所有文件/详细信息
- ls  -l  -h——'-h'转换为人类可读，将文件大小信息转换为 k，G 等表示
#### cat：查看文件内容
- cat——只用 cat，读终端
- tac——倒着显示文件
#### more：查看文本内容（逐页）
- 空格——一页
- 回车——一行
#### head/tail：显示内容前/后 10 行
- head -n——显示前 n 行
- tail  -n——显示
#### tree：文件结构以树状图显示
- 将当前文件结构以树状表示（需要安装插件 [[linux 系统编程#安装插件]]）
#### stat：查看文件状态 (更详细)
- ![](assets/Pasted_image_20230922204257_2.png)
- stat  \[文件]
#### whoami/who：查看当前用户
#### which：查看指定命令所在路径
#### ==man: 查看帮助文档==
- man num \[查找内容]
	 查找在第num章的查找内容
- man man
	 查看目录
#### jobs：显示当前运行的shell
- 显示当前shell下正在运行用户的哪些作业（即后台作业）
#### od -tcx/-tcd：以16/10进制查看文件
- od -tcx \[文件]：用于查看文件中看不懂的那些符号
- ![](assets/Pasted_image_20230926205123_2.png)
	 这里的\0 在普通查看中是看不懂的
#### env：查看环境变量
#### readlink：查看软连接本身
#### ldd：查看程序链接的库
- ldd main
### 操作文件和文件夹
#### cd ：移动
- cd  .. ——移动到上一级目录
- 常用路径 [[linux 系统编程#常用路径]]
#### mkdir：创建文件夹
#### mkfifo：创建管道文件
#### touch：创建空文件
- touch  'xyz  abc'  或  touch  xyz\abc——创建文件名中含有空格的文件 ^space
#### rm ：删除
- rmdir  nulldir——删除空文件夹
	- rm  -r ——删除目录及里面的文件
	- rm -rf——强制删除
#### cp：拷贝
- cp  file  dir——把文件拷贝到目录中
- cp  file  file——用文件创建文件
- cp  -r  dir dir——拷贝目录加递归参数
- cp  -a——文件属性也会被拷贝
#### ln ：链接
- ln  \[参数]\[源文件或目录]  \[目标文件或目录]
	- ln  -s——软连接，其创建的大小为路径的字符串长度
		e.g.  ln  -s  file  file. s
	 - ln  ——不加参数硬链接
		e.g.  ln  file  file. h
#### chmod：修改文件属性
- 方式 1
	- chmod  u+x/u-x  file
	- 参数：u+x
		'u'——uer  /  'g'——group  /  'o'——other  / 'a'——all
		'+'增加权限  /  '-'去掉权限
		'x'文件权限 [[linux 系统编程#文件权限及类型]]
- 方式 2 ^421
	- chmod  471  file
	- 参数：471
		- <font color="red"> 'r'——4  /  'w'——2  /  'x'——1</font>
		-  '471'：
			4——user  'r--'
			7——group  'rwx'
			1——other  '--x'
#### chown：修改文件所有者和所属组
- sudo  chown  user: group  file
	通常需要加 sudo 才能改变文件所有者和组
#### umask：指定掩码
- umask
	 不加任何东西，查看目前的掩码，默认掩码为 0002
- 掩码：
	- 创建文件/修改文件属性时规则为：
		=mode&~umask/掩码+文件码<=666（文件默认不能执行）(创建)
		 e.g.：
		 umask 522
		 <font  color="red"  >创建文件</font>时想要全权限 777->777-522=255->244 (默认无法执行)
		 掩码+文件码<=777 (修改文件)
### 查找和检索
#### find：查找

- find  \[文件目录]\[参数]
	- -type：通过类型检索
		find  ./  -type  f
		f——普通文件
		其他文件类型 [[linux 系统编程#文件权限及类型]]
	- -name：通过名字检索
		find  ./  -name  '\*. jpg'
	- -maxdepth：检索深度
		find  ./  -maxdepth  1  -name  '\*. jpg'
	- -size：通过大小检索
		find  ./  -size  +20 M  -size  -50M
		查找大于（+） 20 和小于（-） 50 M的文件
		如果不写单位（M）则会使用find的默认单位块b（512 字节）文件大小单位 [[linux 系统编程#文件大小]]
	- -atime/-mtime/-ctime：根据时间查找
		find  ./  -ctime  0
		'-ctime' / '-atime' / 'mtime'：根据内容改变时间，根据访问时间，根据属性改变时间
		'0' / '+0' / '-0'：'-n'n天以内，'+n'n天前，'n'第n天
- find检索到的文件执行命令，==find的结果是一个集合，可以对其进行后续操作==
	1. ==find  \[文件目录]  \[参数]   -exec   ls  -l  {}  \\;==
		- 把找到的文件用命令执行
			"{}"——代表搜到的集合
			"ls  -l"——代表要执行的命令
			";"——要加
		- 当执行命令时如果想让其询问是否执行可将-exec换成-ok
	2. ==find  \[文件目录]  \[参数] | xargs  ls  -l==
		- 与 1 相比，通过使用管道实现，而不是-exec，会分片处理，性能要比-exec更好
		- xargs在文件名中含有空格时 [[linux 系统编程#^space]]，会将其误拆分（默认拆分依据为空格）最好不要创建有空格的文件
			解决方法：更改xargs的拆分依据
			find  ./  -maxdepth |  -type   f  -print0  |  xargs  -print0  ls  -l

#### grep：以文件内容搜索
- grep  \[参数]  \[pattern]  \[文件目录]
	- grep  -r -n 'jk'  ./  
		"-r"——递归参数
		"-n"——显示内容行数
		"pattern"——匹配内容
		"files"——文件目录
- ps  aux|grep  \[pattern]
	 在进程中寻找想匹配的内容，如果结果只有一条（这条是grep自己的）说明没有这个进程 ^ps
### 压缩与解压
#### tar：gzip压缩方式（linux特有）
- 文件后缀：. gz
- tar zcvf \[要生成的压缩包] \[压缩材料]
		- tar zcvf test. gz file1 file2
			1. 
				gzip ——压缩单个文件文件
				gunzip ——解压文件
				tar—— 打包文件
			2. 参数zcvf
				'z'——gz；
				'c'——creat；
				'v'——显示压缩过程
				'f'——file
	- tar zxvf \[解压文件]
		 解压gzip方式（"\*. gz"）压缩文件
#### tar：bzip2（linux特有）
- 文件后缀：. gz
- tar jcvf \[要生成的压缩包] \[压缩材料]
	与zcvf相同
- tar jxvf \[解压文件]
	解压bzip方式压缩（"\*. gz"）的文件
#### rar：rar方式 
- 文件后缀：. rar
- 命令：需要安装 [[linux 系统编程#^unrar]]
	- rar a -r \[压缩包名] \[原材料]
	- unrar x \[file]
#### zip：zip方式
- 文件后缀：. zip
- 命令：会显示压缩比
	- zip -r \[压缩包名] \[原材料]
	- unzip \[file]
#### ar rcs：ar工具制作静态库
- 文件格式：lib+\[库名]+. a
- ar rcs lib+\[库名]+. a \[原材料]
	 原材料：预处理汇编后的文件——“\*. o” [[linux 系统编程#^97d79e]]
- 常见错误：“archive has no index“ 静态库生成错误
### 进程
#### ps：用于监视后台进程的工作
- ps 不加任何参数
	 只调用当前与用户互动的进程
- ps aux 
	 显示没有控制终端的进程
	 "a"——all / "u"——uer /  "x"——executable（可执行的）
	 通常用法使用ps  aux获取所有进程，然后通过grep获取想要知道的相关进程
	 [[linux 系统编程#^ps]]
- ps ajx
	 可以获得关于PPID（父），PID（进程id），PGID（组id），SID（会话id），TTY（文字终端）等信息 [[linux 系统编程#^canshuhany]] 
- ps -Lf  进程id
	 查看进程中的线程号、可用 ^d83632
#### jobs：[[linux 系统编程#jobs：显示当前运行的shell]]
#### kill：杀死后台进程
- kill %PID
	 通过ps查看进程号
- kill %jobnum
	 通过jobs查看进程号
- kill -9
	 无条件退出
#### fg、bg：切换前后台进程
#### time：给出程序执行时间
- time 进程
	- 会给出三个结果
		real time
		user time：用户空间运行时间
		system time：内核空间运行时间
### 用户、用户组相关
#### 添加/删除用户和组
- sudo adduser name——添加用户
- sudo  addgroup groupname——创建组
- sudo  deluser  name——删除用户
- sudo  delgroup  name——删除组
#### passwd：设置密码
- sudo passwd \[用户名]
- root用户需要设置密码才能使用
### 网络
#### ifconfig：查看网卡信息
#### ping：检测与另一个主机的网络连接
#### nc：连接服务器测试
- nc IP 端口
### 其他
#### sudo +命令：通常需要以管理员权限运行的命令
- 使用sudo需要有sudo的权限，没有无法使用
- ==sudo  su==  ——切换为 root 用户（最高权限），exit 退出
-  添加/删除用户和组
	- sudo adduser name——添加用户
	- sudo  addgroup groupname——创建组
	- sudo  deluser  name——删除用户
	- sudo  delgroup  name——删除组
	- sudo  chown  user: group  file——改变用户和组 [[linux 系统编程#chown：修改文件所有者和所属组]]
	- sudo  apt-get  install \[安装软件名]—— [[linux 系统编程#安装插件]]
	- sudo aptitude show \[安装软件名]——查看软件信息（需要安装aptitude [[linux 系统编程#^aptitude]]）
#### top：文字版任务管理器
#### clear：清屏
- 也可用ctrl+l
#### alias：为命令起别名
- 如 alias pg='ps aux|grep'
#### echo：回显字符串
- 查看环境变量的值：echo $PATH
	 查看所有环境变量 [[linux 系统编程#env：查看环境变量]]
#### export：改变环境变量
- export LD_LIBRARY_PATH=./
	 改变动态库搜索地址
#### strace：可执行程序
- 跟踪可执行程序的系统调用的文件
#### ulimit：查看最大打开文件数目
- ulimit -a ——查看 openfile 对应的值
	- ulimit -n 4096 ——修改默认打开个数
	- cat  /proc/sys/fs/file-max ——查看电脑可打开最大文件个数，受内存大小影响、
## 工具
### vim 编辑器的使用
#### 基本知识
- vim三种模式：
	 命令模式
	 文本模式
	 末行模式![](assets/vim三种模式及切换.jpg)
#### vim命令
##### 终端的命令
- vi  a.c  +15 （打开并显示第几行）
- vi \[文件名]
	 用vi打开，没有会创建
##### 命令模式转换文本模式
- i——在光标前插入
- a——在光标后插入
- o——在光标的下一行插入
- s——删除光标处字符后插入
- I——在光标所在行首插入
- A——在光标所在行尾插入
- O——在光标的上一行插入
- S——删除光标所在行后插入
##### 光标移动
- 
	 h——左
	 j——下
	 k——上
	 l——右
	 0——移到行首，工作模式不变（I会变）
	 $——移到行尾，工作模式不变（A会变）
- 
	 M——移动到中间行
	 L——屏幕最后一行行首、
-  
	  \[行号]+G——移动到指定行
	  " : " 转换为末行模式->行号->回车
- 
	 gg——跳转到行首
	 G——跳转到行尾
- 
	 gg=G——自动对齐
- 
	 %——如果括号不在同一页会跳转到对应页，小中大括号对应
##### 复制/剪切粘贴
- 
	 x——剪切光标处字符且工作模式不变（s/S会变）
	 dw——剪切单词，光标在单词首字母来操作
	 d$/D——剪切光标到这一行后续全部
	 d0——剪切光标到这一行行首
	 r+\[替换的字符]——替换
	 dd——整行剪切
	 \[行数]+dd——多行剪切，光标要在最开始那一行
	 yy——复制一行
- 
	 p/P——光标下/上一行粘贴
- 
	 v进入可视模式->光标挪移选中区域->d/y——剪切/复制
##### 查找替换
- 查找
	- 命令模式下：
		 1. /+ \[查找单词]->回车->n下一个、N上一个
		 2. 光标在查找单词处->\*下一个、\ #上一个
- 替换
	 - 末行模式下：
		 1. 单行替换：s /\[要替换的单词]/\[替换成的单词]/g，光标要在替换行上
		 2. 所有替换：%s /\[要替换的单词]/\[替换成的单词]/g
		 注：不加/g，只会替换有这个单词的每行的第一个这个单词
##### 其他
- 命令
	 ctrl+p——呼出上一条执行的命令（末行模式）
	 ctrl+n——下一条命令（末行模式）
- 撤销
	 u——撤销
	 ctrl+r——反撤销
- 分屏
	 sp——分横屏（末行模式）
	 vsp——分竖屏（末行模式）
	 ctrl+ww——切换不同屏
	 qall——退出分屏（末行模式）
- manpage
	 K——光标要在查找的单词上
	 number+K——查找对应卷
- 
	 \[+d——查看宏定义 [[C++语法#^b322a4]]
- 
	 !+终端命令——在终端中执行命令（末行模式）
##### 多行注释和取消注释
- vim多行内容批量注释：
	 1. vim打开文档，光标放在批量注释行的首行第一字节。
	 2. 按v进入，进入VISUAL模式。
	 3. 按“ctrl+v”进入VISUAL BLOCK模式。
	 4. 按大写“I”进入可编辑模式。
	 5. 在光标所在位置插入#，然后双击“Esc”，实现行批量注释要求。
- vim多行内容批量取消注释：
	 1. ctrl + v 进入块选择模式，选中你要删除的行首的注释符号，注意// 要选中两个。
	 2. 选好之后按d即可删除注释。

### gcc/g++：编译器
==（要先安装gcc/g++编译器） [[linux 系统编程#^bianyiqi]] ==
- g++/gcc \[. c, . cpp等可编译文件] -o \[编译后可执行文件名]
#### gcc/g++编译流程
- 
	 预处理->编译 ->汇编->链接 
	 
	 预处理
		 gcc/g++ -E "\*. c/\*. cpp" -o "\*. i"
		 展开宏，头文件，替换条件编译，删除注释空行，空白
	 编译 
		 gcc/g++ -S "\*. i" -o "\*. s" 
		 检查语法规范，消耗时间和资源最多 
	 汇编
		 gcc/g++ -c "\*. s" -o "\*. o"
		  将汇编指令翻译成机器指令
	 链接（无参数）
		 gcc/g++ "\*. o" -o \[执行文件名] ^97d79e
#### 参数
- 
	 -o：指定生成文件名称
	 -I：指定头文件所在位置
	 -c：只做预处理汇编，得到二进制文件
	 -g：编译时添加调试文件，用于gdb调试
	 -O0/O1/O2/O3：编译优化，数越大优化越多
	 -Wall：显示所有警告信息
	 -D：注册宏，向程序中动态注册宏定义（用于宏开关）[[C++语法#^e26a3c]]
	 - 库相关
		 -l：指定链接库名
		 -L：指定链接库的路径 （-l，-L为链接过程提供参数）
			 g++ main.cpp -o main -L/path/to/library -lmylib
		 -fPIC：生成与位置无关的代码 （原因： [[linux 系统编程#数据段合并和地址回填]]），用于动态库 
		 -shared：生成动态库
			 g++ -shared -o \[lib+库名+. so] \[材料] ^5d8a28
#### eg
- g++ hello. c add. c sub. c div1. c -o a.out
	 文件连续编译，可以hello里放声明，其他里放内容 ^concpl
### gdb调试工具
#### 基本
- 条件：
	 编译时需要添加调试文件
	 e.g.：g++ -g mian. cpp -o main
- 调用：
	- 终端
		gdb+\[调试程序]
		 e.g.：gdb ./a.out
	- gdb中
		file+经过调试的文件
#### 参数
- 设置
	 l/list+\[行数]：从第几行显示源码，l显示下一页
	 b/break+\[行数]：在第几行设置断点
		 b 41 if i=5：设置条件断点，i=5 时在 41 行停下
	 set args+\[变量]：设置变量
- 调试
	 r/run：运行程序，可以直接查找段错误出现位置
	 n/next：执行下一步（越过函数）
	 s/step：执行下一步（进入函数）
	 until+\[行数]：运行到第几行结束
	 finish：执行完当前函数
	 c/continue：继续执行断点后续指令
	 q/quit：退出gdb

- 查看
	 info b：查看断点信息表
	 p/print+\[变量名]：查看变量的值
	 ptype：查看变量类型
	 bt/backtrace：列出当前程序还存在的栈帧
		 栈帧：随着函数调用而在stack上开辟的一片内存空间，用于存放函数调用时产生的局部变量和临时值
	 f/frame+\[栈帧编号]：切换栈帧
	 display+\[变量]：设置跟踪变量
	 undisplay+\[变量编号]：取消跟踪
#### gdb调试fork
- gdb只能跟踪一个进程，默认跟踪父进程，要改变需要在fork调用前，使用指令更改：
	 set follow-fork-mode child：命令设置在fork后跟踪子进程
	 set follow-fork-mode parent：命令设置在fork后跟踪父进程
#### 常见错误
- “no debugging symbols found in gdbt”——无调试表
### makefile：管理项目
#### 基本
- 命名：makefile/Makefile
	 系统可以识别，直接make就能执行
- 原则：
	 若想生成目标，检查规则中的依赖条件是否存在，如果不存在，则寻找是否有规则用来生成改依赖条件
#### 规则
- 格式：
	 目标：依赖条件
	 （一个tab）命令
	 例：
		hello:hello.c
			g++ hello.c -o hello
- 原则：
	 1. 目标的生成时间必须晚于依赖条件的时间，否则更新（文件连编将编译和链接分开编写，因为编译最耗时间 [[linux 系统编程#^concpl]]）
	 2. 依赖条件不存在，找寻新规则去生成依赖条件（最终目标放最前面）或者用ALL指定最终目标
		e.g： ALL: 最终目标
- 无依赖规则
	- 例：
		 clean:
			 -rm -rf $(obj) a.out [[linux 系统编程#^-mean]]
	- 使用：make clean
- 模式规则 ^modlerule
	1. 自动选择
		%.o:%.c
		 g++ -c $< -o %@（以此取出来执行模式规则）
	2. 静态模式规则
		 $(obj):%.o:%.c
			 g++ -c $< -o %@（用obj的值来比对模式规则）
#### 两个函数
- src=$(wildcard ./\*. c)
	 匹配当前工作目录下的所有. c文件，将文件名组成列表，赋值给变量src。也就是src=add.c sub.c div1.c ...
- obj= $(patsubst %.c,%.o,\$(src))
	 将参数 3 中包含参数 1 的部分替换为参数 2（两个%的内容相同），也就是obj=add.o sub.o div1.o
#### 3个自动变量
- $@：
	在规则命令中表示规则中的目标
- $^：
	在规则命令中表示规则中的所有依赖
- $<：
	规则命令中表示规则中的第一个依赖条件，若该变量应用在模式规则中，可将依赖条件列表的依赖依次取出，套用模式规则 [[linux 系统编程#^modlerule]]
#### 使用makefile
- make使用
- 伪目标：让文件中同名文件不影响指令
	.PHONY：clean ALL
- 参数
	-f：指定makefile文件（文件名不用再是makefile/Makefile）
	-n：尝试运行的结果
	
# 系统函数
## 读写
### perror：打印错误
```cpp
void perror (const char  * s);
```
- 作用 ：相当于打印函数与 ==char strerror (int errnum)==结合，打印括号中的字，并把把出错的原因展示出来。
- 头文件：<stdio.h>
- 范例：
	perror ("open argv 1 error")
	'open argv 1 error : No such file or directory'
### open：打开文件
```cpp
int open(const char *pathname, int flags);
int open(const char *pathname, int flags, mode_t mode);
```
- 作用：打开文件
- 头文件：\<sys/types.h> \<sys/stat.h> \<fcntl.h>
- 参数：
	- pathname：文件路径
	- flags：
		- 读写属性（必选）
			 O_RDONLY：只读方式
			 O_WRONLY：只写方式
			 O_RDWR：可读可写方式
		- 其他属性（可选）
			 O_APPEND：从文件末尾写
			 O_CREAT：如果没有就创建文件，要指定mode
			 O_EXCL：文件存在返回错误信息，可以测试文件是否存在
			 O_TRUNC：原本内容清空，重新写入
			 O_NONBLOCK：使用非阻塞方式打开 [[linux 系统编程#阻塞，非阻塞]]
	- mode：创建用参数 8 进制文件，可以用"421"来建立 [[linux 系统编程#^421]]
- 返回值：
	- 成功：返回文件标识符fd [[linux 系统编程#文件描述符 fd]]
	- 失败：-1
- 注意：
	常见错误：
		1. 打开文件不存在
		2. 以写方式打开只读文件（无对应权限）
		3. 以只写方式打开目录
- 范例：`mycp.cpp`
### close：关闭文件
```cpp
int close(int fd);
```
- 作用：关闭文件
- 头文件：\<unistd.h>
- 参数：
	- 已打开文件描述符fd [[linux 系统编程#文件描述符 fd]]
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：`mycp.cpp`
### read：读文件 
```cpp
ssize_t read(int fd, void *buf, size_t count);
```
- 作用：读文件
- 头文件：\<unistd.h>
- 参数：
	- fd：文件描述符 [[linux 系统编程#文件描述符 fd]]
	- buf：存数据的缓冲区 [[linux 系统编程#^buffer]]
	- count：缓冲区大小
- 返回值：
	- 成功：
		 \>0：读到的字节数
		 0：读到了文件尾
	- 失败：
		 -1
		 -1，且error设置为EAGAIN|EWOULDBLOCK：非阻塞文件未读到内容
- 注意：系统调用唯一读函数
- 范例：`mycp.cpp`
### write：写文件
```cpp
ssize_t write(int fd, const void *buf, size_t count);
```
- 作用：写文件
- 头文件：\<unistd.h>
- 参数：
	- fd：文件描述符 [[linux 系统编程#文件描述符 fd]]
	- buf：存数据的缓冲区 [[linux 系统编程#^buffer]]
	- count：存入数据量（每次读到的量不大于缓存区大小，如果读到的量n小于缓冲区大小，用n）
- 返回值：
	- 成功：
		 返回实际写入数据量
	- 失败：-1
- 注意：系统调用唯一写函数
- 范例：`mycp.cpp`
### exit：退出
```cpp
exit (1);
```
- 作用：退出，当执行出错即可使用其退出；
- 头文件<stdlib.h>
## 文件操作
### fcntl：改变打开文件属性
```cpp
int fcntl (int fd, int cmd,.../\*arg\*/);
```
- 作用：改变已经打开文件的访问控制属性
- 头文件：\<unistd.h> \<fcntl.h>
- 参数：
	- fd：文件描述符
	- cmd：命令
		- F_GETFL：获取文件状态
		- F_SETFL：设置文件状态
		- F_DUPFD：设置重定向 [[linux 系统编程#fcntl实现dup]]
	- .../\*arg\*/：可变参数，根据命令来决定后续参数
- 返回值：
	 成功：flags 说明 [[linux 系统编程#位图]]
	 失败：-1
- 范例：见 `fcntldemo. cpp`
	 e.g.：
	```cpp
	int  flags=fcntl (fd, F_GETFL);
	flags | =O_NONBLOCK;
	int ret=fcntl (fd, F_SETFL, flags);
	```
### lseek：修改文件偏移量
```cpp
off_t lseek (int fd, off_t offset, int whence)
```
- 作用：修改文件的偏移量（读写位置），对应库函数（fseek）
- 头文件：\<sys/types.h>  \<unistd.h>
- 参数：
	- fd：文件描述符
	- offset：文件偏移量（矢量值：前或后）
	- whence：设置偏移起始位置
		SEEK_SET——文件起始位置
		SEEK_CUR——文件当前位置
		SEEK_END——文件末尾位置
- 返回值：
	 成功：一定是从文件起始位置的偏移长度
	 失败：返回-1，设置errno
- 应用：
	- ==文件的“读”，“写”使用同一偏移位置==
	- 使用lseek获取，拓展文件的大小，见 `myfilesize. cpp` 
		1. 获取：lseek (fd, 0, SEEK_END); 
			位置放到末尾，偏移量设为 0，会返回文件起始位置到末尾的偏移量，即大小
		2. 拓展：lseek (fd, 拓展大小, SEEK_END);(不是正规方式，正规方式 [[linux 系统编程#truncate：拓展文件到指定长度]] )
			1. 将起始位置放在文件末尾，偏移量设为想要拓展的大小。
			2. 但要想真正扩展，要引起IO操作，随便写点啥，文件大小=拓展大小+写下的字符数目。
			3. 但只会在最后有写下的字符，前面拓展的会是文件空洞, 即"\0" 想让所有拓展都变为文件空洞：write (fd,"\0", 1)
- 范例：
	 lseek (fd, 0, SEEK_SET);
	 见 `lseekdemo. cpp`
### stat/lstat：获取文件属性
```cpp
int stat (const char *path, struct stat *buf)
int lstat (const char *path, struct stat *buf)
```
- 作用：获取文件属性
- 头文件：\ <sys/types.h>  \<unistd.h> \<sys/stat.h>
- 参数：
	- path：文件路径
	- buf：是一个传出参数，包含查询文件的属性 [[linux 系统编程#^outparm]]
		- ![](assets/struct_stat.jpg)
		- st_mode：文件的访问权限有可用的宏函数，用来获取文件类型或访问权限，也可以通过位图来进行获取
		![](assets/stat得到的st_mode可用宏函数.jpg)
		S_ISREG——普通文件
		S_ISDIR——目录文件
		S_ISFIFO——管道文件
		S_ISLINK——软连接
		![](assets/Pasted_image_20231007213337_1.png)
		S_IFMT——掩码，与s_mode相与可获得类型：
		例：通过位图得到类型 ![](assets/Pasted_image_20231007213701_1.png)
		![](assets/Pasted_image_20231007213403_1.png)
		除了类型还可以得到的信息：
		uid，gid，vtx——黏着位 [[linux 系统编程#^special]]
		其他代表u,g,o的权限
- 返回值：
	- 成功：0
	- 失败：-1
- 注意:
	 默认stat可以“穿透“号连接，所以当使用s_mode的宏函数判断软连接时，会判断软连接指向的文件, ==如果不想其“穿透“，则需要换函数lstat==
- 范例：见 `statdemo. cpp`
### access：查看文件是否存在或拥有权限
```cpp
int access (const char *pathname, int mode)
```
- 作用：测试指定文件是否存在/拥有某种权限
- 头文件：\<unistd.h>
- 参数：	
	- pathname：带拓展的文件路径
	- mode：
		 F_OK 文件存在
		 R_OK 文件可读
		 W_OK 文件可写
		 X_OK 文件可执行
- 返回值
	- 成功：0
	- 失败：-1
- 注意
- 范例：`accessdemo`
### chmod：修改文件访问权限
```cpp
int chmod (const char *pathname, mode_t mode)
```
- 作用：修改文件的访问权限
- 头文件：<sys/stat.h>
- 参数：
	- pathname：带拓展的文件路径
	- mode：可通过 -421 码来设置 [[linux 系统编程#^421]]
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：int fchmod (int fd, mode_t mode)
- 范例：`chmoddemo`
### truncate/ftruncate：拓展文件到指定长度
```cpp
int truncate (const char \*path, off_t length)
int ftruncate(int fd, off_t length)
```
- 作用：拓展文件到指定长度
- 头文件：\<sys/types.h>  \<unistd.h>
- 参数
	- path：带拓展的文件路径
	- length：文件长度
	- fd：文件描述符
	- off_t：文件大小
- 返回值：
	 成功：0
	 失败：-1
- 注意：
	1. path是const所以文件必须存在，也就是无法创建文件
	2. 需要写权限才能拓展（该函数相当于向文件里写数据）
- 范例：
	 truncate ("t", 600);
	 - 见 `trucdemo.cpp`
### link：为文件创建硬链接
```cpp
int link(const char *oldpath, const char *newpath)
```
- 作用：为已经存在的文件创建目录项（硬连接 [[linux 系统编程#^hardlink]]）
- 头文件：\<unistd.h>
- 参数：
	- oldpath：旧文件路径
	- newpath：新文件路径
- 返回值
	- 成功：0
	- 失败：-1
- 注意
- 范例：`mymv.cpp`
### unlink：为文件断开硬链接
```cpp
int unlink (const char *pathname)
```
- 作用：断开硬连接
- 头文件：\<unistd.h>
- 参数：
	-  pathname：文件路径
- 返回值
	- 成功：0
	- 失败：-1
- 注意：
	 linux下文件删除机制，不断将硬链接数-1，直至减到 0 为止，无目录项对应的文件，将会被操作系统择机释放。
	 意味着，删除文件，==只是让文件具备了被释放的条件==
	 如果文件的硬链接数到 0 了，没有dentry对应，但文件不会马上被释放，要等到所有打开该文件的进程关闭该文件，系统才会挑时间将文件释放掉。
- 范例：`unlinkdemo.cpp`
### symlink：为文件创建软连接
```cpp
int symlink (const char *target, const char *linkpath)
```
- 作用：为文件创建软连接
- 头文件：\<unistd.h>
- 参数：
	 - target：创建连接的文件
	 - linkpath：软连接文件路径
- 返回值：
	- 成功：0
	- 失败：-1
- 注意
- 范例：`symlinkdemo.cpp`
### readlink：读取软连接本身
```cpp
ssize_t readlink(const char *pathname, char *buf, size_t bufsiz)
```
- 作用：读取符号连接文件本身内容，得到连接所指文件名
- 头文件：\<unistd.h>
- 参数：
	- pathname：目标文件路径
	- buf：缓冲区
	- bufsiz：缓冲区大小
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：无法像read一样用while来持续阅读，如果缓冲区不够大，路径会被截断
- 范例：`symlinkdemo.cpp`
### rename：重命名
```cpp
int rename(const char *oldpath, const char *newpath)
```
- 作用：重命名一个文件
- 头文件：\<stdio.h>
- 参数：
	- oldpath：旧文件路径
	- newpath：新文件路径
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：`renamedemo.cpp`
### umask：重设文件掩码
```cpp
mode_t umask(mode_t mask)
```
- 作用：改变文件掩码，可用于守护进程 [[linux 系统编程#守护进程]]
- 头文件：\<unistd.h><sys/stat.h>
- 参数：文件421码
- 返回值：总是成功
- 注意：
- 范例：
## 目录操作 
[[linux 系统编程#文件，目录权限]]
### getcwd：获取当前工作目录
```cpp
char *getcwd(char *buf, size_t size)
```
- 作用：获取当前工作目录
- 头文件：\<unistd.h>
- 参数：
	- buf：工作目录复制到的数组
	- size：数组长度
- 返回值：
	- 成功：
		1. 工作目录位置
		2. buf中也会复制工作目录位置
		3. 路径超过数组长度返回NULL
	- 失败： NULL
- 注意：库函数
- 范例：`cwddemo`
### chdir：改变工作目录
```cpp
int chdir(const char *path)
```
- 作用：改变当前进程工作目录
- 头文件：\<unistd.h>
- 参数：
	- path：改变位置
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：`cwddemo`
### opendir：打开一个目录
```cpp
DIR *opendir(const char *name)
```
- 作用：根据传入文件名打开一个目录
- 头文件：\<sys/types.h>\<dirent.h>
- 参数：
- 返回值：
	- 成功：目录标识符（对比文件标识符）
	- 失败：NULL
- 注意：库函数
- 范例：`mylc.cpp`
### closedir：关闭一个目录
```cpp
int closedir(DIR *dirp)
```
- 作用：关闭打开的目录
- 头文件：\<sys/types.h>\<dirent.h>
- 参数：
	- dirp：目录标识符
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：库函数
- 范例：`mylc.cpp`
### readdir：读取目录
```cpp
struct dirent *readdir(DIR *dirp)
```
- 作用：读取目录
- 头文件：\<sys/types.h>\<dirent.h>
- 参数：
	- dirp：目录标识符
- 返回值：
	- 成功：
		1. 目录项结构体指针 [[linux 系统编程#^dentry]]
		2. 空返回NULL
	- 失败：NULL
- 注意：库函数
- 范例：`mylc.cpp`
### rewinddir：回卷目录至起始位置
```cpp
void rewinddir(DIR *dirp)
```
- 作用：回卷目录读写位置至起始
- 头文件：\<sys/types.h>\<dirent.h>
- 参数：
	- dirp：目录标识符
- 返回值：无
- 注意：库函数
- 范例：`mylc.cpp`
### telldir/seekdir：获取/修改目录读写位置
### scandir()：读取目录内容
```cpp
int scandir(const char *dirp, struct dirent ***namelist, int(*filter)(cont struct dirent *), int (*compar)(const struct dirent **, const struct dirent **))
```
- 作用：读取目录内容，一个函数替代了前面一系列的函数
- 头文件：\<dirent.h>
- 参数：
	- dirp：目录标识符
	- namelist：二维目录结构体的地址目
	- filter：过滤器，无需要传NULL
	- compar：比较器，也就是目录的排序方式，一般就alphasort——没有括号
- 返回值：
	- 成功：返回目录内文件的数量
	- 失败：-1
- 注意：
- 范例：`web_server.cpp`
## 重定向
### 原理
- 相当于让两个文件的文件描述符指向同一个value，在任意一个文件里写东西都会跑到同一个文件里
![](assets/重定向.jpg)
### dup：用一个新的文件描述符复制旧的文件描述符
```cpp
int dup(int oldfd);
```
- 作用：用一个未被使用的文件描述符复制旧的文件描述符
- 头文件：\<unistd.h>
- 参数：
	- oldfd：旧文件描述符
- 返回值：
	- 成功：返回新文件描述符
	- 失败：-1
- 注意：
- 范例：`dupdemo.cpp`
### dup2：用指定描述符复制旧描述符
```cpp
int dup2(int oldfd, int newfd);
```
- 作用：
	 1. 用指定描述符复制旧描述符
	 2. 执行结果为参数 2 指向参数 1
- 头文件：\<unistd.h>
- 参数：
	 - oldfd：旧文件描述符 
	 - newfd：新文件描述符
- 返回值：
	- 成功：返回newfd
	- 失败：-1
- 注意：
	- 如果oldfd无效，调用失败，不会关闭newfd
	- oldfd有效，newfd的value与oldfd相同 [[linux 系统编程#文件描述符fd]]]
- 范例：`dup2demo.cpp`
### fcntl实现dup
```cpp
fcntl(fd, F_DUPFD, 0)
```
- cmd：F_DUPFD
	 - 第三个参数
		  1. 参数如果已经被占用，所以使用文件描述表中可用的最小文件描述符返回（dup功能）
		  2. 参数如果未被占用，返回=7 的文件描述符（dup2功能）
## 进程
### fork：创建子进程
```cpp
pid_t fork(void);
```
- 作用：创建一个子进程
	 ![](assets/fork原理.jpg)
	 当代码执行到fork时，会创建一个子进程，子进程执行fork之后的代码并返回一个 0，父进程则返回子进程的pid
- 头文件：\<unistd.h>
- 参数：无
- 返回值：
	- pid_t（一个整数）
		- 成功：子进程返回 0，父进程返回子进程id
		- 失败：父进程返回-1，不创建子进程
	
- 注意：
	1. 子进程中有完整代码，但没有机会执行fork之前的代码，但之后的可以
	2. ==重点==：循环创建多个子程序可以看作是同时产生的，用sleep时，sleep的时间应当累加 `creat_n_child_process.cpp`
	3. 调试产生子进程的程序 [[linux 系统编程#gdb调试fork]]
	4. 子进程输出的东西跑到终端执行命令行上：父进程比子进程先结束，父进程结束后就是bash，子进程输出内容就跑到终端执行命令行上了。
- 范例：`forkdemo.cpp`
### getpid/getppid：获得进程id/父进程id
```cpp
pid_t getpid(void);
pid_t getppid(void);
```
- 作用：获得进程id/父进程id
- 头文件：\<unistd.h>
- 参数：无
- 返回值：
	- 成功：返回当前进程的pid
	- 失败：不会失败
- 注意：
- 范例：`forkdemo.cpp`
### getpgid：获取进程组id
```cpp
pid_t getpgid(pid_t pid);
```
- 作用：获取进程组id
- 头文件：\<unistd.h>
- 参数：
	 pid：进程id，0的话传当前进程id
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：
### exec函数族：创建子进程后用其执行另外一个程序
```cpp
int execl(const char *path, const char *arg, ...);
int execlp(const char *file, const char *arg, ...);
int execvp(const char *file, const char *argv[])
```
- 作用：创建子进程后用其执行另外一个程序
	 ![](assets/exec原理.jpg) 将当前进程的.text和.data段替换为加载程序的.text和.data段，然后让进程从新的.text段的第一条指令开始执行，但进程id不变，换核不换壳。
- 头文件：\<unistd.h>
- 参数：
	 path/file：
		 execl：输入完整路径（执行自己的程序）
		 execlp：借助环境变量搜索文件名（执行系统命令）
	arg：
		 execl/execlp：可变参数，在参数写完后要加一个NULL代表参数输入完毕
		 execvp：将原来的多个参数变为，数组，字符数组中的内容与execlp中需要写的内容一致
- 返回值：
	 执行成功不返回，只在失败时失败：-1
- 注意：
	1. 库函数，只有execve是系统函数
	2. arg的第一个参数式argv\[0],以为这其第一个参数还应该是需要执行的命令：
		 execlp("ls","ls","-r",NULL);
- 范例：`execdemo.cpp`
### wait：回收任意一个子进程
```cpp
pid_t wait(int *status)
```
- 作用：
	 1. 阻塞等待子进程退出
	 2. 回收子进程残留资源
	 3. 获取子进程结束状态PCB（退出原因）
- 头文件：\<sys/types.h><sys/wait.h>
- 参数：
	- NULL：不关心子进程返回参数，只等待子进程结束
	- status：为传出参数 [[linux 系统编程#^outparm]]
		- 可以借助宏函数判断子进程是否正常退出，获取子进程退出返回值。
			1. 
				WIFEXITED(status)：正常退出为真
				WEXITSTATUS(status)：获取正常退出返回值
			2. 
				WIFSIGNALED(status)：异常退出为真，所有异常终止都是因为信号
				WTERMSIG(status)：获取异常退出杀死进程的信号
			3.
				WIFSTOPPED(status)：阻塞，被挂起为真
				WSTOPSIG(status)：查看是什么信号导致挂起
				WIFCONTINUED(status)：查看是什么信号导致继续
- 返回值：
	- 成功：成功回收的子进程pid
	- 失败：-1（当没有子进程时，回收失败）
- 注意：
- 范例：`waitdemo.cpp`
### waitpid：可设置非阻塞的wait
```cpp
pid_t waitpid(pid_t pid, int *status, int options)
```
- 作用：可设置非阻塞的wait,回收指定子进程
- 头文件：\<sys/types.h><sys/wait.h>
- 参数：
	 pid：指定某个进程回收
		 -1：任意子进程
		 >0：指定子进程
		 >0：同组所有子进程
		 <-1：回收指定进程组内任意子进程(符号加进程组编号，-1003)父进程会拿自己的进程id命名进程组id
		 ![](assets/进程组.jpg)
	 status：传出参数，与wait中的status一致，获得子进程的结束信息
	 options：
		 WNOHANG：wait为设置非阻塞
		 0：阻塞
	wait(-1,&status,0)=wait(&status)
- 返回值：
	- >0：成功回收的子进程pid
	- 0：设定为WNOHANG且没有子进程结束，也就是没回收成功
	- -1：-1
- 注意：
	 1. wait/waitpid一次都只能回收一个子进程
	 2. 回收多个加while `recall_n_child_process.cpp`
- 范例：`waitpiddemo.cpp`
### pipe：创建并打开管道
```cpp
int pipe(int pipefd[2]);
```
- 作用：创建并打开管道
- 头文件：\<unistd.h>
- 参数：
	- fd\[0]：读端
	- fd\[1]：写端
- 返回值：
	- 成功：0
	- 失败：-1，设置errno
- 注意：
	1. ![](assets/管道使用.jpg)
		想要哪一方写或读，就要先关闭他的读或写
	2. [[linux 系统编程#^piperw]]

- 范例：`pipedemo.cpp`
### mkfifo：创建命名管道
```cpp
int mkfifo(const char *pathname, mode_t mode)
```
- 作用：创建命名管道
- 头文件：\<unistd.h>
- 参数：\<sys/types.h>\<sys/stat.h>
	 pathname：文件路径
	 mode：可以参考 [[linux 系统编程#open：打开文件]] 的mode，指定管道不存在可以用这个参数创建管道
- 返回值：
	- 成功：0
	- 失败：-1 设置error
- 注意：库函数
- 范例：
	 创建：`mkfifo_demo.cpp`
	 读写：`fifo_r_demo.cpp`、`fifo_w_demo.cpp`
### mmap：内存映射
```cpp
void *mmap(void *addr, size_t length, int prot, int flags, int fd, off_t offset);
```
- 作用：创建共享内存映射区
- 头文件：\<sys/mman.h>
- 参数：
	 addr：指定映射区的首地址，NULL系统自动分配
	 length：共享内存映射区大小（小于等于文件大小）
	 prot：共享内存映射区读写属性
		 PROT_READ（读），PROT_WRITE（写），PROT_READ|PROT_WRITE（读写）
	 flags：标注共享内存共享属性
		 MAP_SHARED：对内存修改会反应到磁盘
		 MAP_PRIVATE：对内存修改不会反应到磁盘
		 MAP_ANONYMOUS：匿名映射 [[linux 系统编程#^62807a]]
	 fd：用于创建共享内存映射区的那个文件的文件描述符
	 offset：偏移位置。默认 0，表示映射文件全部。必须是 4k的整数倍
- 返回值：
	- 成功：映射区的首地址（c++需要强转为对应的指针(char*)）
	- 失败：MAP_FAILED（void*(-1)）,error
- 注意：
	 1. 使用为0的文件创建非0文件大小的映射区，会出现：总线错误，信号为SIGBUS ![](assets/mmap错误.jpg)
	 2. 使用为0的文件，实际制定0大小的映射区，出现错误：“invalid argument”
	 3. 
		（1）打开文件指定readonly，映射区prot指定read and write，出现错误：“invalid argument”
		（2）打开文件指定readonly，映射区prot指定read，不会出错，但使用创建出的映射区指针做写操作会出现段错误。
		（3）打开文件指定writeonly，映射区prot指定write，出错：“permission denied”————在映射时会读文件
	 4. 创建映射区需要读权限，当访问权限为MAP_SHARED，mmap的读写权限要<=文件的open权限，只写不行
	 5. 文件描述符在创建完后即可关闭，后续用地址访问
	 6. offset必须是4096的整数倍（MMU映射的最小单位是4k [[linux 系统编程#==MMU==（1page：4K）]]）
	 7. 对申请的内存，不能进行越界访问
	 8. 如果对申请的内存进行++操作，mumap无法回收，因为地址不一样了
	 9. 映射区访问权限为私有（MAP_PRIVATE），对内存所做所有修改只对内存有效，不会反映到磁盘上
	 10. 当映射区的访问权限为MAP_PRIVATE，只需要open文件时有读权限，用于创建映射区（不会改变物理磁盘上的内容）[[linux 系统编程#内存、磁盘]]
- 范例：`mmap_demo.cpp`
	 - 保险调用方式
		  1. open("文件名",O_RDWR)
		  2. mmap(NULL,有效文件大小,PROT_READ|PROTWRITE,MAP_SHARED,fd,0)
### munmap：释放映射区
```cpp
int munmap(void *addr, size_t length)
```
- 作用：释放映射区
- 头文件：\<sys/mman.h>
- 参数：
	 addr：mmap的返回值
	 length：映射区大小
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：`mmap_demo.cpp`
## 会话
### getsid：获取进程所属会话id
```cpp
pid_t getsid(pid_t pid);
```
- 作用：获取进程所属会话id
- 头文件：\<unistd.h>
- 参数：
	 pid：进程编号，0的话传当前进程会话id
- 返回值：
	- 成功：会话id
	- 失败：-1
- 注意：
- 范例：
### setsid：创建一个会话
```cpp
pid_t setsid(void);
```
- 作用：创建一个会话，并以自己的id设置进程组id，同时也是新会话的id
- 头文件：\<unistd.h>
- 参数：无
- 返回值：
	- 成功：会话id
	- 失败：-1
- 注意：
- 范例：`setsid_demo.cpp`
## 信号
### kill：发送信号
```cpp
int kill(pid_t pid, int sig);
```
- 作用：向进程发送信号
- 头文件：\<sys/types.h>\<signal.h>
- 参数：
	 pid：
		 pid>0：发送信号给指定进程
		 pid=0：发送信号给与调用kill函数进程属于同一进程组的所有进程
		 pid<-1：取|pid|发送给对应进程组 [[linux 系统编程#waitpid：可设置非阻塞的wait]]
		 pid=-1：发送给进程有权限发送的系统中所有进程
			 权限保护：普通用户基本规则：发送者实际或有效用户id\==接受者实际或有效用户id
	 sig：信号
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：`kill_demo.cpp`
### alarm：定时发送SIGALRM给当前进程（使用自然计时法）
```cpp
unsigned int alarm(unsigned int seconds);
```
- 作用：设定定时器，在指定seconds后，内核会给当前进程发送(14)SIGALRM信号，进程收到信号，默认动作终止
- 头文件：\<unistd.h>
- 参数：
	 seconds：时间
- 返回值：
	无错误现象
	- 返回0或者上次闹钟剩余时间
		1. 返回的是旧时钟的余下秒数，如果定义alarm(5)但在3秒后又定义alarm(5)，此时会返回2
		2. alarm(0)，取消定时，返回剩余秒数
- 注意：
	 1. 每个进程只有一个定时器
	 2. 实际执行时间=系统时间+用户时间+等待时间 [[linux 系统编程#time：给出程序执行时间]] （等待的时间最长，说明程序运行优化瓶颈在于IO）
- 范例：`alarm_demo.cpp`
### setitimer：更精细的设置定时器
```cpp
int setitimer(int which, const struct itimerval *new value, struct itimerval *old value)
```
- 作用：设置定时器，可以代替alarm，精度微妙量级，可以实现周期定时
- 头文件：\<sys/time.h>
- 参数：
	 which：定时方式
		 1. 自然定时：ITIMER_REAL——>SIGLARM(14)
		 2. 虚拟空间计时（用户空间）：ITIMER_VIRTUAL——>SIGVTALRM(26)
		 3. 运行时间计时（用户+内核）：ITIMER_PROF——>SIFPROF(27)
	 new_value：定时秒数
	 old_value：传出参数，上次定时剩余时间
		 struct itimerval的说明：
		 ![](assets/Pasted_image_20231128200551.png)
		 it_value：定时时长
		 it_interval：两次定时任务之间的间隔
		 tv_sec：秒
		 tv_usec：微秒
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：`setitimer.cpp`
### sigemptyset：信号集设置
```cpp
int sigemptyset(sigset_t *set)
int sigfillset(sigset_t *set)
int sigaddset(sigset_t *set, int signum)
int sigdelset(sigset_t *set, int signum)
int sigismember(const sigset_t *set, int signum)
```
- 作用：设置用户自己定义的信号集 [[linux 系统编程#设置信号集]]
	- sigemptyset：信号集所有位置0
	- sigfillset：信号集所有位置1
	- sigaddset：把某个信号加到信号集中
	- sigdelset：把某个信号从信号集中去掉
	- sigismember：查看某个信号是否在信号集中
- 头文件：\<signal.h>
- 参数：
	- set：信号集合
	- signum：信号（编号或者名字）
- 返回值：
	- 成功：
		- 0
		- 注：sigismember：0不存在，1存在
	- 失败：-1
- 注意：
- 范例：`sigs_func_demo.cpp`
### sigprocmask：屏蔽或解除屏蔽信号
```cpp
int sigprocmask(int how, const sigset_t *set, sigset_t *oldset);
```
- 作用：将用户定义的信号集用于屏蔽或解除屏蔽信号（修改信号屏蔽字）
- 头文件：\<signal.h>
- 参数：
	- how:
		 SIG_BLOCK：阻塞
		 SIG_UNBLOCK：解除阻塞
		 SIG_SETMASK：将设置的set覆盖原本的
	- set：传入参数，位图，set中那个位置为1就屏蔽哪一个
	- oldset：传出参数，旧的屏蔽信号集
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：`sigs_func_demo.cpp`
### sigpending：读取未决信号集
```cpp
int sigpending(sigset_t *set);
```
- 作用：读取当前进程的未决信号集
- 头文件：\<signal.h>
- 参数：
	- set：传出参数
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：`sigs_func_demo.cpp`
### signal：注册一个信号捕捉函数
```cpp
typedef void (*sighandler_t)(int);
sighandler_t signal(int signum, sighandler_t handler);
```
- 作用：**注册**一个信号捕捉函数（捕捉是由内核来完成），不同系统中可能对于这个函数是不一样的，尽量用sigaction
- 头文件：\<signal.h>
- 参数：
	  signum：信号编号
	  handler：捕捉后执行的函数
- 返回值：
	- 成功：信号处理之前的值
	- 失败：SIG_ERR，设置error
- 注意：
- 范例：`signal_demo.cpp`
### sigaction：功能与signal一致，但更标准
```cpp
int sigaction(int signum, const struct sigaction *act, struct sigaction *oldact);
```
- 作用：注册一个信号捕捉函数
- 头文件：\<signal.h>
- 参数：
	  signum：信号编号
	  act：
	  oldact：
	  
	```cpp
			struct sigaction{
			  void (*sa_handler)(int);
			  void (*sa_sigaction)(int, siginfo_t \*, void \*);//几乎不用
			  sigset_t sa_mask;//（信号屏蔽字）只工作于信号捕捉函数执行期间
			  int sa_flags;
			  void (*sa_restorer)(void) //废弃
			 }
	```
	- 
		sa_handler：捕捉后执行函数
		sa_mask：用于屏蔽信号，防止在执行函数时同种信号再次出现，导致死循环
		sa_flags：
			为0时，自动屏蔽同种信号
			SA_INTERRURT 中断系统调用时不重启
			SA_RESTART 中断系统调用时重启
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：[[linux 系统编程#信号捕捉特性]]
- 范例：`sigaction_demo.cpp`
## 线程
注：
	1. g++编译时要加上-pthread
	2. 检查错误打印不能使用perror，应该使用strerror来打印，否则打印出的错误不正确
### pthread_self：获取线程id
```cpp
pthread_t pthread_self(void)
```
- 作用：获取线程id，类比getpid()，线程id是给进程用的，LWP号是给cpu用的，
- 头文件：\<pthread.h>
- 参数：void
- 返回值：不会失败
- 注意：
- 范例：`pthread_demo.cpp`
### pthread_create：创建线程
```cpp
int pthread_create(pthread_t *thread, const pthread_attr_t *attr, void *(*start_routine)(void *),void *arg);
```
- 作用：创建线程
- 头文件：<pthread.h>
- 参数：
	- thread：传出参数，传出创建成功线程的线程id
	- \*attr：线程属性，一般不传（NULL）
	- 子线程回调函数：线程需要执行的函数（返回和传入参数都为void*），自动调用
	- arg：子线程回调函数的参数，如果无参数传NULL
- 返回值：
	- 成功：0
	- 失败：返回错误号
- 注意：
- 范例：`pthread_demo.cpp`
### pthread_exit：退出单个进程
```cpp
void pthread_exit(void *retval)
```
- 作用：退出当前线程
- 头文件：\<pthread.h>
- 参数：
	 retval：线程退出状态，通常传NULL
- 返回值：
	 无返回值
- 注意：
	1. 在嵌套中也可退出当前线程
	2. 
		 exit()：退出当前进程
		 return：返回当前调用的函数
- 范例：`pthread_exit_demo.cpp`
### pthread_join：回收线程
```cpp
int pthread_join(pthread_t thread, void **retval)
```
- 作用：阻塞等待线程退出，获取线程退出状态，对应 [[linux 系统编程#waitpid：可设置非阻塞的wait]]
- 头文件：\<pthread.h>
- 参数：
	 thread：线程编号（普通变量，对比pthread_create传出参数为指针）
	 retval：退出状态，线程异常值为-1
- 返回值：
	- 成功：0
	- 失败：返回错误号
- 注意：
- 范例：`pthread_join_demo.cpp`
### pthread_detach：实现线程分离
```cpp
int pthread_detach(pthread_t thread)
```
- 作用：实现线程分离，设置线程分离后，线程终止后会自动清理pcb，无需回收
- 头文件：\<pthread.h>
- 参数：
	 thread：待分离的线程id
- 返回值：
	- 成功：0
	- 失败：返回错误号
- 注意：
- 范例：`pthread_detach.cpp`
### pthread_cancel：杀死（取消）线程
```cpp
int pthread_cancel(pthread_t thread);
```
- 作用：杀死（取消）线程，其作用，对应进程中kill()函数
- 头文件：\<pthread.h>
- 参数：
	 thread：线程号
- 返回值：
	- 成功：0
	- 失败：返回错误号
- 注意：
	 1. 执行后，进程被取消，如果用join回收，会回收-1，表示进程异常终止，同信号
	 2. 该命令如果要取消需要到达一个取消点（要进入内核），在线程函数中需要包含进入内核的函数，如果只是while(1);死循环的话，是不会被回收的
	 3. 如果执行线程函数为死循环，可以自己添加取消点函数pthread_testcancel()
	 范例：`pthread_cancel_demo_2.cpp`
- 范例：`pthread_cancel_demo.cpp`
### pthread_attr_init：初始化/销毁线程属性所占用资源
```cpp
int pthread_attr_init(phtread_attr_t *attr)
int pthread_attr_destory(pthread_attr_t *attr)
```
- 作用：初始化/销毁线程属性，要先初始化再进行create
- 头文件：\<pthread.h>
- 参数：
- 返回值：
	- 成功：0
	- 失败：返回错误号
- 注意：
- 范例：`pthread_suxing_demo.cpp`
### pthread_attr_setdetachstate：设置/获取线程属性分离或者不分离
```cpp
int pthread_attr_setdetachstate(pthread_attr_t *attr, int detachstate)
int pthread_attr_getdetachstate(phtread_attr_t *attr,int *detachstate)
```
- 作用：设置线程属性分离或者不分离
- 头文件：\<pthread.h>
- 参数：
	 attr：已经初始化的线程属性
	 detachstate：属性
		 PTHREAD_CREATE_DETACHED（分离）
		 PTHREAD_CREATE_JOINABLE（不分离）
- 返回值：
	- 成功：0
	- 失败：返回错误号
- 注意：
- 范例：`pthread_suxing_demo.cpp`
### pthread_mutex_系列函数：设置互斥锁
```cpp
int pthread_mutex_init(pthread_mutex_t *restrict mutex, const phtread_mutexattr_t *restrict attr);
int pthread_mutex_destroy(pthread_mutex_t *mutex);
int pthread_mutex_lock(pthread_mutex_t *mutex);
int pthread_mutex_trylock(pthread_mutex_t *mutex);
int pthread_mutex_unlock(pthread_mutex_t *mutex);
```
- 作用：互斥锁设置
	 1. pthread_mutex_t lock 创建锁
	 2. pthread_mutex_init 初始化
	 3. phtread_mutex_lock 加锁
	 4. 访问共享数据（stdout）
	 5. phtread_mutex_unlock() 解锁
	 6. pthread_mutex_destry() 销毁
- 头文件：\<pthread.h>
- 参数：
	1. init:
		 mutex：锁
		 attr：属性
		 注：restrict关键字：修饰指针的关键字，表示该指针变量指向的内存操作只能由该指针完成
	 2. pthread_mutex_t 结构体，可当作整数看待，0和1两种取值
- 返回值：
	- 成功：0
	- 失败：返回错误号
- 注意：
	 1. 如果manpage中查询不到该类型函数![](assets/Pasted_image_20231226205034.png)
- 范例：`pthread_mutex_demo.cpp`
### pthread_rwlock_系列函数：设置读写锁
```cpp
int pthread_rwlock_init(pthread_rwlock_t *restrict rwlock, const pthread_rwlockattr_t *restrict attr);
int pthread_rwlock_destroy(pthread_rwlock_t *rwlock);
int pthread_rwlock_rdlock(pthread_rwlock_t *rwlock);
int pthread_rwlock_wrlock(pthread_rwlock_t *rwlock);
int pthread_rwlock_tryrdlock(pthread_rwlock_t *rwlock);
int pthread_rwlock_trywrlock(pthread_rwlock_t *rwlock);
int pthread_rwlock_unlock(pthread_rwlock_t *rwlock);
```
- 作用：设置
- 头文件：\<pthread.h>
- 参数：
	 1. pthread_rwlock_t类型，用于定义一个读写锁变量
- 返回值：
	- 成功：0
	- 失败：返回错误号
- 注意：
	 1. 锁只有一把，但可以以不同方式加，所以unlock只有一个，但加锁有两个
- 范例：`rwlock_demo.cpp`
### pthread_cond_系列函数：条件变量相关函数
```cpp
int pthread_cond_init(pthread_cond_t *restrict cond, const pthread_condattr_t *restrict attr);
int pthread_cond_destroy(pthread_cond_t *cond);
int pthread_cond_wait(pthread_cond_t *restrict cond, pthread_mutex_t *restrict mutex);
int pthread_cond_timewait(pthread_cond_t *restrict cond, pthread_mutex_t *restrict mutex, const struct timespec *restrict abstime);
int pthread_cond_signal(pthread_cond_t *cond);
int pthread_cond_broadcast(pthread_cond_t *cond);
```
- 作用：
	- 设置条件变量，满足条件通知线程，signal一次至少唤醒一个线程，broadcast一次唤醒多个线程
	- pthread_cond_wait()：
		 1. 阻塞等待条件变量满足
		 2. 释放已掌握的互斥锁（解锁互斥量）相当于pthread_mutex_unlock(&mutex)
		      `1,2两步为一个原子操作`
		 3. 当被唤醒：pthread_cond_wait函数返回时，解除阻塞并重新申请互斥锁pthread_mutex_lock(&mutex)；通过signal或者broadcast来唤醒。![](assets/Screenshot_20240103_200740.jpg)
	- pthread_cond_timewait()：
		 拥有超时设置的wait，一旦超过这个时间就不在等待了
- 头文件：\<pthread.h>
- 参数：
	  1. pthread_cond_t类型
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：`conditionvar_product_consumer.cpp`
### sem_系列函数：设置信号量
```cpp
int sem_init(sem_t *sem, int pshared, unsigned int value);
int sem_destroy(sem_t *sem);
int sem_wait(sem_t *sem);
int sem_trywait(sem_t *sem);
int sem_timedwait(sem_t *sem, const struct timespec *abs_timeout);
int sem_post(sem_t *sem);
```
- 作用：设置信号量，wait相当于加锁，post相当于解锁 [[linux 系统编程#信号量的基本操作]] 
- 头文件：\<semaphore.h>
- 参数：
	 1. init：
		  sem_t：信号量
		  pshared：
			  0：用于线程间同步
			  1：进程间同步
		  value：指定同时访问的线程数
	2. timewait：
		 struct timespec结构体：![](assets/Pasted_image_20240104201222.png)
		 abs_timeout：该参数使用的是绝对时间，从unix操作系统发明之后开始计算，如果要使用可以按以下方式：先获得当前时间，然后在当前时间的基础上设定时间
		 ![](assets/Screenshot_20240104_201736.jpg)
- 返回值：
	- 成功：0
	- 失败：-1
- 注意：
- 范例：`semaphore_product_consumer.cpp`
# 系统编程
## 进程
### 内存、磁盘
![](assets/Pasted_image_20231120210500.png)
- 内存：计算机是利用CPU进行数据的运算的，但==CPU只能对内存中的数据进行运算==，而对于磁盘中的数据是不能运算的。如果要运算磁盘中的数据，必须先把磁盘中的数据读入内存，CPU才能进行运算。
- 虚拟内存
	- 指把磁盘的一部分作为假想的内存来使用。这与磁盘缓存是假想的磁盘（实际上是内存）相对，虚拟内存是假想的内存（实际上是磁盘）。
	- 如何把磁盘当做内存来使用呢？CPU只能对内存中的数据进行处理，这点是不变的，如果想要把磁盘当做内存来用，那么也必须把磁盘中的数据读入内存才能使用。因此，虚拟内存虽说是把磁盘作为内存的一部分来使用，但实际上正在运行的程序部分，在这个时间点上是必须存在在内存中的。也就是说，为了实现虚拟内存，就必须把实际内存（也可称为物理内存）的内容，和磁盘上的虚拟内存的内容进行部分置换（swap），并同时运行程序。也就是说在某一时刻，将内存中不用的数据放到磁盘中，空出内存空间，然后把磁盘中需要计算的数据读入内存中来完成置换。

### 文件相关
#### 系统函数调用和库函数调用
- 调用过程
	 ![](assets/系统和库函数调用.png)
	 应用程序->标库函数->系统调用->驱动->硬件
- 库函数调用函数——预读入，缓输出
	 ![](assets/库函数缓冲区.jpg)
	 - 库函数：自己有一个缓冲区（蓝色部分），等缓冲区满了再跨越用户区到内核区去。
	 - 系统调用函数：只能有用户自己设定的 buf 缓冲区，没有其他的缓冲区，所以如果缓冲区设置不合理就会让其反复出入用户和内核区，耗时过长
	 - 内核缓冲区：内核也有缓冲区，缓冲区满了再往磁盘写或向外输出，用户或内核缓冲区默认都为 4kb
	 ps：像 read，write 函数通常被称为 unbuffered I/O，无用户及缓冲区，但不保证不使用内核缓冲区 ^buffer
#### 文件描述符fd
- ![](assets/PCB.jpg)
- PCB 进程控制块（描述每个进程的）
	- 本质：结构体
		Struct task struct
		{
		成员 1....
		成员 2....
		.....
		成员 x（指针）——其中一个成员指向文件描述符表
		.....
		}
- 文件描述符：
	- 本质：键值对映射
		- key 为整数，也就是 fd（==相当于句柄==） ；value 为指向文件结构体的一个指针
			Value (指针) 指向文件结构体（已经用 open 或其他打开命令打开的文件）
			Struct file
			{
			......
			}
	- 文件描述符的结构
		0：stdin//标准输入，==推荐使用其宏 STDIN_FILENO==
		1：stdout//标准输出，推荐使用其宏STDOUT_FILENO
		2：stderr//标准错误，推荐使用其宏STDERR_FILENO
		3：打开的文件（使用的文件描述符一直是可用的最小的文件描述符）
		.......
		1023：//一个进程最多可以打开 1024 个文件，也就是最多到 1023
		[[linux 系统编程#strace 可执行程序]]
#### 阻塞，非阻塞
- <font color="red">读常规文件不会阻塞，只会在读设备文件和网络文件时发生</font>
	- 现阶段使用的设备就是终端，/dev/tty ——终端的文件
	- 阻塞与非阻塞并不是函数的特性，而是文件的一种属性，且常规文件没有，设备文件和网络文件有的一种属性。且可以明白，终端设备的默认属性是阻塞
	- 阻塞（默认状态）
		- blockdemo：在用 read 读终端输入（STDIN_FILENO），如果没有读到东西，就会一直等待
	- 非阻塞：open ("/dev/tty", O_RDONLY|O_NONBLOCK)——设置非阻塞
		- 更改阻塞的属性：通过重新打开文件，使用 open 的 flags—— O_NONBLOCK 来设定非阻塞，对于设备文件可以不用先 close (), 直接使用 open ()即可
		- 设备（终端）上有数据就读，没有就返回：
		- read 中设定了特殊情况：如果返回-1，且将 errno 设置 EAGAIN|EWOULDBLOCK ，不是 read 失败，说明文件为非阻塞状态且未读到数据
- 范例：`noblockdeomo`：一般会设定时间，如果一直没有数据读到就退出

#### 位图
- ![](assets/位图.jpg)
- 
	 每个格子都是一个二进制位，来储存诸如：O_CREAT，O_TRUNC，O_NONBLOCK 等信息，用 fcntl 取得的 flags 就是这个二进制位图表示的数，当想设置非阻塞时，让 flags 与 O_NONBLOCK 相或，然后 fcntl 设置回去![](assets/fcntl的flags.jpg)
	-  特殊权限位：包含三个二进制位，设置组ID位、设置用户ID位、黏着位 ^special
#### 指针传参
- 传入参数
	1. 指针作为函数参数
	2. 通常有关键字const修饰
	3. 指针指向有效区域，在函数内部做读操作

- 传出参数 ^outparm
	1. 指针作为函数参数
	2. 在函数调用之前，指针指向的空间可以无意义，但必须有效
	3. 在函数内部，做写操作
	4. 在函数调用后，充当函数返回值
- 传入传出参数
	1. 指针作为函数参数
	2. 在函数调用之前，指针指向的空间有实际意义
	3. 在函数内部，先做读操作，后做写操作
	4. 函数调用结束后，==充当函数返回值==
- e.g. 
	1. char \*strcpy (char \*dest, const char \*src) 
		传入：const char \*src
		传出：char \*dest
	2. char \*strtok_r (char \*str, const char \*delim, char \*\*saveptr)
		传入传出函数：char \*\*saveptr

#### 文件存储
- inode 
	- 相关： [[linux 系统编程#stat：查看文件状态 (更详细)]] 和 [[linux 系统编程#^Inode]]
	- 本质：
		- 结构体
		- 存储文件的属性信息：如权限、类型、时间、大小、用户、盘块位置等——即ls -l出来的信息
		- 大多数inode都存储在磁盘上
- dentry ^dentry
	- 目录项
		其本质依然是结构体（如下图），重要的成员变量有两个{文件名, inode,......}，而文件内的data保存在磁盘盘块中，其中文件名是一个 256 大小的静态字符数组，说明文件名最长 255（还有一个\0）
	 ![](assets/目录项结构体_1.png)
- ![](assets/目录项与inode_1.jpg)
	 ==创建硬链接相当于加了一个指向inode的新的dentry==
- 隐式回收
	 当进程结束运行时，所有该进程打开的文件会被关闭，申请的内存空间会被释放。系统的这一特性称之为隐式回收系统资源。
#### 文件，目录权限
- 目录文件也是文件，其文件内容是该目录下所有子文件的目录项dentry。可以用vim打开查看
- 目录与文件权限的区别
	 ![](assets/目录的权限_1.jpg)
### 进程
#### 进程
- 程序与进程
	 程序：死的，只占用磁盘空间（剧本）
	 进程：活的，运行起来的程序，占用内存，CPU等系统资源（戏）
	 同一个剧本可以在多个舞台上演，同一个程序也可以被加载为不同的进程，且彼此互不影响
- 并发
	在操作系统中一个时间段内有多个进程都处于已启动运行到运行完毕之间的状态，但任一个时间点上只有一个进程在运行（分时复用，unix是第一个真正意义上的分时复用操作系统）![](assets/并发.jpg) ^b208db
	- 单道程序设计（->->->->...）
		 串行执行程序，一个执行完才能执行下一个（微软bios）
	- 多道程序设计（| | | | |）
		 1. 在计算机内存中同时存放几道相互独立的程序，在管理程序的控制下，相互穿插运行。
		 2. 时间中断：多道程序设计的理论基础。并发时，任意进程在执行期间都不希望放弃cpu，因此系统需要一种强行让进程让出cpu的手段，操作系统中的中断处理函数，来负责调度程序执行
		 3. 其在宏观上是并行，但在微观上仍然是串行，只是因为硬件强大，人无法察觉。
#### CPU&MMU
##### CPU
- ![](assets/cpu.jpg)
	- 存储介质由下到上：空间越来越小（网络理论上无限），速度越来越快
	- 以前是将内存中内容直接写入寄存器（4 字节），现在多了一个cache（高速缓存器）
	- 指令执行过程：cpu获得指令后->使用译码器进行译码->让ALU（算数逻辑单元，只会执行+1，和左移命令）执行->cpu取寄存器中的数据进行计算->计算完后在放回寄存器中->算完再回到缓存->再回到内存
##### ==MMU==（1page：4K）
- ![](assets/MMU.jpg) ![](assets/MMU2.jpg)
- MMU作用：
	1. 虚拟内存与物理内存的映射
	2. 修改内存访问级别
- 虚拟内存与物理内存的映射
	 1. 每次执行一个进程./a.out就会开辟一个虚拟的 4G内存区，代表的是它的可用范围为 4G，而不是实际使用的大小
	 2. 如果在data段定义了一个a=10，这个 10 会参与计算，那么就会通过MMU进行映射到物理内存上。（用哪些才会真正去映射哪些）
	 3. 如果想要创建一个连续的数组如arr\[10000],即使真正的物理内存上没有这么大的区域，可以不连续的进行创建，充分利用内存条
	 4. 多个进程在uer段（0~3G）开辟的空间是不相同的，==但对应的内核区（操作系统）是相同的，只是在一块区域内放了多个pcb的表（进程之间通信、分时复用的基础）
- 修改内存访问级别
	 用户和内核都被映射到物理内存，但物理内存是不会区分的，所以MMU会将内存分级：设定一个内存访问级别，user为 3，kernel为 0，这就是为什么用户到内存空间会慢，因为MMU在切换内存访问等级。
#### PCB进程控制块
- 本质：struct task_struct结构体
- 成员
	- 进程id：每个进程唯一的id，在c语言中用pid_t表示，为非负整数（PID）[[linux 系统编程#ps：用于监视后台进程的工作]]
	- 进程状态：就绪，运行，挂起，终止，（初始化）
	 ![](assets/进程状态.jpg)
	- 进程切换时需要保存和恢复的一些cpu寄存器
		 分时复用时，cpu切换到其他程序，进程要被挂起时，寄存器中的内容会被保存，方便下一次运行（cpu的寄存器要去算别的程序） ^acceb2
	- 描述虚拟地址空间的信息
		 MMU写的物理和虚拟内存的对应表，pcb将其存下来，可参考 [[linux 系统编程#三级映射]]
	- 描述控制终端的信息
		 进程运行是否需要终端
	- 当前工作目录
		 ls时，会显示当前工作目录下的文件（shell进程pcb表下的当前工作目录）
	- umask掩码 
		用 [[linux 系统编程#umask：指定掩码]]改变掩码后，再打开一个终端发现没变，因为是新的pcb
	- 文件描述符表 [[linux 系统编程#文件描述符 fd]]
	- 和信号相关的信息
	- 用户id和组id
	- 会话和进程组
	- 进程可使用的资源上限
#### 环境变量
- 特征：字符串，name=value，描述环境信息
- 查看：env（所有）echo $PATH（单独）
- 常用
	- PATH：记录可执行文件目录位置
	- SHELL：解析命令
	- TERM：所使用的终端
	- LANG：当前使用的语言
	- HOME：当前用户的家目录
- 存在位置：
	 ![](assets/环境变量.png)
#### 子进程共享
- 父子进程刚在fork后
	 - 相同：全局变量、data、.text（代码段）、栈、堆、环境变量、用户id、宿主目录位置、进程工作目录、信号处理方式（几乎 0~3G用户空间）
	 - 不同：进程id、fork返回值、父进程id、进程运行时间、闹钟（定时器）、未决信号集
- 读时共享、写时复制
	 - 子进程复制了父进程 0~3G的user内存空间，是否每个子进程都要将父进程中的user内存空间都要完全拷贝一份，然后映射到物理空间呢：
		 答：否，==父子都遵守读时共享、写时复制==，也就是如果只是读，原来代码中该是什么值就是什么值，即便父进程中改变值的大小（复制了一份），子进程中也不会改变
	- 注意：读时共享、写时复制，表明改变全局变量并不会父子共享
- 进程共享：
	文件描述符，mmap建立的映射区（进程通信）
- 执行
	 fork之后父子执行时间并不确定，取决于内核使用的调度算法
#### 回收子进程
##### 孤儿进程（Orphan）
- 父进程先于子进程结束，子进程则变为孤儿进程，子进程的父进程成为init进程，称为init进程领养孤儿进程
##### 僵尸进程（Zombie）
- 进程终止，父进程尚未回收，子进程残留资源（PCB）存放于内核中，变成僵尸进程。任何程序都会经历僵尸进程，父进程死亡，子进程就会被回收。如果父进程未死亡，就可通过 [[linux 系统编程#wait：回收子进程]]进行，kill对其无效，因为进程已经结束，只是资源未回收
`
### 进程间通信（IPC）
- 方式
	 1. 管道：（使用最简单）
	 2. FIFO：可用非血缘
	 3. 信号：（开销最小）
	 4. 共享内存：mmap共享映射区（速度最快）
	 5. socket本地套接字：（最稳定）
#### 管道
- 原理：内核借助环形队列机制，借助内核缓冲区（4K，4096）实现的
##### pipe管道 
![](assets/管道.jpg)
- 创建：
	使用函数pipe创建 [[linux 系统编程#pipe：创建并打开管道]]
- 特质
	1. 本质：伪文件
	2. 由两个文件描述符引用，一个表示读端，一个表示写端
	3. 规定数据从管道的写端流入管道，从读端流出（数据单向流动，可以一个读多个写，一个写多个读，不能多个读多个写）
	4. 管道中数据不可反复读取，一旦读走管道不再存在（环形队列，一旦读掉，后边的数据就覆盖掉前面的数据，但缓冲区是可以反复读取的）
- 局限：
	1. 数据不能进程自己写，自己读
	2. 管道中数据不可反复读取，一旦读走管道不再存在
	3. 采用双向半双工（一旦指定了数据流动方向，数据就只能按这个方向流动）通信方式，数据只能在单方向上流动
	4. 进程间必须有血缘关系
- ==管道读写行为== ^piperw
	- 读管道
		1. 管道中存在数据，read返回实际读到的字节数
		2. 管道中无数据：
			1. 管道写端被全部关闭，read返回 0
			2. 写端没有全部关闭，read阻塞等待（不久后可能有数据递送，此时会让出cpu）
	- 写管道
		1. 管道读端全部关闭，进程异常终止（SIGPIPE信号使其终止）
		2. 管道没有全部关闭：
			1. 管道已满：write阻塞
			2. 管道未满：write写入，并返回实际写入字节数
- 优劣
	 1. 优点：简单，相比信号，套接字实现进程间通信，简单很多
	 2. 缺点：只能单向通信，双向通信需要建立两个管道；只能用于血缘关系进程（使用fifo有名管道解决）
##### 命名管道fifo
- 创建：
	 1. 终端：[[linux 系统编程#mkfifo：创建管道文件]]
	 2. 库函数：[[linux 系统编程#mkfifo：创建命名管道]]
- 使用：相当于一个文件中转，使用时用open打开后来读写
	读：
		fd=open(管道名，O_RDONLY)
		read(fd,buf,bufsize)
	写：
		fd=open(管道名，O_WRONLY)
		write(fd,buf,bufsize)
	
- 可以一个读端，多个写端；也可以一个写端，多个读端。但数据读走后就没有了

#### ==存储映射I/O==
##### 理论基础：使用文件来通信
- 打开的文件使用同一个缓冲区，可以用来通信，即便是没有血缘关系的进程也可以
- 范例： `file_commu_child.cpp` `file_commu_two.cpp` `file_commu_two2.cpp`
##### mmap
![](assets/内存映射.jpg)
- 原理
	 把磁盘上的东西映射到内存，映射到内存后，就有了指针，可使用的函数就变多了
- mmap父子进程通信
	1. 父进程创建映射区。open(O_RDWR) mmap();
	2. 指定 MAP_SHARED
	3. fork创建子进程
	4. 一个进程读，一个进程写
	 范例：`fork_mmap.cpp`
- mmap无血缘进程通信
	1. 两个进程打开同一个文件，创建映射区
	2. 指定flags为MAP_SHARED
	3. 一个进程写入，另外一个进程读出
	 注意：无血缘关系进程间通信：mmap：数据可以反复读取；fifo：数据只能一次读取
	 范例：`unfamily_mmap.cpp` `unfamily_mmap2.cpp`
##### 匿名映射（有血缘关系才能使用）
- 原理：由于用于创建映射区的文件创建后就没有用了，可以直接unlink掉这个操作，可以通过flags的参数MAP_ANONYMOUS来实现
- 范例：mmap(NULL,40,PROT_READ|PROT_WRITE,MAP_SHARED|MAP_ANONYMOUS,-1,0)
	 不用打开文件，大小，权限按需要写，flags要写MAP_ANONYMOUS，文件描述符写-1 ^62807a
- 两个文件：
	- 文件/dev/zero，可以一直读的文件读出的数据都为“\\0”(也不能用于无血缘，毕竟读出来都是\\0)
		 当老的系统中没有MAP_ANONYMOUS这个参数时，就可以通过该文件来创建无限制大小的映射区
		int fd=open("/dev/zero",O_RDWR);
		 p=(int\*)mmap(NULL,490,PROT_READ|PROT_WRITE,MAP_SHARED,fd,0);
		 close(fd);
	- 文件/dev/null，可以一直写的文件
#### 本地套接字
- 本地套接字——使用cs模型实现
- 对比网络编程TCP cs模型，注意一下几点
	 - int socket(domain, int type, int protocol)
		 1. 参数
			 domain：AF_UNIX、AF_LOCAL
			 type：SOCK_STREAM，SOCK_DGRAM都可以
	- bind()
		 1. 地址结构改变：sockaddr_un  srv_addr
		 ![](assets/Screenshot_20240425_202710.jpg)
		 2. 
			srv_addr.sun_family=AF_UNIX;
			strcpy(srv_addr.sun_path,"srv.socket")
			len=offsetof(struct sockaddr_un,sun_path)+strlen("srv.socket")
			bind(fd,(stuct sockaddr \*)&srv_addr,len);
		3. bind函数调用成功会创建一个socket，为保证调用成功，在bind之前，使用unlink("srv.socket") [[linux 系统编程#unlink：为文件断开硬链接]]
		4. 客户端不能依赖隐式绑定，并且在建立通信过程中，创建且初始化2个地址结构
			1. client_addr->bind()
			2. sever_addr->connect()
## 信号
### 基本
- 共性：简单、不能携带大量信息、满足条件才能发送
- 机制：
	- 收到信号，不管程序执行到哪里，都会中断，优先处理信号，软件层面上的“中断”，进程的分时复用“系统上的终端” [[linux 系统编程#^acceb2]]
	- 所有信号的产生和处理都是内核完成的
### 产生
#### 终端按键产生
- 
	ctrl+c：(2)SIGINT（终止/中断）
	ctrl+z：(20)SIGTSTP（暂停）
	ctrl+\\：SIGQUIT（退出）
- 软件条件产生：如：定时器alarm
#### 硬件异常产生 
- 
	除0操作：(8)SIGFPE（浮点数例外）
	非法访问内存：(11)SIGSEGV（段错误）
	总线错误：(7)SIGBUS

#### kill函数/命令产生信号
- 
	 kill命令产生信号：kill -SIGKILL pid（信号编号）
### 递达
- 递送并且到达进程
### 未决
- 产生和递达之间的状态。主要由于阻塞（屏蔽）导致该状态
### 处理方式
- 执行默认动作
- 忽略（丢弃）
- 捕捉（调用户处理函数）：将信号用于用户的处理函数
### 信号集
- 本质是位图
![](assets/Screenshot_20231124_210400.jpg)
#### 阻塞信号集（信号屏蔽字）
- 将某些信号加入集合，对他们设置屏蔽，当屏蔽x信号后，再收到该信号，该信号的处理将推后（解除屏蔽后）
#### 未决信号集
1. 信号产生，未决信号集中描述该信号的位立刻翻转为1，表示该信号处于未决状态。当信号被处理对应位翻转回为0，这一时刻往往非常短暂
2. 信号产生后由于某些原因（主要是阻塞）无法抵达，这类信号的集合称之为未决信号集，在屏蔽解除前，信号一直处于未决状态
3. 未决信号集无法操作，但可读
#### 设置信号集
- 原理：![](assets/Screenshot_20231129_201422.jpg)
### 常规信号
- 通过kill -l可以查看当前可用信号
	 ![](assets/Screenshot_20231125_175606.jpg)
	 1-31为常规信号（有默认行为），其他为实时信号（无默认行为）
#### 信号4要素
- 信号使用前要先确定4要素
	1.编号；2.名称；3.事件；4.默认处理动作；
- 查看：可通过man 7 signal 查看帮助文档获取，不同操作系统的信号编号可能不一样，但名字是一样的
- 默认动作
	 term：终止进程
	 lgn：忽略信号（默认即时对该种信号忽略操作）
	 core：终止进程，生成core文件（查验进程死亡原因，用于gdb调试）
	 stop：暂停进程
	 cont：继续运行进程
	注：
	1. SIGKILL和SIGSTOP信号无法忽略，捕捉，只能执行默认动作，甚至不能设置为阻塞
	2. 只有每个信号所对应的事件发生了，该信号才会被递送（但不一定递达），不能乱发信号
	
#### 常用信号
- 
	 ![](assets/Screenshot_20231125_181649.jpg) ![](assets/Screenshot_20231125_181754.jpg) ![](assets/Screenshot_20231125_181815.jpg)
	 注：
	   1. SIGKILL和SIGSTOP信号无法忽略，捕捉，只能执行默认动作，甚至不能设置为阻塞
	   2. SIGCHLD默认处理是忽略
### 信号捕捉特性
- 
	 1. 捕捉函数执行期间，信号屏蔽字会与sa_mask想或，等执行结束，在恢复会原本的信号屏蔽字
	 2. 捕捉函数执行期间，本信号自动屏蔽（flags=0）
	 3. 捕捉函数执行期间，被屏蔽信号多次发送，解除屏蔽后只处理一次（没有记录次数的变量）
### 信号捕捉过程
- ![](assets/Screenshot_20231202_154121.jpg)
- 回调函数执行结束后使用sigreturn的原因：函数执行结束后要将返回值返回给调用者，这里的调用者是内核使用会又进入一次内核
### 借助信号回收子进程
#### SIGCHLD的产生条件
1. 子进程终止时
2. 子进程收到SIGSTOP信号停止时
3. 子进程处在停止态，接受到SIGCONT后唤醒时
#### 借助SIGCHLD信号回收子进程
- 子进程结束运行，父进程会收到SIGCHILD信号，该信号的默认处理动作是忽略，可以捕捉该信号，在捕捉函数中使用wait函数完成回收。
- 例： `catch_child.cpp`
- 注意：
	 由于信号捕捉特性，在捕捉函数执行期间的信号不会排队，所以会被默认执行，故捕捉函数中的回收函数要循环执行，保证所有死亡子程序都被回收
### 中断系统调用
#### 原因
- 慢速系统调用：可能会使进程永远阻塞的一类调用。如果在阻塞期间收到一个信号，该系统调用就被中断，不再继续执行，也可以设定系统调用重启
- 意义在于，收到信号会优先处理信号，而慢速系统调用未收到数据会一直阻塞，但信号又导致目前的慢速系统调用退出，并不是程序原本的执行逻辑，所以系统会给出一个选项在处理完信号后是否重启系统调用
#### 使用
- 修改sa_flags参数：SA_INTERRURT不重启，SA_RESTART重启
## 进程组和会话

- 父进程创建子进程，默认子进程与父进程是同一个进程组，进程组id=第一个进程id（组长进程），所以，组长进程标识，其进程组id=其进程id
- 杀死一组：kill \[负号加上组id号]
### 创建会话
- 多个进程形成一个进程组，3个进程组是一个会话
	创建：
	 1. 调用进程不能是进程组组长，该进程会变成新会话的首进程（session leader）
	 2. 该进程成为一个新进程组的组长进程
	 3. 需要有root权限（unbuntu不需要）
	 4. 新会话会丢弃原有的控制终端，该会话没有控制终端
	 5. 该调用进程是组长进程，则出错返回
	 6. 建立新会话时，先调用fork，父进程终止，子进程调用setsid() [[linux 系统编程#setsid：创建一个会话]] 
- session leader的进程id，组id，会话id都是一个值
### 守护进程
- daemon（精灵）进程，是linux中的后台服务进程，通常独立于控制终端并且周期性地执行某种任务或等待处理某些发生的时间，一般不与用户交互，一般以d结尾的名字。**不受用户登录注销影响**
- 创建守护进程：
	 最关键的一步是调用setsid函数创建一个新的session，并成为session leader
- 创建守护进程模型：
	 1. 创建子进程，父进程退出
		 所有工作在子进程中进行形式上脱离了控制终端
	 2. 在子进程中创建新会话
		  1. setsid()函数
		  2. 使子进程完全独立出来，脱离控制
	 3. 根据需要，改变当前目录为根目录
		  1. chdir()函数
		  2. 防止占用可卸载的文件系统，以为守护进程是一直在后台运行，不能由于文件被卸载而无法运行
		  3. 也可以换成其他路径
	 4. 根据需要，重设文件掩码
		  1. [[linux 系统编程#umask：重设文件掩码]]
		  2. 防止继承的文件创建屏蔽字拒绝某些权限
		  3. 增加守护进程灵活性
	 5. 根据需要，关闭文件描述符
		1. 不会与用户交互，可以将文件描述符中的0、1、2关闭 [[linux 系统编程#文件描述符fd]]，继承的打开文件不会用到，浪费系统资源，无法卸载 
		2. 为保证在守护进程中新创建的文件描述符是从3开始（符合习惯）一般将0关闭，再打开/dev/null，此时其文件描述符为0，在将1、2重定向到0上去。
	 6.  开始执行守护进程核心工作守护进程退出处理程序模型，具有一个大循环while() [[linux 系统编程#会话]]
- 范例：`daemon_demo.cpp`
## 线程
### 基本概念
- LWP：轻量级进程，本质仍是进程（linux环境下，本身是windows下的概念）
- 进程与线程
	 进程：独立地址空间，拥有PCB
	 线程：有独立的PCB，但没有独立的地址空间（共享）
	 区别：在于是否共享地址空间
	 ![](assets/Screenshot_20231214_202851.jpg)
- linux下：
	 线程：最小执行单位
	 进程：最小分配资源单位，可看做只有一个线程的进程
	 - 注：cpu将线程也看作进程，由于 [[linux 系统编程#^b208db]] 并发，更多线程的进程将会获得更多抢夺cpu的机会（有极限）![](assets/Screenshot_20231214_203839.jpg)
- 线程id与LWP号
	- 线程id：在进程地址空间内部，用来标识线程身份的id号
	- LWP号：在cpu辨识线程的号，命名方式与进程类似
- 查看进程中的线程号（给cpu用的）： [[linux 系统编程#^d83632]]
### 实现原理
#### 三级映射
- ![](assets/Pasted_image_20231214205359.png)
- MMU的虚拟内存于物理地址进行映射时，使用的是PCB中的存下的虚拟内存和物理内存的对应表，如图中的data段进行对应的过程，图中的红圈即是，三级映射：
	- 在pcb中有个指针：进程pcb->页目录（可看出数组，首地址位于pcb中）->页表->物理页面->内存单元，这样三级映射到物理地址
	- 子进程与线程
		- 线程的pcb中的三级映射与原本的pcb是一致的，所以对应的物理内存是一致，这也就是为什么线程没有独立地址空间
		- 子进程在相同内核中创建了一个pcb表，但表中的三级映射表是不一致的
#### 关系
- 轻量级进程（线程），也有PCB，创建线程使用的函数与进程的底层函数是一致的，都是clone
- 从内核里看进程和线程是一样的，都有各自不同的PCB，但是PCB中指向内存资源的三级页表是相同的
- 进程可以蜕变成线程
- 线程可以看作寄存器（计算）和栈（局部变量存储）的集合
- 在Linux下线程是最小执行单位，进程是最小资源分配单位
### 线程共享资源
- 文件描述符表
- 每种信号的处理方式
- 当前工作目录
- 用户ID和组ID
- 内存地址空间（.text/.data/.bss/heap/共享库）
### 线程非共享资源
- 线程id
- 处理器现场和栈指针（内核栈）
- 独立的栈空间（用户空间栈）
- errno变量
- 信号屏蔽字
- 调度优先级
### 优缺点
- 优点：1.提高程序并发性 2.开销小 3. 数据通信，共享数据方便
- 缺点：1. 库函数，不稳定 2. 调试、编写困难、gdb不支持 3.对信号支持不好
### 线程与共享
- **线程间共享全局变量，进程不共享全局变量**
	 线程默认共享数据段、代码段等地址空间，而进程不共享全局变量，只能借助mmap
- 范例
	 `glb_var_pthrd.cpp`
### 进程与线程函数对比
| 进程 | 线程 |
| ---- | ---- |
| fork() | thread_creat() |
| getpid() | pthread_self() |
| exit() | pthread_exit() |
| wait()/waitpid() | pthread_join() |
| kill() | pthread_cancel() |
|  | pthread_detach() |

### 线程属性
#### 线程属性初始化
[[linux 系统编程#pthread_attr_init：初始化/销毁线程属性所占用资源]]
#### 设置分离
[[linux 系统编程#pthread_attr_setdetachstate：设置/获取线程属性分离或者不分离]]
#### 流程代码
```cpp
pthread_attr_t attr;//创建
pthread_attr_init(&attr);//初始化
pthread_attr_setdetachstate(&attr,PTHREAD_DETACHED);//设置分离
pthread_create(&tid,&attr,tfn,NULL);//创建线程
pthread_attr_destroy(&attr)；//摧毁
```
### 注意
1. malloc和mmap申请的内存可以被其他线程释放
2. 避免在多线程模型中使用fork()，子进程中只有调用fork()的线程存在，其他线程在子进程中均pthread_exit()
3. 避免使用信号：（线程的屏蔽字是独立的）
## 同步
### 概念
- 线程同步：协同，协同步，工作时按预定的先后次序运行。指一个线程发出某一个功能调用时，在没有得到结果之前，该调用不返回，同时其他的线程为了保证数据的一致性，不能调用该功能。
#### 线程同步
- 为了避免与“时间有关的错误”，造成数据混乱，线程需要同步
- 同步的目的是为了避免数据混乱，解决与时间有关的错误，实际上，不仅线程间需要同步，进程间、通信间等等都需要同步机制
- 因此，所有“多个控制流，共同操作一个共享资源”的情况，都需要同步
#### 数据混乱原因
- 
	1. 资源共享（独享资源则不会）
	2. 调度随机（意味着数据访问会出现竞争）
	3. 线程间缺乏必要的同步机制
### 锁
#### 互斥量mutex
##### 概念
- linux中提供一把互斥锁mutex（也叫做互斥量）
- 每个线程在对资源操作前都尝试加锁，成功加锁才能操作，操作结束解锁
- 资源还是共享的，线程间也还是竞争的
- 但通过“锁”就将资源的访问变成互斥操作，而后与时间相关的错误也不会再产生 ![](assets/Screenshot_20231226_200339.jpg)
##### 使用
- 初始化：
	1. 动态初始化：pthread_mutex_init(&cond, NULL);
	2. 静态初始化：phtread_mutex_t mutex=PTHREAD_MUTEX_INITIALIZER;
- 建议锁！对公共数据进行保护，所有线程应该在访问公共数据前先拿锁再访问，但，锁本身不具备强制性
- 范例：无协调的情况：`pthread_timewrong_demo.cpp`
- 一般步骤 [[linux 系统编程#互斥锁]] 
- 注意：
	 尽量保证锁的粒度，越小越好（访问共享数据前加锁，访问结束立即解锁）
	 互斥锁，本质是结构体，可以看做为整数，初值为1（pthread_mutex_init()函数调用成功）
	 加锁：--操作，阻塞线程
	 解锁：++操作，唤醒阻塞在锁上的线程
	 try锁：尝试加锁，成功--，失败返回错误号（EBUSY），不阻塞
##### 死锁
- 使用锁不恰当导致的现象：
	 1. 对一个锁反复lock
	 2. 线程1拥有锁A，请求获得锁B，线程2拥有锁B，请求获得锁A ![](assets/Screenshot_20231229_193727.jpg)
#### 读写锁
- 与互斥量类似，但读写锁允许更高的并行性，其特性为：**写独占，读共享，写锁优先级高**
##### 读写锁状态
- 读写锁**只有一把**，但具备两种状态
	 1. 读模式下的加锁状态（读锁）
	 2. 写模式下的加锁状态（写锁）
##### 特性
- 
	1. 读写锁是“写模式加锁”时，解锁前，所有对该锁加锁的线程都会被阻塞
	2. 读写锁是“读模式加锁”时，如果线程以读模式对其加锁会成功，如果以写模式加锁会阻塞
	3. 读写锁是“读模式加锁”时，既有试图以写模式加锁的线程，也有试图以读模式加锁的线程，那么读写锁会阻塞随后的读模式锁请求，优先满足写模式锁。读锁，写锁并行阻塞，写锁优先级高
- 读写锁也叫共享-独占锁。当读写锁以读模式锁住时，他是以共享模式锁住的；当他以写模式锁住时，他是以独占模式锁住的。写独占、读共享。
- 读写锁非常适合对数据结构读次数远大于写的情况，相较于互斥量，也只是当读线程多的时候更加效率
#### 条件变量
- 不是锁，但通常要结合互斥锁来使用，给多线程提供一个回合的场所
- 初始化条件变量：
	1. 动态初始化：pthread_cond_init(&cond, NULL);
	2. 静态初始化：phtread_cond_t cond=PTHREAD_COND_INITIALIZER;
#### 信号量
##### 基础
- 可用于进程和线程
- 相当于初始话值为N的互斥量，N值表示可以同时访问共享数据区的线程数
##### 信号量的基本操作
- sem_wait：
	 1. 信号量大于0，则信号量--（类比pthread_mutex_lock）
	 2. 信号量等于0，再次使用会造成线程阻塞
- sem_post：
	  将信号量++，同时唤醒在信号量上的线程（类比pthread_mutex_unlock）
- **信号量的初值，决定了最多占用信号量的线程的个数**
## 生产者消费者模型
- 互斥量实现`conditionvar_product_consumer.cpp`![](assets/Screenshot_20240103_202216.jpg)
- 信号量实现`semaphore_product_consumer.cpp`![](assets/Screenshot_20240104_210840.jpg)
### 生产者
- 
	 1. 生产数据
	 2. 加锁pthread_mutex_lock(&mutex)
	 3. 将数据放置到公共区域
	 4. 解锁pthread_mutex_unlock(&mutex)
	 5. 通知阻塞在条件变量上的线程
		  pthread_cond_signal()
		  pthread_cond_broadcast()
	 6. 循环生产后续数据
### 消费者
- 
	 1. 创建锁：pthread_mutex_t mutex;
	 2. 初始化：pthread_mutex_init(&mutex, NULL)
	 3. 加锁：pthread_mutex_lock(&mutex)
	 4. 等待条件满足：pthread_cond_wait(&cond, &mutex)
		 1). 阻塞等条件变量
		 2). 解锁unlock(mutex)
		 3). 加锁lock(mutex)
	 5. 访问共享数据
	 6. 解锁、释放条件变量。释放锁

# 练习
- fork三个子进程，一个调用ps，一个调用自定义程序，一个调用会出段错误的自定义程序，父进程使用waitpid对子进程回收
	`process_practice.cpp`
- 管道：完成ls | wc -l 父进程实现ls，子进程实现wc
	`pipe_ls_wc.cpp`
- 兄弟进程：实现兄弟间通信：兄：ls，弟：wc -l，父：回收子进程
	`brother_process.cpp`
	注：父进程未使用读写，要关闭
- 循环创建5个子进程，父进程用kill终止任一子进程
- 循环创建5个子线程
	 `creat_5_thread.cpp`
	 无法按顺序打印的原因，传的是一个值，不是一个地址 ![](assets/Pasted_image_20231215213907.png)
- 使用pthread_join循环回收5个线程

