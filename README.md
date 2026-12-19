# Klozon 可编辑模块

这里存放可复制到站点的业务源码。首次示例 page-review 使用站点实际的 page 契约，读取已发布标题和摘要，也可以基于用户提供的文案创建独立草稿。

需要带有 `klz add` 和 `klz run` 的引擎。在已初始化站点中，使用有 module:write 的身份运行以下命令。将目录替换成本仓库的实际路径。

```sh
klz add page-review --registry /path/to/klozon-modules --dry-run
klz add page-review --registry /path/to/klozon-modules
klz module test page-review
klz run page-review.audit -p maxTitle=60
```

安装后直接编辑站点的 modules/page-review，运行模块测试和 klz check。上游更新不会覆盖站点文件。

## 持续运营示例

[review-cycle.yaml](examples/workflows/review-cycle.yaml) 是独立的工作流示例。安装模块不会复制或激活这个计划。确认站点已有 page-review 和相应字段后，按需复制到站点的 `workflows/` 目录。时间、字段、角色和审核策略均由站点维护。

- 每周一上海时间 9 点检查至多 100 条已发布页面，将样本数和发现项交给 editor。编辑在有明确需求时返回新页面的 slug、title、summary，必须使用未占用的 slug。没有合适选题时请审批人拒绝派单或执行者取消运行。
- site-worker 使用站点范围的 drafter 身份，需 workflow:read、workflow:run 和激活时的 workflow:schedule。editor 需 workflow:task，另一名审批人需 workflow:approve。派单和创建草稿分别审批，全程不会发布。
- 先运行 `klz workflow check`、`klz workflow run review-cycle --key trial-1`。使用 `klz runs work --once` 逐步推进，审批人通过 `klz approval list` 核对提案，editor 从 `klz runs tasks` 领取任务。试验通过后再由执行身份预览 `klz schedule enable review-cycle --dry-run`，确认摘要后单独启用并常驻 worker。
