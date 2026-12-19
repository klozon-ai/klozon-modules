# klz-shop 独立交易服务

可选的受信任原生服务，拥有会员会话、购物车、订单、库存、支付、履约、退款、对账、微信 Native 和回调。独立构建、部署、授权和迁移。不要通过 klz add 安装原生代码。目录中的 presets 是可选站点数据，启用功能开关不会安装或启动服务。

## 构建和部署

开发期使用并列的 klozon 和 klozon-modules 检出目录。go.mod 中的 replace 指向 ../../../klozon/engine。核心不反向依赖这个模块，服务通过公开的 service 包复用站点解析、数据库、Agent 鉴权、能力检查、审计和事务事件。

```sh
cd klozon-modules/services/commerce
go build -o /path/to/bin/klz-shop ./cmd/klz-shop
go test ./...
```

1. 用操作契约 3 的引擎创建全新 ecommerce-store 站点或在全新目标执行部署引导，确保已有站点配置、核心迁移和商品契约。与内容 API 共用本站数据库，使用独立的 svc_shop_ 表。商品读取仍以已发布站点数据为准。
2. 在目标站点目录运行命令，也可指定 --dir 和 --env。每个命令都需要宿主进程的 KLZ_TOKEN，可用 KLZ_AGENT 绑定身份。不会从站点 .env 自动读取管理员令牌。所有 CLI 响应使用 JSON。部署人员单独签发短期 db:migrate 凭证，授权非管理员时需 --allow-platform。用该身份运行 klz-shop migrate，验证结果后撤销迁移凭证。
3. 为服务进程签发独立的 shop:serve 凭证，设置 SHOP_SESSION_SECRET，启动 klz-shop serve。默认绑定 127.0.0.1:8181，严格模式默认开启。SHOP_SESSION_TTL 可选，默认 24h。服务启动验证身份和库中的唯一站点绑定。长驻进程的凭证变更后应重启。会员 API 使用独立的会员会话。服务进程与前端均不得继承平台管理员凭证。
4. 前端服务端的 SHOP_API_URL 指向该服务。内容和意向表单继续使用 KLOZON_BASE_URL。客户端单独安装 @klozon-ai/storefront，将 baseUrl 指向交易服务。只允许受信任的 HTTPS 地址或本地 HTTP 回环。
5. 使用站点模板声明的 auth、commerce 等能力，明确授权后开启。服务使用 /api/v1/auth/*、/api/v1/carts、/api/v1/carts/items、/api/v1/orders 和 /api/v1/payments 等路径。核心不代理这些路径。外网只按实际需要暴露服务，保护回调原始请求和签名头。
6. 执行角色分开授予 order:read、order:write、payment:read、payment:refund、payment:reconcile。核心默认 operator、auditor 不含这些权限。保持订单事务与事件出站记录同库、同事务。外部支付结果必须依赖受信任渠道回执。

## 数据切换

这是破坏性切换。含旧版 0004_commerce 迁移记录的库会被拒绝初始化。没有旧表回退、自动改名或自动删表。保留旧库整库备份和旧服务，先在独立目标逐表迁移与核对业务记录、用户凭证格式、余额、对账状态、回调和未结订单。旧版备份不能直接作为新版交易库使用。切流前停止旧写入并完成最终对账。新版跨库恢复先应用核心迁移和 klz-shop migrate，再通过受控的 deploy plan 和 restore 验证数据。备份含敏感服务数据，按私有数据管理。

## 隔离验收

可执行 python3 scripts/recovery.py --sdk。需要 Docker、并列的模板仓库、已构建的 storefront SDK。脚本仅使用临时数据库、虚构账号和 mock。生产模式拒绝 mock。测试回调密钥 SHOP_PAYMENT_WEBHOOK_SECRET 仅用于隔离的模拟支付。真实微信 API 行为在 Go 测试中使用本地替身，不能替代商户验收。

## 微信支付 Native 直连商户

使用 [微信支付官方 Go SDK](https://github.com/wechatpay-apiv3/wechatpay-go) 的公钥模式。向独立交易服务进程及执行对账的受信任命令行注入下列环境变量。严禁把密钥放入前端、仓库、发布包或聊天记录。

| 环境变量 | 用途 |
|---|---|
| SHOP_PAYMENT_PROVIDER | wechat。默认 disabled，mock 仅供非严格模式测试 |
| SHOP_SESSION_SECRET | 至少 32 字节的随机会话密钥，多实例一致 |
| SHOP_WECHAT_SITE | 本服务对应的站点名，每实例配置一个商户站点 |
| SHOP_WECHAT_APP_ID、SHOP_WECHAT_MCH_ID | 已绑定的应用 ID 和商户号 |
| SHOP_WECHAT_SERIAL、SHOP_WECHAT_PRIVATE_KEY_FILE | 商户证书序列号与私钥 PEM 文件路径 |
| SHOP_WECHAT_PUBLIC_KEY_ID、SHOP_WECHAT_PUBLIC_KEY_FILE | 微信支付公钥 ID 与公钥 PEM 文件路径 |
| SHOP_WECHAT_API_V3_KEY | API v3 密钥 |
| SHOP_WECHAT_NOTIFY_URL | 无查询参数的公网 HTTPS 地址，转发至 POST /api/v1/payments/webhook，保留原始请求体和微信签名头 |

先配置商户，再用 `klz site enable-capability --site shop --feature auth,commerce,wechatPay` 切换电商模板。商品须已发布，使用人民币正数价格，精确到分。用 klz-shop inventory 设置真实可售量。商品展示字段 stock 不会覆盖业务库存。仅登录会员可以下单，商品规格与收货信息随订单保存，计价与库存粒度为商品 slug。

```sh
klz-shop inventory --slug widget --set 20 --dry-run
klz-shop list --limit 20 --offset 0
klz-shop get --id <id>
klz-shop payments --id <id>
klz-shop ship --id <id> --carrier SF --tracking <number> --dry-run
klz-shop complete --id <id> --dry-run
klz-shop cancel --id <id> --dry-run
klz-shop refund --id <id> --dry-run
klz-shop reconcile --id <id> --dry-run
```

写操作先展示试算，确认后将 --dry-run 换成 --confirm <digest>，摘要来自 data.digest。试算不联系支付渠道。订单查询要求 order:read，支付查询要求 payment:read。库存和履约要求 order:write。退款和对账分别要求 payment:refund 和 payment:reconcile，按需单独授权。对账可能更新状态，审计员只能执行只读查询。

- 微信 Native 下单返回二维码。以签名通知或已验签的主动查询为准，不能把支付意图当作到账。收到重复成功通知只结算一次。
- 未支付订单占用库存，运营人员需主动处理超时订单。有微信支付会话时先查单和关单，确认关闭后才释放库存。closing 状态可用 cancel 重试或 reconcile 核验。
- 已支付订单可发货和确认送达，或发货前全额退款。退款请求使用固定退款单号。refunding 状态下用 reconcile 查询，收到 SUCCESS 后才回补库存。网络中断先查单，再决定是否重试同一单号。异常状态由商户核查。未实现部分退款和售后退货。
- 已有旧订单不会自动生成收货资料或库存预留。迁移前的交易要单独对账。生产上线还需用实际商户配置验收扫码支付、通知、关单和退款。

## 服务发现

将 storefront.json 原样复制到站点 services/storefront.json。在诊断进程中注入 KLZ_SERVICE_STOREFRONT_URL 指向可信服务源站。运行 `klz doctor --intent services --format json` 验证当前站点、迁移及清单摘要。健康回执不证明支付渠道已经验收。生产使用独立商户账户和回调对账。
