# 2025-10-23 【需求】公网OpenAPI适配三方id

# 需求信息

#2207852 【服务端】【开放】【工作台】公网OpenAPI适配三方id（含文档更新）

https://ones.dig.kso.net/project/#/team/MuZLKcYe/task/6VKFwiYbrBMBeVGf

# 需求分析

用户使用自己的第三方id使用我们公司的接口，但是我们的接口原本只适用于wps_uid，因此要进行id的转换，保证接口能够使用

预期的目标是，传入的是第三方的id，传出的也是第三方id，因此，要在代码主要逻辑执行之前进行id的转换，转换完成再执行，最后传出id是再转换回去

# 方案

## 普通接口

1. 首先设置上下文中的字段

![](assets/image_1797563543087.png)

    - 标识我们需要处理转换的id的请求，便于后续处理，没有这个标识的，就不会进入转换的逻辑
1. 转换的时机
    - 在shouldbindjson和shouldbindquery时进行
    - 通过替换全局的bind.JSON

![](assets/image_1797563543829.png)

1. 转换的逻辑

![](assets/image_1797563543753.png)

    - bind中在最后的for循环中会依次执行handlers中登录了的函数request

![](assets/image_1797563543459.png)

    - 在result中执行handlers中的response

![](assets/image_1797563543351.png)

    - 这是manager中的函数

![](assets/image_1797563543607.png)

    - 初始化kit工具库（工具库中的函数用来转换），然后将manager中将exhandler注册上

![](assets/image_1797563544013.png)

    - 这里时exhandler中的转换逻辑，一个时用于request，一个用于response

## xidl生成的接口

- 通过hook来进行转换，分为request hook和response hook，通过注册这两个hook中的request和response函数，来实现传入参数的转换和响应的转换

## 测试

### 自动化测试

首先在青鸟上创建自动化测试的场景案例

### 私网

在私网部署：https://private-ci.kso.net/job/dev-dc-woa-10.13.72.30/

部署完成后，将案例环境选择私网（24环境）

### 公网

推到private_test，在sre上部署

部署完成后，将案例环境选择beta环境

## 修正xidl的model（也就是添加标签）

[xidl快速上手指南.otl](https://365.kdocs.cn/l/cpLXeNzkj1jz)

**!!!关于添加标签，要添加两个一个是x-tags，一个是x-ext-tags，否则代码无法正确生成，具体生成情况可以查看idl-go仓库里的代码!!!**

- 对于开放接口，首先要修改`open-std/axis`下的文件
- 然后，apis改了后，你在`chat/idl`创建你的分支，然后idl同步apis的分支（`make sync-xidl b=分支名`））、
- 最后，在admin同步你的idl分支，执行`make  update-idl b=private_test`
