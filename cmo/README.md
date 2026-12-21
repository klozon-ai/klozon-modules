# CMO · 渠道复盘和实验预算建议

cmo.plan 比较同一币种、归因口径和周期的活动。orders 表示成交会话数，所有金额均为最小货币单位。样本不足或无支出时补测，其余按广告收入与支出之比排序。只对有成交且收入大于支出的活动分配测试预算，分别受总额和单渠道 cap 限制。仅输出建议，不下单、不改投放平台，历史回报不保证未来收益。

在已安装该模块的站点运行 `klz module test cmo`。tests/ 中的 params 可以直接作为 MCP module_run 的 params。动作权限按 module.yaml 单独授予。示例数据全部为虚构数据。

## 1.1.0 预算审批示例

原 plan 仍为确定性试算。examples/workflows/budget-review.yaml 可单独采纳，先生成预算建议，再用独立审批复核同一结果。reviewPlan 原样返回已审建议，不接入采购、投放或自动预算执行。已安装旧动作不改写。
