# repost_status 解码成 *Status

`statuses/show` 的字段表写 `repost_status` 是对象。同页示例里的「转发的消息详情」是占位文字。SDK 把它解码成 `*Status`。响应若是 JSON 字符串，这次请求返回解码错误。

## Considered Options

- 解码成字符串，以迁就那句占位文字。真正的转发详情会被丢掉。
