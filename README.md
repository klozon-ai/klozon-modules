# Klozon 可编辑模块

将所需模块复制到站点，由用户和 AI 直接维护。以下模块均不自动发布、联系客户或购买流量。

| 模块 | 用途 | 动作权限 |
| --- | --- | --- |
| [page-review](page-review/README.md) | 样本检查和经确认的新草稿 | content:page:read 或 content:page:write |
| [seo-audit](seo-audit/README.md) | 检查最多 100 个已发布页面的元数据 | content:page:read |
| [lead-triage](lead-triage/README.md) | 依据匿名信号给出人工复核优先级 | triage:assess |
| [funnel-review](funnel-review/README.md) | 用同批用户聚合数据计算转化与流失 | funnel:analyze |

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

运行 `python3 scripts/pack.py --klz /path/to/klz` 生成 dist。脚本在两个临时站点执行样例、打包、生成目录、重新安装及验证。使用 `--check` 对比仓库内产物，使用 `shasum -a 256 -c dist/SHA256SUMS` 验证文件。通过 HTTPS 分发时将 dist 作为静态目录，独立交付 modules.json 的 sha256 摘要。消费者将其以 sha256: 加十六进制值写入 KLZ_MODULE_CATALOG_INTEGRITY。禁止把同一未验证来源的摘要当作信任凭据。

## 持续运营示例

[review-cycle.yaml](examples/workflows/review-cycle.yaml) 是独立的工作流示例。安装模块不会复制或激活这个计划。确认站点已有 page-review 和相应字段后，按需复制到站点的 `workflows/` 目录。时间、字段、角色和审核策略均由站点维护。

- 每周一上海时间 9 点检查至多 100 条已发布页面，将样本数和发现项交给 editor。编辑在有明确需求时返回新页面的 slug、title、summary，必须使用未占用的 slug。没有合适选题时请审批人拒绝派单或执行者取消运行。
- site-worker 使用站点范围的 drafter 身份，需 workflow:read、workflow:run 和激活时的 workflow:schedule。editor 需 workflow:task，另一名审批人需 workflow:approve。派单和创建草稿分别审批，全程不会发布。
- 先运行 `klz workflow check`、`klz workflow run review-cycle --key trial-1`。使用 `klz runs work --once` 逐步推进，审批人通过 `klz approval list` 核对提案，editor 从 `klz runs tasks` 领取任务。试验通过后再由执行身份预览 `klz schedule enable review-cycle --dry-run`，确认摘要后单独启用并常驻 worker。
