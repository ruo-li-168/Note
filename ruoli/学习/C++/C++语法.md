
## 知识点
### char \*p="jkj"
- 这样创建的是一个静态数组，大小不能扩展
- 读一个char \*p，可以直接cout<<p<<endl，使用\*p只会读一个字符，因为是地址
### .和->
- .的左边是一个实体，->是一个指针
### 函数指针
- 和变量一样，函数在内存中有固定的地址。函数的实质也是内存中一块固定的空间，函数名代表该内存的地址
- <https://blog.csdn.net/qq_27825451/article/details/103081289>
### ASCII码表
- ![](assets/Pasted_image_20231127193114.png)
### 函数返回
- 返回值：函数的返回值不能返回局部变量的地址，因为，局部变量在执行完函数后会被销毁，地址指向的内容会变为空，可以开辟动态空间mallloc来返回
### 枚举类型
- 枚举是 C 语言中的一种基本数据类型，用于定义一组具有离散值的常量，它可以让数据更简洁，更易读。
```cpp
enum DAY
{
      MON=1, TUE, WED, THU, FRI, SAT, SUN
};
```
- 枚举元素按照顺寻进行推导，如MON=1，TUE=2，WED=3....
```cpp
enum season {spring, summer=3, autumn, winter};
```
- 可以改变枚举值，此时spring=0（因为默认为 0），summer=3，autumn=4，winter=5
```cpp
enum DAY
{
      MON=1, TUE, WED, THU, FRI, SAT, SUN
} day;
```
- 可在枚举时定义枚举变量
### 类的成员函数
- 类的成员函数指针需要通过&类名:: 成员函数的形式获取
## 函数
#### void \*memcpy(void\*dest, const void \*src, size_t n);
- 作用：由src指向地址为起始地址的连续n个字节的数据复制到以destin指向地址为起始地址的空间内（任何数据类型）
- 返回值：一个指向dest的指针。
#### sizeof：获取内存大小
- sizeof与strlen的区别：sizeof获取的是开辟内存的大小，strlen获取的是已经写入的大小
### fstream：读写文件

### String相关
#### 截取字符串：String.Substr (pos, len)
- 参数：
	- Pos——截取位置，len——截取长度
	- 默认值：pos：0，len：s.size ()-pos (不加参数默认截取所有)
- 返回值：string
- 异常：pos 超过 string——"out_of_range"
#### 字符串长度：strlen (string)
- 头文件：\<cstring>
- 参数：字符串
- 返回值：字符串长度
#### 字符串比较：strcmp (str1, str2)
- 头文件：\<cstring>
- 参数：字符串
- 返回值：
	- 0——相等
	- 1——str1>str2
	- 2——str1\<str2
#### 拼接字符串：int sprintf(char \*buffer, const char \*format,...)
- 头文件：\#\include <stdio.h>
- 参数：
	- buffer 字符串指针
	- format 固定形式
- 范例：sprintf (str,”%s/%s”, a, b);
- 返回值：写入字符总数
#### 查找字符出现位置：strrchr()
- 头文件： \<string.h>
- char \*strrchr(const char \*str, int c)
	 
- 参数
	c：要寻找的字符，ASCII码所以是int，直接传字符即可
	str：要搜索的字符串
- 返回值：
	返回一个char*，也就是找的字符后的内容，如果是str=html. htel，那么strrchr (str,'.')的结果是". htel"
#### extern
- 声明默认全局函数，不需要标明头文件
### once_flag, call_once
- 头文件：\<mutex>
- 用于确保函数或者代码块在多线程环境中只执行一次，在函数中使用静态版本，在调用该函数时，只会初始化一次，以后调用函数都不会初始化。
```cpp
#include <mutex>

std::once_flag flag;  // 声明一个 once_flag 对象

void initialize() {
    // 这里的代码只会执行一次
    std::cout << "Initialization done!" << std::endl;
}

void thread_function() {
    std::call_once(flag, initialize);  // 确保 initialize()是回调函数， 只被调用一次
}
```

### priority_queue
- 优先队列，默认是最大堆，最小堆要加greater
- 堆——完全二叉树
## 截取相关的词串：scann
### include\<algorithm>
#### 排序：sort (begin, end, cmp)
- 参数：
	- 迭代器 begin
	- 迭代器 end
	- 比较器 cmp
