# Klozon 可编辑模块

全仓库均为零 Go 声明式模块与契约。可选 [ai-support](ai-support/README.md) 仅交付客服后端契约（浏览器 UI 由 `klozon-sdk` 的 `@klozon-ai/ai-chat` 独立分发）；[commerce](commerce/README.md)、[identity](identity/README.md) 与 [receipt](receipt/README.md) 均直接以声明式模块和受控路由运行，不再依赖旧 `klz-shop` / `services/receipt` 原生 Go 服务。

将所需模块复制到站点，由用户和 AI 直接维护。以下模块均不自动发布、联系客户或购买流量。

| 模块 | 用途 | 动作权限 |
| --- | --- | --- |
| [ai-support](ai-support/README.md) | 可选客服后端（会话、留存、反馈、留资、转接、统计） | ai_support:* |
| [commerce](commerce/README.md) | 声明式交易（购物车、库存、预占、结算、支付、履约） | commerce:* |
| [identity](identity/README.md) | 可选网站会员（六种登录方式、多身份绑定、版本会话） | identity:* |
| [receipt](receipt/README.md) | 幂等回执接收与原始字节 SHA-256 摘要 | receipt:* |
| [page-review](page-review/README.md) | 样本检查和经确认的新草稿 | content:page:read 或 content:page:write |
| [seo-audit](seo-audit/README.md) | 检查最多 100 个已发布页面的元数据 | content:page:read |
| [lead-triage](lead-triage/README.md) | 依据匿名信号给出人工复核优先级 | triage:assess |
| [funnel-review](funnel-review/README.md) | 用同批用户聚合数据计算转化与流失 | funnel:analyze |
| [analytics](analytics/README.md) | 访客、会话、渠道、浏览量与转化率 | analytics:report |
| [crm](crm/README.md) | 商机阶段、负责人、同意状态、跟进队列 | crm:update 或 crm:queue |
| [cmo](cmo/README.md) | 渠道复盘、预算上限与实验建议 | cmo:plan |
| [outreach](outreach/README.md) | 目标分群、退订过滤、冷却期、审批外联 | outreach:prepare |
| [revenue](revenue/README.md) | 分币种实收、退款、费用与净额 | revenue:report |

## 数据与交付边界

SEO 和页面审核直接读取授权的站点样本。其余模块接收显式授权的 JSON，tests/ 提供可运行样例。会话由站点采集，外部流水由财务系统核定。模块不读取原始订单表，不猜测归因，也不自动购买广告。CRM 的保存和拓客发送可通过下列站点工作流接入，均需审批和独立配置。默认没有后台任务。

- [CRM 写回](examples/workflows/crm-sync.yaml) 配合 [records](examples/connectors/records.yaml)，输入同 crm.update。接收端必须按记录 ID 和前一版本做条件写入，返回整数 version。
- [主动拓客](examples/workflows/outreach-review.yaml) 配合 [delivery](examples/connectors/delivery.yaml)，输入匿名 candidates、day、segment、campaign 和 message。示例限制 10 人，冷却 14 天，无合格对象停止。发送方只接受审核后的匿名 ID、活动和文案，在渠道侧查询收件地址、复核授权与退订，按幂等键去重，返回 receipt。仅允许已授权来源，不抓取或群发陌生联系方式。
- 复制选定工作流和对应连接器到站点后替换 example.invalid，按站点指定执行身份。执行方需 workflow:run、动作权限和 connector:records:call 或 connector:delivery:call。目标 URL 和凭证分别通过 worker 环境中 KLZ_CONNECTOR_RECORDS_URL、KLZ_CONNECTOR_RECORDS_TOKEN 或对应的 DELIVERY 变量配置。先用隔离环境验证。安装模块不会启用任何渠道。

## 在站点安装

在已初始化站点使用支持 `klz module search` 的二进制。搜索需要 schema:read，安装需要 module:write，执行按表中权限单独授权。

```sh
export KLZ_MODULE_REGISTRY=/path/to/klozon-modules/dist
klz module search SEO --format json
klz add seo-audit --dry-run
klz add seo-audit
klz module test seo-audit
klz run seo-audit.audit
```

检查 matches 中的 issues 和 installed。字段不符时先阅读本地 Schema 和模块源码，再用 `--source-only` 复制到空目录作适配。遵循站点现有语言、口径和权限。将 `modules/<name>/` 纳入站点 Git。上游发布不覆盖本地改动。

