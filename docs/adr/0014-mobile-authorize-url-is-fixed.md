# 手机授权页固定在 m.fanfou.com

换 token 和桌面 `AuthorizeURL` 用 OAuth 主机，默认 `https://fanfou.com`。`MobileAuthorizeURL` 固定拼 `https://m.fanfou.com/oauth/authorize`。更换 OAuth 主机不改手机授权页。

## Considered Options

- 手机授权页跟着 OAuth 主机走。自定义主机多半是 token 代理，手机浏览器仍应打开饭否的授权页。
