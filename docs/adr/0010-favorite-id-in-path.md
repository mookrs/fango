# 收藏的 id 在路径里

`Favorites.List` 在有用户 id 时请求 `GET /favorites/{id}.json`，没有则请求 `GET /favorites.json`。`Create` 和 `Destroy` 请求 `/favorites/create/{id}.json` 和 `/favorites/destroy/{id}.json`。`POST /direct_messages/new` 的方法叫 `DirectMessages.Create`，`user` 和 `text` 都是实参。

## Considered Options

- 收藏 id 跟其他接口一样放在 query 或表单里。Wiki 和 Node SDK 都把它放在路径里。
- 私信方法叫 `New`，和路径上的 `new` 相同。在 Go 里这读起来像构造函数。