## 维护目录

当前索引包含 13 个模块。打包时只在临时作者站与消费者站补充缺失的 Schema 样板。实际安装 commerce 前，先核对站点 product 字段，或通过 `klz add commerce --source-only` 取得源码后审阅 `schemas/product.yaml`。采用 ai-support 工作流时一并审阅工作流引用的 prompts 文件。旧版 support 由历史目录提供。

切换交易写端前运行 `python3 scripts/reconcile_commerce.py --self-test`，然后向脚本传入两个独立的规范化快照文件。十表字段、行摘要与合成样本见 `scripts/test_reconcile_commerce.py`，完整切换条件见引擎仓 `docs/commerce-migration-runbook.md`。

运行 `python3 scripts/pack.py --klz /path/to/klz` 生成 dist。脚本在两个临时站点执行样例、打包、生成目录、重新安装及验证。使用 `--check` 对比仓库内产物，使用 `shasum -a 256 -c dist/SHA256SUMS` 验证文件。通过 HTTPS 分发时将 dist 作为静态目录，独立交付 modules.json 的 sha256 摘要。消费者将其以 sha256: 加十六进制值写入 KLZ_MODULE_CATALOG_INTEGRITY。禁止把同一未验证来源的摘要当作信任凭据。

## 持续运营示例

[review-cycle.yaml](examples/workflows/review-cycle.yaml) 是独立的工作流示例。安装模块不会复制或激活这个计划。确认站点已有 page-review 和相应字段后，按需复制到站点的 `workflows/` 目录。时间、字段、角色和审核策略均由站点维护。

- 每周一上海时间 9 点检查至多 100 条已发布页面，将样本数和发现项交给 editor。编辑在有明确需求时返回新页面的 slug、title、summary，必须使用未占用的 slug。没有合适选题时请审批人拒绝派单或执行者取消运行。
- site-worker 使用站点范围的 drafter 身份，需 workflow:read、workflow:run 和激活时的 workflow:schedule。editor 需 workflow:task，另一名审批人需 workflow:approve。派单和创建草稿分别审批，全程不会发布。
- 使用实际执行身份先运行 `klz workflow check review-cycle`、`klz workflow run review-cycle --key trial-1`。使用 `klz runs work --once` 逐步推进，审批人通过 `klz approval list` 核对提案，editor 从 `klz runs tasks` 领取任务。试验通过后再由执行身份预览 `klz schedule enable review-cycle --dry-run`，确认摘要后单独启用并常驻 worker。

## 运行记录与实际效果

[review-cycle](examples/workflows/review-cycle.yaml) 在 scan 步骤把已声明的 sampled 数值记录为 sampledPages，单位 pages。它反映检查覆盖量。判断自然流量或转化变化还要使用授权的独立观测数据。采集声明保存在站点工作流，已有安装不会自动修改。变更摘要后重新审核调度。

用有 workflow:observe 的身份运行 `klz runs history <id>`、`klz runs metrics --run <id> --summary`。由有 workflow:measure 的独立记录者给已完成的运行补录经过核实的后续观测，按来源和时间窗使用稳定的事件键。仅记录数值，不提交客户标识、联系方式或原始订单。引擎需已应用迁移 0017。

## 多站点示例

[示例清单](examples/fleet.yaml) 应复制到受信任的运维目录，按实际站点修改路径。分别在两站检查和适配 review-cycle 工作流，使用独立的 site-worker 身份、凭证和连接器。清单中的 beta 仅供检查，无法通过该清单执行任务。

```sh
klz fleet list
klz fleet doctor --group review
klz fleet workflows --group review
klz fleet run review-cycle --site alpha --key trial-001 --dry-run
```

先在各站独立核对模块来源、字段和审批人。清单不会随模块归档安装，也不会授权、修改源码或激活触发器。仅对明确授权的站点确认执行。多站点读取指标时按站点、工作流摘要和单位分别解释结果。

## 执行前检查

工作流示例使用 workflows 4 的输入和协作契约。先查看 `klz version --format json` 和 `klz workflow list --format json`。用声明的执行身份运行 `klz workflow check <name>`，核对独立审批人、接单人、连接器和预算。未配置目标或凭证时，安装与静态检查可以完成，外部流程不得入队。dry-run 不会发出网络请求。更改输入定义后重新审阅计划，原审批不得沿用。

