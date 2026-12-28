|                    |                                                             |
| ------------------ | ----------------------------------------------------------- |
| TypeScript 基础与类型系统 | 基础类型、interface/type、联合/交叉类型、泛型、类型收窄、工具类型、tsconfig、与 Go 类型对比 |

# TypeScript是什么
1. TypeScript是微软开发的开源编程语言，是JavaScript的超集
2. 通过添加可选的静态类型、接口、枚举等特性，极大增强了JavaScript的开发体验
## TypeScript的主要优势
1. **静态类型检查**：编译时发现类型错误
2. **强大的IDE支持**：智能代码补全、导航和重构
3. **更好的代码可读性**：类型本身就是最好的文档
4. **现代JavaScript特性**：支持ES6+语法，如箭头函数、模块、类等
5. **渐进式迁移**：可逐步将现有的JavaScript项目迁移到TypeScript
## TypeScript工作原理
1. TS不能直接再浏览器中运行，首先需要编译为JS，编译过程会进行类型检查，并将TS特有的语法转换为纯JS![](assets/Pasted_image_20260928151350.png)
## 语言特性
1. TS是对JS的类型增强扩展，再保持原有语法兼容的基础上，引入了更强的类型系统和工程能力
### 核心增强能力（TS独有）
| 特性              | 说明                 |
| --------------- | ------------------ |
| 类型批注&编译时检查      | 开发阶段发现类型错误，提高代码可靠性 |
| 类型推断            | 无需显式声明类型，编译器可自动推断  |
| 类型擦除            | 编译后移除类型信息，输出纯JS    |
| 接口（interface）   | 用于定义对象结构，增强代码约束    |
| 枚举（Enum）        | 提供命名常量集合，提升可读性     |
| 泛型（Generics）    | 支持类型复用，增强函数和类的灵活性  |
| Mixin           | 实现多重继承的组合模式        |
| 命名空间（Namespace） | 组织代码结构（旧方案，现多用模块）  |
| 元组（Tuple）       | 固定长度，不同类型的数组       |
| 异步（Await）       | 提供更直观的异步流程控制       |
### 来自ES2015的语法支持（向下兼容）
TS同时支持并向下编译ES2015核心特性：

| 特性         | 说明                     |
| ---------- | ---------------------- |
| 类（Class）   | 面向对象编程支持               |
| 模块（Module） | 支持模块化开发（import/export） |
| 箭头函数（=>）   | 更简洁的函数写法，绑定语法作用域       |
| 可选参数       | 函数参数可以省略               |
| 默认参数       | 为参数提供默认值               |
## JS和TS区别
1. TS是JS的超集，扩展了JS的语法，因此现有的JS可以与TS一起工作无需修改，TS通过类型注解提供编译时的静态类型检查
2. TS可以处理已有的JS代码，并只对其中的TS代码进行编译![](assets/Pasted_image_20260928155015.png)
## TS安装
1. 安装`npm install -g typescript`，查看版本号`tsc -v`
2. 执行`tsc xxx.ts`将TS文件转换为JS文件，然后可以使用`node xxx.js`执行js文件
# 类型系统
## TS基础类型
1. TS包含的数据类型如下

| 类型        | 描述                | 示例                                                   |
| --------- | ----------------- | ---------------------------------------------------- |
| string    | 字符串               | `let name: string ="Alice";`                         |
| number    | 数字，包括整数和浮点数       | `let age: number=30;`                                |
| boolean   | 表示布尔值true或false   | `let isDone: boolean=true;`                          |
| array     | 数组                | `let list: number[]=[1,2,3];`                        |
| tuple     | 已知类型和长度的数组        | `let person: [string,number]=["Alice",30];`          |
| enum      | 定义一组命名常量          | `enum Color {Red, Green, Blue}`                      |
| any       | 任意类型，不进行类型检查      | `let value: any=42;`                                 |
| void      | 无返回值（常用于函数）       | `function log(): void{}`                             |
| null      | 表示空值              | `let empty: null=null;`                              |
| undefined | 表示未定义             | `let undef: undefined=undefined;`                    |
| never     | 表示不会有返回值          | `function error(): never{throw new Error("error");}` |
| object    | 表示非原始类型           | `let obj: object={name: "Alice"};`                   |
| union     | 联合类型，表示可以是多种类型之一  | `let id: string \| number`                           |
| unknown   | 不确定类型，需要进行类型检查后使用 | `let value: unknown="hello";`                        |
**TS和JS没有整数类型**
2. 
	1. string字符串
		1. `let message: string="hello, ts"`
		2. 模板字符串，TS支持模板字符串，用单引号来定义，允许在字符串中插入变量或者表达式，适合多行文本和拼接变量
			```TypeScript
				let name:string="Alice";
				let greet:string=`hello ${name}!`;
				console.log(greet);
			```
	2. number数字
		1. TS使用number表示所有数字，包含整数和浮点数
		```ts
		let age: number=25;
		let temperature: number=36.5;
		```
	3. boolean布尔值
	4. array数组
		1. 表示一组相同类型的元素。可以使用type\[]或者Array\<type>来表示
		```ts
		let parents: string[] = ["bob", "mas"]
		let ages:Array<number>=[1.2,1.6]
		```
	5. tuple元组
		1. 表示已知数量和类型的驻足，每个元素可以是不同的类型
		```ts
		let person: [string, number] = ["Alcie", 165]
		```
	6. enum枚举
		1. 定义命名常量，默认情况下从0开始递增
		```ts
		enum Color {
		    red,
		    greeen,
		    blue
		}
		let f: Color = Color.blue
		```
	7. any类型
		1. 可以表示任何类型，不确定数据类型的情况下使用，但因为会绕过类型检查，要谨慎使用
		2. 变量的值会动态改变，也可以定义各种类型数据的数组
		```ts
		let r: any=123.1;
		r="hello"
		r=false
		```
	8. void 空类型
		1. 没有返回值的函数，声明变量是，类型void意味着只能赋值null或undefined
		```ts
		function logessage(message:string):void{
		    console.log(message);
		}
		```
	9. null和undefined
		1. null和undefined分别表示“空值”和“未定义”，在默认情况下，是所有类型的子类型，可以通过设置strictNullChecks严格检查
		```ts
		let empty: null=null;
		let notAssigned: undefined=undefined;
		```
		2. null在JS表示什么都没有；null是一个只有一个值的特殊类型，表示一个空对象引用；用typeof检测null返回object（**显式赋值为空**）
		3. undefined在JS中是一个没有设置值的变量；typeof一个没有值的变量会返回undefined（**变量声明但未赋值**）
		4. null和undefined是其他任何类型的子类型，可以赋值给其他类型，如数字类型，赋值后的类型会变成null或undefined。如果在TS中启用严格空校验特性，就可以使null和undefined只能被赋值给void或本身对应的类型
		```ts
		let x: number | null | undefined
		x = 1
		x = undefined
		x = null
		```
	10. never类型
		1. 表示不会有返回值，通常用于抛出错误或进入无限循环的函数，表示该函数永远不会正常结束
		```ts
		function throwError(message: string): never {
		    throw new Error(message)
		}
		```
		2. never使其他类型的子类型，代表从不会出现的值，意味着声明为never类型的变量只能被never类型所赋值，在函数中通常表现为抛出异常或无法执行到终止点（例如无限循环）
		```ts
		let x: never;
		let y: number;
		
		// 编译错误，数字类型不能转为 never 类型
		x = 123;
		
		// 运行正确，never 类型可以赋值给 never类型
		x = (()=>{ throw new Error('exception')})();
		
		// 运行正确，never 类型可以赋值给 数字类型
		y = (()=>{ throw new Error('exception')})();
		
		// 返回值为 never 的函数可以是抛出异常的情况
		function error(message: string): never {
		    throw new Error(message);
		}
		
		// 返回值为 never 的函数可以是无法被执行到的终止点的情况
		function loop(): never {
		    while (true) {}
		}
		```
	11. object对象类型
		1. 非原始类型的值，用于复杂的对象结构
		```ts
		let person: object = { name: "Alice", age: 125 }
		```
	12. 联合类型（Union）
		1. 一个变量可以是多种类型之一，通过“|”符号实现
		```ts
		let id: string | number
		id = 12
		id = "12"
		```
	13. unKnown不确定类型
		1. 与any类似，但更严格，必须经过类型检查后才能赋值给其他类型变量
		```ts
		let value: unknown = 12
		if (typeof value === "number") {
		    let message: number = value
		}
		```
	14. 类型断言（Type Assertions）
		1. 类型断言可以让开发中明确告诉编译器变量的类型，常用于无法推断的情况，可以使用as或者尖括号的语法
		```ts
		let some: any = "this is string"
		let somelen: number = (some as string).length
		```
	15. 字面量类型
		1. 让变量只能拥有特定的值，用于结合联合类型定义变量的特定状态
		```ts
		let direction: "up" | "down" | "left" | "right"
		direction = "up"
		```
## 变量声明
### 变量声明
1. 变量声明四种方式：
	```ts
	// 声明变量类型和初始值 
	// var [变量名] : [类型] = 值
	var unname1: string = "123"
	// 声明变量类型，但没有初始值，变量值会设置为undefined 
	// var [变量名] : [类型]
	var unname2: string
	// 声明变量和初始值，但不设置类型，变量可以为任意类型
	// var [变量名] = 值
	var unname3 = "123"
	// 声明变量不设置类型和初始值，类型可以是任意类型，默认初始值为undefined
	// var [变量名]
	var unname4
	```
### 类型断言（Type Assertion）
1. 类型断言可以手动指定一个值的类型，允许变量从一种类型变更为另一种类型
2. 语法格式：<类型>值，值 as 类型
3. 类型断言纯粹是一个编译时语法，它也是一种为编译器提供关于如何分析代码的方法
```ts
var str1 = "1"
var str2: number = <number><any>str1
console.log(str2)
```
### 类型推断
1. 当类型没有给出，TS编译器利用类型推断类型，如果由于缺乏声明，他的类型被视为默认的动态any类型
```ts
var num = 2
console.log("num变量的值为+num")
num="1"//编译错误
```
### 变量作用域
1. 变量作用域制定了变量定义的位置，程序中变量的可用性由变量作用域决定
2. TS的作用域
	1. **全局作用域**：全局变量定义在程序结构的外部，可以在代码中任何位置使用
	2. **类作用域**：该变量可以称为字段。类变量声明在一个类里面，但在类方法外面，可以通过类对象访问，也可以是静态的，静态变量可以通过类名直接访问
	3. **局部作用域**：局部变量，只能在声明他的一个代码块中（如：方法）使用
	```ts
	var global_num=12 //全局
	class Numbers{
	    num_val=12 //实例
	    static sval=10 //静态
	    storeNum():void{
	        var local_num=14 //局部
	    }
	}
	```
## 运算符
### 算术运算符

| 运算符 | 描述     |
| --- | ------ |
| +   | 加法     |
| -   | 减法     |
| *   | 乘法     |
| /   | 除法     |
| %   | 取模（余数） |
| ++  | 自增     |
|     |        |
| --  | 自减     |
|     |        |
### 关系运算符

| 运算符 | 描述   |
| --- | ---- |
| ==  | 等于   |
|     |      |
| !=  | 不等于  |
| >   | 大于   |
| <   | 小于   |
| >=  | 大于等于 |
| <=  | 小于等于 |
### 逻辑运算符
| 运算符  | 描述  |
| ---- | --- |
| &&   | and |
| \|\| | or  |
| !    | not |
### 位运算
| 运算符 | 描述    |
| --- | ----- |
| &   | AND   |
| \|  | OR    |
| ~   | 取反    |
| ^   | 异或    |
| <<  | 左移    |
| >>  | 右移    |
| >>> | 无符号右移 |
### 赋值运算符

| 运算符 | 描述        |
| --- | --------- |
| =   | 赋值        |
| +=  | 先进行加运算后赋值 |
| -=  | 先进行减运算后赋值 |
| \*= | 先进行乘运算后赋值 |
| /=  | 先进行除运算后赋值 |
### 三元运算符
1. `Test ？expr1 : expr2`
### 类型运算符

1. typeof是一元运算符，返回操作数的数据类型

```ts
var num = 12
console.log(typeof num) //输出结果：number
```


## 条件语句
1. 略，与go一致
## 循环
1. 略，与go一致
### for...in 

1. for...in用于一组值的集合或列表进行迭代输出，i是键/索引

```ts
var j:any
var n:any="a b c"
for(j in n){
    console.log(n[j])
}
```

### for...of

1. for...of创建一个循环来迭代可迭代对象，i是对象，允许遍历Arrays（数组），Strings（字符串），Maps（映射），Sets（集合）等可迭代的数据结构

```ts
let someArray = [1, "string", false]
for (let entry of someArray) {
    console.log(entry)
}
```

## 函数
### 函数定义

```ts
function test(){
    console.log("function test")
}
test()
```

### 带参数函数

```ts
function add(x: number, y: number): number {
    return x + y
}
console.log(add(5, 9))
```

### 可选参数与默认参数
1. 在TS函数中，如果定义了参数，则必须传入，除非参数设置为可选，可选参数使用问号表示，可选参数必须在必需参数后面
  	```ts
  	function test2(x:string,y?:string){
  	    if(y){
  	        console.log(y)
  	    }else{
  	        console.log(x)
  	    }
  	}
  	test2("1")
  	test2("1","2")
  	```
2. 可以设置参数的默认值，调用函数时，如果不传入该参数的值，则使用默认参数
	```ts
	function cal(x: number, y: number = 0.5) {
	    return x + y
	}
	cal(1)
	cal(1, 5)
	```
### 剩余参数
1. 有一种情况，不知道要向函数传入多少个参数，可以使用剩余参数来定义，剩余参数语法允许将一个不确定量的参数作为一个数组传入，最后一个参数以`...`为前缀即为剩余参数
	```ts
	function buildName(firstName:string,...restOfName:string[]){
	    return firstName+restOfName.join("")
	}
	console.log(buildName("j","k","l","m"))
	```
### 匿名函数
1. 匿名函数是没有函数名的函数，可以在程序运行时动态声明，出来没有函数名外，其他与标准函数一样，匿名函数可以赋值给一个变量，这个表达式就成为函数表达式
	```ts
	var msg = function () {
	    return "hello world"
	}
	console.log(msg())
	```
2. 带参数匿名函数：
```ts
var res = function (a: number, b: number) {
    return a * b
}
console.log(res(1, 2))
```
3. 匿名函数自调用
	```ts
	(function () {
	    var x = "Hello!"
	    console.log(x)
	})()
	```
### 构造函数
1. TS支持使用JS内置的构造函数Function()来定义函数，语法如下
	```ts
	var res=new Function(arg1,arg2...argN, functionBody)
	```
2. 示例
	```ts
	var res = new Function("a", "b", "return a*b")
	console.log(res(1, 2));
	```
### 递归函数
1. 函数内部调用函数本身，阶乘函数示例：
	```ts
	function factorial(x: number): number {
	    if (x <= 0) {
	        return 1;
	    }
	    return x * factorial(x - 1)
	}
	console.log(factorial(6))
	```
### Lambda函数（箭头函数）
1. Lambda表达式语法比函数表达式更短，语句如下
	```ts
	(param1,param2,...param n)=>statement;
	```
	1. 示例
	```ts
	//基础示例
	var z = (x: number, y: number) => x / y
	console.log(z(5, 9))
	
	//无参数可以设置空括号
	var disp=()=>{
		console.log("hello")
	}
	disp()
	```
## 函数重载
### 函数重载（Function Overloading）
1. 允许为一个函数定义多个签名，编译器会根据传入的参数类型来选择正确的实现![](assets/Pasted_image_20260929171751.png)
### 基本语法
1. 先声明多个函数签名，然后实现一个统一的函数
	```ts
	function add(a: number, b: number): number;
	function add(a: string, b: string): string;
	function add(a: any, b: any): any {
	    return a + b
	}
	console.log("数字:" + add(1, 2))
	console.log("字符串:" + add("hello ", "world"))
	```
### 多参数重载
```ts
function greet(name: string): string
function greet(name: string, greeting: string): string
function greet(name: any, greeting?: any): any {
    if (greeting) {
        return greeting + "," + name + "!"
    }
    return "Hello " + name
}
console.log(greet("bob"))
console.log(greet("bob", "hi"))
```
### 方法重载
1. 类中的方法也可以使用重载
    ```ts
	class Calculator {
	    add(a: number, b: number): number;
	    add(a: string, b: string): string;
	    add(a: number, b: string): string;
	    
	    add(a: any, b: any): any {
	        return a + b
	    }
	}
	var calc = new Calculator();
	console.log(calc.add(1, 2))
	console.log(calc.add(1, "是"))
	console.log(calc.add("hello ", "world"))
	```
### 构造函数重载
1. 构造函数也可以重载
	```ts
	class User{
	    name:string;
	    age:number;
	    constructor(name:string);
	    constructor(name:string,age:number);
	    constructor(name:any,age?:any){
	        this.name=name
	        this.age=age||0
	    }
	}
	var user1=new User("Alice")
	var user2=new User("Bob",25)
	console.log("用户1"+JSON.stringify(user1))
	console.log("用户2"+JSON.stringify(user2))
	```
### 重载与联合类型
1. 使用重载而不是联合类型可以获得更精确的类型推断。
## 箭头函数
### 箭头函数的this
1. 箭头函数是TS中的常用语法，与普通函数的最大区别是，箭头函数不绑定自己的`this`，而是捕获定义时所在上下文的`this`
2. 示意图![](assets/Pasted_image_20261008192426.png)
### 箭头函数的作用
1. JS中，this的指向常常让人困惑
	1. 普通函数中的`this`是动态的，取决于函数如何调用，而不是如何定义，导致在回调函数、事件处理等场景下，this的指向常常出错
	2. 箭头函数出现解决了这个问题，箭头函数不绑定自己的`this`，而是继承外层作用域的`this`
2. 普通函数中的`this`![](assets/Pasted_image_20261008193545.png)
### 箭头函数基础
1. 箭头函数写法更简洁可以省略大括号和return（单个表达式）
	```ts
	function add1(a:number,b:number){
	    return a+b
	}
	var add2=(a:number,b:number):number=>a+b
	
	var double=(n:number):number=>n*2
	
	var getRandom=():number=>Math.random();
	
	console.log("add1 "+add1(1,2))
	console.log("add2 "+add2(1.2,2.14))
	console.log("double "+double(56))
	console.log("getRandom "+getRandom())
	```
