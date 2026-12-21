# Revenue · 按币种汇总收款、退款和费用

revenue.report 接受选定时间窗内已经结算的流水，每个 ID 唯一，金额是非负最小货币单位。capture 为实收，refund 为退款，fee 为费用。net 是实收减退款与费用，不代表利润。允许跨期退款产生负净额。不合并不同币种，不读取支付凭证。

在已安装该模块的站点运行 `klz module test revenue`。tests/ 中的 params 可以直接作为 MCP module_run 的 params。动作权限按 module.yaml 单独授予。示例数据全部为虚构数据。

## 1.1.0 已核实财务投影

report 保留原交易数组试算。新动作以独立 revenue 能力和逐动作授权运行。registerSource 声明来源及三字母币种，recordVerified 只接收授权财务已核实的 capture/refund/fee 事实，来源交易键唯一，币种必须与来源一致，金额为非负精确最小单位整数。此模块只是收入事实投影，调用不会发起渠道收款或退款。recordWatermark 以版本及单调条件记录已完成对账水位。

income 分来源显示水位和分币种收入，incomeByCurrency 将本站已核实流水按币种汇总；金额总计以十进制字符串返回以保持大额精度。未知来源返回空，已注册但无交易源明确返回零与水位，跨币种不合并净额。导入身份必须核实外部证据，不能把预测或未核对流水当作事实。
