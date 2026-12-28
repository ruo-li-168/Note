## new
### new operator
- 
### placement new：new(buf)point\<int>(1)
- 特殊的内存分配方式，允许编写者在已经分配好的内存块上构造对象
- 示例：
```cpp
template<class T>class point
{
public:
    point(T i) : i(i)
    {
        cout << "point constructor" << endl;
    }
void *operator new(size_t size, void *p, const string& str) 
    {
        cout << "operator new" << endl;
        if (!p)
        {
            cout << "new" << endl;
            return ::operator new(size);
        }
        return p;
    }
private:
    T i;
};
char buf[sizeof(point<int>)];
point<int> *pc = new (buf, "first new") point<int>(1);
```
- 这段代码是先编写了一个简单的new重载，这里重载有三个参数，但其中size的参数是编译器自动计算的，也就是point \<int>类型的大小。
- 与malloc相比的优势：
	 1. 直接调用构造函数，malloc不会调用
	 2. malloc返回一个void\*指针，placement new需要指定对象类型，直接可以使用