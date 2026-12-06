# Friendship 的四个字段解码成 bool

`friendships/show` 示例里 `following`、`followed_by`、`blocking`、`notifications_enabled` 是字符串 `"true"` 和 `"false"`。SDK 把它们解码成 `bool`。

## Considered Options

- 保持字符串，和响应原文一致。调用方每次和 `"true"` 比较。
