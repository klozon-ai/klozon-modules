# Analytics · 访问、访客和渠道表现

analytics.report 读取同一窗口已去重的会话，每条包含匿名会话和访客 ID、来源、浏览量、是否转化。重复会话拒绝计算。按访客 ID 去重，按会话计算转化；单页且未转化视为跳出。无会话时省略比率。上游埋点或获准的数据源负责采集与匿名化。

在已安装该模块的站点运行 `klz module test analytics`。tests/ 中的 params 可以直接作为 MCP module_run 的 params。动作权限按 module.yaml 单独授予。示例数据全部为虚构数据。

## 1.1.0 本站事实查询

report 仍按原调用方 JSON 会话试算。新动作要求 analytics 能力及独立权限，先审阅迁移与选择项。openBatch 声明稳定采集来源及批次，startSession 记录唯一会话与首个事件；pageView、qualify、convert 通过同一批次的稳定事件 ID、会话版本和固定有序阶段写入。重复事件或非法阶段整笔失败，事件与会话状态同一事务。

batchStatus、overview、channels、funnel 从同一批次查询。未注册批次返回空，已注册空批次有明确零计数且转换率为未定义。funnel 按会话主体统一统计开始、确认、转换，禁止倒序和混合批次。overview 跨渠道按 visitor 去重访客，channels 按渠道统计会话、访客、浏览、转换和跳出。固定键区分批次，不把不同批次相加成同一漏斗。