### 箭头函数与this
1. 箭头函数最核心的特性是不绑定自己的this
2. 它会捕获定义时所在的外层作用域的this，并保持不变，解决了普通函数中this指向混乱的问题
	```ts
	interface Person {
	    name: string;
	}
	class Person1 {
	    name: string;
		//普通函数会创建自己的this
		//在setTimeout回调中，this指向window或undefine
	    constructor() {
	        this.name = "Alice";
	        setTimeout(function(this: Person) {
	            console.log("普通函数: " + this.name);
	        }, 100);
	    }
	}
	
	class Person2 {
	    name: string;
		//箭头不创建自己的this
		//它捕获外层的this，能正确访问到name
	    constructor() {
	        this.name = "Bob";
	        setTimeout(() => {
	            console.log("箭头函数: " + this.name);
	        }, 100);
	    }
	}
	
	new Person1();
	new Person2();
	```
3. 普通函数的this在调用时确定，箭头函数的this在定义时确定
### 类中的箭头函数
1. TS中，可以使用箭头函数作为类的方法或属性，可以确保方法被传递或作为回调使用时，this仍然指向类的实例
	```ts
	class Counter{
	    count:number=0;
	    //使用箭头函数作为类属性
	    //每次创建实例时，都会创建一个新的函数
	    //this 指向实例
	    increment=()=>{
	        this.count++
	        console.log("当前计数："+this.count)
	    }
	    //普通方法
	    decrement(){
	        this.count--;
	        console.log("当前计数："+this.count)
	    }
	}
	var counter=new Counter()
	counter.increment();
	counter.increment();
	counter.decrement();
	```
2. 箭头函数属性会在每个实例中创建新函数，可能增加内存开销，但当方法需要作为回调传递时，这是最好的选择
### 回调函数中的this
1. 箭头函数在数组方法（`map`，`filter`，`reduce`）的回调中特别有用，确保回调内部可以正确访问外层的this
	```ts
	var handler={
	    name:"Handler",
	    numbers:[1,2,3],
	    processAll:function(){
	        this.numbers.forEach((n)=>{
	            console.log(this.name+": "+n)
	        })
	    }
	}
	handler.processAll()
	```
### 箭头函数的类型
1. TS中箭头函数类型
	```ts
	//直接定义箭头函数的类型
	//(a:number,b:number)=>number表示接受两个number参数，返回number
	var add:(a:number,b:number)=>number=(a,b)=>a+b;
	
	// 使用接口定义箭头函数类型
	// 这种定义更适合再接口或类型别名中复用
	interface MathOperation{
	    //定义函数签名
	    (a:number,b:number):number
	}
	var multiply:MathOperation=(a,b)=>a*b
	console.log("加法："+add(2,3))
	console.log("乘法："+multiply(4,5))
	```
### 使用时机
1. 需要保持this上下文时：如回调函数、事件处理、数组方法
2. 简单的一行函数
3. 类方法需要传递时
## TS迭代器
### TypeScript迭代器与生成器
1. 迭代器与生成器时JS/TS中处理集合的重要模式
2. 于是提供了统一的遍历数据的方式，处理大数据流，无限序列变得更简单![](assets/Pasted_image_20261009191534.png)
### 迭代器与生成器的意义
1. 提供统一的、可自定义的遍历接口，让任何对象都可以被遍历
2. 生成器时创建迭代器的简洁方式，允许使用函数来暂停和恢复指向，适合处理大数据流或无限序列
3. 迭代器是一个对象，提供next()方法用于遍历数据，生成器是一种特殊的函数，可以再指向过程中暂停并返回一个值
### 可迭代协议
1. 实现Symbol.iterator方法的对象可以被for...of循环遍历
	```ts
	//数组默认可迭代
	var arr=[1,2,3]
	for (var _i=0,arr_1=arr;_i<arr_1.length;_i++){
	    var item=arr_1[_i]
	    console.log("数组元素："+item)
	}
	
	//字符串默认可迭代
	var str="hello"
	for (var _i=0,str_1=str;_i<str_1.length;_i++){
	    var char=str_1[_i]
	    console.log("字符："+char)
	}
	```
### 自定义可迭代对象
1. 普通对象实现Symbol.iterator接口，使其可以被遍历
2. 迭代器必须有一个next()方法，返回`{done:boolean, value:any}`
	```ts
	// 创建自定义可迭代对象：范围
	var range={
	    from:1,
	    to:5,
	    //实现Symbol.iterator方法
	    [Symbol.iterator]:function(){
	        return {
	            current:this.from,
	            last:this.to,
	            //next 方法返回迭代结果
	            next:function(){
	                if(this.current<=this.last){
	                    //未完成，返回当前值并递增
	                    return {done:false,value:this.current++}    
	            }
	            //已完成
	            return {done:true,value:undefined}
	        }
	    }
	}
	}
	for (var num of range){
	    console.log("范围："+num)
	}
	```
### 生成器函数
1. 使用`function*`语法创建生成器，使用yield暂停执行并返回
```ts
function* numberGenerator(){
    yield 1 //暂停并返回1
    yield 2 //暂停并返回2
    yield 3 //暂停并返回3
}
var gen=numberGenerator()
console.log("第一个：",gen.next())
console.log("第二个：",gen.next())
console.log("第三个：",gen.next())
```
2. 生成器函数会返回一个迭代器，每次调用next()都会执行到下一个yeild语句
### 无限生成器
1. 生成器可以生成无限序列，由于是惰性求值，不会无限占用内存
	```ts
	var gen2=infiniteNumbers()
	console.log("第一个："+gen2.next().value)
	console.log("第二个："+gen2.next().value)
	console.log("第三个："+gen2.next().value)
	
	var nums=[]
	var iter=infiniteNumbers()
	for(var i=0;i<5;i++){
	    nums.push(iter.next().value)
	}
	console.log("前五个："+nums)
	```
1. 惰性求值：生成器的最大优势是惰性求值，只有在调用next()是才会计算下一个值，非常适合处理无限序列
### 委托生成器
1. 使用`yield*`委托另一个生成器或可迭代对象
	```ts
	function* gen3(){
	    yield 1
	    yield 2
	}
	function* gen4(){
	    yield 3
	    yield 4
	}
	function* combined(){
	    yield* gen3()
	    yield* gen4()
	}
	// 遍历组合生成器
	for (var num1 of combined()) {
	    console.log("值: " + num1);
	}
	```
2. 委托生成器可以组合多个生成器或可迭代对象，非常适合构建可复用数据流
### TS生成器类型
1. 生成器的类型注解使用`Generator`类型
	```ts
	//生成器类型：Generator<yield类型,return类型,next参数类型>
	function* idGenerator():Generator<number,void,unknown>{
	    var i=1
	    while(i<=3){
	        yield i++
	    }
	}
	var gen5=idGenerator()
	console.log(Array.from(gen5))
	```
2. `Generator<T,R,N>`表示：T是yield的类型，R是最终返回的类型，N是next()参数的类型
## async/await
### TS异步编程
1. async/await是ES2017引入的异步编程语法糖，让异步代码看起来像同步代码![](assets/Pasted_image_20261010173149.png)
### Promise基础
1. `Promise`代表一个异步操作的最终结果
	```ts
	var promise=new Promise(function(resolve,reject){
	    var success=true
	    if(success){
	        resolve("操作成功")
	    }else{
	        reject("操作失败")
	    }
	})
	promise.then(function(result){
	    console.log("成功："+result)
	}).catch(function(error){
	    console.log("失败："+error)
	})
	```
2. `resolve`，`reject`是`Promise`执行器函数收到的参数，相当于一个通知按钮：
	1. 调用`resolve`（值）：告诉`Promise`，这些异步操作成功了，结果是这个值
	2. 调用`reject`（原因）：告诉`Promise`，这些异步操作失败了，原因是这个
3. `Promise`的结果使用`then`和`catch`来进行判断
### Async函数
1. 使用`async`关键字声明异步函数
	```ts
	//async 函数自动返回Promise
	async function greet():Promise<string>{
	return "Hello,World"
	}
	
	greet().then(function(result){
	    console.log("结果："+result)
	})
	
	async function getData() {
	    return {name:"Alice",age:25}
	}
	
	getData().then(function(data){
	    console.log("数据",data)
	})
	```
### await关键字
1. `await`等待`Promise`完成并获取结果
	```ts
	//模拟异步操作
	function delay(ms:number){
	    return new Promise(function(resolve){
	        setTimeout(function(){
	            resolve("完成")
	        },ms)
	    })
	}
	async function main() {
	    console.log("开始...")
	    var result=await delay(100)
	    console.log("结果"+result)
	    console.log("结束")
	}
	main()
	```
### 错误处理
1. 使用`try/catch`处理异步错误
	```ts
	function mayFail(shouldFail:boolean){
	    return new Promise(function(resolve,reject){
	        if(shouldFail){
	            reject(new Error("操作失败"))
	        }else{
	            resolve("操作成功")
	        }
	    })
	}
	async function handleError(){
	    try{
	        var result=await mayFail(true)
	        console.log("结果："+result)
	    }catch(error){
	        console.log("捕获错误："+error)
	    }
	}
	handleError()
	```
### 并行执行
1. 使用`Promis.all`可以并行执行多个异步操作
	```ts
	function fetchUser(id:number){
	    return Promise.resolve({id:id,name:"User "+id})
	}
	async function main1() {
	    //串行
	    console.time("串行")
	    var user1=await fetchUser(1)
	    var user2=await fetchUser(2)
	    console.log("串行完成： "+user1.name+","+user2.name)
	    console.timeEnd("串行")
	    //并行
	    console.time("并行")
	    var res=await Promise.all([fetchUser(1),fetchUser(2)])
	    console.log("并行完成： "+user1.name+","+user2.name)
	    console.timeEnd("并行")
	
	}
	main1()
	```
### async/await相比Promise
1. 更简洁易读
2. 同步代码风格
3. 更好的错误堆栈
4. 易于调试
## Promise
### Promise详解
1. `Promise`是JS异步编程的基础，TS对Promise有完整的类型支持
2. 通过泛型参数，可以精确指定`Promise`解决值和拒绝值的类型![](assets/Pasted_image_20261012152554.png)
### 为什么需要Promise
1. 在JS中，很多操作时异步的，如果网络请求，文件读取，定时器等
2. Promise提供了统一的异步编程接口，让异步代码更容易编写和管理
3. TS通过泛型支持，让Promise的类型安全得到保障
4. Promise是一个对象，表示一个异步操作的最终结果，有三种状态：`pending`（进行中）、`fulfilled`（已成功）、`rejected`（已失败）
### 创建Promise
1. 使用`Promise`构建函数创建`Promise`，传入执行器函数
	```ts
	//创建Promise，使用泛型指定解决值的类型
	//Promise<string>表示成功时返回字符串
	var promise2=new Promise<string>(function(resolve,reject){
	    var success=true
	    if(success){
	        //调用resolve表示操作成功，传入结果值
	        resolve("成功！")
	    }else{
	        //调用reject表示操作失败，传入错误
	        reject(new Error("失败"))
	    }
	})
	//使用then处理成功情况
	promise2.then(function(value){
	    console.log("完成："+value)
	}).catch(function(error){
	    //使用catch处理失败情况
	    console.log("错误："+error)
	})
	```
2. 泛型说明：`Promise<T>`中的T时`Promise`成功解决时的值的类型，让TS能够推断返回值的类型
### Promise链式调用
1. `then`和`catch`方法返回新的`Promise`，可以链式调用
	```ts
	var promise=Promise.resolve(1)
	    .then(function(n){
	        return n*2
	    })
	    .then(function(n){
	        return n+10
	    })
	    .then(function(n){
	        console.log("最终结果："+n)
	        return n
	    })
	console.log("Promise 链："+promise)
	```
### Promise.all
1. `Promise.all`等待所有`Promise`完成，返回一个包含所有结果的数组
	```ts
	var p1=Promise.resolve(1)
	var p2=Promise.resolve(2)
	var p3=Promise.resolve(3)
	
	//Promise.all等待所有Promise完成
	//返回一个数组，包含所有Promise的结果
	Promise.all([p1,p2,p3]).then(function(results){
	    console.log("全部完成："+results)
	    //计算总和
	    console.log("总和："+results.reduce(function(a,b){return a+b},0))
	})
	```
2. 如果任何一个`Promise`失败，`Promise.all`会立刻`rejection`，不会等待其他`Promise`完成
### Promise.race
1. `Promise.race`返回最先完成（无论成功或失败）的`Promise`的结果
	```ts
	//创建三个不同延迟的Promise
	var p4=new Promise(function(resolve){
	    setTimeout(function(){resolve("p4")},100)
	})
	var p5=new Promise(function(resolve){
	    setTimeout(function(){resolve("p5")},50)
	})
	var p6=new Promise(function(resolve){
	    setTimeout(function(){resolve("p6")},30)
	})
	Promise.race([p4,p5,p6]).then(function(value){
	    console.log("最先完成："+value)
	})
	```
2. `Promise.race`常用于实现超时功能：把一个长时间操作的`Promise`和一个超时`Promise`竞争
### Promise.allSettled
1. `Promise.allSettled`等待所有`Promise`结束（无论成功或失败），返回每个`Promise`的状态和结果
	```ts
	//创建三个Promise，其中一个会失败
	var p7=Promise.resolve("成功")
	var p8=Promise.reject(new Error("失败"))
	var p9=Promise.resolve("完成")
	
	//Promise.allSettled等待所有Promise结束
	//返回每个Promise的状态和值/reason
	Promise.allSettled([p7,p8,p9]).then(function(results){
	    results.forEach(function(result,index){
	        if(result.status=="fulfilled"){
	            console.log("Promise "+index+": "+result.value)
	        }else{
	            console.log("Promise "+index+": "+result.reason.message)
	        }
	    })
	})
	```
2. `Promise.all`会在第一个失败时立即停止，`Promise.allSettled`会等待所有`Promise`结束
### Promise类型注解
1. TS的泛型支持让`Promise`的类型声明变得精确
	```ts
	//定义返回Promise的函数
	//Promise<{name:string;age:number}>指定了返回的用户对象类型
	function getUser():Promise<{name:string;age:number}>{
	    return Promise.resolve({name:"Alice",age:25})
	}
	//async函数：隐式返回Promise
	async function main() {
	    //await会自动推断user的类型
	    var user=await getUser()
	    console.log("用户：",user)
	}
	main()
	```
2. TS会根据泛型参数自动推断`Promise`的返回类型，这样可以在`async/await`中也能获取完整的类型提示
## Number
### TS Number
1. TS和JS类似，支持`Number`对象
2. 在TS中，`Number`对象用于包装数值类型
3. `Number`对象是原始数值的包装对象
4. 类似于`String`对象，`Number`对象是引用类型，与基本的`number`类型有所不同
5. 尽管`Number`对象提供了一些额外的属性和方法，但在TS中更推荐直接使用基本的`number`类型，因为`Number`对象会带来性能开销和类型混淆
	```ts
	var num=new Number(value)
	```
6. 如果一个参数值不能转换为一个数字将返回`NaN`（非数字值）
### Number对象与基本number对象的区别
1. 基本类型`number`：原始数据类型，用于存储数值
2. `Number`对象：引用类型，是一个包装对象，用于包装基本数值
	```ts
	let numLiteral:number=42
	let numObject:Number=new Number(42)
	console.log(typeof numLiteral)
	console.log(typeof numObject)
	```
### Number对象属性
1. 下面列出来`Number`对象支持的属性：

| 属性                | 描述                                                                                            |
| ----------------- | --------------------------------------------------------------------------------------------- |
| MAX_VALUE         | 可表示的最大数，属性值接近于1.79E+308，大于该值代表`infinity`                                                      |
| MIN_VALUE         | 可表示的最小数，即最接近0的证书，最大的负数是-MIN_VALUE，MIN_VALUE的值约为5e-324，小于MIN_VALUE("underflow values")的值将会转换为0 |
| NaN               | 非数字值                                                                                          |
| NEGATIVE_INFINITY | 负无穷大，溢出时返回该值，该值小于MIN_VALUE                                                                    |
| POSITIVE_INFINITY | 正无穷大，溢出时返回该值，该值大于MAX_VALUE                                                                    |
| prototype         | Number对象的静态属性                                                                                 |
| constructor       | 返回对创建此对象的Number函数的引用                                                                          |
```ts
console.log("最大值为："+Number.MAX_VALUE)
console.log("最小值为："+Number.MIN_VALUE)
console.log("负无穷大："+Number.NEGATIVE_INFINITY)
console.log("正无穷大："+Number.POSITIVE_INFINITY)
console.log("NaN："+Number.NaN)
```
#### prototype实例
1. `prototype`代表对象所有的实例共有的属性
2. TS中不推荐使用这个prototype，直接用class中的默认参数
### Number对象方法
1. 支持以下方法：

| 方法               | 描述                   | 实例                                                                                                                                                                      |
| ---------------- | -------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| toExponentail()  | 把对象的值转换为指数计数法        | var num1=1225.30<br>var val=num1.toExponential();<br>console.log(val)                                                                                                   |
| toFixed()        | 把数值转换为字符串，并对小数点指定位数  | var num3=177.234<br>console.log("num3.toFixed()为"+num3.toFixed())<br>console.log("num3.toFixed(2)为"+num3.toFixed(2))<br>console.log("num3.toFixed(6)为"+num3.toFixed(6)) |
| toLacaleString() | 把数字转换为字符串，使用本地数字格式顺序 | var num=new Number(177.1234)<br>console.log(num.toLocaleString())<br>                                                                                                   |
| toPrecision()    | 把数字格式化为指定的长度         | var num=new Number(7.123456)<br>console.log(num.toPrecision())<br>console.log(num.toPrecision(1))<br>console.log(num.toPrecision(2))                                    |
| toString()       | 把数字转换为字符串            | var num=new Number(10)<br>console.log(num.toString())<br>console.log(num.toString(2))<br>console.log(num.toString(8))                                                   |
| valueOf()        | 返回一个Number对象的原始数字值   | var num=new Number(10)<br>console.log(num.valueOf())                                                                                                                    |
#### Number对象的使用建议
1. 在TS中，通常推荐使用基本的number类型，而不是Number对象
	1. 性能：基本类型更轻量，性能更好
	2. 类型一致性：TS的类型系统更倾向于基本类型，使用Number对象可能导致意外的类型不匹配
	3. 最佳事件：基本类型的number更符合TS最佳实践，避免了对象包装带来的不必要复杂性
