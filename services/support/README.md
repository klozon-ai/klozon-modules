# @klozon-ai/support 2.0

只包含浏览器 Web Component 的客服插件。聊天、检索、工作流和模型凭证统一由 Go 的 klz serve 处理。2.0 不再提供独立的 Node 服务或模型客户端。

## 安装

在插件目录执行 npm pack，在模板项目内执行 npm install /path/to/klozon-ai-support-2.0.0.tgz。将插件导入浏览器入口，SSR 框架只在客户端导入。

```js
import "@klozon-ai/support";
```

```html
<klozon-chat lang="zh" brand="Acme" logo="/logo.svg"
  greeting="你好，有什么可以帮你？"
  questions='["如何开始使用？","怎样联系团队？"]'></klozon-chat>
```

纯 HTML 项目可将 klozon-chat.js 复制到静态目录，用模块脚本加载。组件默认请求同源 POST /api/v1/support/chat，前端不需要模型地址和任何密钥。转发到 klz serve 时透传 Accept 和响应流。旧版 klz 没有这个接口，需要先更新后端。

## 配置

站点已启用 aiSupport 时，klz doctor 会提示缺失的对话配置。已有站点可执行 klz site enable-capability --feature aiSupport。运行时服务端从已发布 site_config 检查开关。模板根据其开关决定是否挂载组件。

- 在站点根目录的 .env.local 设置 KLZ_LLM_ENDPOINT、KLZ_LLM_MODEL 和托管服务需要的 KLZ_LLM_API_KEY。生产使用 klz serve -e prod 和 .env.prod.local。支持 OpenAI 兼容的流式 Chat Completions 完整地址及本机 Ollama /api/chat。
- KLZ_EMBEDDING_ENDPOINT、KLZ_EMBEDDING_MODEL、KLZ_EMBEDDING_API_KEY 用于可选混合检索。首次启用后对公开内容运行 klz ai reindex。未启用时仍可全文搜索。
- 默认检索 page。可在站点 support/config.json 声明检索范围及链接映射，例如 `{"brand":"Acme","types":["page","faq"],"links":{"page/home":"/"}}`。只列出站点已注册的类型。
- 仅在已配置配套工作流时启用 plans 和 contact 属性。可选属性 endpoint、description、questions 和 CSS 变量 --chat-accent 支持站点定制。

## 调用

```sh
curl -N http://127.0.0.1:8080/api/v1/support/chat \
  -H 'Content-Type: application/json' -H 'Accept: text/event-stream' \
  -d '{"message":"如何开始使用？","lang":"zh"}'
```

事件依次为 status、sources、delta、done。error 或断流表示请求未完成。非流式调用返回标准 klz JSON 信封。收起保留当前页对话，新对话清空记录。
