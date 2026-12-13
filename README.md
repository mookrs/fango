# fango

饭否 v1 API 的 Go 客户端。

运行时只依赖 Go 标准库，使用 OAuth 1.0a（HMAC-SHA1）签名，接口数据全部走 JSON。模块路径是 `github.com/mookrs/fango`，导入后的包名是 `fanfou`。

## 安装

需要 Go 1.26.1 或更高版本：

```bash
go get github.com/mookrs/fango
```

## 快速开始

如果你已经拿到用户的 access token，可以直接构造 `Client` 调用接口：

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/mookrs/fango"
)

func main() {
	client := fanfou.New(
		fanfou.Credentials{Key: consumerKey, Secret: consumerSecret},
		fanfou.Credentials{Key: accessToken, Secret: accessSecret},
	)

	ctx := context.Background()

	// 读取首页时间线
	statuses, err := client.Statuses.HomeTimeline(ctx, fanfou.TimelineParams{
		Count: 20,
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, s := range statuses {
		fmt.Printf("%s: %s\n", s.User.Name, s.Text)
	}

	// 发送一条新消息
	posted, err := client.Statuses.Update(ctx, "你好，饭否", fanfou.UpdateParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("posted:", posted.ID)
}
```

一个 `Client` 固定绑定一组 access token，创建后不会再变动。如果需要同时服务多个账号，为每个账号各自创建一个 `Client` 即可。

## 认证（获取 Access Token）

换取 token 的流程独立放在 `Auth` 里，和具体调 API 的 `Client` 分开。拿到 access token 后，可以直接用 `auth.Client(access)` 生成对应的 `Client`，它会自动沿用 `Auth` 的 consumer 凭证和 HTTP 客户端配置。

### OAuth 1.0a 浏览器授权

```go
auth := fanfou.NewAuth(fanfou.Credentials{
	Key:    consumerKey,
	Secret: consumerSecret,
})

// 1. 获取未授权的 request token
reqToken, err := auth.RequestToken(ctx)
if err != nil {
	log.Fatal(err)
}

// 2. 引导用户在浏览器打开授权页
// 桌面端或 CLI 传 "oob"，授权后由用户输入页面上的 PIN；Web 应用传回调地址
authURL := auth.AuthorizeURL(reqToken, "oob")
// 移动端页面请用 auth.MobileAuthorizeURL(reqToken, callback)
fmt.Println("请在浏览器打开并授权：", authURL)

// 3. 用 PIN 或回调里的 oauth_verifier 换取 access token
accessToken, err := auth.AccessToken(ctx, reqToken, verifier)
if err != nil {
	log.Fatal(err)
}

client := auth.Client(accessToken)
```

### xAuth

如果你的应用开通了 xAuth 权限，可以用用户名和密码直接换取 access token：

```go
auth := fanfou.NewAuth(fanfou.Credentials{
	Key:    consumerKey,
	Secret: consumerSecret,
})

accessToken, err := auth.XAuth(ctx, username, password)
if err != nil {
	log.Fatal(err)
}

client := auth.Client(accessToken)
```

## 常用用法

### 参数约定

- 接口里**唯一的必填参数**（如消息正文、目标 ID、搜索词）直接作为方法实参传入。
- **可选参数**和「多选一必填」的参数放在值结构体里（如 `TimelineParams`、`UpdateParams`、`FriendshipParams`）。结构体里的零值字段不会随请求发出，留给饭否按默认值处理。
- 返回的时间字段（如 `Status.CreatedAt`、`User.CreatedAt`）已解码为内嵌 `time.Time` 的 `fanfou.Time`，可以直接调用标准库的时间方法。

### 回复、转发与上传图片

```go
// 回复或转发消息
_, err := client.Statuses.Update(ctx, "转@某人 确实如此", fanfou.UpdateParams{
	RepostStatusID: targetStatusID,
})

// 带图发消息（multipart 上传，文件流不参与 OAuth 签名）
f, err := os.Open("cat.jpg")
if err != nil {
	log.Fatal(err)
}
defer f.Close()

status, err := client.Photos.Upload(ctx, f, "cat.jpg", fanfou.UploadParams{
	Status: "今天拍的猫",
})
```

### 解析消息正文与来源

`Status.Text` 始终保留接口返回的原始字符串。如果需要拆出正文里的 `@` 提及、`#话题#` 和链接，请求时把 `Format` 设为 `fanfou.FormatHTML`，再把 `Status.Text` 交给 `fanfou.Entities` 处理：

```go
statuses, err := client.Statuses.HomeTimeline(ctx, fanfou.TimelineParams{
	Count:  20,
	Format: fanfou.FormatHTML,
})
if err != nil {
	log.Fatal(err)
}

for _, s := range statuses {
	entities := fanfou.Entities(s.Text)
	for _, e := range entities {
		switch v := e.(type) {
		case fanfou.TextEntity:
			fmt.Print(v.Text)
		case fanfou.MentionEntity:
			fmt.Printf("[%s -> %s]", v.Text, v.ID)
		case fanfou.TopicEntity:
			fmt.Printf("[话题:%s]", v.Query)
		case fanfou.LinkEntity:
			fmt.Printf("[%s](%s)", v.Text, v.Link)
		}
	}
	fmt.Println()
}
```

同一组文本工具还包括：

- `fanfou.PlainText(entities)`：拼回纯文本并还原 HTML 转义字符。
- `fanfou.HasBold` / `fanfou.RemoveBoldTag` / `fanfou.BoldTexts`：处理搜索结果里饭否用 `<b>` 标出的高亮片段。
- `fanfou.Kind(status)`：按饭否字段判断消息类型（`KindReply`、`KindRepost`、`KindOrigin`），另有 `IsReply`、`IsRepost`、`IsOrigin` 和 `IsOriginRepost`（识别无转发记录但正文带「转@」的惯例转发）。
- `fanfou.SourceName(s.Source)` / `fanfou.SourceURL(s.Source)`：从来源字段的 `<a>` 标签里提取客户端名称和链接（纯文本则原样返回）。

### 错误处理

所有方法返回的错误都会包一层方法名（如 `Statuses.Show: ...`），判断具体错误类型请用 `errors.Is` / `errors.As`：

- `fanfou.ErrParams`：参数在发请求前就无法组成合法调用（比如必填参数为空，或 `Friendships.Show` 没指定双方用户）。字数限制、分页范围等交由饭否服务端校验。
- `*fanfou.BadRequestError`（400）、`*fanfou.AuthError`（401）、`*fanfou.ForbiddenError`（403）、`*fanfou.NotFoundError`（404）：对应 HTTP 状态码的接口错误，均内嵌 `*fanfou.APIError`（包含 `HTTP`、`Message`、`Request` 字段）。
- `*fanfou.APIError`：其他非 2xx 响应。

```go
_, err := client.Statuses.Show(ctx, statusID, fanfou.ShowParams{})
if err != nil {
	var notFound *fanfou.NotFoundError
	var authErr *fanfou.AuthError
	switch {
	case errors.Is(err, fanfou.ErrParams):
		// 调用参数不完整
	case errors.As(err, &notFound):
		// 消息不存在或已删除
	case errors.As(err, &authErr):
		// token 失效或签名未通过
	default:
		log.Fatal(err)
	}
}
```

### 反向代理与自定义 HTTP 客户端

饭否服务端按 `http://` 校验 OAuth 签名，因此本库默认请求走 `https://api.fanfou.com` / `https://fanfou.com`，默认签名基址则使用 `http://api.fanfou.com` / `http://fanfou.com`。通过反代访问时，只需用 `WithBaseURL` 指向反代地址即可保持默认签名；如需自定义签名基址，可用 `WithSignatureBaseURL` 覆盖（传空字符串则跟随请求地址）：

```go
client := fanfou.New(
	consumer,
	access,
	fanfou.WithBaseURL("https://proxy.example.com"),
	fanfou.WithSignatureBaseURL("http://api.fanfou.com"),
	fanfou.WithHTTPClient(&http.Client{Timeout: 15 * time.Second}),
)
```

`NewAuth` 同样支持 `WithOAuthBaseURL`、`WithOAuthSignatureBaseURL` 和 `WithAuthHTTPClient`（用于替换 token 换取域名、签名基址和桌面授权页域名；`MobileAuthorizeURL` 始终指向 `https://m.fanfou.com`）。

### 调用未封装的接口

如果某个冷门接口没有现成方法，可以直接用 `Client.Get` 或 `Client.Post`，路径不需要带 `.json` 后缀，会自动完成 OAuth 签名和 JSON 解码：

```go
var ok string
err := client.Get(ctx, "/help/test", nil, &ok)
```

## API 覆盖范围

| 服务 | 方法 | 说明 |
| --- | --- | --- |
| `Statuses` | `HomeTimeline`, `PublicTimeline`, `UserTimeline`, `Replies`, `Mentions`, `ContextTimeline`, `Show`, `Update`, `Destroy` | 时间线、上下文对话、发消息与删消息 |
| `Users` | `Show`, `Tagged`, `TagList`, `Followers`, `Followings`, `RecentFollowers`, `RecentFollowings`, `FollowerIDs`, `FollowingIDs`, `Recommendation`, `CancelRecommendation` | 用户资料、标签、关注与关注者列表、推荐用户 |
| `Friendships` | `Create`, `Destroy`, `Requests`, `Accept`, `Deny`, `Exists`, `Show` | 关注/取消关注、关注请求审批、关系查询 |
| `DirectMessages` | `Inbox`, `Sent`, `ConversationList`, `Conversation`, `Create`, `Destroy` | 收发件箱、私信会话、发送与删除私信 |
| `Favorites` | `List`, `Create`, `Destroy` | 收藏列表、收藏与取消收藏 |
| `Photos` | `UserTimeline`, `Upload` | 带图消息时间线、上传图片 |
| `Account` | `VerifyCredentials`, `UpdateProfile`, `UpdateProfileImage`, `RateLimitStatus`, `Notification`, `NotifyNumber`, `UpdateNotifyNumber` | 当前账号资料与头像、接口限额、未读提醒 |
| `Blocks` | `IDs`, `Blocking`, `Exists`, `Create`, `Destroy` | 黑名单查询、拉黑与解除 |
| `SavedSearches` | `List`, `Show`, `Create`, `Destroy` | 保存的搜索词管理 |
| `Search` | `PublicTimeline`, `UserTimeline`, `Users` | 全站消息、单用户消息和用户搜索 |
| `Trends` | `List` | 当前热门话题 |

> 注：饭否把部分用户列表挂在 `/statuses/followers`、`/statuses/friends` 等路径下，本库按返回对象统一归到 `Users` 服务中，并将单向关注列表命名为 `Followings` 而非 `Friends`。

## 相关文档

- [GLOSSARY.md](GLOSSARY.md)：本库对饭否各项概念的术语约定。
- [docs/adr](docs/adr)：接口设计与取舍记录（如参数零值策略、错误分类、签名规则等）。