- 默认：
	- 从小到大，从大到小 cmp=greater\<int>()
#### 翻转：reverse (frist, last)
- 参数：
	- 初始位置：first
	- 结束位置：last（翻转不包括这个元素）
- 范围：\[first, last)
#### 查找：std::find(v.begin(), v.end(), key) 
- 参数：
	- v.begin()：开始位置迭代器
	- v.end()：结束位置迭代器
	- key：查找元素
- 返回值
	- 成功：返回元素迭代器
	- 失败：v.end()
#### 查找最小元素：std::min_element(v.begin(),v.end())
- 参数
	- v.begin()：开始位置迭代器
	- v.end()：结束位置迭代器
- 返回值
	- 成功：返回元素迭代器
	- 失败：v.end()
### static_cast<转换后的数据>要转换的数据类型
### vector及相关函数
#### 初始
- 头函数：\<vector>
- 构造 ：
	1. vector\<type>name (n)
		int 的默认元素为 0
	2. 二维数组初始化
		vector<vector\<int>> matrix (M, vector\<int>(N));
		vector\<vector\<int>>matrix (M) 构建M空的vector\<int>
### unordered_
#### .count(Key)：
- unoredered_map不允许重复元素，count是在检查是否有给定键的元素
### 数处理
- abs：整数求绝对值
- fabs：浮点数求绝对值
- round：四舍五入
### malloc：动态分配内存
- double * ptd; ptd = (double * ) malloc (30 * sizeof(double));
- 分配了一定要释放free(ptd);，否则有可能内存泄漏
- 在函数中申请内存也需要释放，申请内存在堆上，函数在栈上，没法销毁内存
### 数学
- 幂运算：x^y：pow(x,y)
### isalnum()
- 用于检查传入的字符是否是字母（字母a到z或A到Z）或数字（0到9）如果传入的字符是字母或数字，函数返回非零值（在C中通常是1，在C++中是 `true`）；如果不是，函数返回0（在C++中是 `false`）。
### tolower
- `   tolower` 是 C 和 C++ 标准库中的一个函数，用于将字符转换为小写。如果传入的字符是大写字母，则返回其小写等价物；如果字符已经是小写或者不是字母，则返回该字符本身。
## 写法
### 带参数的main
- int main (int argc, char \*argv\[])
- main 函数是可以带参数的
	 这个参数可以认为是 main 函数的形参（形式参数）。C 语言规定 main 函数的参数只能有两个，习惯上把这两个参数写为 argc 和 argv。C 语言还规定C语言还规定了==argc（第一个形参）必须是整型变量，argv（第二个形参）必须是指向字符指针的指针==（注意：它不是指针数组，但你可以理解为指向一个字符指针数组名或字符串数组)
	 ==argc是输入的参数argv数目加 1==
原文链接： https://blog.csdn.net/m0_50683929/article/details/118925926
### main中写函数
```cpp
function<void(int)>dfs = [&](int i)//function<函数返回值类型(参数类型)>
	function<vector<int>(vector<vector<vector<int>>>&,int,int)> 
		dfs = [&ops,&dfs](vector<vector<vector<int>>>&dp,int l ,int r)->vector<int> //lambda表达式的写法，有递归
```
### 模板
- template \<class T>
### 宏
- 宏定义 ^b322a4
	- \#define A B
		 A：名称
		 B：文本
- 宏开关 ^e26a3c
	- 调试用
	```cpp
	#define __DEBUG
	当需要调试的时候，使用语句：
	#ifdef __DEBUG
	printf(xxx);
	#endif
	```
	- 头文件用：防止重复导入
	```cpp
	#ifndef _MYMATH_H_
	#define _MYMATH_H_
	......
	#endif
	```
### 函数指针声明
- typedef int (\*f_ptr)(int, int);
	 （返回值（指针名）（参数1，参数2））；


### 位运算
#### 位运算知识
- 原码
	 第一位代表符号位
	 原码=符号位+真值绝对值
- 补码
	 正数：本身
	 负数：反码+1\/~原码+1   是在其原码的基础上，符号位不变，其余各位取反，最后+1。(也即在反码的基础上+1)
