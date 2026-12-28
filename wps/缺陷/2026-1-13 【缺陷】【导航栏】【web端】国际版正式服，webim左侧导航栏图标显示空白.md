# 2026-1-13 【缺陷】【导航栏】【web端】国际版正式服，webim左侧导航栏图标显示空白

# 问题

![](assets/image_1797563290228.png)

海外环境tab_bar不显示

![](assets/image_1797563290138.png)

接口报错

# 分析

1. **reqid：1978321c07903ade88af3da958af8d6b 日志**

"[ X-Request-Id = 9d45b723cc94fcd957bdaff2922fccfc Trace-ID = 9d45b723cc94fcd957bdaff2922fccfc ] ClientLogRoundTrip Warn http://plus.wps.cn/ops/opsd/api/v3/policy* status=400 Bad Request"

1. 权益判断问题，如果为err不往上游返回，打印且直接为不展示

![](assets/image_1797563290381.png)

# 测试

![](assets/image_1797563289847.png)

新加坡测试环境已正常
