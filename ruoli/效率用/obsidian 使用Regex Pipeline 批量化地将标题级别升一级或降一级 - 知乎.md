# obsidian 使用Regex Pipeline 批量化地将标题级别升一级或降一级

[zhuanlan.zhihu.com](https://zhuanlan.zhihu.com/p/679773824)大海增强现实，深度学习，目标检测，位姿估计

## 标题级别降一级

标题级别降一级的意思是使标题中的 '#' 增加一个。

    "^(\#+)\s(.*)$"->"#$1 $2"

这个正则表达式的含义是：

    ^：开头
    (\#+)：匹配以一个或多个# 
    \s： 匹配一个空格
    (.*)：捕获标题内容
    $：结尾

[替换字符串](https://zhida.zhihu.com/search?content_id=239190815&content_type=Article&match_order=1&q=%E6%9B%BF%E6%8D%A2%E5%AD%97%E7%AC%A6%E4%B8%B2&zd_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJ6aGlkYV9zZXJ2ZXIiLCJleHAiOjE3ODcxOTYxNjEsInEiOiLmm7_mjaLlrZfnrKbkuLIiLCJ6aGlkYV9zb3VyY2UiOiJlbnRpdHkiLCJjb250ZW50X2lkIjoyMzkxOTA4MTUsImNvbnRlbnRfdHlwZSI6IkFydGljbGUiLCJtYXRjaF9vcmRlciI6MSwiemRfdG9rZW4iOm51bGx9.mjl92Mp-Sb7dFyC-lewJAPdFSt38jhqjrxj5hr5uvqE&zhida_source=entity)中的 $1 和 $2 分别代表[正则表达式](https://zhida.zhihu.com/search?content_id=239190815&content_type=Article&match_order=2&q=%E6%AD%A3%E5%88%99%E8%A1%A8%E8%BE%BE%E5%BC%8F&zd_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJ6aGlkYV9zZXJ2ZXIiLCJleHAiOjE3ODcxOTYxNjEsInEiOiLmraPliJnooajovr7lvI8iLCJ6aGlkYV9zb3VyY2UiOiJlbnRpdHkiLCJjb250ZW50X2lkIjoyMzkxOTA4MTUsImNvbnRlbnRfdHlwZSI6IkFydGljbGUiLCJtYXRjaF9vcmRlciI6MiwiemRfdG9rZW4iOm51bGx9.R98EQ0E-TOLRLj04MsABC-WzK6gi7e_aPGs6cXMYYks&zhida_source=entity)中的第一组和第二组捕获内容，分别对应 # 的数量和标题内容，并在它们之间添加一个空格。

效果是标题中的 # 增加一个。

## 标题级别升一级

标题级别升一级的意思是使标题中的 '#' 减少一个。

    "^(\#+)(#)\s(.*)$"->"$1 $3"

这个正则表达式的含义是：

    ^：开头
    (\#+)：匹配以一个或多个# 
    \s： 匹配一个空格
    (.*)：捕获标题内容
    $：结尾

替换字符串中的 $1 和 $3 分别代表正则表达式中的第一组和第三组捕获内容。

效果是标题中的 # 减少一个。

<br />

[Read in Cubox](https://cubox.pro/web/card/7489230914824702325)
