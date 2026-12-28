# 关键字
## 声明
1. `var / let / const`：变量声明
	1. `var`：老语法，问题较多
		1. 无块级作用域
		```js
		function test(){
			if (true){
				var x=10
			}
			console.log(x) //这里还可以访问到
		}
		```
		2. 变量提升
		```js
		console.log(a) //未定义a但是不报错，变量被提升了
		var a=5
		```
		3. 重复声明
		```js
		var a=1
		var a=2 //不报错
		```
	2. `let`：现代语法，上述问题都不存在，优先使用
	3. `const`：常量，内容可变但是无法重新赋值
		```js
		const arr=[1,2,3]
		arr.push(4) //可以！修改的是内容
		//arr=[5] //不可以！是重新赋值
		```
	4. 需要重新赋值用`let`，不需要使用`const`
2. `function / return`：函数声明/返回值
3. `class / extends`：类/继承
4. `new`：创建实例
5. `import/export`：模块导入/导出
## 控制流
1. `if/else/else if`：条件分支
2. `switch/case/break/default`：多分支
3. `for/while/do`：循环
4. `for...of/for...in`：遍历可迭代对象/对象属性
## 异常
1. `try/catch/finally/throw`
## 异步
1. `async/await`
## 其他
1. `this`：当前上下文
2. `typeof/instanceof`：类型判断
3. `true/false/null/undefined/NaN/Infinity`：字面量
4. `delete/void/in`：删除属性/返回undefined/判断属性是否存在