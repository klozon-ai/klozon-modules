# Analytics · 访问、访客和渠道表现

analytics.report 读取同一窗口已去重的会话，每条包含匿名会话和访客 ID、来源、浏览量、是否转化。重复会话拒绝计算。按访客 ID 去重，按会话计算转化；单页且未转化视为跳出。无会话时省略比率。上游埋点或获准的数据源负责采集与匿名化。

在已安装该模块的站点运行 `klz module test analytics`。tests/ 中的 params 可以直接作为 MCP module_run 的 params。动作权限按 module.yaml 单独授予。示例数据全部为虚构数据。
