# 独立回执服务示例

该服务演示通用服务协议 1。与 klozon 仓库并列检出，运行 `go test ./...` 和 `go build -o /tmp/klz-receipt .`。使用独立凭证和工作区。先用 db:migrate 身份执行 `/tmp/klz-receipt --dir /srv/site migrate`。之后用 receipt:serve 身份和至少 32 字节的 RECEIPT_SECRET 执行 `/tmp/klz-receipt --dir /srv/site serve`。只监听本机回环，默认端口 8182。

复制 receipt.json 到工作区 services/receipt.json，在诊断进程设置 KLZ_SERVICE_RECEIPT_URL=http://127.0.0.1:8182。对外连接器使用独立的受控 HTTPS 入口。POST /receive 要求 Bearer 和 Idempotency-Key，正文为不超过 1 MiB 的 JSON。只保存摘要和记录时间，首次写入与 receipt.recorded 事件共用事务。重复键、相同字节返回相同回执，内容不同返回冲突。并发冲突或超时后使用完全相同的请求核实。回执只证明已接收，不证明外部交付。