## String
### TS String 字符串
1. TS中，字符串（String）是用于表示文本数据的基本数据类型，继承并扩展了JS的字符串类型校验
	```ts
	var txt=new String("string")
	var txt="string"
	```
2. 两种创建方式及核心区别
	1. 字符串字面量（推荐）：这是TS中最常用，性能最优的方式，创建的是原始字符串类型（string），也是TS类型系统中默认的字符串类型
	2. `String`对象（不推荐）：通过`new String()`创建的是包装对象类型（`String`），本质是一个对象，而非原始值，会带来类型混淆和性能

|特性|字符串字面量（string）|String 对象（String）|
|---|---|---|
|类型本质|原始值|引用类型（对象）|
|性能|高效，无额外内存开销|低效，创建对象实例|
|类型校验（TypeScript）|符合 TS 基础类型规范|类型不匹配（如 string 类型变量无法赋值 String 对象）|
|比较方式|直接比较值|比较引用地址（需用 valueOf() 取原始值）|
#### 字符串字面量和String对象的类型兼容性
1. TS中，`String`对象类型和`string`字面量类型不完全兼容
2. 如，`string`类型的变量无法直接使用`String`对象的方法，反之亦然，通常情况下不需要使用`String`对象
	```ts
	let strLiteral:string="Test"
	let strObject:String=new String("Test")
	
	console.log(strLiteral===strObject) //内容相同，类型不同
	console.log(strLiteral==strObject) //内容相同
	console.log(strLiteral===strObject.valueOf()) //将对象转换为原始字符串后比较
	```
### String对象属性
1. `String`对象支持的属性：

| 属性          | 描述           | 实例                                                                        |
| ----------- | ------------ | ------------------------------------------------------------------------- |
| constructor | 创建该对象的函数的引用  |                                                                           |
| length      | 返回字符串的长度     | var str=new String("This is string")<br>console.log("length:"+str.length) |
| prototype   | 允许向对象添加属性和方法 |                                                                           |
### String方法
1. `String`对象支持的方法：

| 方法                 | 描述                                                         | 实例  |
| ------------------ | ---------------------------------------------------------- | --- |
| charAt()           | 返回指定位置的字符                                                  |     |
| charCodeAt()       | 返回指定位置的字符的Unicode编码                                        |     |
| concat()           | 连接两个或更多字符串，返回新的字符串                                         |     |
| indexOf()          | 返回某个指定字符串值在字符串首次出现的位置                                      |     |
| lastIndexOf()      | 从后向前搜索字符串，并从起始位置（0）开始计算返回字符串最后出现的位置                        |     |
| localeCompare()    | 两个字符串在当前语言环境下的“字典排序顺序”，负数，前面的字符串在前面，0，两个排序相等，正数，前面的字符串排在后面 |     |
| match()            | 查找找到一个或多个正则表达式匹配                                           |     |
| replace()          | 替换与正则表达式匹配的子串                                              |     |
| search()           | 检索与正则表达式相匹配的值                                              |     |
| slice()            | 提取字符串的片段，并在新的字符串中返回被提取的部分                                  |     |
| split()            | 把字符串分割为子字符串数组                                              |     |
| substr()           | 从起始索引号提取字符串中指定数目的字符                                        |     |
| substring()        | 提取字符串中两个指定的索引号之间的字符                                        |     |
| toLocalLowerCase() | 根据主机的语言环境把字符串转换为小写，只有几种语言（如土耳其语）具有地方特有的大小写映射               |     |
| toLocalUpperCase() | 根据主机的语言环境把字符串转换为大写，只有几种语言（如土耳其语）具有地方特有的大小写映射               |     |
| toLowerCase()      | 把字符串转换为小写                                                  |     |
| toString()         | 返回字符串                                                      |     |
| toUpperCase()      | 把字符串转换为大写                                                  |     |
| valueOf()          | 返回指定字符串对象的原始值                                              |     |
### String对象使用建议
1. TS中，使用`String`对象通常不必要，直接使用`string`字面量会更高效且符合TS的最佳实践
	1. 性能：`String`对象是一个引用类型，会占用更多内存，每次创建一个新对象性能开销更大
	2. 类型安全：TS更鼓励使用`string`字面量类型，保持代码的简洁和一致性
2. 如果确实需要使用`String`对象的方法，可以通过`valueOf()`方法将对象转为原始字符串，然后继续处理
## 数组
### TS Array
1. 数组对象是使用单独的变量名来存储一系列的值
2. 数组声明
	```ts
	var array_name:[datatype] //声明
	array_name=[val1,val2,valn] //初始化
	```
3. 如果数组声明未设置类型，会被认为是`any`类型，初始化时根据第一个元素的类型来推断数组的类型
4. 实例：
	```ts
	var numlist:number[]=[1,2,3,4,5,6]
	 console.log(numlist[0])
	 console.log(numlist[2])
	 console.log(numlist[3])
	 console.log(numlist[5])
	```
### Array对象
1. 我们也可以使用`Array`对象创建数组
2. `Array`对象的构造函数接受一下两种值
	1. 表示数组大小的数值
	2. 初始化的数组列表，元素使用逗号分隔值
3. 实例：
	```ts
	//初始化数组大小
	var arr_names:number[]=new Array(4)
	for(var i=0;i<arr_names.length;i++){
	    arr_names[i]=i*2
	    console.log(arr_names[i])
	}
	//直接初始化数组元素
	var arr_names:number[]=new Array(1,2,3,4)
	for(var i=0;i<arr_names.length;i++){
	    console.log(arr_names[i])
	}
	```
### 数组解构
1. 可以将数组元素赋值给变量：
	```ts
	var arr:number[]=[12,13]
	var [x,y]=arr
	console.log(x)
	console.log(y)
	```
### 数组迭代
1. 可以使用for...in 循环输出
	```ts
	var j:any
	var nums:number[]=[1001,1002,1003,1004]
	for (j in nums){
	    console.log(nums[j])
	}
	```
### 多维数组
1. 一个数组的元素可以是另一个数组，这样就构成了多维数组（Multi-dimensional Array）
2. 如二维数组：
	```ts
	var arr_name:datatype[][]=[[val1,val2,val3],[v1,v2,v3]]
	//实例
	var multi:number[][]=[[1,2,3],[23,24,25]]
	console.log(multi[0][0])
	console.log(multi[0][1])
	console.log(multi[0][2])
	console.log(multi[1][0])
	console.log(multi[1][1])
	console.log(multi[1][2])
	```
### 数组在函数中的使用
#### 作为参数传递给函数
1. 示例
	```ts
	var sites:string[]=new Array("google","runoob","taobao","facebook")
	function disp(arr_sites:string[]){
	    for(var i=0;i<arr_sites.length;i++){
	        console.log(arr_sites[i])
	    }
	}
	disp(sites)
	```
#### 作为函数返回值
1. 示例
```ts
function disp():string[] { 
        return new Array("Google", "Runoob", "Taobao", "Facebook");
} 
var sites:string[] = disp() 
for(var i in sites) { 
        console.log(sites[i]) 
}
```
### 数组方法
| 方法            | 描述                                 | 示例                                                                                                                                                                                                                                                                                       |
| ------------- | ---------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| concat()      | 连接两个或更多的数组返回结果                     | var alpha=["a","b","c"]<br>var numeric=["1","2","3"]<br>var alphaNumeric=alpha.concat(numeric)<br>console.log("alphaNumeric:"+alphaNumeric)                                                                                                                                              |
| every()       | 检查数组每个元素是否都符合条件                    | function isBigEnough(element:number,index:number,array:number[]){<br>    return (element>=10)<br>}<br>var passed=[12,5,8,130,44].every(isBigEnough)<br>console.log("Test Value:"+passed)<br>                                                                                             |
| filter()      | 检测数值元素，并返回符合条件的所有元素                | var passed1=[12,5,8,130,44].filter(isBigEnough)<br>console.log("Test Value:"+passed1)                                                                                                                                                                                                    |
| forEach()     | 数组每个元素都执行一次回调函数                    | let num=[7,8,9]<br>num.forEach(function(value){<br>    console.log(value)<br>})<br>                                                                                                                                                                                                      |
| indexOf()     | 搜索数组中的元素，并返回它所在的位置                 | var index=\[12,5,8,130,44].indexOf(8)<br>console.log("index is:"+index)                                                                                                                                                                                                                  |
| join()        | 把数组的所有元素放入一个字符串                    | var arr1=new Array("Google","Runoob","Taobao")<br>var str=arr1.join()<br>console.log("str:"+str)<br>var str=arr1.join(", ")<br>console.log("str:"+str)<br>var str=arr1.join(" + ")<br>console.log("str:"+str)                                                                            |
| lastIndexOf() | 返回指定字符串值最后出现的位置，在一个字符串中的指定位置从后向前搜索 | var index=\[12,5,8,130,44].lastIndexOf(8)<br>console.log("index is:"+index)                                                                                                                                                                                                              |
| map()         | 通过指定函数处理数组的每个元素，并返回处理后的数组          | var numbers=\[1,4,9]<br>var roots=numbers.map(Math.sqrt)<br>console.log("roots is:"+roots)                                                                                                                                                                                               |
| pop()         | 删除最后一个元素并返回                        | var numbers=\[1,4,9]<br>var element=numbers.pop()<br>console.log("element is:"+element)<br>var element=numbers.pop()<br>console.log("element is:"+element)                                                                                                                               |
| push()        | 向数组末尾添加一个元素，并返回新长度                 | var numbers=new Array(1,4,9)<br>var length=numbers.push(10)<br>console.log("new numbers is:"+numbers)<br>length=numbers.push(20)<br>console.log("new numbers is:"+numbers)                                                                                                               |
| reduce()      | 将数组元素计算为一个值从左到右                    | var total=\[0,1,2,3].reduce(function(a,b){<br>    return a+b<br>})<br>console.log("total is:"+total)                                                                                                                                                                                     |
| reduceRight() | 将数组元素计算为一个值从右到左                    | var total=\[0,1,2,3].reduceRight(function(a,b){<br>    return a+b<br>})<br>console.log("total is:"+total)                                                                                                                                                                                |
| reverse()     | 反转数组顺序                             | var arr=\[0,1,2,3].reverse()<br>console.log("Reversed array is:"+arr)                                                                                                                                                                                                                    |
| shift()       | 删除并返回数组的第一个元素                      | var arr2=\[10,1,2,3].shift()<br>console.log("shfited value is:"+arr2)                                                                                                                                                                                                                    |
| slice()       | 选取数组的一部分，并返回一个新数组                  | var arr3=["orange","mango","banana","sugar","tea"]<br>console.log("arr.slice(1,2):"+arr3.slice(1,2))<br>console.log("arr.slice(1,3):"+arr3.slice(1,3))                                                                                                                                   |
| some()        | 检测数组元素中是否有元素符合指定条件                 | function isBigEnough1(element:number,index:number,array:number[]){<br>    return (element>=10)<br>}<br>var retval=\[2,5,8,1,4].some(isBigEnough1)<br>console.log("Returned value is:"+retval)<br>var retval=\[12,5,8,1,4].some(isBigEnough1)<br>console.log("Returned value is:"+retval) |
| sort()        | 对数组元素进行排序                          | var arr4=new Array("orange","mango","banana","sugar")<br>var sorted=arr4.sort()<br>console.log("Returned string is:"+sorted)                                                                                                                                                             |
| splice()      | 从数组中添加后删除元素                        | var arr3=["orange","mango","banana","sugar","tea"]<br>var removed=arr3.splice(2,0,"water")<br>console.log("After adding 1:"+arr3)<br>console.log("removed is:"+removed)<br>removed=arr3.splice(3,1)<br>console.log("After adding 1:"+arr3)<br>console.log("removed is:"+removed)         |
| toString()    | 把数组转换为字符串，并返回结果                    | var arr5=new Array("orange","mango","banana","sugar")<br>var str=arr5.toString()<br>console.log("Returned string is:"+str)                                                                                                                                                               |
| unshitf()     | 向数组开头添加一个或多个元素，并返回新长度              | var arr5=new Array("orange","mango","banana","sugar")<br>var length=arr5.unshift("water")<br>console.log("Returned string is:"+arr5)<br>console.log("Length of the array is:"+length)                                                                                                    |
## Map对象
### Map对象
1. `Map`对象保存键值对，并且能够记住键的原始插入顺序
2. 任何值（对象或者原始值）都可以作为一个键或一个值
### 创建Map
1. TS使用`Map`类型和`new`关键字来创建`Map`
	```ts
	let myMap=new Map()
	```
2. 初始化`Map`，可以使用数组格式来传入键值对
	```ts
	let myMap=new Map([
		["key1","value1"],
		["key2","value2"]
	])
	```
3. `Map`相关函数与属性：
	1. `map.clear()`：移除`Map`对象的所有键值对
	2. `map.set()`：设置键值对，返回该`Map`对象
	3. `map.get()`：返回键对应的值，如果不存在，则返回`undefined`
	4. `map.has()`：返回一个布尔值，用于判断`Map`中是否包含键对应的值
	5. `map.delete()`：删除`Map`中的元素，删除成功返回`true`
	6. `map.size`：返回`Map`对象键值对的数量
	7. `map.keys()`：返回一个`Iterator`对象，包含`Map`对象中每个元素的键
	8. `map.values()`：返回一个新的`Iterator`对象，包含`Map`对象中每个元素的值
	9. `map.entries()`：返回一个包含`Map`中所有键值对的迭代器
#### 常用函数
1. `set(key:K, value:V):this`向`Map`中添加或更新键值对
	```ts
	myMap.set("key1","value1")
	```
2. `get(key:K):V|undefined`根据键获取值，如果键不存在则返回`undefined`
	```ts
	var value=myMap.get("key1")
	```
3. `has(key:K):boolean`检查Map中是否存在指定的键
	```ts
	const exists=myMap.has("key1")
	```
4. `delete(key:K):boolean`删除指定键的键值对，成功删除返回`true`，否则返回`false`
	```ts
	const removed=myMap.delete("key1")
	```
5. `clear():void`清空Map中所有键值对
6. `size:number`返回Map中键值对的数量
	```ts
	const size=myMap.size
	```
#### 迭代方法
1. `keys():IterableIterator<K>`返回一个包含Map中所有键的迭代器
	```ts
	for(const key of myMap.keys()){
	    console.log(key)
	}
	```
2. `values():IterableIterator<V>`返回一个包含Map中所有键值的迭代器
```ts
for(const value of myMap.values()){
    console.log(value)
}
```
3. `entries():IterableIterator<[K,V]>`返回一个包含Map中所有键值对的迭代器，每个元素是一个`[key,value]`数组
	```ts
	for(const [key,value] of myMap.entries()){
	    console.log(key,value)
	}
	```
4. `forEach(callbackfn:(value:V,key:K,map:Map<K,V>)=>void,thisArg?:any):void`对`Map`中的每个键值对执行一次提供的回调函数
	```ts
	myMap.forEach((value,key)=>{
	    console.log(key,value)
	})
	```
5. 注：ts中的Map是有顺序的不是无序的
## TS枚举
### TS枚举（Enum）
1. 枚举（Enum）是TS中非常有用的特性，运行定义一组命名常量，枚举可使得代码更易读，更易维护，可以用有意义的名称代替"魔术数字"
### 数字枚举
1. 默认情况下，枚举从0开始编号
### 手动赋值
1. 可以手动为枚举成员指定值
	```ts
	enum Status{
	    Success="SUCCESS",
	    Error="ERROR",
	    Warning="WARNING"
	}
	console.log("消息: " + Status.Success);
	```
## TS 类型推断
### TS类型推断
1. 类型推断是（TS）是TS最强大和便捷的特性之一
2. 它允许编译器自动分析代码的上下文，并根据变量的值，函数的返回值等自动推断出变量的类型
3. 这意味着开发者无需为每个变量显示声明类型，可以编写更简洁，更易于维护的代码![](assets/Pasted_image_20261018110524.png)
### 为什么需要类型推断
1. 在JS开发中，需要手动为每个变量声明类型，不仅增加了代码的冗余度，也降低了开发效率
2. TS的类型推断功能可以在大多数情况下自动推断出变量的类型，开发者只需要在类型复杂或不明确的情况下显示声明类型
3. TS编译器分析代码上下文，自动确定变量类型。基于初始值，函数返回值，参数类型等多个维度进行推断
### 基础类型推断
1. 变量声明并初始化的时候，TS会根据初始值自动推断变量类型
	```ts
	var num=10
	var str="hello"
	var isActive=true
	console.log(typeof num) //number
	console.log(typeof str) //string
	console.log(typeof isActive) //boolean
	```
### 函数返回类型推断
1. TS会根据函数的`return`语句自动推断返回类型
	```ts
	function add(a:number,b:number){
	    return a+b
	}
	function greet(name:string){
	    return "Hello,"+name
	}
	console.log(typeof add(1,2))
	console.log(typeof greet("ts"))
	```
2. 实际项目中，建议显式声明函数返回类型提高代码可读性
### 上下文推断
1. 类型推断不仅基于变量本身，还会考虑变量使用的上下文
	```ts
	//数组map方法的回调函数参数类型根据数组元素的类型自动推断
	var numbers=[1,2,3,4,5]
	console.log(numbers.map(function(n){
	    return n*2
	}))
	```
### 最佳通用类型推断
1. 当有多个类型候选时，TS会选择能容纳所有类型的“最佳通用类型”，确保类型的兼容性
	```ts
	//ts推断为(number | string)[]（联合类型）
	var mixed=[1,"2",3,"4"]
	console.log(typeof mixed[0])
	console.log(typeof mixed[1])
	```
### 类型推断限制
1. 虽然TS的类型推断很强大，但某些情况下会无法推断，这时需要显式声明类型
	```ts
	//声明变量不复制，没有初始值TS无法推断类型，判断为any
	var unknown
	unknown="hello"
	unknown=123
	//这种行为容易导致类型错误，显式指定以获得更好的类型安全
	console.log(typeof unknown)
	```
2. 尽量避免声明变量不赋值
### 泛型函数推断
1. 泛型函数的类型参数 会根据传入的参数自动推断
	```ts
	function identity<T>(arg:T):T{
	    return arg
	}
	var str=identity("hello")
	var num=identity(42)
	//传入对象，T推断为对象类型
	var obj=identity({name:"test"})
	console.log("泛型："+typeof str)
	console.log("泛型："+typeof num)
	console.log("泛型："+typeof obj)
	```
