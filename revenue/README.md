# Revenue · 按币种汇总收款、退款和费用

revenue.report 接受选定时间窗内已经结算的流水，每个 ID 唯一，金额是非负最小货币单位。capture 为实收，refund 为退款，fee 为费用。net 是实收减退款与费用，不代表利润。允许跨期退款产生负净额。不合并不同币种，不读取支付凭证。

在已安装该模块的站点运行 `klz module test revenue`。tests/ 中的 params 可以直接作为 MCP module_run 的 params。动作权限按 module.yaml 单独授予。示例数据全部为虚构数据。
