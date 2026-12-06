# 用户列表都在 Users

`/statuses/followers`、`/statuses/friends`、`/users/followers`、`/users/friends`、`/followers/ids`、`/friends/ids` 返回的是用户或用户 id。方法放在 `Users`：`Followers`、`Followings`、`RecentFollowers`、`RecentFollowings`、`FollowerIDs`、`FollowingIDs`。`Statuses` 只返回消息。

## Considered Options

- 方法跟着 URL 前缀走。关注者列表会落在 `Statuses` 上，而它返回的是用户。