## TS 类型断言
### TS类型断言
1. 类型断言（Type Assertion）是告诉编译器“我比你更清楚这个值的类型”的机制，允许开发者手动覆盖TS的类型推断结果，类似于Go中的断言，仅在**编译阶段生效，不产生任何运行时代码**
### 语法形式
1. 类型断言有两种写法，推荐使用as语法，尖括号语法在JSX文件中会与标签语法冲突
	```ts
	const str1:any="hello"
	const len1:number=(<string>str1).length
	
	const str2:any="world"
	const len2:number=(str2 as string).length
	
	console.log(len1)
	console.log(len2)
	```
### 常见使用场景
#### 1. 处理any/unknown类型
1. 从外部接口，JSON解析等场景获取的数据通常为any，通过断言可以恢复类型提示
	```ts
	const response:any={name:"Alice",age:25}
	const user=response as {name:string,age:number}
	console.log(user.name)
	console.log(user.age)
	```
#### 2. 收窄联合类型
1. 当已知联合类型的具体分支，但编译器无法自动判断时，可使用断言明确类型
	```ts
	type shape =
	    | { kind: "circle"; radius: number }
	    | { kind: "rect"; width: number; height: number }
	function getArea(s: shape): number {
	    if (s.kind == "circle") {
	        return Math.PI * (s as { kind: "circle"; radius: number }).radius * 2
	    }
	    const rect = s as { kind: "rect"; width: number; height: number }
	    return rect.width * rect.height
	}
	console.log(getArea({ kind: "circle", radius: 12 }).toFixed(2))
	console.log(getArea({ kind: "rect", width: 12,height:12 }))
	```
#### 3. 操作DOM元素
1. `document.querySelector`返回的时`Element | null`，断言为具体元素类型后才能访问其专属属性
	```ts
	// querySelector 返回 Element | null
	const input = document.querySelector("#username") as HTMLInputElement;
	// 断言后可访问 HTMLInputElement 的专属属性
	// console.log(input.value);
	// 更安全的写法：先判空再断言
	const btn = document.querySelector("#submit");
	if (btn) {
	    (btn as HTMLButtonElement).disabled = true;
	}
	```
### 非空断言!
1. 在值后加!，告诉编译器该值不为`null`或`undefined`，适用于能确保非空但编译器无法推断的场景
	```ts
	function printLength(str?:string){
	    //用!断言str一定有值
	    console.log(str!.length)
	}
	printLength("hello")
	```
### 常量断言 as const
1. `as const`将字面量推断为最窄的只读字面量类型，用于定义枚举值，配置常量和元组
	```ts
	const colors1=["red","green","blue"]
	colors1.push("yellow")
	const colors2=["red","green","blue"] as const
	//colors2.push("yellow")//错误：只读数组不能push
	const config={
	    host:"localhost",
	    port:3000
	} as const
	//config.port=8080
	console.log(colors2)
	console.log(config.host)
	console.log(config.port)
	```
### 断言不是类型转换
1. 类型断言只影响编译器的类型检查，编译后不生成任何转换代码，将`42`断言为`number`，运行时仍然是字符串
	```ts
	const strNum:any="42"
	const wrongNum=strNum as number
	console.log(typeof wrongNum)
	console.log(wrongNum+1)
	const realNum=Number(strNum)
	console.log(typeof realNum)
	console.log(realNum+1)
	```
### 双重断言
1. 当两个类型之间没有重叠关系，TS会拒绝直接断言，可以借助`unknown`作为中转，但是这是危险操作，要尽量避免
	```ts
	const num=42
	const str=num as unknown as string
	console.log(str)
	console.log(typeof str)//运行时类型未变，断言只在编译期生效
	```
## TS null和undefined
### null和undefined
1. TS中，`null`和`undefined`有特殊的处理方式
2. 启用`strictNullChecks`后，需要显式处理这些值，这有助于编写更安全的代码![](assets/Pasted_image_20261022193645.png)
### 为什么要处理
1. JS中`null`和`undefined`是常见的错误来源，很多运行错误都与之相关
2. TS中的`strictNullChecks`选项要求开发者显示处理可能为空的值
3. 这虽然增加了编码工作量，但能大幅减少空值导致的运行时错误，提高代码可靠性
4. `null`表示空值，即这里没有值，`undefined`表示未定义，即这里还没有被赋值
### null和undefined基础
1. `null`表示控制，`undefined`表示未定义，两者在TS中是独立的类型
	```ts
	//声明null类型的变量，只能赋值为null
	var empty:null=null
	//声明unfined类型的变量，只能赋值为undefined
	var notDefined:undefined=undefined
	console.log("null:"+empty)
	console.log("undefined:"+notDefined)
	```
2. 在不启用`strictNullChecks`的情况下，这些类型可以相互赋值。启用后需要显式声明
### 联合类型处理null
1. 启用`strictNullChecks`后，需要使用联合类型显式声明可能为`null`的值
	```ts
	var name:string|null="Alice"
	name=null
	//访问可能是null的值需要先检查
	//函数参数可能是字符串或null
	function getLeng(str:string|null):number{
	    if(str===null){
	        return 0;
	    }
	    return str.length//推断str不是null
	}
	console.log("长度："+getLeng("hello"))
	console.log("长度："+getLeng(null))
	```
### 可选参数和属性
1. 可选参数和属性自动包含`undefined`，不需要显式声明`null`
	```ts
	//可选参数：使用？标记
	//参数可能是string或者undefined
	function greet2(name?: string): string {
	    if (name === undefined) {
	        return "Hello,stanger"
	    }
	    return "hello," + name
	}
	console.log(greet2("allice"))
	console.log(greet2())
	//可选属性：使用？标记 
	//age属性可选，可能不存在
	interface User {
	    name: string
	    age?: number//可选属性
	}
	var user: User = { name: "bob" }
	console.log("用户:" + JSON.stringify(user))
	```
2. 可选参数`name?:string`等同于`string|undefined`
### 非空断言运算符
1. 使用！告诉编译器值不为`null`和`undefined`
	```ts
	function getLeng2(str: string | null) {
	    //非空断言：告诉编译器str不为null
	    //这是一个危险的写法，如果str真的为null会报错
	    return str!.length
	}
	console.log("长度: " + getLeng2("hello"));
	```
2. 非空断言会绕过TS的类型检查，如果值实际为null，运行时仍会报错，尽量避免使用
### 空值合并运算符
1. 使用`??`提供默认值，只有值为`null`和`undefined`时才会使用默认值
	```ts
	var name:string|null=null
	//??运算符：左侧为null/undefined时使用右侧值
	//如果name为null，使用"Guest"
	var displayName=name??"Guset"
	console.log("显示名称："+displayName)
	
	//对比||运算符（会把0和空字符串是为false）
	var num1:number|null=0
	var result1=num??100
	var result2=num||100
	console.log("?? 结果: " + result1);
	console.log("|| 结果: " + result2);
	```
### 可选链
1. 使用`?.`安全访问可能不存在的嵌套属性，避免多层嵌套时的空值检查
	```ts
	interface Person{
	    name:string
	    address?:{
	        city:string;
	    }
	}
	var person:Person={name:"Alice"}
	// 可选链：安全访问可能不存在的属性
	// 如果 address 不存在，返回 undefined 而不会报错
	var city = person.address?.city;
	console.log("城市: " + city);
	console.log("城市: " + (person.address?.city ?? "未知"));
	```
## TS Symbol
### TS Symbol
1. `Symbol`是ES6映入的原始数据类型，表示唯一的标识符
2. 在TS中，Symbol可以用作对象的属性键，确保属性的唯一性
3. 在需要创建私有属性，避免属性名冲突等场景非常有用
4. ![](assets/Pasted_image_20261102144151.png)
### Symbol的意义
1. JS中对象的属性名都是字符串，有时可能发生冲突
2. `Symbol`中提供了创建唯一标识符的方式，每次调用`Symbol()`都会创建一个新的、唯一的值，与任何其他值都不相等
	```ts
	var sym1=Symbol("description")
	var sym2=Symbol("description")
	console.log("sym1===sym2:"+(sym1===sym2))
	console.log("sym1:"+sym1.toString())
	```
### Symbol作为对象属性
1. `Symbol`可以用作对象的属性值，创建唯一的属性名
	```ts
	//创建Symbol作为属性键
	var sym=Symbol("key")
	//使用Symbol作为对象的属性键
	var obj={
	    name:"Alice",
	    [sym]:"secret value"// Symbol属性，计算属性名
	}
	console.log("普通属性"+obj.name)
	console.log("Symbol属性"+obj[sym])
	// Symbol属性不会出现在JSON中
	console.log("对象："+JSON.stringify(obj))
	```
2. Symbol属性不会出现在JSON序列化中，也不会被`for...in`遍历到，可以用来创建私有属性
### 全局Symbol注册表
1. 使用`Symbol.for()`访问全局注册表中的`Symbol`，相同的`key`会返回相同的`Symbol`
2. 使用`Symbol.for()`创建/获取全局`Symbol`，没有创建新的，存在返回已有的
	```ts
	var globalSym1=Symbol.for("global")
	var globalSym2=Symbol.for("global")
	    // 相同key的Symbol是相同
	    console.log("全局Symbol相等"+(globalSym1===globalSym2))
	    //获取Symbol的key
	    console.log("Symbol key:"+Symbol.keyFor(globalSym1))
	```
### 内置Symbol
1. JS定义了一些内置的`Symbol`，用于自定义语言行为
	```ts
	// Symbol.iterator用于定义对象的默认迭代器
	var arr=[1,2,3]
	// 获取数组中的迭代器
	var iterator=arr[Symbol.iterator]()
	// 使用迭代器遍历
	console.log("第一个元素："+iterator.next().value)
	console.log("第二个元素："+iterator.next().value)
	// 用Symbol.toStringTag自定义对象toString() 返回值
	var obj1={
	    [Symbol.toStringTag]:"MyObject"
	}
	console.log("对象类型："+obj1.toString())
	```
2. 内置`Symbol`用于自定义语言行为，如迭代器，类型转换等，是JS高级特性的基础
### Symbol类型注解
1. 在TS中使用`Symbol`类型进行类型注解，就是用小写的 `symbol` 告诉编译器类型是`Symbol`
	```ts
	// Symbol类型注解
	var sym: symbol=Symbol("key")
	// 对象类型为symbol，值为string
	var obj2:{[key:symbol]:string}={}
	// 使用Symbol作为键
	obj[sym]="value"
	console.log("Symbol属性值："+obj[sym])
	```
## TS特殊类型
### 特殊类型
1. 包括四种：`never`，`void`，`unkonwn`和`any`
2. 在类型中扮演着重要的作用，分别处理特定的场景![](assets/Pasted_image_20261108100715.png)
### never类型
1. `never`表示永不返回的类型，通常用于抛出异常或无限循环的函数
	```ts
	function throwError(message:string):never{
	    throw new Error(message)
	}
	
	// never是所有类型的子类型
	// never可以赋值给任何类型
	let neverValue:never=throwError("test")
	let num:number=neverValue
	console.log("never 赋值给number"+num)
	```
2. `never`赋值给`number:undefined`
### void类型
1. `void`表示没有返回值，通常声明没有`return`的函数
	```ts
	// 无返回值函数
	// 函数执行后没有返回值
	function logMessage(message: string): void {
	    console.log("日志: " + message);
	    // 没有 return 语句，或 return undefined
	}
	
	logMessage("Hello");
	
	// void 变量（很少使用）
	// 只能赋值为 undefined
	var empty: void = undefined;
	console.log("void 变量: " + empty);
	```
1. 与undefined相似，表示这个函数没有返回值
### unknown类型
1. `unknown`是类型安全的`any`，使用`unknown`，必须先进行类型检查
	```ts
	var value: unknown="123"
	value=42
	value=true
	//未知类型不能直接赋值给其他类型
	//var str:string=value;//会报错
	if(typeof value==="string"){
	    var str:string=value
	    console.log("字符串长度"+str.length)
	}
	```
2. 安全：`unknown` 强制要求在使用前进行类型检查，这保护了类型安全。处理未知来源的数据时，应该使用 `unknown` 而不是 `any`。
### any类型
1. 上述，any会直接绕过类型检查，可以赋值任意类型，在TS中很不安全
	```ts
	var anyting:any="hello"
	anyting=1
	anyting=true
	var str:string=anyting
	var num:number=anyting
	console.log("字符串："+str)
	console.log("数字："+num)
	var obj:any={}
	//不会报错，即使没有这个方法
	obj.foo();
	obj.bar="value"
	```
2. 尽量避免使用
### 对比
1. `any`和`unknown`

|特性|any|unknown|
|---|---|---|
|接受任意类型|✓ 是|✓ 是|
|直接赋值给其他类型|✓ 是|✗ 否（需检查）|
|直接调用方法|✓ 是|✗ 否（需检查）|
|类型安全|✗ 无|✓ 有|

2. `never`和`void`

|特性|never|void|
|---|---|---|
|含义|永不返回|没有返回值|
|用于函数|抛出异常/无限循环|普通无返回值函数|
|可赋值给其他类型|✓ 是（子类型）|只能赋值给 void/any|
### never的穷举检查
1. `never`类型的一个重要用途是进行穷举检查，确保所有可能的情况都被处理
	```ts
	type Shape = { kind: "circle", radius: number } | { kind: "square", side: number }
	function area(shape: Shape): number {
	    switch (shape.kind) {
	        case "circle":
	            return 123
	        case "square":
	            return 321
	        default:
	            //default分支处理所有未料到情况
	            //如果添加新的shape但没有处理，编译器会报错
	            var _exhaustive: never = shape
	            return _exhaustive
	    }
	}
	```
## TS Set/WeakMap
### Set/WeakMap
1. 需要处理唯一值集合和键值对映射
2. `Set`提供自动去重功能
3. `WeakSet/WeakMap`使用弱引用，不会阻止垃圾回收，适用于需要避免内存泄漏的场景
### Set
1. `Set`值的集合，值唯一，不允许重复
	```ts
	var numbers=new Set<number>()
	
	//添加元素
	numbers.add(1)
	numbers.add(2)
	numbers.add(3)
	numbers.add(1)
	
	//检查大小和包含
	console.log("set 大小"+numbers.size)
	console.log("是否包含2："+numbers.has(2))
	
	//遍历Set
	numbers.forEach(function(value){
	    console.log("值："+value)
	})
	//转换为数组
	var arr=Array.from(numbers)
	console.log("转换为数组："+arr)
	```
### Set类型注解
1. 可以显式指定`Set`中值的类型
	```ts
	//字符串Set只能添加字符串类型的值
	var stringSet:Set<string>=new Set()
	stringSet.add("a")
	stringSet.add("b")
	
	//对象Set
	interface Person{
	    name:string
	}
	var personSet:Set<Person>=new Set()
	personSet.add({name:"Alice"})
	personSet.add({name:"Bob"})
	
	console.log("字符串 Set: " + Array.from(stringSet));
	console.log("对象 Set 大小: " + personSet.size);
	```
### WeakSet
1. `WeakSet`存储对象引用，引用未弱引用（不影响垃圾回收）
	```ts
	var weakSet=new WeakSet()
	var obj1={name:"a"}
	var obj2={name:"b"}
	weakSet.add(obj1)
	weakSet.add(obj2)
	
	console.log("是否包含obj1"+weakSet.has(obj1))
	weakSet.delete(obj1)
	console.log("删除后是否包含obj1"+weakSet.has(obj1))
	```
1. `WeakSet`不能遍历，类型注解只能是`object`，使得`WeakSet`适合存储需要被垃圾回收的对象
### Map
1. `Map`是键值对集合，键可以是任意类型
	```ts
	var map=new Map<string,number>()
	map.set("one",1)
	map.set("two",2)
	map.set("thr",3)
	console.log("获取two："+map.get("two"))
	console.log("Map大小"+map.size)
	console.log("是否包含three"+map.has("thr"))
	
	map.forEach(function(value,key){
	    console.log(key+":"+value)
	})
	console.log("转换为数组："+Array.from(map.entries()))
	```
### WeakMap
1. `WeakMap`的键是弱引用，不影响垃圾回收
	```ts
	// WeakMap 的键必须是对象
	// 键类型为 object，值类型为 string
	var weakMap=new WeakMap<object,string>()
	var keyObj={id:1}
	weakMap.set(keyObj,"value1")
	// 获取值
	console.log("获取值: " + weakMap.get(keyObj));
	console.log("是否包含: " + weakMap.has(keyObj));
	// 删除键值对
	weakMap.delete(keyObj);
	console.log("删除后: " + weakMap.has(keyObj));
	```
### 实际应用
1. 统计数组元素出现次数
	```ts
	function contEle(arr:string[]):Map<string,number>{
	    var counts=new Map<string,number>()
	    for(var i=0,arr_1=arr;i<arr_1.length;i++){
	        var item=arr_1[i]
	        var cur=counts.get(item)||0
	        counts.set(item,cur+1)
	    }
	    return counts
	}
	// 测试
	var fruits = ["apple", "banana", "apple", "orange", "banana", "apple"];
	var result = contEle(fruits);
	// 遍历结果
	result.forEach(function(count, fruit) {
	    console.log(fruit + ": " + count);
	});
	```
## TS元组
### 元组（Tuple）
1. 数组中元素的数据类型都一般是相同的（`any[]`类型的数组可以不同），如果存储的元素数据类型不同，则需要使用元组，元组是一种特殊类型的数组，允许在数组中存储不同类型的元素，与普通数组不同，元组中每个元素都有明确的类型和位置，元组可以在很多场景下用于表示固定长度，且各元素类型已知的数据结构
2. `let tuple:[类型1,类型2,类型3]`
```ts
let mytuple:[number,string]
mytuple=[42,"Runoob"]
console.log("Tuple1 is"+mytuple[0])
```
### 元组运算
1. 可以使用`push()`和`pop()`添加和移除元素
2. 添加的元素必须符合元组定义中的类型约束，否则会报错
	```ts
	let mytuple2=["124",13]
	mytuple2.push("work")
	console.log(mytuple2)
	let last=mytuple2.pop()
	console.log(last)
	console.log(mytuple2)
	```
### 更新元组
1. 元组是可变的
	```ts
	var mytuple = [42, "Runoob", "Taobao", "Google"]; // 创建一个元组
 console.log("元组的第一个元素为：" + mytuple[0]) 
  
 // 更新元组元素
 mytuple[0] = 121     
 console.log("元组中的第一个元素更新为："+ mytuple[0])
	```
