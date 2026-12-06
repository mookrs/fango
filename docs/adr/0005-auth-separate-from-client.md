# Auth 发 token，Client 不更换 token

`Auth` 持有 consumer key 和 secret，负责 request token、授权地址、access token 和 xauth。`Client` 用 access token 构造，之后这份 token 不变。一个 `Client` 对应一个登录用户。

consumer、request token、access token 都是 `Credentials`，里面是 `Key` 和 `Secret`。`NewAuth` 构造 `Auth`。`New` 直接构造 `Client`。`Auth.Client` 把 consumer 和 `Auth` 上的 HTTP client 抄进新的 `Client`。

## Considered Options

- 像 Node SDK 那样把换 token 和调 API 放在同一个对象上，换到的 token 写回这个对象。
