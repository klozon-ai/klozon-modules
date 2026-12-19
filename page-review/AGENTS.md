# 修改指南

1. 查看当前站点的 page Schema 和真实路由。若目标类型不同，直接在本地 module.yaml 调整读取字段、执行权限和草稿类型。
2. 若标题或摘要是多语言对象，修改 scripts/audit.js，按站点真实语言提取字符串，并补充 tests/ 中的样例。
3. 保留原有用户定制，运行 klz module check page-review、klz module test page-review、klz check。用 Git 检查差异。
4. 输入输出不得包含联系资料、私密字段或凭证。不要自动发布页面。
