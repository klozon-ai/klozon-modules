# Support 客服模块

浏览器只运行 Web Component。Go 引擎负责聊天、检索、工作流和模型凭证。

## 安装

在站点根目录运行 `klz version --format json`，确认 `features.moduleFrontend` 和 `features.support` 均为 1。通过可信目录分发时，先设置 KLZ_MODULE_REGISTRY 和独立验证过的 KLZ_MODULE_CATALOG_INTEGRITY。也可以在本地使用 --registry 指向 klozon-modules/dist。

```sh
klz module search support
klz add support --dry-run
klz add support
klz module check support
klz module test support
klz doctor
```

安装后重启 klz dev 或 klz serve，按站点能力决定是否挂载以下组件。资源来自本站 modules/support/public，模板无需复制文件或安装 npm 依赖。

```html
<script type="module" src="/api/v1/modules/support/assets/klozon-chat.js"></script>
<klozon-chat lang="zh" brand="Acme" logo="/logo.svg"
  greeting="你好，有什么可以帮你？"
  questions='["如何开始使用？","怎样联系团队？"]'></klozon-chat>
```

部署层需将 /api/v1/* 和 /media/* 原路径转发到 klz serve，保留 SSE 流。安装不会改模板、启用能力、授权或写入密钥。已安装的站点保留可编辑副本和 klozon.lock，不会被重复安装覆盖。

## 配置

站点已启用 aiSupport 时，klz doctor 会提示缺失的对话配置。已有站点可执行 klz site enable-capability --feature aiSupport。运行时服务端从已发布 site_config 检查开关。模板根据其开关决定是否挂载组件。

- 本地在 .env 设置 KLZ_LLM_ENDPOINT、KLZ_LLM_MODEL 和托管服务需要的 KLZ_LLM_API_KEY。生产使用 klz serve -e prod 和 .env.prod.local。支持 OpenAI 兼容的流式 Chat Completions 完整地址及本机 Ollama /api/chat。
- KLZ_EMBEDDING_ENDPOINT、KLZ_EMBEDDING_MODEL、KLZ_EMBEDDING_API_KEY 用于可选混合检索。首次启用后对公开内容运行 klz ai reindex。未启用时仍可全文搜索。
- 站点品牌来自已发布的 site_config.brandName。未配置可选的 klozon.yaml knowledge.sources 时使用 page 和已注册的 knowledge。配置来源后，由启用的来源确定范围，content 来源的 links 可按 slug 指定站内路径。
- 扩展业务需要 features.supportBindings = 1。由站点工作流声明 support.actions、mode 和 prepare，业务规则归站点模块。基础问答不需要工作流令牌。
- 仅在已配置配套工作流时启用 plans 和 contact 属性。可选属性 endpoint、description、questions 和 CSS 变量 --chat-accent 支持站点定制。

## 调用

```sh
curl -N http://127.0.0.1:8080/api/v1/support/chat \
  -H 'Content-Type: application/json' -H 'Accept: text/event-stream' \
  -d '{"message":"如何开始使用？","lang":"zh"}'
```

事件依次为 status、sources、delta、done。error 或断流表示请求未完成。非流式调用返回标准 klz JSON 信封。收起保留当前页对话，新对话清空记录。

## 外观定制

顶部默认跟随面板背景，用户消息使用中性灰。宿主页面可以在 `klozon-chat` 元素上设置以下 CSS 变量。只修改品牌色时，顶部与用户气泡保持中性。

| 变量 | 用途 |
| --- | --- |
| `--chat-accent`、`--chat-accent-dark` | 品牌色和深色模式的交互强调色 |
| `--chat-header-bg`、`--chat-header-color` | 顶栏背景与文字颜色 |
| `--chat-user-bg`、`--chat-user-color` | 用户消息背景与文字颜色 |

可用 `theme="dark"` 显式选择深色模式。Klozon 官网沿用外层的 `data-theme="dark"`。
