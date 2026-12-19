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
