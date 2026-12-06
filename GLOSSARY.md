# Fanfou

这个 SDK 里饭否对象的说法。词用代码里的英文名。

## Language

**Status**:
饭否上的一条消息。
_Avoid_: tweet, post, weibo, 微博

**User**:
饭否上的一个账号。
_Avoid_: account, friend, 好友

**Following**:
一个 **User** 所关注的另一个 **User**。A 关注了 B，B 没有回关，B 依然是 A 的 Following。
_Avoid_: Friend, 好友

**Follower**:
关注某个 **User** 的 **User**。
_Avoid_: fan

**Repost**:
一条 **Status** 通过饭否的转发记录指向另一条 **Status**。正文里只有「转@」、没有这条记录的，不算 **Repost**。
_Avoid_: retweet

**Origin repost**:
没有转发记录、正文里含有「转@」的 **Status**。它是文本惯例上的转发，和 **Repost** 分开。

**Favorite**:
一个 **User** 收藏的一条 **Status**。
_Avoid_: like, star

**Direct message**:
两个 **User** 之间的私信。
_Avoid_: chat

**Block**:
一个 **User** 把另一个 **User** 放进黑名单。
_Avoid_: ban, mute

**Photo**:
附在 **Status** 上的图片。
_Avoid_: image

**Trend**:
饭否上的一个热门话题。
_Avoid_: hashtag, topic

**Saved search**:
一个 **User** 保存的搜索词。
_Avoid_: query, keyword

**Friendship**:
两个 **User** 之间的关注关系，从一方指向另一方。对方可以回关，也可以不回关。
_Avoid_: mutual friend, 好友关系

**Conversation**:
当前 **User** 和另一个 **User** 之间的一组 **Direct message**。包含最近一条、对方的 id、条数，以及有没有新私信。
_Avoid_: thread, chat

**Source**:
一条 **Status** 的来源。展示时可能是纯文本，也可能是一段带链接的 HTML。发消息时提交的 source 是应用的英文名，用的是同一个字段。
_Avoid_: client, app

**Mention**:
一条 **Status** 正文里的 @，指向一个 **User**。
_Avoid_: at

**Topic**:
一条 **Status** 正文里用 `#` 标出的话题。
_Avoid_: hashtag, tag

**User tag**:
标在 **User** 身上的标签。
_Avoid_: topic, trend, tag

**Entity**:
**Status** 正文拆开后的一段。是普通文本、**Mention**、**Topic** 或链接。
_Avoid_: token
