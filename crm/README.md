# CRM · 商机阶段、责任人和跟进队列

crm.update 根据已核实的授权状态生成新版匿名记录。允许同阶段更新，或从 new 依次到 qualified、proposal、won，未关闭阶段可转 lost。day 为 UTC 自纪元起天数。crm.queue 按逾期天数列出可跟进记录，排除关闭和未同意联系的记录。记录由站点持有，更新返回新版本，需调用方保存或经审批写回外部 CRM。写回时按 id 及旧版本校验，拒绝并发覆盖。禁止将姓名、手机或邮箱作为 ID。

在已安装该模块的站点运行 `klz module test crm`。tests/ 中的 params 可以直接作为 MCP module_run 的 params。动作权限按 module.yaml 单独授予。示例数据全部为虚构数据。

## 可选的站内商机

1.1.0 保留 update 和 queue 的 JSON 试算。持久动作需要 `klz version --format json` 同时报告 moduleRoutes 和 routeWrites 为 1。安装后不会自动创建表、开通 crm 能力、注册路由或授予权限。

1. 在已完成引擎迁移的站点运行 `klz module inspect crm --format json` 和 `klz module migrate crm --dry-run --format json`。核对迁移后用返回的 digest 执行 `klz module migrate crm --confirm "$DIGEST"`。
2. 从 installation.routes 的 create、get、advance 中选择必要的 selection，写入站点 routes/modules.yaml 的 moduleActions 数组。顶层同时声明 schemaVersion 为 1 和 engine 为 ">=1.1.2"。每项都会开放对应的 Agent HTTP 接口。选用后执行 `klz change plan` 和 `klz route check`。
3. 由治理方显式启用 crm，按职责分别授权 crm:create、crm:get、crm:advance。不得复用外部 CRM 写回链路重复落库。

```sh
klz run crm.create -p recordId=r7 -p owner=team1 --idempotency-key=create7 --dry-run --format json
# 核对目标后，把 data.confirm 安全传给下一次调用
klz run crm.create -p recordId=r7 -p owner=team1 --idempotency-key=create7 --confirm "$CREATE_REVIEW"
klz run crm.get -p recordId=r7
klz run crm.advance -p recordId=r7 -p version=1 --idempotency-key=advance7 --dry-run --format json
klz run crm.advance -p recordId=r7 -p version=1 --idempotency-key=advance7 --confirm "$ADVANCE_REVIEW"
```

create 写入 new、版本 1。advance 仅允许 new 转为 qualified 并增加版本，冲突后重新读取。响应丢失时使用原参数、原请求键和原凭据重试。源码变化要重新审阅 selection。仓库内用 `python3 scripts/check_routes.py /path/to/klz` 在临时站点回归 CLI、MCP 和旧试算。

## 1.2.0 本站 CRM 事实

原 update、queue 的匿名试算和 1.1 商机接口保留。新增线索动作要求 crmLocal 能力及独立 crm:动作 权限。安装后先验证 0002_leads 和 0003_delivery_receipts，审阅迁移、显式选择动作，再由治理方启用能力。

ingestLead 记录最小匿名来源键与已授权同意事实，site/source/sourceId 去重。leadPriority 实时计算 hold/high/normal/low，dueQueue 以本站记录和指定日查询。followUp、qualifyLead、proposeLead、winLead、loseLead 使用预期版本和合法阶段，revokeConsent 原子撤回同意并抑制外联。旧 triage:assess 不授予 CRM 数据读取权。

eligibleRecipients 输入渠道、分群和值班日期，使用 14 天冷却窗口，每次最多 10 条且超限阻断。新 outreach-review 从引擎可信运行创建日取日期。审批后的连接器重新查询整个候选结果与版本，相异则阻断。实际发送方必须按 Idempotency-Key 原子去重，并验证当前同意及冷却期。将核实的成功投递以 recordDelivery（独立权限、campaign+lead 唯一、单事务更新 last_day）入账；未核实回执不得推进冷却记录。外联发送权依然独立于查询和回执导入。

crm-sync 的旧匿名记录外部写回保留，但新版工作流在 crm 或 crmLocal 启用时拒绝运行。切换前停用旧锁定工作流及其外部写端，核对来源和历史，显式采用新选择。不能运行两条写链路。
