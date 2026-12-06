# ErrParams 只检查结构

`ErrParams` 只在请求无法组成时返回。例如 `Friendships.Show` 的双方都空着，或必填实参是空字符串。字数、`count` 范围和地点长度发给饭否，由服务器用 `BadRequestError` 拒绝。

## Considered Options

- 在 SDK 里按 wiki 检查 140 字和每页条数。这些上限变过，中文按字节还是按字符也和服务器容易不一致。
