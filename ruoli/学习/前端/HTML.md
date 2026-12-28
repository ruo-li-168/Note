# head
- 界定html文件头部区域，用于存放页面的元数据，不会直接显示在页面内容中
```html
<head>
</head>
```

## meta
- 提供网站元数据的标签，不会显示在页面
```html
<meta charset="UTF-8">//告诉网页使用UTF-8编码，确保中文字符正确显示
<meta name="description" content="这是一个关于HTML标签的介绍页面">//提供网页信息
```
## link
- 定义当前文档于被链接资源之间的关系类型，告诉浏览器所链接的外部资源与当前按页面存在何种关联
```html
<link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.0.0/css/all.min.css">//引入网页中使用各种现成的图标
```
- rel：有固定的属性，想浏览器表明这链接的外部资源是什么
## script
- 用于执行代码，引入js脚本
``` html
<script src="https://cdn.jsdelivr.net/npm/chart.js"></script>//创建交互式图表的JavaScript库
```