- 反码
	 正数：本身
	 负数：是符号位不变，其余各位取反
- 注：
	b&(-b)：得到b二进制中最低位的 1，==因为-b以补码的形式储存，即~b+1==
![](assets/Pasted_image_20230928105002_1.png)
#### <<：左移
- 左移多的位置用 0 补足
#### >>：右移
- 右移多的位置用 0 补足，有符号数高位补足符号位 
#### ~：取反
- 1->0，0->1
#### ^：异或
- 同取 0，不同取 1
#### &：与
- 同为 1 取 1，不同为 1 为 0
#### |：或
- 有 1 取 1，同为 0 取 0
## 写代码时积累的
#### pair
- 头函数：\<utility>

#### memset：初始化内存
- memset (str, 0, sizeof (str));
	- 参数：
		1. str：数组名
		2. 0：数组值
		3. sizeof (str)：数组的大小
#### bzero：将指针的前n个字节清0
- void bzero(void \*s, int n);
#### \_\_builtin_：返回各种位的数目（vs中找不到）
- \_\_builtin_ctz (x)
	 返回x的二进制末尾 0 的个数
- 等价写法
	```cpp
	int myctz(int a)
	{
	return log2(a&(-a))//a&(-a)获得最后一个1，log2可得到结果
	}
	```
#### lambda表达式
##### 本质
- lambda表达式本质是一个匿名函数对象
##### 格式
- [capture list] (parameter list) -> return type { function body }
```cpp
	function<int(int)>dfs;
	dfs=[&](int)->int{}; //lambda表达式的写法，有递归
	auto dfs=[&](int,auto&&dfs)->int{};//c++14以上，auto的写法
```
##### 存储
- 当存储没有捕获的lambda时，可以使用函数指针进行储存，因为此时lambda进行优化为一个自由函数。
- 而当有捕获的lambda时，可以使用自动推导，或者通用存储std::function<返回值类型(参数类型...)>(通用存储函数的，啥都能存)
##### 捕获注意
- 值捕获（capture by value）：在捕获列表中使用变量名，表示将该变量的值拷贝到 Lambda 表达式中，作为一个数据成员。值捕获的变量在 Lambda 表达式定义时就已经确定，不会随着外部变量的变化而变化。值捕获的变量默认不能在 Lambda 表达式中修改，除非使用 mutable 关键字。例如：
```cpp
int x = 10;
auto f = [x] (int y) -> int { return x + y; }; // 值捕获 x
x = 20; // 修改外部的 x
cout << f(5) << endl; // 输出 15，不受外部 x 的影响
```
- 引用捕获（capture by reference）：在捕获列表中使用 & 加变量名，表示将该变量的引用传递到 Lambda 表达式中，作为一个数据成员。引用捕获的变量在 Lambda 表达式调用时才确定，会随着外部变量的变化而变化。引用捕获的变量可以在 Lambda 表达式中修改，但要注意生命周期的问题，避免悬空引用的出现。例如：
```cpp
int x = 10;
auto f = [&x] (int y) -> int { return x + y; }; // 引用捕获 x
x = 20; // 修改外部的 x
cout << f(5) << endl; // 输出 25，受外部 x 的影响
```
#### shared from this
- 允许一个对象安全的获取指向自身的std:: shared_ptr, 前提是该对象已经由shared_ptr管理
- 前提：
	 类必须公开继承std:: enable_shared_from_this\<T>
	 对象必须已经呗std::shared_ptr管理
```cpp
#include <memory>

class MyClass : public std::enable_shared_from_this<MyClass> {
public:
    void doSomething() {
        // 获取指向自身的shared_ptr
        std::shared_ptr<MyClass> self = shared_from_this();
        // 使用self...
    }
};
```
### CRPT
- 继承模板类的子类的T是自身
```cpp
// 我们先定义一个模板类作为基类
template <typename T>
class Base
{
    ...
};
 // 定义一个派生类，这个类继承以自身作为参数的基类
class Derived : public Base<Derived>
{
    ...
};
```
1. **静态多态**：在编译期而非运行期实现多态
2. **无虚函数开销**：避免了虚函数调用的性能损耗
3. **控制反转**：基类可以调用派生类的方法