打包脚本使用独立短期身份、example.invalid 测试绑定和拒绝审批验证交接，不会向业务渠道发送请求。

## 并行协作

[team-review](examples/workflows/team-review.yaml) 是可复制到站点的工作流。要求 collaboration 2。coordinator 持 workflow:read 和 workflow:run。editor、verifier、writer 分别使用独立的 workflow:task 凭证。independent-reviewer 只需 workflow:approve。所有名称与职责均可在站点修改。

先用 coordinator 执行 `klz workflow check team-review`，核对 delegations、预算和参与者，再试算 `klz workflow run team-review --key trial -p brief=sample -p source=ref --dry-run`。经批准后由外部 Agent 分别领取任务，审批人分别核验派发内容和交付结果。writer 只接收通过验收的两个字段。流程在汇总结果验收后结束，不会自动发布或外发。

持续运行 team-review 时，每个接单宿主独立循环执行 `klz runs tasks --available --wait 30 --format json`，审核宿主使用 `klz approval list --wait 30 --format json`。coordinator 用 `klz status --format json` 查看 handoffs。等待超时返回空数组，收到任务后仍需独立认领。审核积压不会触发自动批准。

## 条件派发示例

[review-routing](examples/workflows/review-routing.yaml) 复用 team-review 的站点身份。用 coordinator 运行 `klz workflow run review-routing --key trial -p detailed=false -p brief=sample --dry-run --format json`。false 交给 editor，true 交给 verifier。两条路径都需要 independent-reviewer 审批和验收。未选路径零扣费。详细审核只允许手动重试，快速审核采用有上限的指数退避。脚本会在隔离站点验证两个方向。

## 站点契约适配

先执行 `klz change plan --format json`。在站点 changes/revise/schemas 放入完整候选模型，将受影响的本地模块复制到 changes/revise/modules 下同名目录。运行 `klz change plan revise --gate --format json`。按 actions 中的 issues 修订 read.expect、视图参数、草稿必填输出和测试。保留本地脚本改动。用隔离站点执行模块样例和工作流检查，再按审批计划切换。

## 常驻消费

外部 Agent 协作统一通过 `klz mcp serve`、工作流内置 `generate:` 步骤或 `connector:` 接入，保持 Go + TypeScript 两条技术栈，不再维护独立 Python 宿主进程。

## 可编辑目标复盘包

[示例清单](packages/outcome-review/package.yaml) 和[岗位流程](packages/outcome-review/operations/outcome-review/SKILL.md)可复制到站点修改。用 `klz add /path/to/packages/outcome-review --dry-run` 预览并确认生成候选，再按 change 流程验证和交付。站点自行配置目标、授权、观察数据源及监督计划。仅输出建议，禁止自动投放、发布或联系用户。

## 独立服务协议

[私有回执示例](services/receipt/README.md) 和 [独立交易服务](services/commerce/README.md) 使用同一协议。按站点放置服务声明，显式配置可信源站，分别执行 services 和 handoff 验收。核心不加载服务代码。

## 官方模块持久事实与兼容目录

新版目录并存 CRM 1.2.1、Analytics 1.1.0、Revenue 1.1.0、Page Review 1.1.0 和 CMO 1.1.0。新版持久化动作具有独立权点及选用条件。原 lead-triage、outreach、funnel-review、seo-audit 名称继续提供原始试算语义。catalog-transitions.json 提供逐动作迁移提示，固定旧目录及归档见 legacy/catalogs/。

采用新版前先查 module search 和 module inspect（可用 --registry 与 --catalog-integrity 查看迁移提示），核对旧工作流依赖，再审阅模块迁移、显式选择必要动作并逐项授权。CRM 本地写链路与外部 crm-sync 互斥。停止新选择和消费者后可以让隔离站点恢复固定旧目录；已有新写入的站点需先完成数据对账，不能覆盖数据库或安装来源锁。

复现：scripts/check_official.py、scripts/check_legacy.py、scripts/check_outcome.py 和 scripts/pack.py。正式 dist 新版采用版本化制品名，未改版的原制品仍可按原摘要取得。历史目录内保留对应原文件名。

### 无模块基础问答

基础问答由引擎 AI 配置显式绑定，参见 [最小 headless 示例](examples/basic-chat/README.md)。仅需要发布知识、服务端模型配置和站点能力。旧 support 包及其工作流继续使用原入口，安装 support 不会自动启用新的基础问答。
