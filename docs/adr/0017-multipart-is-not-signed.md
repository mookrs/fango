# multipart 正文不参与签名

饭否签名说明写明：`Content-Type` 不是 `application/x-www-form-urlencoded` 的 POST，参数都不参加签名，包括 `multipart/form-data`。照片和头像因此整段不进签名。表单 POST 的字段要进签名。

## Considered Options

- 只把文件字节排除，其余 multipart 字段仍参与签名。服务端按上面的规则计算时，两边的 base string 对不上。
