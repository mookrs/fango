# 两种转发信号保持两个函数

`IsRepost` 看饭否的转发记录。`IsOriginRepost` 看一条既不是回复、也不是 **Repost** 的 **Status**，正文里有没有「转@」。

## Considered Options

- 把「转@」并进 `IsRepost`。正文里随手写的转@会被当成饭否的转发记录。
