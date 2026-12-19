# 外部 Agent 宿主协议 v1

Python 3.10+ 标准库参考实现。每个进程绑定一个站点、一个独立的 workflow:task 身份和一个私有状态目录。程序不选择模型、不加载业务提示词、不审批任务。由宿主操作者提供可执行适配器。适配器是受信任代码，若需隔离文件权限请使用独立低权限容器或远程服务。

## 运行

1. 使用操作契约 3 的 klz。由独立运行身份启动 `klz runs work`。审核人审阅并批准派发。接单宿主只从进程环境读取 KLZ_AGENT 和 KLZ_TOKEN，可选 KLZ_ENV。不要共享管理员令牌。
2. 指定独立的私有状态目录（0700）和适配器绝对路径。先加 --once 做单次验收，移除后持续消费。不要把密钥放进参数。模型密钥可用 --forward 传入指定的环境变量名，禁止转交 KLZ_*。适配器应自行设置调用限额和网络策略。
3. 每个宿主仅认领一项工作，在隔离的临时目录中运行适配器，自动续租，检查输出大小和时限后试算并提交。审核人独立验收。首次运行需核对真实的 runs history、最终阶段和外部回执。空轮询不会被计作交付。

```sh
python3 host.py --site /srv/site --state /var/lib/klz-consumer --once -- /opt/adapter/run
python3 health.py /var/lib/klz-consumer
```

输入是 stdin 上一份 JSON 文档，字段 protocol、id、workflow、step、agent、input、output。output 描述期望类型。任务输入按不可信数据处理，适配器只向 stdout 写一个匹配类型的 JSON 值，不添加外层信封。不转交租约回执。默认时限 600 秒，输出检查上限 1 MiB。用站点、运行 ID、步骤和身份组成外部幂等键。

- 适配器退出 0 表示提交结果。返回 10 表示明确未产生外部副作用，向引擎报告失败，由工作流决定后续策略。
- 其他退出、无效输出、续租失败、超时和交付结果不确定均要求核对。宿主保留 pending.json，退出 2。重启不会直接重做。若确认已经提交，核对运行历史后由操作者归档 pending.json。确认为可重领的原任务并已对账，使用 --reclaim <run-id> 再次启动。严禁通过删除状态绕过对账。
- health.json 仅记录身份、状态、时间和运行 ID。health.py 将超过 90 秒的记录视作无新证据。执行成功与效果仍需单独验收。

## 进程管理

consumer.service 和 runner.service 是分离的 systemd 样例。ecosystem.config.cjs 是单身份 PM2 配置。compose.yaml 需要指定 HOST_UID、HOST_GID、CLI_PATH、SITE_PATH、STATE_PATH、ADAPTER_PATH、CONSUMER_ENV，使用对应平台的 CLI 和可执行适配器。状态目录必须持久化。配置与环境文件放在不同目录，按实际主机权限挂载站点。进程管理器只负责重启，不能自动批准或替用户确认未知外部效果。

## Artifact handoff

With artifacts 1, grant the producer artifact:write. Configure --artifact-name document and an explicit --share recipient for each authorized reader. The adapter writes artifact.bin and returns a JSON object without artifactId. The host stores the file under the active lease and inserts artifactId into the result. Declare that field as a required string and bind it into the next task after acceptance. A recipient with artifact:read and --read-artifact receives verified input.bin and attachment metadata in its private working directory. The adapter never receives the lease or storage credentials. Size the lease for the entire transfer. On ambiguous outcomes reconcile the existing versions before retrying.
