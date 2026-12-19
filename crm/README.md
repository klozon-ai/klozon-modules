# CRM · 商机阶段、责任人和跟进队列

crm.update 根据已核实的授权状态生成新版匿名记录。允许同阶段更新，或从 new 依次到 qualified、proposal、won，未关闭阶段可转 lost。day 为 UTC 自纪元起天数。crm.queue 按逾期天数列出可跟进记录，排除关闭和未同意联系的记录。记录由站点持有，更新返回新版本，需调用方保存或经审批写回外部 CRM。写回时按 id 及旧版本校验，拒绝并发覆盖。禁止将姓名、手机或邮箱作为 ID。

在已安装该模块的站点运行 `klz module test crm`。tests/ 中的 params 可以直接作为 MCP module_run 的 params。动作权限按 module.yaml 单独授予。示例数据全部为虚构数据。