### 解构元组
1. 可以把元组元素赋值给变量
	```ts
	let a: [number, string, boolean] = [42, "Hello", true];// 创建一个元组
	 
	var [b,c] = a 
	console.log( b )    
	console.log( c )
	```
### 标签元组
1. TS允许为元组中的每个元素添加标签，使元组的含义更清晰
	```ts
	let tuple:[id:nubmer, name: string]=[1,"a"]
	```
### 元组实际应用
1. 元组常用于函数返回多个值的场景，或者表示某些固定结构的数据 
	```ts
	function getUserInfo():[number,string]{
	    return [1,"john"]
	}
	const [userId,userName]=getUserInfo()
	console.log(userId)
	console.log(userName)
	```
### 元组的类型推断
1. TS可以根据数组的元素自动推断出元组的类型
	```ts
	let tuple=[42,"hello"] as const
	```
### 连接元组
1. 元组可以使用数组的`concat`方法进行连接，连接之后结果是一个普通的数组
```ts
let tuple_1:[number,string]=[42,"123"]
let tuple_2:[boolean,number]=[true,123]
// 展开运算符，更现代简洁
let res = [...tuple_1, ...tuple_2]; 
```

### 切片元组
1. 可以使用数组的slice方法对元组进行切片操作，返回新数组
```ts
let tuple_3:[number,string,boolean]=[42,"111",true]
let sliced=tuple_3.slice(1)
console.log(sliced)
```
### 遍历元组
1. for...of或者forEach都可以用来遍历元组
	```ts
	let tuple_4=[42,"hello",true]
	for(let item of tuple_4){
	    console.log(item)
	}
	tuple_4.forEach(item=>console.log(item))
	```
### 转换为普通数组
1. 元组是固定长度，固定类型的数组，但是可以转换为普通数组处理
	```ts
	let tuple_5=[42,"hello",true]
	let array=Array.from(tuple_5)
	array.push("new")
	console.log(array)
	```
### 扩展元组
1. 使用剩余运算符可以将多个元组合并为新元组
	```ts
let tuple1: [number, string] = [42, "Hello"];
 let tuple2: [boolean] = [true];
 let expand:[...typeof tuple1 ,...typeof tuple2]=[42,"hello",...tuple2]
 console.log(expand)	
	```
## TS 联合类型
### TS联合类型
1. 联合类型可以通过管道将变量设置为多种类型，赋值时可以根据设置的类型来赋值
	```ts
	var val:string|number
 val=12
 console.log("数字"+val)
 val="range"
 console.log("字符串"+val)
	```
2. 如果赋值的不是定义时指定的类型就会报错
3. 联合类型也可以作为函数入参使用：
	```ts
	function disp(name:string|string[]){
     if(typeof name=="string"){
         console.log(name)
     }else{
         var i
         for(i=0;i<name.length;i++){
             console.log(name[i])
         }
     }
 }
 disp("Runoob")
 console.log("输出数组")
 disp(["Runoob","Google","fie"])
	```
### 联合类型数组
1. 也可以将数组声明为联合类型
```TypeScript
var arr:number[]|string[]
var i:number
arr=[1,2,4]
console.log("数字数组"+arr)
arr=["df","32r","dfa"]
console.log("字符串数组"+arr)
```
## TS 接口
### TS 接口
1. 接口时一系列抽象方法的声明，是一些方法特征的集合，这些方法都应该是抽象的，需要有具体的类去实现，然后第三方就可以通过这组抽象方法调用，让具体的类执行具体的方法
	```ts
	interface IPerson{
	    firstName:string
	    lastName:string
	    sayHi:()=>string
	}
	var customer:IPerson={
	    firstName:"Tom",
	    lastName:"Hanks",
	    sayHi:():string=>{return "hi"}
	}
	console.log("customer 对象")
	console.log(customer.firstName)
	console.log(customer.lastName)
	console.log(customer.sayHi())
	var employee:IPerson={
	    firstName:"Tom",
	    lastName:"Hanks",
	    sayHi:():string=>{return "hi"}
	}
	console.log("employee 对象")
	console.log(employee.firstName)
	console.log(employee.lastName)
	console.log(employee.sayHi())
	```
### 联合类型和接口
1. 如何在接口中使用联合类型
	```ts
	interface RunOptions{
     program:string
     commandline:string[]|string|(()=>string)
 }
 //commandline是字符串
 var options:RunOptions={program:"test",commandline:"hello"}
 console.log(options.commandline)
 
 options={program:"test1",commandline:["hello","world"]}
 
 console.log((options.commandline as string[])[0])
 console.log((options.commandline as string[])[1])
 
 options={program:"tes",commandline:()=>{return "hello"}}
 var fn:any=options.commandline
 console.log(fn())
	```
### 接口和数组
1. 接口可以将数组的索引和元素设置为不同类型，索引可以是数字或字符串
	```ts
	interface namelist{
	    [index:number]:string
	}
	// 不能是其他类型，需要时string数组
	var list2:namelist=["a","b","c"]
	
	interface age{
	    [index:string]:number
	}
	var agelist:age={}
	// 可以使用string作为索引
	agelist["fff"]=15
	```
### 接口继承
1. 接口继承可以通过其他接口来扩展自己
2. TS允许接口继承多个接口
3. 继承使用关键字`extends`
	```ts
	//单继承
	interface Person{
	    age:number
	}
	interface Musician extends Person{
	    instrument:string
	}
	var drummer=<Musician>{}
	drummer.age=27
	drummer.instrument="ru"
	console.log("年龄:  "+drummer.age)
	console.log("喜欢的乐器:  "+drummer.instrument)
	//多继承
	interface IParent1{
	    v1:number
	}
	interface IParent2{
	    v2:number
	}
	interface Child extends IParent1,IParent2{}
	var Iobj:Child={v1:12,v2:23}
	console.log("value 1: "+Iobj.v1+" value 2: "+Iobj.v2)
	```
## TS 类
### TS 类
1. 类是面向对象编程（OOP）的核心概念，是一种模板或蓝图，用于创建具有相同属性和方法的对象，TS完全支持面向对象编程，提供了类，继承，访问修饰符等特性
2. 类封装了数据（属性）和行为（方法），使代码更加模块化、可复用和易维护。通过类，可以创建多个具有相同结构的对象，这些对象称之为类的实例
### 类的定义
1. TS使用`class`关键字定义类，一个类可以包含：
	1. 字段（`Field`）：类中声明的变量，表示对象的属性
	2. 构造函数（`Constructor`）：类实例化时调用的特殊方法，用于初始化对象
	3. 方法（`Method`）：类中定义的函数，表示对象的行为
	```ts
	class class_name{
	    field1:string
	    field2:string
	    constructor(field1:string,field2:string){
	        this.field1=field1
	        this.field2=field2
	    }
	}
	var c=new class_name("11","22")
	console.log(c.field1+" "+c.field2)
	```
### 构造函数
1. 类的字段存储对象数据，构造函数在对象创建时自动调用，用于初始化字段
	1. `this`关键字指向当前类的实例
	2. 构造函数的参数名可以与字段名相同，通过`this.field`区分
	3. 使用`new`关键字创建类的实例
2. TS的类在比编译后会转换为JS的构造函数原型模式，接口不会出现在编译结果中
### 访问控制修饰符
1. `public`：公有成员，可以在任何地方访问（默认）
2. `private`：私有成员，只能在类的内部访问
3. `protected`：受保护成员，可以在类的内部和子类中访问
### 类的继承
1. 继承允许创建一个类（子类）从另一个类（父类）获取属性和方法，子类可以复用父类的代码，还可以扩展和重写父类的方法
2. TS不支持多继承（一个类继承多个类），但支持多层继承（A继承B，B继承C）
	```ts
	class Root{
	    str:string
	    constructor(str:string){
	        this.str=str
	    }
	}
	class Child extends Root{
	
	}
	class Leaf extends Child{
	
	}
	var leaf=new Leaf("1112")
	leaf.str="hello"
	console.log("str值："+leaf.str)
	```
### 方法重写
1. 子类可以重写（`Override`）父类的方法，即子类中定义与父类同名的方法，实现自己的行为，使用`super`关键字可以调用父类的方法
	```ts
	class PrinterClass{
	    doPrint():void{
	        console.log("father")
	    }
	}
	class ChildPrinter extends PrinterClass{
	    doPrint(): void {
	        super.doPrint()
	        console.log("child")
	    }
	}
	var obj=new ChildPrinter()
	obj.doPrint()
	```
### 静态成员
1. 使用`static`关键字定义的成员属于类本身，而不是类的实例。可以直接通过类名访问，不需要创建实例
	```ts
	class test{
	    static num:number
	    static disp():void{
	        console.log("111")
	    }
	}
	test.num=12
	test.disp()
	```
2. 静态成员常用于定义类的常量，工具方法，单例模式
### instanceof运算符
1. `instanceof`用于判断对象是否某个类的实例
	```ts
	class Person{}
	var obj1=new Person()
	var isPerson=obj1 instanceof Person
	console.log(isPerson)
	```
### 类实现接口
1. 类可以使用`implements`关键字实现接口，确保类符合接口定义的契约
	```ts
	interface ILoan{
	    interest:number
	}
	class AgrLoan implements ILoan{
	    interest: number
	    rebate:number
	    constructor(){
	        this.interest=1
	        this.rebate=2
	    }
	}
	var loan=new AgrLoan()
	console.log(loan.interest+" "+loan.rebate)
	```
### 抽象类
1. 抽象类不能实例化，只能作为基类供子类继承。抽象类可以包含抽象方法（没有实现的占位方法），子类必须实现这些方法
	```ts
	abstract class Animal{
	    abstract makeSound():void //抽象方法，子类必须实现
	    move():void{
	        console.log("move")
	    }
	}
	class Dog extends Animal{
	    makeSound(): void {
	        console.log("bark")
	    }
	}
	var dog=new Dog()
	dog.move()
	dog.makeSound()
	```
## TS对象
### 对象
1. 对象时包含一组键值对的实例，值可以是标量，函数，数组，对象
	```ts
	var object_name={
	    key1:"name1",
	    key2:"name2",
	    key3:function(){},
	    key4:["content1","constent2"]
	}
	```
### 鸭子类型（Duck Typing）
1. 鸭子类型是动态类型的一种风格，是多态的一种形式
2. 在这种风格中，一个对象有效的语义，不是继承自特定的类或实现特定的接口，而是由“当前方法和属性的集合”决定
## TS 泛型
### TS 泛型
1. 泛型（`Generics`）是一种编程语言特性，允许在定义函数、类、接口等时使用占位符来表示类型，而不是具体的类型
2. 泛型是一种在编写可重用，灵活且类型安全的代码时非常有用
3. 使用泛型的主要目的是为了处理不特定类型的数据，使得代码可以适用于多种数据类型而不失去类型检查
4. 优势：
	1. **代码重用**：可以编写与特定类型无关的通用代码，提高代码的复用性
	2. **类型安全**：在编译时进行类型检查，避免在运行时出现类型错误
	3. **抽象性**：允许编写更抽象和通用的代码，适应不同的数据类型和数据结构
### 泛型标识符
1. 在泛型中，通常使用约定熟成的标识符，比如T（表示Type）、U、V等，但实际上可以使用任何标识符
	1. T：代表Type，是最常见的泛型类型参数名
	2. K，V：用于表示键（Key）和值（Value）的泛型类型参数
	3. E：用于表示数组元素的泛型类型参数
	4. R：用于表示函数返回值的泛型类型参数
	5. U，V：表示第二个，第三个泛型类型参数
### 泛型函数（Generic Functions）
1. 使用泛型创建一个可以处理不同类型的函数：
	```ts
	function identity<T>(arg:T):T{
		return arg
	}
	// 使用泛型函数用<>指定类型
	let result=identity<string>("Hello")
	console.log(result)
	let numberResult=identity<number>(42)
	console.log(numberResult)
	```
### 泛型接口（Generic Interfaces）
1. 可以使用泛型来定义接口，使接口的成员能够使用任意类型
	```ts
	interface Pair<T,U>{
	    first:T
	    second:U
	}
	let pair:Pair<string,number>={first:"hello",second:42}
	console.log(pair)
	```
2. 这里定义了一个泛型接口`Pair`，它有两个类型参数T和U。然后，使用这个泛型接口创建了一个对象`pair`，其中`first`是字符串类型，`second`是数字类型
### 泛型类（Generic Classes）
1. 泛型也可以应用于类的实例变量和方法
	```ts
	class Box<T>{
	    private value:T
	    constructor(value:T){
	        this.value=value
	    }
	    getValue():T{
	        return this.value
	    }
	}
	let stringBox=new Box<string>("TS")
	console.log(stringBox.getValue())
	```
### 泛型约束
1. 想限制泛型的类型范围，可以使用泛型约束
	```ts
	interface LengthWise{
	    length:number
	}
	function logLength<T extends LengthWise>(arg:T):void{
	    console.log(arg.length)
	}
	logLength("hello")
	// 错误的使用，因为数字没有 length 属性  
	logLength(42); // 错误
	```
2. 定义了一个泛型函数`logLength`，它接受一个类型为T的参数，约束条件为必须实现`LengthWise`接口，该接口要求有`length`属性，因此`string`可以正常调用，但是`number`不行，它没有length属性
### 泛型与默认值
1. 可以给泛型设置默认值，使得在不指定类型参数时能够使用默认类型
	```ts
	// 基本语法
	function defaultValue<T = string>(arg: T): T {
	    return arg;
	}
	// 使用带默认值的泛型函数
	let result1 = defaultValue("hello"); // 推断为 string 类型
	let result2 = defaultValue(42);      // 推断为 number 类型
	```
2. 没有显示指定类型，会使用默认类型string
## TS 命名空间
### TS 命名空间
1. 命名空间的目的是解决重名问题
2. TS中命名空间使用`namespace`来定义，语法格式如：
	```ts
	namespace SomeNameSpaceName{
	    export interface ISomeInterfaceName{}
	    export class SomeClassName{}
	}
	```
3. 以上定义了一个命名空间`SomeNameSpaceName`如果需要在外部可以调用`SomeNameSpaceName`中的类和接口，需要在类和接口添加`export`关键字，调用方式为：
	```ts
	SomeNameSpaceName.SomeClassName
	```
4. 如果一个命名空间在一个单独的TS文件中，应该使用三斜杠`///`引用它，格式如下：
	```ts
	/// <reference path="SomeFileName.ts" />
	```
5. 以上的跨文件合并在全局脚本模式下可以使用，但目前开发中基本都是用ES模式，绝大情况下都不需要使用namesapce，因此该章节跳过
## TS 模块系统
### 模块系统
1. 模块系统是现代TS开发的基础，
2. TS完全支持ES Module语法，并提供了丰富的模块解析策略
3. 通过模块系统，可以将代码分割成可重用的单元，实现代码组织和复用![](assets/Pasted_image_20261209192724.png)
### 使用模块系统的目的
1. 随着项目规模增长，代码量会越来越大
2. 将代码分散到多个文件中，通过模块组织，可以提高代码可维护性和可复用性
3. 模块系统让每个文件都有自己的作用域，避免变量污染
4. `export`导出，`import`导入
### 导出
1. 可以将变量，函数，类，接口等导出供其他模块使用
	```ts
	// 导出变量
	export var name = "Alice";
	export const age = 25;
	
	// 导出函数
	export function greet(message: string): string {
	    return "Hello, " + message;
	}
	
	// 导出类
	export class User {
	    // 构造函数参数属性
	    constructor(public name: string) {}
	
	    // 自我介绍方法
	    introduce(): string {
	        return "I am " + this.name;
	    }
	}
	
	// 导出接口（接口在编译后会消失，仅用于类型检查）
	export interface Config {
	    // 配置主机
	    host: string;
	    // 配置端口
	    port: number;
	}
	
	// 批量导出：重命名导出
	export { name as userName, age as userAge };
	```
### 导入
1. 使用`import`从其他模块导入导出内容
	```ts
	// 命名导入：从模块中导入指定的内容
	import { name, age, greet } from "./user";
	
	// 默认导入：导入模块的默认导出
	import User from "./user";
	
	// 全部导入：将模块所有导出放入一个对象
	import * as UserModule from "./user";
	
	// 重命名导入：避免命名冲突
	import { greet as sayHello } from "./user";
	
	// 使用导入的内容
	console.log(greet("World"));
	console.log(sayHello("TypeScript"));
	```
### 默认导出
1. 每个模块可以有一个默认导出，默认导出在导入时可以取任何名字
	```ts
	var disp=()=>{
	    console.log("123")
	}
	export default disp
	
	```
	```ts
	import test from "./Export.js"
	test()
	```
### 重新导出
1. 重新导出用于聚合多个模块的内容，或将一个模块的导出暴露给另一个模块
	```ts
	// 从其他模块重新导出指定内容
 export { name, age } from "./user";
 
 // 重新导出默认导出（需要重命名）
 export { default as User } from "./user";
 
 // 重新导出所有内容
 export * from "./math";
	```
### 动态导入
1. 动态导入可以在运行时加载模块
	```ts
	async function load() {
	    var {disp:math}=await import("./Array.js")
	    math(["1","2","3"])
	}
	load()
	```
2. 注：导入的时候会把文件从头到位执行一遍，模块文件一般只方定义和export，不要调用函数
## TS 声明文件
### 声明文件
1. 声明文件时TS与JS库直接的翻译官，它告诉TS一个JS库暴露了哪些功能，参数是什么类型，返回值是什么
### 原因
1. 用TS写项目时，需要引入一个第三方的JS库（如`jQuery`），可能会写出
	```ts
	$('#foo');
	// 或
	jQuery('#foo');
	```
2. 这段代码在纯JS项目中完全没有问题，但在TS文件中会直接报错，因为TS不认识`$`和`jQuery`是什么，TS的核心功能就是类型检查——它在编译截断就要知道每个变量，每个函数的类型，但是`jQuery`是一个纯JS库，没有任何类型信息，TS看不懂它
### 修复
1. 最简单的方式是使用`declare`关键字手动告诉TS：\[这个变量存在，它的类型是这样的]：
	```ts
	declare var jQuery:(selector: string)=>any
	jQuery("#foo")
	```
