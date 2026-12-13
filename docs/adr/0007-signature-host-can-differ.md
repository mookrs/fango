# 签名里的 host 可以和请求 host 不同

请求默认发到 `https://api.fanfou.com`（OAuth 发到 `https://fanfou.com`）以保证传输加密，但饭否服务端在后端按 `http://` 校验 OAuth 签名，因此默认签名基址分别为 `http://api.fanfou.com` 和 `http://fanfou.com`。反向代理或自定义环境可以通过 `WithSignatureBaseURL` 和 `WithOAuthSignatureBaseURL` 单独指定签名基址；传空字符串时跟随请求地址。

## Considered Options

- 只留一个 base URL。代理场景下签名 host 会跟着变，饭否会拒绝这份签名。
- 提供一个改写整段 signature base string 的函数。调用方要自己拼对 OAuth 字符串。
