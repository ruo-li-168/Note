# 需求背景
仿造微信朋友圈，设计并实现以下能力：
1. 企业用户可以发布或删除企业圈内容
2. 同企业成员互相可见
3. 支持点赞企业圈内容，24小时内发布且点赞数超过10的企业圈内容中，点赞数前三的自动置顶，置顶的内容按点赞数高到低排序
4. (可选)支持企业圈内容评论
# 初步需求分析
## 功能型需求
- 发送和删除朋友圈内容
- 拉取朋友圈内容，且按照点赞数排序
- 拉取朋友圈的内容仅仅只有该企业成员发布的
## 非功能需求
- 企业数量：1w
- 每日新增内容：50w条
- 日活用户数：500w
# 数据建模
- 需要两张表，写模型一张，读模型一张，主要通过userid和companyid来区分可见与否
- 写模型
	- PushMessage：
		messageid（PK）
		userid
		campanyid
		body
		create_time
		modify_time
		likenum
	- User：
		userid
		companyid

- 读模型：
	- Message：
		userid（PK）
		campanyid
		messageid（UK）
		body
		create_time
		modify_time
		likenum
# API
- 注册：POST /register/:userid/:companyid
- 登录：POST /login/:userid
- 发送企业圈内容：POST /api/
- 删除企业圈内容：POST /api/:messageid
- 查看企业圈：GET /api/
- 点赞内容：PUT /api/like/:messageid
# 实现
- 数据量较大需要分区分表
- 使用CQRS模型+Cache-As-Sor
- 查看企业圈内容时，会根据当前的companyid，将统一企业的所有内容筛选出来，并根据点赞数进行排序