# Status.Text 保持接口原文

`Status.Text` 是饭否返回的字符串，解码时不拆实体。调用方把 `Format` 设为 `"html"` 后，自己把正文交给 `Entities`。`Kind` 只看转发记录、回复字段和「转@」，不改正文。

## Considered Options

- 解码时把 HTML 正文拆进 `Status`。没请求 `format=html` 的纯文本会被误拆。