2. 声明一个变量`jQuery`是一个函数，接受一个`string`类型的参数，返回值可以是任意类型（`any`）
3. `declare`关键字声明的类型只在编译阶段起作用，编译后的JS代码会被完全删除，不会影响运行时的行为
4. 但是`declare`只能解决单个文件的临时问题，每个文件中去手写不好用，因此可以使用声明文件
### 声明文件
1. 所有`declare`声明集中放到一个单独文件中，项目中任何TS都可以引用
#### 文件命名规范
1. 声明文件统一以`.d.ts`为后缀，`d`代表`declaration`（声明）。例如：
	```
	runoob.d.ts
	```
2. 声明模块
```ts
declare module Module_Name {
}
```
3. 在TS文件中通过三斜线引入声明文件
```ts
/// <reference path = "runoob.d.ts" />
```
#### 示例
1. Calc.js
	```ts
	// 文件路径：Calc.js
	// 这是一个模拟的第三方 JavaScript 库
	
	// 声明 Runoob 命名空间变量（如果不存在则创建空对象）
	var Runoob;
	
	// 使用立即执行函数（IIFE）封装代码，避免内部变量泄漏到全局作用域
	(function(Runoob) {
	    // Calc 构造函数，用于创建计算器对象
	    var Calc = (function () {
	        function Calc() {
	            // 当前无需初始化参数，保留构造函数以便后续扩展
	        }
	        return Calc;
	    })();
	
	    // doSum 方法：计算从 0 到 limit 的所有整数之和
	    // limit（必填）：累加的上限值，包含该值本身
	    // 示例：limit=10 时，计算 0+1+2+...+10 = 55
	    Calc.prototype.doSum = function (limit) {
	        var sum = 0;
	
	        for (var i = 0; i <= limit; i++) {
	            sum = sum + i;
	        }
	        return sum;
	    }
	
	    // 将 Calc 构造函数挂载到 Runoob 命名空间下
	    // 这样外部就可以通过 new Runoob.Calc() 来创建实例
	    Runoob.Calc = Calc;
	    return Calc;
	})(Runoob || (Runoob = {}));
	
	// 库内部自测代码
	var test = new Runoob.Calc();
	```
2. Calc.d.ts
	```ts
	// 文件路径：Calc.d.ts
	// 这是声明文件，只包含类型信息，不包含任何可执行代码
	
	// 声明 Runoob 模块，与 JS 库中的 Runoob 命名空间对应
	declare namespace Runoob {
	   export class Calc {
	      // 声明 doSum 方法：接收一个 number 参数，返回一个 number
	      // 注意：这里只声明了方法的签名，没有方法体（大括号）
	      doSum(limit: number): number;
	   }
	}
	
	```
3. 引用
	```ts
	/// <reference path = "Calc.d.ts" />
	
	// 创建 Calc 实例，TypeScript 现在能正确识别 obj 的类型
	var obj = new Runoob.Calc();
	
	// obj.doSum("Hello"); // 编译错误！"Hello" 是字符串，而 doSum 要求传入 number
	console.log(obj.doSum(10)); // 正确调用：传入 10，期望得到 55
	```
## TS type别名
### TS type别名
1. `type`别名用于为现有类型创建别名，使代码更简洁易读
2. 通过类型别名，可以为复杂类型定义一个简短的名字，提高代码的可维护性![](assets/Pasted_image_20261211103807.png)
### 别名目的
1. 当代码中多次使用同一个复杂类型，每次些完整类型会很冗长
2. `type`别名可以为复杂类型定义一个简洁的名字，让代码更易读，更易维护
3. 特别是在使用联合类型，函数类型，元组等复杂类型时，`type`别名非常有用
### 基本用法
1. 使用`type`关键字为类型定义别名
	```ts
	type ID = string | number
	type Point = { x: number; y: number }
	var userId: ID = "123"
	var productId: ID = 456
	var point:Point={x:10,y:20}
	console.log("用户ID: " + userId);
	console.log("产品ID: " + productId);
	console.log("坐标: " + JSON.stringify(point));
	```
2. 类型别名只是给类型起了个新名字，编译后不会产生实际代码，完全用于开发时的类型检查
### 接口vs类型别名
1. 类型别名和接口非常相似，都可以用来定义对象类型，但有一些细微区别
	```ts
	type PersonType={
	    name:string
	    age:number
	}
	interface PersonInterface{
	    name:string
	    age:number
	}
	var person1:PersonType={name:"A",age:25}
	var person2:PersonInterface={name:"B",age:30}
	console.log("PersonType: " + JSON.stringify(person1));
	console.log("PersonInterface: " + JSON.stringify(person2));
	```
2. `type`可以定义任何类型（联合类型、元组、函数类型），而接口主要用于定义对象类型。接口支持声明合并，`type`不支持
### 类型别名和联合类型
1. 类型别名非常适合定义联合类型，让代码更清晰
	```ts
	type Status="pending"|"success"|"error"
	type Result=string|number|boolean
	function getStatus(status:Status):void{
	    console.log("状态："+status)
	}
	getStatus("success");
	getStatus("error");
	var result: Result = "hello";
	result = 42;
	console.log("结果: " + result);
	```
2. 联合类型别名常用于定义状态码、错误类型、API返回值等场景
### 类型别名与元组
1. 类型别名也可以用于定义元组类型
	```ts
	type Coordinate=[number,number]
	type NameAge=[string,number]
	var coord:Coordinate=[10,20]
	var person:NameAge=["Alice",25]
	console.log("坐标: " + coord);
	console.log("信息: " + person[0] + ", " + person[1]);
	```
2. 元组类型别名让元组的使用更加清洗，避免了每次都需要写出完整元组类型的问题
### 类型别名与函数
1. 类型别名可以简化函数类型的声明
	```ts
	type Callback=(result:string)=>void
	type MathOperation=(a:number,b:number)=>number
	var add:MathOperation=function(a,b){return a+b}
	var multiply:MathOperation=function(a,b){return a*b}
	console.log("加法: " + add(2, 3));
	console.log("乘法: " + multiply(4, 5));
	```
2. 函数类型别名让函数类型声明更简洁，特别在需要多次使用函数签名时
### 类型别名与泛型
1. 类型别名可以配合泛型使用，创建可复用的类型定义
	```ts
	type Result1<T>={success:boolean;data?:T;error?:string};
	type Pair<K,V>={key:K;value:V}
	var result1:Result1<string>={success:true,data:"Hello"}
	var pair:Pair<string,number>={key:"age",value:25}
	console.log("结果: " + JSON.stringify(result));
	console.log("键值对: " + JSON.stringify(pair));
	```
2. 泛型优势：泛型类型别名可以适应不同的数据类型，提高代码复用性
### 类型别名与映射类型
1. 类型别名可以与映射类型结合，创建强大的类型转换
	```ts
	// 映射类型：将所有属性变为只读
	// Readonly<T> 遍历 T 的所有属性并添加 readonly
	type Readonly<T>={readonly[P in keyof T]:T[P]}
	// 映射类型：将所有属性变为可选
	// Partial<T> 遍历 T 的所有属性并添加 ?
	type Partial<T>={[P in keyof T]?:T[P]}
	interface User{
	    name:string
	    age:number
	}
	var readonlyUser:Readonly<User>={name:"A",age:25}
	// readonlyUser.name=1 //只读属性无法修改
	var partialUser:Partial<User>={name:"B"}
	console.log("只读用户: " + JSON.stringify(readonlyUser));
	console.log("部分用户: " + JSON.stringify(partialUser));
	```
2. 映射类型是TS非常强大的特性，可以基于现有类型创建新的类型变化
## TS 字面量类型
### TS 字面量类型
1. 字面量类型（Literal Types）是TS中一种表示特定值而不是通用类型的特性
2. 允许我们将变量类型限制为具体的值，而不是宽泛的`string`，`number`等类型![](assets/Pasted_image_20261211164423.png)
### 字面量类型的目的
1. 在TS中，默认的类型如`string`和`number`过于宽泛
2. 有时需要精确的类型控制，一个变量只能取特定的几个值
3. 字面量类型正是为了解决这类问题而生的
4. 字面量类型是泛型类型（`string`，`number`）的具体值。例如“up”是`string`的子类型，只能赋值给它的值是特定的字符串
### 字符串字面量类型
1. 字符串字面量类型将变量的取值限制为特定的字符串，在需要限制变量只能取某些固定值时非常有用
	```ts
	// 定义字符串字面量类型
	// direction 只能是四个特定值之一
	var direction: "up" | "down" | "left" | "right";
	// 正确：赋值为字面量类型中的值
	direction = "up";
	// 错误：赋值不在列表中的值
	// direction = "upup"; // 编译错误！
	console.log("方向: " + direction);
	// 使用类型别名创建可复用的字面量类型
	// 定义状态类型：只能是三个固定值之一
	type Status = "pending" | "active" | "completed";
	// 使用类型别名
	var currentStatus: Status = "active";
	console.log("状态: " + currentStatus);
	```
2. 字符串字面量常用于定义枚举值、状态码、配置选项等需要限制为特定值的场景
### 数字字面量类型
1. 数字字面量类型将变量的取值限制为特定的数字
2. 这在需要使用特定数值（如状态码、错误码）时非常有用
	```ts
	// 定义数字字面量类型
	// code 只能是三个特定值之一
	var code: 200 | 404 | 500;
	// 正确：赋值 200
	code = 200;
	// 错误：赋值不在列表中的值
	// code = 301; // 编译错误！
	console.log("状态码: " + code);
	// 使用数字字面量模拟枚举
	// 定义一周的天数
	type Weekday = 1 | 2 | 3 | 4 | 5 | 6 | 7;
	// 只能赋值 1-7 之间的数字
	var today: Weekday = 1;
	console.log("今天是星期: " + today);
	```
3. 数字字面量可以替代简单的枚举（enum）使用，尤其在只需要几个固定数值时
### 布尔字面量类型
1. 布尔字面量类型将变量的取值限制为`true`或`false`
	```ts
	// 定义布尔字面量类型
	// isActive 只能是 true 或 false
	var isActive: true | false;
	// 赋值 true
	isActive = true;
	// 实际上 boolean 就是 true | false 的联合类型
	// 所以这两种写法是等价的
	var flag: boolean = true;
	console.log("是否激活: " + isActive);
	```
### 对象字面量类型
1. 对象字面量类型可以定义对象的结构，并可以使用`readonly`修饰符将属性设为只读，这在需要创建不可变对象时非常有用
	```ts
	// 定义对象字面量类型
	// 指定对象的结构和属性类型
	type Point = {
	    // 点的 x 坐标
	    x: number;
	    // 点的 y 坐标
	    y: number;
	};
	// 使用对象字面量类型
	var p: Point = { x: 10, y: 20 };
	console.log("点: " + JSON.stringify(p));
	// 定义只读对象类型
	// 使用 readonly 修饰符将属性设为只读
	type ReadonlyPoint = {
	    // 只读的 x 坐标
	    readonly x: number;
	    // 只读的 y 坐标
	    readonly y: number;
	};
	// 使用只读对象类型
	var rp: ReadonlyPoint = { x: 1, y: 2 };
	// 尝试修改只读属性会报错
	// rp.x = 3; // 编译错误：只读属性不能修改
	console.log("只读点: " + JSON.stringify(rp));
	```
2. 只读对象常用于定义配置对象、常量对象等不希望被修改的数据
### 字面量类型与类型推断
1. TS会根据变量的声明方式自动推断为字面量类型
2. 使用`const`声明的变量会被推断为具体的字面量类型，而不是宽泛的类型
```ts
// 使用 var 声明并赋值
// TypeScript 会推断为宽泛类型
var name = "Alice";    // 类型: string（因为 var 可以重新赋值）
var age = 25;          // 类型: number
var enabled = true;    // 类型: boolean
console.log("名字: " + name + ", 年龄: " + age + ", 启用: " + enabled);
// 使用 as const 创建深度只读字面量
// 数组变为只读元组，值为字面量类型
var colors = ["red", "green", "blue"] as const;
// colors 的类型变为：
// readonly ["red", "green", "blue"]
// 访问数组元素
console.log("颜色: " + colors[0]);
// 尝试修改会报错
// colors[0] = "yellow"; // 编译错误：只读
```
2. `as const`会将类型推断为最具体的字面量类型，并添加`readonly`修饰符
### 模板字面量类型
1. 模板字面量类型使用`JS`模板字符串的语法来创建新类型，允许动态生成字符串类型
	```ts
	// 使用模板字面量类型定义事件名称
	// `on${string}` 表示以 "on" 开头的任意字符串
	type EventName = `on${string}`;
	
	// 使用模板字面量类型定义处理器名称
	// Capitalize 将字符串首字母大写
	type Handler = `handle${Capitalize<string>}`;
	
	// 使用模板字面量类型
	var event: EventName = "onClick";
	var handler: Handler = "handleSubmit";
	
	console.log("事件: " + event);
	console.log("处理器: " + handler);
	
	// 错误：不符合模板格式
	// var e: EventName = "click"; // 编译错误：不是以 "on" 开头
	```
	允许结果：
	```ts
	事件: onClick
 处理器: handleSubmit
	```
## TS 抽象类
### 抽象类
1. 抽象类（`Abstract Class`）是TS面向对象编程中的重要概念，是一种不能直接被实例化的类，只能作为基类供其他类继承
2. 主要用于定义子类的公共属性和方法，为子类提供一个统一的结构和行为模板![](assets/Pasted_image_20261214115748.png)
### 抽象类目的
1. 在面向对象编程中，经常需要定义一些基类，这些基类描述了子类共同的属性和方法，但有些方法的实现细节需要由子类自己决定
2. 抽象类就是来解决这个问题的：允许定义方法的签名（声明），具体实现交给子类
3. 抽象类是介于普通类和接口之间的类型，既有接口的特征（定义方法签名），又有类的特征（可以有具体的方法实现和构造函数）
### 抽象类基础
1. 使用`abstract`关键字声明抽象类和抽象方法
2. 抽象类可以包含抽象方法和具象方法（已有实现的方法）
	```ts
	// 使用 abstract 关键字声明抽象类
	// 抽象类不能直接实例化，只能作为基类
	abstract class Animal {
	    // 动物的名字属性
	    name: string;
	    // 构造函数
	    constructor(name: string) {
	        this.name = name;
	    }
	    // 抽象方法：使用 abstract 修饰，没有方法体
	    // 子类必须实现这个方法
	    abstract speak(): void;
	    // 具象方法：有具体实现的方法
	    // 子类可以直接继承使用，不需要重写
	    move(): void {
	        console.log(this.name + " 在移动");
	    }
	}
	
	// 尝试实例化抽象类会报错
	// var animal = new Animal("动物"); // 错误：不能实例化抽象类
	// 定义 Dog 类继承 Animal
	class Dog extends Animal {
	    // 子类必须实现父类的抽象方法 speak()
	    speak(): void {
	        console.log(this.name + " 汪汪汪!");
	    }
	}
	// 创建 Dog 实例
	var dog = new Dog("旺财");
	dog.speak();  // 调用子类实现的方法
	dog.move();   // 继承父类的具象方法
	```
3. 抽象方法没有方法体（只有方法签名），子类必须实现该方法，具象方法有具体实现，子类可以直接继承使用
### 抽象方法
1. 抽象方法是抽象类中只声明但不实现的方法，子类继承抽象类后，必须实现所有抽象方法，否则会报错
  ```ts
  // 定义抽象类 Shape（图形）
  abstract class Shape {
      // 抽象方法：只有声明，没有实现
      // 子类必须实现这两个方法
      abstract area(): number;
      abstract perimeter(): number;
  
      // 具象方法：可以使用抽象方法
      // 这个方法调用了抽象方法，子类继承后可以正常使用
      describe(): void {
          console.log("面积: " + this.area().toFixed(2));
      }
  }
  
  // 定义矩形类继承 Shape
  class Rectangle extends Shape {
      // 矩形的宽度
      width: number;
      // 矩形的高度
      height: number;
  
      // 构造函数
      constructor(width: number, height: number) {
          super();  // 调用父类构造函数
          this.width = width;
          this.height = height;
      }
  
      // 实现抽象方法：计算面积
      area(): number {
          return this.width * this.height;
      }
  
      // 实现抽象方法：计算周长
      perimeter(): number {
          return 2 * (this.width + this.height);
      }
  }
  
  // 创建矩形实例
  var rect = new Rectangle(4, 5);
  
  // 调用继承的 describe 方法，内部会调用子类的 area 方法
  rect.describe();
  console.log("周长: " + rect.perimeter());
  ```
2. 具象方法可以调用抽象方法，因为具象方法被调用时，子类已经实现了抽象方法，所以可以正常执行
### 抽象类作为类型
1. 抽象类可以作为参数类型使用，这意味着函数可以接受任何抽象类的子类实例，实现了多态
	```ts
	// 定义抽象类 Animal
	abstract class Animal {
	    // 抽象方法：所有动物都会发出声音
	    abstract speak(): void;
	}
	
	// 定义 Cat 类继承 Animal
	class Cat extends Animal {
	    // 实现抽象方法
	    speak(): void {
	        console.log("喵喵喵!");
	    }
	}
	
	// 定义 Dog 类继承 Animal
	class Dog extends Animal {
	    // 实现抽象方法
	    speak(): void {
	        console.log("汪汪汪!");
	    }
	}
	
	// 定义函数参数类型为抽象类 Animal
	// 这个函数可以接受任何 Animal 的子类实例
	function makeSpeak(animal: Animal): void {
	    animal.speak();
	}
	
	// 传入不同的子类实例，实现不同的行为（多态）
	makeSpeak(new Cat());
	makeSpeak(new Dog());
	
	// 抽象类类型数组：可以存储不同子类实例
	var animals: Animal[] = [new Cat(), new Dog()];
	```
2. 抽象类作为类型时，实际执行的时子类的方法实现，就是面向对象的多态特性
### 抽象类与接口的区别
1. 抽象类和接口都用于定义类型规范，但有一些关键区别

