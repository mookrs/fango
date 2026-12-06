# created_at 解码为 time.Time

饭否返回的时间是 `Mon Jan 02 15:04:05 -0700 2006` 这种字符串。SDK 解码成 `time.Time`。某个值解析失败时，整次请求返回错误。

## Considered Options

- 保留原始字符串，调用方自己解析。
- 解析失败时填零值时间。时间线里会混进一年 1 月 1 日。
