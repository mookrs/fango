# 签名里的 host 可以和请求 host 不同

请求默认发到 `https://api.fanfou.com`，签名也用这个地址。反向代理可以把请求指到别的 host，同时让签名仍使用 `api.fanfou.com`。OAuth 主机默认 `https://fanfou.com`，单独配置。没单独设置签名地址时，签名 host 等于请求 host。

## Considered Options

- 只留一个 base URL。代理场景下签名 host 会跟着变，饭否会拒绝这份签名。
- 提供一个改写整段 signature base string 的函数。调用方要自己拼对 OAuth 字符串。