| 特性    | 抽象类                           | 接口                            |
| ----- | ----------------------------- | ----------------------------- |
| 实例化   | 不能直接实例化                       | 不能直接实例化                       |
| 方法实现  | 可以有具体实现                       | 只能有声明（TypeScript 3.6+ 可有默认实现） |
| 成员修饰符 | 可以添加 public、protected、private | 只能有 readonly                  |
| 继承    | 单继承（只能 extends 一个类）           | 多实现（可以 implements 多个接口）       |
| 构造函数  | 可以有构造函数                       | 不能有构造函数                       |
2. 需要共享代码使用（用抽象类），需要定义规范/契约（用接口）；需要多继承（用接口）
	```ts
	// 定义抽象支付类
	abstract class Payment {
	    // 抽象方法：处理支付，子类必须实现
	    abstract process(amount: number): boolean;
	
	    // 具象方法：验证支付信息
	    // 所有子类都可以使用这个方法
	    validate(): void {
	        console.log("验证支付信息");
	    }
	}
	
	// 信用卡支付类
	class CreditCardPayment extends Payment {
	    // 信用卡号码
	    cardNumber: string;
	
	    // 构造函数
	    constructor(cardNumber: string) {
	        super();  // 调用父类构造函数
	        this.cardNumber = cardNumber;
	    }
	
	    // 实现抽象方法：处理信用卡支付
	    process(amount: number): boolean {
	        console.log("处理信用卡支付: " + amount);
	        return true;
	    }
	}
	
	// PayPal 支付类
	class PayPalPayment extends Payment {
	    // PayPal 邮箱
	    email: string;
	
	    // 构造函数
	    constructor(email: string) {
	        super();
	        this.email = email;
	    }
	
	    // 实现抽象方法：处理 PayPal 支付
	    process(amount: number): boolean {
	        console.log("处理 PayPal 支付: " + amount);
	        return true;
	    }
	}
	
	// 使用多态处理不同的支付方式
	var payments: Payment[] = [
	    new CreditCardPayment("1234"),
	    new PayPalPayment("test@example.com")
	];
	
	// 遍历处理每种支付方式
	for (var _i = 0, payments_1 = payments; _i < payments_1.length; _i++) {
	    var payment = payments_1[_i];
	    // 调用继承的验证方法
	    payment.validate();
	    // 调用子类的处理方法
	    payment.process(100);
	}
	```
2. 抽象类常用于框架涉及和业务逻辑分层。例如支付处理、用户认证、数据持久化等场景
## TS 访问修饰符
### 访问修饰符
1. 访问修饰符（`Access Modifiers`）是TS面向对象编程的核心特性之一，用于控制类成员（属性、方法、构造函数）的可见性
2. 通过访问修饰符，可以实现封装，保护类的内部实现细节![](assets/Pasted_image_20261214165816.png)
### 访问修饰符的目的
1. 面向对象编程的三大原则之一是封装，封装意味着将数据和操作数据隐藏，对外只暴露必要的接口
2. 访问修饰符就是实现封装的手段，控制类成员的可见范围
3. 访问修饰符有三种：`public`，`protected`，`private`
### public修饰符
1. public是默认的访问修饰符，表示成员可以再任何地方被访问
2. 类的内部，子类还是还是类的外部，都可以访问`public`成员
	```ts
	// 定义动物类
	class Animal {
	    // 使用 public 修饰 name 属性（可以省略，默认就是 public）
	    public name: string;
	
	    // 构造函数
	    public constructor(name: string) {
	        this.name = name;
	    }
	
	    // 公开的说话方法
	    public speak(): void {
	        console.log(this.name + " 发出声音");
	    }
	}
	
	// 创建实例
	var animal = new Animal("动物");
	
	// 在类外部访问 public 属性
	console.log(animal.name);
	
	// 在类外部调用 public 方法
	animal.speak();
	```
1. 如果不写访问修饰符，TS默认使用`public`，因此public可以省略
### private 修饰符
1. `private`表示私有成员，只能在定义它的类内部访问
2. 子类和类的外部不能直接访问`private`成员，常用于隐藏类的内部实现细节，保护数据不被意外修改
	```ts
	// 定义银行账户类
       class BankAccount {
           // 使用 private 修饰余额，只能在类内部访问
           private balance: number;
       
           // 构造函数
           constructor(initialBalance: number) {
               this.balance = initialBalance;
           }
       
           // 存款方法
           public deposit(amount: number): void {
               if (amount > 0) {
                   this.balance += amount;  // 类内部可以访问 private 属性
                   console.log("存款成功，当前余额: " + this.balance);
               }
           }
       
           // 获取余额
           public getBalance(): number {
               return this.balance;  // 类内部可以访问 private 属性
           }
       }
       
       // 创建账户实例
       var account = new BankAccount(1000);
       
       // 存款
       account.deposit(500);
       
       // 通过公共方法获取余额
       console.log("余额: " + account.getBalance());
       
       // 错误：在类外部不能直接访问 private 属性
       // console.log(account.balance); // 编译错误！
	```
1. 类的内部状态设为private，通过`public`方法提供受控的访问途径，是实现封装的标准做法
### protected修饰符
1. `protected`表示受保护成员，可以在类内部和子类中访问
2. 类的外部不能直接访问`protected`成员
3. 在需要让子类继承父类的某些功能，同时隐藏实现细节时非常有用
	```ts
	// 定义人员基类
	class Person {
	    // 使用 protected 修饰 name，子类可以访问
	    protected name: string;
	
	    constructor(name: string) {
	        this.name = name;
	    }
	}
	
	// 定义员工类，继承 Person
	class Employee extends Person {
	    // 部门是私有的
	    private department: string;
	
	    constructor(name: string, department: string) {
	        super(name);  // 调用父类构造函数
	        this.department = department;
	    }
	
	    // 自我介绍方法
	    public introduce(): string {
	        // 子类可以访问 protected 成员 name
	        return "我是 " + this.name + "，在 " + this.department + " 工作";
	    }
	}
	
	// 创建员工实例
	var emp = new Employee("Alice", "技术部");
	
	console.log(emp.introduce());
	
	// 错误：在类外部不能访问 protected 成员
	// console.log(emp.name); // 编译错误！
	```
### readonly 修饰符
1. `readonly`用于将属性设置为只读，只能在声明时或构造函数中赋值，之后不能修改，在定义常量或标识符时非常有用
	```ts
	// 定义用户类
	class User {
	    // 使用 readonly 修饰的属性只能在初始化时赋值
	    // 用户 ID
	    readonly id: number;
	    // 用户名
	    readonly name: string;
	
	    constructor(id: number, name: string) {
	        this.id = id;
	        this.name = name;
	    }
	}
	// 创建用户实例
	var user = new User(1, "Alice");
	console.log("用户: " + user.id + ", " + user.name);
	// 错误：不能修改 readonly 属性
	// user.id = 2; // 编译错误！
	// user.name = "Bob"; // 编译错误！
	```
1. `readonly`和`private`不冲突，可以同时使用`readonly`和`private`，既不能修改也无法从外部访问
### 参数属性
1. TS提供了参数属性（`Parameter Properties`）的简写语法，可以在构造函数的参数上直接使用访问修饰符，自动创建并初始化属性
	```ts
	// 定义点类
       // 计算三维度总和
           public sum(): number {
               // 可以在类内部访问所有属性
               return this.x + this.y + this.z;
           }
       }
       
       // 创建点实例
       var point = new Point(1, 2, 3);
       
       // 公开属性可以从外部访问
       console.log("x: " + point.x);
       console.log("y: " + point.y);
       
       // 调用方法
       console.log("总和: " + point.sum());
       
       // 错误：私有属性不能从外部访问
       // console.log(point.z); // 编译错误！
	```
1. 参数属性可以大幅简化类的定义，避免重复的声明和代码赋值
## TS 混入（Mixin）

### 混入

1. 混入（Mixin）是一种代码复用模式，用于将多个独立的功能模块混入到一个类中
2. TS通过泛型函数返回扩展类的方式实现`Mixin`弥补了单继承无法复用多个来源行为的不足

![粘贴的图片](assets/20261215-141234.png)

### 基本概念

1. `Mixin`的核心是一个接收基类、返回扩展类的泛型函数。`Constructor`类型约束用于描述“任意可被继承的类”
2. 

```ts
// Constructor 类型：描述任意可实例化的类
type Constructor<T = {}> = new (...args: any[]) => T;

// Mixin 函数：接收基类，返回扩展后的新类
function Timestamped<TBase extends Constructor>(Base: TBase) {
    return class extends Base {
        createdAt = new Date();
    };
}

// 基类
class User {
    constructor(public name: string) {}
}

// 混入后得到新类
const TimestampedUser = Timestamped(User);
const user = new TimestampedUser("Alice");

console.log(user.name);                        // Alice
console.log(user.createdAt instanceof Date);   // true
```

2. `Mixin`不修改原始类，而是返回一个全新的扩展类，原始的`User`类不受影响

### 组合多个Mixin

1. 将多个Mixin函数嵌套调用，即可将多份能力依次叠加到同一个类上

```ts
type Constructor<T = {}> = new (...args: any[]) => T;

// Mixin 1：添加时间戳
function Timestamped<TBase extends Constructor>(Base: TBase) {
    return class extends Base {
        createdAt = new Date();
    };
}

// Mixin 2：添加序列化
function Serializable<TBase extends Constructor>(Base: TBase) {
    return class extends Base {
        serialize(): string {
            return JSON.stringify(this);
        }
    };
}

// Mixin 3：添加日志（依赖 serialize 方法）
function Loggable<TBase extends Constructor<{ serialize(): string }>>(Base: TBase) {
    return class extends Base {
        log(): void {
            console.log("[LOG]", this.serialize());
        }
    };
}

class Product {
    constructor(public name: string, public price: number) {}
}

// 依次叠加三个 Mixin
const AdvancedProduct = Loggable(Serializable(Timestamped(Product)));

const p = new AdvancedProduct("Phone", 999);
p.log();
console.log(p.createdAt instanceof Date);  // true
```

### Mixin与接口结合

1. `Mixin`返回的类可以声明实现某个接口，使消费方通过接口类型操作混入后的对象，而不依赖具体实现

```ts
type Constructor<T = {}> = new (...args: any[]) => T;

// 定义能力接口
interface ISerializable {
    serialize(): string;
}

interface ICloneable<T> {
    clone(): T;
}

// Mixin 实现接口
function Serializable<TBase extends Constructor>(Base: TBase) {
    return class extends Base implements ISerializable {
        serialize(): string {
            return JSON.stringify(this);
        }
    };
}

function Cloneable<TBase extends Constructor>(Base: TBase) {
    return class extends Base {
        clone() {
            return Object.assign(
                Object.create(Object.getPrototypeOf(this)),
                this
            );
        }
    };
}

class Article {
    constructor(public title: string, public content: string) {}
}

const RichArticle = Cloneable(Serializable(Article));

const a1 = new RichArticle("TypeScript 入门", "正文内容...");
const a2 = a1.clone();
a2.title = "TypeScript 进阶";

console.log(a1.serialize());
// {"title":"TypeScript 入门","content":"正文内容..."}

console.log(a2.serialize());
// {"title":"TypeScript 进阶","content":"正文内容..."}

console.log(a1.title === a2.title);  // false（克隆后独立修改）
```

### 带约束的Mixin

1. 通过泛型约束，可以限定Mixin只能混入满足特定条件的类，避免运行时缺少必要属性

```ts
type Constructor<T = {}> = new (...args: any[]) => T;

// 约束：基类必须有 id 和 name 属性
type WithIdAndName = Constructor<{ id: number; name: string }>;

function Printable<TBase extends WithIdAndName>(Base: TBase) {
    return class extends Base {
        print(): void {
            console.log(`[${this.id}] ${this.name}`);
        }
    };
}

class Item {
    constructor(public id: number, public name: string) {}
}

// 正确：Item 满足约束
const PrintableItem = Printable(Item);
const item = new PrintableItem(42, "Keyboard");
item.print();  // [42] Keyboard

// 错误示例（编译器会阻止）：
// class NoId { constructor(public name: string) {} }
// const Bad = Printable(NoId);  // 错误：NoId 缺少 id 属性
```

### Mixin和继承的对比

<table>
<thead>
<tr><th style="background-color:#D9F5D6" data-bg="green">维度</th><th style="background-color:#D9F5D6" data-bg="green">继承（extends）</th><th style="background-color:#D9F5D6" data-bg="green">Mixin</th></tr>
</thead>
<tbody>
<tr><td>来源数量</td><td>只能继承一个父类</td><td>可叠加任意数量</td></tr>
<tr><td>耦合程度</td><td>子类与父类强耦合</td><td>每个 Mixin 独立，低耦合</td></tr>
<tr><td>复用粒度</td><td>复用整个类的能力</td><td>按需复用单一功能</td></tr>
<tr><td>类型安全</td><td>原生支持</td><td>需借助泛型约束保证</td></tr>
<tr><td>适用场景</td><td>强 &#34;is-a&#34; 关系</td><td>横切关注点（日志、序列化、缓存等）</td></tr>
</tbody>
</table>

## TS装饰器

### TS装饰器

1. 本质：装饰器（`Decorator`）是一种特殊声明，用`@函数名`贴在**类、方法、属性、访问器**上面。在类定义阶段（代码加载时）自动执行，用来在不修改原来代码的前提下，进行增强、替换或登记元数据
2. TS中两套装饰器：
   1. TS 5.0+标准装饰器：ECMAScript正式标准，无需任何配置，默认可用，所有装饰器函数签名统一为（`value,context`）
   2. 旧版实验性装饰器：TS早期实现，需在`tsconfig.json`中开启`"experimentalDecorators":true`。

>注意：两者不要混用。一旦开启 `experimentalDecorators: true`，TS 就会切回旧版语法校验。

### 核心概念：`context`上下文

1. 新版装饰器的第二个参数固定时`context`对象，用来描述当前在装饰谁，常用属性有：
2. 

| **属性/方法** | **说明** |
| --- | --- |
| `kind` | 被装饰的目标类型：`class/method/getter/setter/field/accessor` |
| `name` | 目标的名称（类名，方法名或属性名） |
| `static` | 布尔值，是否是静态成员（类装饰器无此属性） |
| `private` | 布尔值，是否是私有成员 |
| `addInitializer(fn)` | 注册一个初始化回调，在类实例化（或静态块执行）时自动运行（类装饰器则在类定义完成后运行） |

### 常用装饰器类型与示例（TS 5.0+b标准）

#### 类装饰器（Class Decorator）

1. 接收类的构造函数作为第一个参数
   1. 不返回值（或返回`undefined`）：仅作检查、登记（如注册路由，收集类信息）
   2. 返回一个新的类（继承自原类）：在原类基础上扩展属性或重写构造函数
2. 示例
3. 

```ts
type Constructor<T = {}> = new (...args: any[]) => T

// 1）无返回值的装饰器，仅作登记/打标
// JS中类也是函数的一种，因此这里的任意类可以简写Function
function Register(value: Function, context: ClassDecoratorContext) {
    console.log(`登记类：${String(context.name)}`)
}

// 2）返回扩展后的子类，增加默认属性
// 这里是标准的写法，应该用泛型接收任意类
// <>中用extends来限制条件为类
function WithCreatedAt<T extends Constructor>(
    value: T,
    context: ClassDecoratorContext<T>
) {
    return class extends value {
        createdAt = new Date();
    }
}

@Register
@WithCreatedAt
class User {
    constructor(public name: string) { }
}
const u = new User("Alice") as User & { createdAt: Date }
console.log(u.name, u.createdAt)
```

#### 方法装饰器（Method Decorator）

1. 接收原方法函数作为第一个参数，如果返回一个新函数，就会替换掉原方法（常用于日志，耗时统计，权限校验，防抖节流登AOP切面逻辑）
2. 示例：

```ts
function LogTime(
    target:Function,
    context: ClassMethodDecoratorContext
) {
    const methodName=String(context.name)
    // 返回包装函数，替换原方法
    return function(this:any, ...args:any[]){
        console.time(methodName)
        // 用target.apply(this,args)保留原来的this指向和参数
        const result=target.apply(this,args)
        console.timeEnd(methodName)
        return result
    }
}

class Cal{
    @LogTime
    heavySum(n:number):number{
        let total=0;
        for(let i=1;i<=n;i++)total+=i
        return total
    }
}
const calc=new Cal()
console.log(calc.heavySum(10000))
```

```ts
function Bound(target:Function,context:ClassMethodDecoratorContext){
    const methodName=context.name
    // addInitializer会在每个实例创建时运行一次
    context.addInitializer(function(this:any){
        this[methodName]=this[methodName].bind(this)
    })
}
class Button{
    label="提交"
    @Bound
    onClick(){
        console.log("点击了：",this.label)
    }
}
const btn=new Button()
const fn=btn.onClick
fn() // 即使脱离实例单独调用，this依然指向btn
```

#### 属性装饰器（Field Decorator）

1. <strong>属性装饰器的第一个参数固定是`undefined`（此时实例还没有创建，属性还没有值）。</strong>它可以返回一个<strong>初始化转换函数`(initialValue)=>newValue`，</strong>在实例属性赋值时拦截并修改初始值

```ts
function DefaultIfEmpty(defaultValue: string) {
    return function (
        _target: undefined,
        context: ClassFieldDecoratorContext
    ) {
        // 返回的函数会在实例初始化该字段时被调用
        return function (initialValue: string) {
            return initialValue.trim() === "" ? defaultValue : initialValue
        }
    }
}
class Profile {
    @DefaultIfEmpty("匿名用户")
    nickname = ""
}
const p=new Profile()
console.log(p.nickname)
```

#### Getter/Setter与accessor装饰器

1. `Getter/Setter`装饰器：分别对应`ClassGetterDecoratorContext`和`ClassSetterDecoratorContext`，用法与方法装饰器类似，可以返回一个新函数替换原`get/set`逻辑
2. `accessor`自动访问器：在属性前加`accessor`关键字，TS会自动生成私有的存储槽+`get/set`，非常适合用装饰器拦截属性的读取和修改
3. 示例：

```ts
function Observe<This, Value>(
    target: ClassAccessorDecoratorTarget<This, Value>,
    context: ClassAccessorDecoratorContext<This, Value>
):ClassAccessorDecoratorResult<This,Value>{
    return {
        get(){
            return target.get.call(this)
        },
        set(newValue:Value){
            console.log(`属性${String(context.name)}修改为:`,newValue)
            target.set.call(this,newValue)
        }
    }
}
class Store{
    @Observe
    accessor count=0
}
const s=new Store()
s.count=10
```

### 装饰器工厂（给装饰器传参）

1. 如果想写成 `@Get("/users")`、`@Log("DEBUG")` 这样带参数的装饰器，只需要写一个外层函数，让它返回真正的装饰器函数，这就是装饰器工厂：
2. 示例：
3. 

