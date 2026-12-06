# 正文实体是四个结构

`Entities` 返回 `TextEntity`、`MentionEntity`、`TopicEntity`、`LinkEntity`。`#` 话题的类型叫 `TopicEntity`。用户标签仍叫 **User tag**。加粗片段是 `BoldText`。

## Considered Options

- 一个 struct 加 `Type` 字符串。链接上也能填正文，编译器区分不了。
