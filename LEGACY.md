# 旧版交付清单

运行 `python3 scripts/legacy_inventory.py > legacy.json` 从 dd8546a 的受控树生成路径、原生工程、协议清单、包摘要、固定提交地址和仓内文本引用。需要保留该 Git 对象。清单共 135 个文件，19 个 Go 源码、工程或构建文件，10 个归档。索引 dist/modules.json 的 SHA-256 为 194023ca3c82340d43f419e0bf94775a29ca53353c1d53285480a23a3515a316。地址按 origin 推导，未验证远端可用性。已有站点保留原 registry、独立摘要和锁定副本。

| 旧路径 | 归属与保留方式 |
| --- | --- |
| services/commerce、services/receipt | 旧服务原地运行，切换前保留原生工程和清单。后续分别归 commerce、identity、渠道适配器及 receipt |
| services/support | support.tgz 和 @klozon-ai/support 2.1.0。旧 klozon-chat.js 已移到 public/klozon-chat.js，后续由 ai-support 和 SDK ai-chat 承接 |
| services/agent-host | 已从当前分支退役（历史版本保留在 Git 标签）；工作流执行统一使用 Go `klz` 内置 `generate:`、`connector:` 与 `klz mcp serve` |
| crm、lead-triage、outreach | 旧试算保留，持久事实归 CRM，发送审批归工作流 |
| analytics、funnel-review、revenue | 漏斗归 analytics，财务独立 |
| page-review、seo-audit、cmo | 页面检查归 page-review，预算试算归运营工作流 |
| packages/outcome-review、examples | 保留独立包、连接器和工作流边界 |
| dist、scripts/pack.py | 发布维护者保留历史索引、归档、SHA256SUMS，禁止以原版本覆盖发布 |