```ts
// 外层接收自定义参数
function Prefix(tag: string) {
  // 内层返回标准装饰器
  return function (target: Function, context: ClassMethodDecoratorContext) {
    return function (this: any, ...args: any[]) {
      console.log(`[${tag}] 调用 ${String(context.name)}`);
      return target.apply(this, args);
    };
  };
}

class ApiService {
  @Prefix("API")
  fetchData() {
    return { ok: true };
  }
}

new ApiService().fetchData(); // 输出：[API] 调用 fetchData
```

### 多个装饰器的执行顺序

1. 当多个装饰器同时贴在一个目标上时，遵循<strong>“求值从上到下，执行（套壳）从下到上”</strong>（类似数学里的复合函数 Dec1(Dec2(fn))）：
2. 示例：

```ts
function Dec1() {
    console.log("1. Dec1 工厂求值");
    return function (target: Function, _ctx: ClassMethodDecoratorContext) {
        console.log("4. Dec1 装饰器执行");
    };
}

function Dec2() {
    console.log("2. Dec2 工厂求值");
    return function (target: Function, _ctx: ClassMethodDecoratorContext) {
        console.log("3. Dec2 装饰器执行");
    };
}

class Test {
    @Dec1()
    @Dec2()
    run() { }
}
```

```
结果
1. Dec1 工厂求值
2. Dec2 工厂求值
3. Dec2 装饰器执行
4. Dec1 装饰器执行
```

## 类型收窄（Type Narrowing）

1. **核心思想**：通过代码里的条件判断，让TS编辑器在某个分支里自动把宽泛类型（如`string|number、unknown`）缩小为更精确的类型，从而摆脱危险的`as`断言

### 常见内置收窄方式

1. 示例：

```ts
// 1) type of 收窄（适合原始类型）
function format(val:string|number) {
    if(typeof val==="string"){
        return val.trim()// 这里自动收窄为string
    }
    return val.toFixed(2)// 这里自动收窄为number
}
// 2) 真值收窄（排除 null/undefined/""/0/false）
function printName(name?:string|null){
    if(name){
        console.log(name.toUpperCase()) // string
    }
}
// 3) in 操作符收窄（适合区分不同结构的对象）
type Dog={bark:()=>void}
type Cat={meow:()=>void}
function speak(animal:Dog|Cat){
    if("bark" in animal){
        animal.bark() // 收窄为Dog
    }else{
        animal.meow() // 收窄为Cat
    }
}
// 4) instanceof 收窄（适合区分class实例）
function logError(err:Error|string) {
    if(err instanceof Error){
        console.log(err.message) // Error
    }else{
        console.log(err) // string
    }
}
```

### 可辨识联合（Discriminated Unions）

1. 给联合类型中的每个对象加一个共同的字面量标签字段（如`kind、type、status`），TS就能通过`switch/if`自动收窄，并用`never`做穷举检查
2. 示例：
3. 

```ts
type ApiResponse =
  | { status: "success"; data: string[] }
  | { status: "error"; message: string };

function handleResponse(res: ApiResponse) {
  switch (res.status) {
    case "success":
      return res.data; // 自动识别出有 data，没有 message
    case "error":
      return res.message;// 自动识别出有 message
    default:
      // 走到这里时，success 和 error 都被排除掉了
      // TS 推断此时 res 的类型只剩下：never
      const _exhaustive: never = res; // ✅ never 赋值给 never，编译通过
      return _exhaustive;
  }
}
```

### 自定义类型谓词（参数is类型）

1. 当判断逻辑比较复杂、需要抽成独立函数复用时，普通函数返回`boolean`是无法收窄类型的，必须把返回值写成`x is Type`
2. 示例：

```ts
interface User {
  name: string;
  email: string;
}

// 返回值类型谓词：如果返回 true，TS 就会把 data 当作 User
function isUser(data: unknown): data is User {
  return (
    typeof data === "object" &&
    data !== null &&
    "name" in data &&
    "email" in data
  );
}

function processData(input: unknown) {
  if (isUser(input)) {
    console.log(input.name, input.email); // 这里 input 自动收窄为 User
  }
}
```

### 断言函数（asserts）

1. 用于校验函数：如果校验失败就抛出异常；只要函数正常返回，后续代码的类型就自动收窄
2. 示例：

```ts
function assertIsString(val: unknown): asserts val is string {
  if (typeof val !== "string") {
    throw new Error("必须是字符串");
  }
}

function handle(input: unknown) {
  assertIsString(input);
  // 能走到这一行，说明没抛异常，input 自动变成 string
  console.log(input.toUpperCase());
}
```

## 交叉类型（intersection Types:&）

1. **核心思想**：把多个类型合并成一个同时具备所有成员的类型（相当于且的关系）

### 合并对象类型

1. 示例：
2. 

```ts
type HasName = { name: string };
type HasAge = { age: number };

type Person = HasName & HasAge;

const p: Person = {
  name: "Alice",
  age: 25,
};
```

### 同名属性冲突会怎样

1. 如果两个对象有同名属性且类型兼容（如`string`和`"alice"`），合并为更窄的`"alice"`
2. 如果类型完全不兼容（如`string`和`number`），该属性会变成`never`（无法构造合法值
3. 示例

```ts
type A = { id: string };
type B = { id: number };
type C = A & B; // { id: never }
```

### 联合类型的交叉（取交集）

1. 对两个联合类型使用`&`，结果是它们的**公共部分：**

```ts
type T1 = string | number | boolean;
type T2 = number | boolean | symbol;
type Common = T1 & T2; // number | boolean
```

## keyof、typeof与索引访问类型T\[K]

1. 这三者是TS**类型编程的基石**，能让你基于现有类型或变量动态派生出新类型，不用手写重复定义

### keyof:提取对象的所有键名

1. `keyof T`会把对象类型`T`的所有键名提取出来，组成一个联合类型：
2. 示例：

```ts
interface User {
  id: number;
  name: string;
  age: number;
}

type UserKeys = keyof User; // 等价于 "id" | "name" | "age"

const k: UserKeys = "name"; // 正确
// const bad: UserKeys = "email"; // 编译错误
```

### typeof(在类型位置):从JS值反推TS类型

1. 注意区分两个`typeof`
   1. 值位置（JS运行时）：`typeof x`返回`"string"`、`"object"`等字符串
   2. 类型位置（TS编译时）：`type T=typeof x`提取变量`x`的静态类型
2. 示例：
3. 

```ts
const config = {
  host: "localhost",
  port: 3000,
  https: false,
};

// 从现有对象直接反推出类型，不用再手写一遍 interface
type Config = typeof config;
// 等价于：{ host: string; port: number; https: boolean }
```

3. 经典搭配：`as const`+`typeof`+`keyof`（替代传统`enum`）

```ts
const Roles = {
  ADMIN: "admin",
  USER: "user",
  GUEST: "guest",
} as const;

type RoleKey = keyof typeof Roles;                 // "ADMIN" | "USER" | "GUEST"
type RoleValue = (typeof Roles)[keyof typeof Roles]; // "admin" | "user" | "guest"
// RoleValue类似
/*
type Obj = {
  readonly ADMIN: "admin";
  readonly USER: "user";
  readonly GUEST: "guest";
};

type A = Obj["ADMIN"]; // 查 "ADMIN" 对应的值类型 -> "admin"
type B = Obj["USER"];  // 查 "USER" 对应的值类型  -> "user"
*/
```

### 索引访问类型T\[K]：提取属性的值类型

1. 像JS用`obj["name"]`取值一样，TS用`Type["name"]`取类型

```ts
interface User {
  id: number;
  name: string;
  tags: string[];
}

type IdType = User["id"];                 // number
type IdOrName = User["id" | "name"];      // number | string
type AllValues = User[keyof User];        // number | string | string[]
type TagItem = User["tags"][number];      // string（用 [number] 提取数组元素类型）
```

### in，遍历对象中的属性

1. in 和 typeof 一样，是一个<strong>“一词两用”</strong>的关键字——写在 JS 代码里 和写在 TS 类型里，含义完全不同：
   1. 值位置（JS 运行时）：判断属性是否在对象里（用于类型收窄）。
   2. 类型位置（TS 映射类型）：遍历联合类型，批量生成对象属性。

#### 值位置

```ts
type Bird = { fly: () => void };
type Fish = { swim: () => void };

function move(animal: Bird | Fish) {
  if ("fly" in animal) {
    animal.fly(); // TS 自动收窄为 Bird
  } else {
    animal.swim(); // TS 自动收窄为 Fish
  }
}
```

#### 类型位置

```ts
type Keys = "a" | "b" | "c";

// 遍历 Keys，把 "a"、"b"、"c" 依次作为属性名，值全设为 number
type Obj = {
  [P in Keys]: number;
};
// 等价于：{ a: number; b: number; c: number }
```

### 三者结合的实战案例：类型安全的取值函数

```ts
function getProp<T, K extends keyof T>(obj: T, key: K): T[K] {
  return obj[key];
}

const user = { id: 1, name: "Alice" };
const userName = getProp(user, "name"); // 返回值自动推断为 string
// getProp(user, "email");              // 编译报错：email 不是 user 的键
```

## 内置工具类型（Utility Types）

1. TS内置了一批全局工具类型，本质上都是用`keyof`、映射类型、条件类型封装好的快捷方式

### 对象操作类（最高频）

1. 假设有一个基础接口：

```ts
interface User {
  id: number;
  name: string;
  email?: string;
}
```

| 工具类型 | 作用 | 示例与等价结果 |
| --- | --- | --- |
| `Partial<T>` | 所有属性变为可选（常用于更新接口入参） | `Partial<User>` → `{ id?: number; name?: string; email?: string }` |
| `Required<T>` | 所有属性变为必填，去掉`?` | `Required<User>` → `{ id: number; name: string; email: string }` |
| `Readonly<T>` | 所有属性变为只读 | `Readonly<User>` → `{ readonly id: number; ... }` |
| `Pick<T,K>` | 从`T`中挑选指定属性`K` | `Pick<User, "id" \| "name">` → `{ id: number; name: string }` |
| `Omit<T,K>` | 从`T`中排除指定属性`K` | `Omit<User, "id">` → `{ name: string; email?: string }` |
| `Record<K,V>` | 构造键为K，值为V的对象/字典 | `Record<"a" \| "b", number>` → `{ a: number; b: number }` |

2. 示例

```ts
// 实战示例：更新用户信息时，id 不能改，其余字段可选
type UpdateUserDto = Partial<Omit<User, "id">>;

// 实战示例：用 Record 定义字典映射
const roleLabels: Record<"admin" | "user", string> = {
  admin: "管理员",
  user: "普通用户",
};
```

### 联合类型操作类

| 工具类型 | 作用 | 示例 |
| --- | --- | --- |
| `Exclude<T,U>` | 从联合类型`T`中剔除可以赋值给`U`的类型 | `Exclude<"a" \| "b" \| "c", "a"> → "b" \| "c"` |
| `Extract<T,U>` | 从联合类型`T`中提取与`U`兼容的类型 | `Extract<"a" \| "b" \| 1, string>` → `"a" \| "b"` |
| `NonNullable<T>` | 剔除`null`和`undefined` | `NonNullable<string \| null \| undefined> → string` |

### 函数与异步类型提取类

1. 

| 工具类型 | 作用 | 示例 |
| --- | --- | --- |
| `ReturnType<T>` | 获取函数类型`T`的返回值类型 | `ReturnType<() => number>` → `number` |
| `Parameters<T>` | 获取函数类型`T`的参数元组类型 | `Parameters<(a: string, b: number) => void> → [a: string, b: number]` |
| `Awaited<T>` | 递归解包`Promise`内部的返回值类型 | `Awaited<Promise<Promise<string>>>` → `string` |

2. 示例

```ts
// 实战：第三方函数没有导出返回值类型时，直接用 typeof + ReturnType 提取
function createSession(userId: number, remember: boolean) {
  return { token: "abc", expiresIn: 3600 };
}

type Session = ReturnType<typeof createSession>;
// Session 类型为 { token: string; expiresIn: number }

type CreateParams = Parameters<typeof createSession>;
// CreateParams 类型为 [userId: number, remember: boolean]
```

## 条件类型与infer（类型编程核心）

### 条件类型：T extends U ? X:Y

1. **核心思想**：类型世界里的“三元运算符”。如果T可以复制给U（满足约束），就返回类型X，否则返回Y

```ts
type IsString<T> = T extends string ? "yes" : "no";

type A = IsString<string>;  // "yes"
type B = IsString<number>;  // "no"
```

2. **分布式特性**：当`T`是一个**联合类型**时，条件类型会自动拆开，逐个计算再合并（内置工具`Exclude`就是靠它实现的）
3. 

```ts
type MyExclude<T, U> = T extends U ? never : T;

// 过程："a" | "b" | "c" 拆开分别判断，命中的变成 never 被丢弃
type Res = MyExclude<"a" | "b" | "c", "a">; // "b" | "c"
```

### infer关键字：在条件类型中“声明变量并提取类型”

1. `infer R`的意思是：“**帮我把这里对应的类型自动推导出来，暂存到变量R中**”。是`ReturnType`、`Parameters`、`Awaited`等工具类型的底层原理

```ts
// 1) 手写 ReturnType：提取函数返回值类型
type MyReturnType<T> = T extends (...args: any[]) => infer R ? R : never;

function getUser() {
  return { id: 1, name: "Alice" };
}
type UserType = MyReturnType<typeof getUser>; // { id: number; name: string }

// 2) 提取数组元素类型
type ElementOf<T> = T extends (infer E)[] ? E : T;

type Num = ElementOf<number[]>; // number
type Str = ElementOf<string>;   // string

// 3) 提取 Promise 内部类型
type UnwrapPromise<T> = T extends Promise<infer V> ? V : T;

type Data = UnwrapPromise<Promise<string>>; // string
```

## satisfies运算符（TS 4.9+）

1. 出现原因：以前校验对象结构，写:`Type`会丢失具体的字面量类型；不写类型注解又检查不出拼写错误
2. 作用：`satisfies`既能检查对象是否符合目标类型，又能**保留变量原本最精确的推断类型**

```ts
type ThemeConfig = Record<"primary" | "secondary", string | [number, number, number]>;

// ❌ 写法 1：直接加 `: ThemeConfig`
// 缺点：TS 会把 primary 宽泛成 string | [number, number, number]，调用 .toUpperCase() 会报错
const theme1: ThemeConfig = {
  primary: "#ff0000",
  secondary: [0, 255, 0],
};
// theme1.primary.toUpperCase(); // 报错！TS 不确定它是 string 还是数组

// ✅ 写法 2：使用 satisfies
const theme2 = {
  primary: "#ff0000",
  secondary: [0, 255, 0],
} satisfies ThemeConfig;

theme2.primary.toUpperCase(); // ✅ 正常！TS 知道 primary 就是 string
theme2.secondary.map((x) => x * 2); // ✅ 正常！TS 知道 secondary 就是元组
```

## tsconfig.json 核心配置

1. `tsconfig.json`是TS项目的编译配置文件，日常开发中需要掌握以下几类核心选项：

### 1.严格模式家族（强烈建议开启）

```ts
{
  "compilerOptions": {
    "strict": true,                     // 严格模式总开关（开启以下多项严格检查）
    "noImplicitAny": true,              // 禁止隐式 any（未声明且无法推断时报错）
    "strictNullChecks": true,           // 严格空值检查（null / undefined 必须显式处理）
    "noUncheckedIndexedAccess": true    // 数组 arr[0] 或字典 obj[k] 取值自动带 | undefined
  }
}
```

> 特别注意`noUncheckedIndexedAccess:true`：能提前拦截绝大多数数组越界、对象键不存在导致的运行时`Cannot read properties of undefined` 报错

### 2.模块解析与输出控制

| 选项 | 常见取值 / 说明 |
| --- | --- |
| `target` | 编译输出的 JS 语法版本（如 `"ES2020"`、`"ES2022"`） |
| `module` | 生成的模块规范（现代前端常用 `"ESNext"`，Node 常用 `"NodeNext"`） |
| `moduleResolution` | 模块查找策略：配合 Vite/Webpack 用 `"bundler"`；纯 Node 项目用 `"NodeNext"` |
| `outDir` / `rootDir` | 编译输出目录（如 `"dist"`）与源码根目录（如 `"src"`） |
| `noEmit` | 设为 `true` 时**只做类型检查、不生成 JS 文件**（交给 Vite / esbuild 等打包器去编译） |
| `verbatimModuleSyntax` | 强制要求纯类型导入必须写成 `import type { User } from "./user"`，避免编译后残留无用 import |

### 3. 包含范围与第三方声明

```ts
{
  "include": ["src/**/*"],      // 需要编译的文件范围
  "exclude": ["node_modules"]   // 排除的目录
}
```

1. 第三方纯 JS 库补类型：通过 `npm i -D @types/库名` 安装社区维护的类型声明（如 `@types/node`、`@types/lodash`）。
2. 非 JS 资源声明（前端项目常见）：在 `env.d.ts` 中写：

```ts
declare module "*.css";
declare module "*.svg" {
  const src: string;
  export default src;
}
```

## TS与Go类型系统对比

| 对比维度 | TypeScript | Go |
| --- | --- | --- |
| **类型存在周期** | **仅编译期存在**，编译成 JS 后类型全部擦除 | **编译期 + 运行时均保留**（支持 `reflect` 反射） |
| **类型兼容规则** | **纯粹的结构化类型**：`interface`、`type`、`class` 只要形状一致即可互相赋值 | `interface` 是隐式结构化实现；`struct` 是**名义类型**（不同名结构体不能直接互转） |
| **类型断言** | `x as T` **无运行时检查**，断言错了编译不报错但运行会炸 | `v, ok := x.(T)` **有运行时真检查**，不匹配会返回 `ok = false` 或 panic |
| **空值处理** | `strictNullChecks` 下靠联合类型 `T \| null \| undefined` + `?.` / `??` | 靠各类型的零值（`0`、`""`）与指针 `nil` |
| **多态与组合** | 支持 `class extends` 单继承 + `interface` + `Mixin` | 无继承，靠结构体嵌入（Embedding）+ `interface` 组合 |
| **错误处理** | `throw` / `try...catch` / `Promise` 异步异常 | 值语义多返回值 `(result, error)` |
| **枚举方式** | `enum`（有运行时代码）或 `as const` 对象 + 联合类型（推荐） | `const` + `iota` 常量 |
| **泛型约束** | `<T extends Constraint>`（支持条件类型、`infer` 等高级类型演算） | `[T Constraint]`（偏向函数/数据结构复用，无类型层面的条件编程） |


