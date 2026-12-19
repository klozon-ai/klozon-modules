# SEO 元数据抽查

运行 `klz run seo-audit.audit -p maxTitle=60 -p maxDescription=160`。只读已发布页面，最多 100 条。优先 seoTitle 和 seoDescription，回退 title 和 summary。按字符计数，样本内忽略大小写比较重复值。阈值是编辑偏好。请核对模板真实回退逻辑和语言，结果不能代表渲染后的全站或搜索排名。
