# 错误按 wiki 的 HTTP 状态分类

非 2xx 里，400 是 `BadRequestError`，401 是 `AuthError`，403 是 `ForbiddenError`，404 是 `NotFoundError`，其余是 `APIError`。响应体用 `error` 和 `request`。这些错误用方法名包一层，`errors.As` 仍能认出具体类型。Wiki 没有 HTTP 420，SDK 不设 `RateLimitError`。限额看 `Account.RateLimitStatus`。

## Considered Options

- 照早期草稿设 420 `RateLimitError`，并解析 `error_code`。Wiki 的错误体没有这个字段。
