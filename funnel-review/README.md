# 转化漏斗

需要 funnel:analyze。使用相同时间窗、同一批用户逐阶段去重后的人数，按顺序输入至少两级。禁止混用访问次数和独立用户数。人数增加或阶段重名时拒绝计算。conversion 为 0 到 1 的比率，分母为零时省略。结果描述样本，不推断增长原因。

```sh
klz run funnel-review.analyze -p 'stages=[{"name":"visit","count":100},{"name":"signup","count":20},{"name":"purchase","count":5}]'
```
