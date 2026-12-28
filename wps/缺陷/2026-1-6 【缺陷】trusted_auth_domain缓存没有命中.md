# 2026-1-6 【缺陷】trusted_auth_domain缓存没有命中

#2293653 【性能】【服务端】trusted_auth_domain缓存没有命中

https://ones.dig.kso.net/project/#/team/MuZLKcYe/task/D3FFNv5Ct4gamFXu

# 问题现象

sys_admin_app_config_trusted_auth_domain

## qps没有减少

## 大量错误日志

![](assets/image_1797563303812.png)

# 问题分析

## 代码位置

func (s *TrustedAuthDomainCache) GetTrustedAuthDomains(c context.Context, cfgID int64) ([]*model.AppConfigTrustedAuthDomain, error) {

//调用位置

func (s *AppConfigMgtService) getAppConfigById(c context.Context,

//调用接口

更新应用配置

# 问题解决

通过一个Key对应全表数据，更新时更新全表数据，

# 测试结果

数据库中不重复的id有33条

![](assets/image_1797563304407.png)

与日志打印的数量相同

![](assets/image_1797563303390.png)

 
