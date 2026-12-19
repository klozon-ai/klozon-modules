# 页面文案检查

`audit` 最多抽取 100 条已发布页面。它报告空摘要和超过指定字符数的标题。默认阈值 60 可直接修改，结果不代表搜索排名或完整站点覆盖。

`propose` 从审核后的文案创建一条新的页面草稿。它不会覆盖已有 slug。

```sh
klz module inspect page-review
klz run page-review.audit -p maxTitle=36
klz run page-review.propose -p slug=about-team -p title=团队介绍 -p summary=团队与服务范围 --dry-run --format json
```

核对输出后用相同参数和身份将 --dry-run 换为 --confirm <digest>。确认后用 content get 回读草稿。上线需单独走内容发布流程。
