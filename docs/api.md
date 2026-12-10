# Postatron REST API v1

Base URL: `https://api.postatron.com`
Every endpoint is JSON over HTTPS and needs an API key.
The MCP server (remote at `https://api.postatron.com/mcp`, or local as `postatron-mcp`) and the CLI mirror these endpoints one to one.

| Method | Path | What it does | Scope |
| --- | --- | --- | --- |
| `POST` | `/v1/posts` | Create a post; `scheduled_at` schedules it, `queue` puts it in a queue's next free slot | `posts:write` |
| `GET` | `/v1/posts` | List posts, filter by status, platform, profile and date | `posts:read` |
| `GET` | `/v1/posts/{id}` | One post with per-platform delivery status | `posts:read` |
| `PATCH` | `/v1/posts/{id}` | Change a draft or scheduled post, publish it now, or move it into a queue | `posts:write` |
| `DELETE` | `/v1/posts/{id}` | Delete a post; a published one is only removed from Postatron | `posts:write` |
| `POST` | `/v1/posts/bulk-delete` | Delete up to 100 posts at once | `posts:write` |
| `POST` | `/v1/posts/{id}/retry` | Send a failed post again to the accounts it failed on | `posts:write` |
| `GET` | `/v1/events` | The event log: post outcomes, account changes and API calls | `posts:read` |
| `GET` | `/v1/accounts` | Connected social accounts and their profiles | `accounts:read` |
| `POST` | `/v1/accounts/connect` | A link the person opens to connect an account, or sign one in again | `accounts:read` |
| `DELETE` | `/v1/accounts/{id}` | Disconnect an account | `posts:write` |
| `PUT` | `/v1/accounts/{id}/profile` | Move an account to another profile | `posts:write` |
| `GET` | `/v1/accounts/{id}/pinterest/boards` | A Pinterest account's boards, read from Pinterest | `accounts:read` |
| `POST` | `/v1/accounts/{id}/pinterest/boards` | Create a public board on a Pinterest account | `posts:write` |
| `PUT` | `/v1/accounts/{id}/pinterest/default-board` | Choose a Pinterest account's default board | `posts:write` |
| `GET` | `/v1/accounts/{id}/tiktok/creator-info` | What TikTok lets this creator post right now | `accounts:read` |
| `GET` | `/v1/profiles` | Profiles and the accounts in each | `accounts:read` |
| `POST` | `/v1/profiles` | Create a profile, such as one per customer | `posts:write` |
| `PATCH` | `/v1/profiles/{id}` | Rename a profile | `posts:write` |
| `DELETE` | `/v1/profiles/{id}` | Delete a profile with no accounts in it | `posts:write` |
| `POST` | `/v1/connect/sessions` | A hosted connect link for someone without a Postatron login | `posts:write` and `accounts:read` |
| `GET` | `/v1/connect/sessions/{id}` | Whether an account was connected through that link | `accounts:read` |
| `GET` | `/v1/queues` | Posting queues and the next free slot in each | `posts:read` |
| `POST` | `/v1/queues` | Create a queue | `posts:write` |
| `PATCH` | `/v1/queues/{id}` | Change, pause or resume a queue | `posts:write` |
| `DELETE` | `/v1/queues/{id}` | Delete a queue | `posts:write` |
| `GET` | `/v1/automations` | Comment-to-DM automations and how each is doing | `posts:read` |
| `POST` | `/v1/automations` | Create a comment-to-DM automation | `posts:write` |
| `PATCH` | `/v1/automations/{id}` | Change an automation, or switch it off or on | `posts:write` |
| `DELETE` | `/v1/automations/{id}` | Delete an automation | `posts:write` |
| `GET` | `/v1/inbox/posts` | Recent posts with their comment counts, read live | `posts:read` |
| `GET` | `/v1/inbox/comments` | One post's comments and replies | `posts:read` |
| `POST` | `/v1/inbox/comments` | Reply to a comment, or comment on a post, as the account | `posts:write` |
| `GET` | `/v1/inbox/conversations` | Direct-message conversations, newest first | `posts:read` |
| `GET` | `/v1/inbox/messages` | One conversation's messages | `posts:read` |
| `POST` | `/v1/inbox/messages` | Reply in a direct-message conversation | `posts:write` |
| `GET` | `/v1/usage` | Posts per platform, and the X caps used and remaining | `usage:read` |
| `GET` | `/v1/analytics` | Engagement, reach, followers and best posts | `posts:read` |
| `POST` | `/v1/media/uploads` | A link a person uses to attach a file from their device | `posts:write` |
| `GET` | `/v1/media/uploads/{id}` | Whether that file has arrived | `posts:read` |
| `GET` | `/v1/webhooks` | The account's webhooks and how each last delivery went | `posts:read` |
| `POST` | `/v1/webhooks` | Add a webhook; the answer carries its signing secret, once | `posts:write` and `posts:read` |
| `PATCH` | `/v1/webhooks/{id}` | Change a webhook's URL or events, or switch it off or on | `posts:write` |
| `DELETE` | `/v1/webhooks/{id}` | Delete a webhook | `posts:write` |
| `POST` | `/v1/webhooks/{id}/test` | Send a signed `webhook.test` event now | `posts:write` |
| `POST` | `/v1/webhooks/{id}/rotate-secret` | A new signing secret; the old one signs beside it for a day | `posts:write` |

## OpenAPI

The API is also described in OpenAPI 3.1, at `https://api.postatron.com/v1/openapi.json`.
That address needs no key and no plan.
The description covers every route above, with its parameters, bodies and errors, the rate limit and idempotency headers, and every webhook event with its headers.
Each operation's security requirement names the scope it needs, and `x-postatron-rate-limit` names its rate limit class.
Point a code generator or an agent at it for a typed client, or read it from this module as `apiv1.OpenAPI` (`apiv1/openapi.json`).

## Authentication

Create a key in the dashboard under **API & MCP** (`/dashboard/api`).
Keys look like `ptn_` followed by 40 characters and are shown once.
Only a SHA-256 hash is stored, so a lost key has to be revoked and replaced.

Send the key as a bearer token:

```bash
curl https://api.postatron.com/v1/usage \
  -H "Authorization: Bearer ptn_..."
```

`X-API-Key: ptn_...` is accepted as well.

Each key carries scopes chosen at creation time: `posts:read`, `posts:write`, `accounts:read`, `usage:read`.
A key without the scope an endpoint needs gets `403 insufficient_scope`.
Revoking a key takes effect immediately.
A user can hold up to 10 active keys.

API access is included on every paid plan.
Keys keep working through a cancellation-pending period and stop when the subscription ends.
Without a plan every endpoint answers `403 subscription_required`, reads included, so nothing is posted, scheduled, sent or uploaded; the error's `details.plans_url` is where to choose one.
The same goes for the MCP server and the CLI, which use this API.

The remote MCP endpoint also accepts OAuth access tokens (`pto_...`), which MCP clients obtain themselves through the authorisation code flow with PKCE.

### Team workspaces

A key or MCP connection made by a team member can work in the team owner's account instead of the member's own.
Create the key while the dashboard is in that workspace, or choose the workspace on the sign-in page when connecting an agent.
It then sees only the profiles the member was granted, uses the owner's plan and quota, and what it changes appears in the team's activity under the member's name.
Membership is checked on every request: once the member leaves or is removed, or the owner's plan no longer includes teams, the key gets `403 workspace_forbidden`.

## Profiles

A profile groups connected accounts, usually one per brand or client.
Every user has a Default profile, and paid plans can add more (Starter 2, Growth 5, Scale 20).
A profile holds at most one account per platform, so a second Instagram account lives in a second profile.
Create, rename and delete them in the dashboard or with the endpoints below; an app whose customers connect their own accounts makes one per customer (see [Connect your customers' accounts](#connect-your-customers-accounts)).

Wherever the API takes a `profile`, it accepts either the profile's `id` or its name, ignoring case.
An unknown profile is a `422 validation_error` whose `details.profiles` lists the ones that exist.

## Quota and metering

Posts are not capped on any plan.
They are counted in **destination-posts**, one post delivered to one account, so a post sent to X, LinkedIn and Bluesky is three destination-posts.
`destination_posts` reports them with a `null` limit, and deliveries whose text contains a link are counted as well (`link_posts`).

X is the one platform with a monthly cap, because X bills Postatron for every post and every other platform is free to post to.
`x_posts` counts posts to X per calendar month (UTC): 300 on Starter, 1,000 on Growth and 2,500 on Scale.
X posts with a link (`x_link_posts`) have a smaller cap inside that, because X charges far more for them: 30 on Starter, 80 on Growth, 200 on Scale.
Each tweet of an X thread counts as its own X post, and as an X link post if it has a link.
Links are detected in the post text: `http(s)://` URLs, `www.` hosts and bare domains with a common TLD.

At the X post cap, a post that goes to X is refused (`402 quota_exceeded`, `details.resource` = `x_posts`), and posts to every other platform carry on.
At the X link cap, only X posts with a link are refused (`details.resource` = `x_link_posts`); plain X posts and every other platform carry on.
A refused request publishes nothing, so take the X accounts off a post, or the link off its X text, to send the rest.

Posts are counted when they are created, whether they publish immediately or later.
Cancelling a scheduled post does not refund it, and retrying a failed one (`POST /v1/posts/{id}/retry`) does not count it again.
The dashboard and the API share the same counters, and `GET /v1/usage` reports them.

Every plan has a fixed price, so the X caps are hard stops on monthly and yearly plans alike; nothing is ever billed on top:

```json
{
  "error": {
    "code": "quota_exceeded",
    "message": "You have reached your monthly X post limit of 300. Posts to every other platform still go out, so take X off this post to send it now. The limit resets on 1 October, or upgrade for more.",
    "details": {
      "resource": "x_posts",
      "used": 300,
      "limit": 300,
      "requested": 2,
      "resets_at": "2026-10-01T00:00:00Z"
    }
  }
}
```

Unlimited is meant for people and agents posting their own content.
Automated spam, or using Postatron to break a platform's rules, can get an account suspended (see the [terms](https://postatron.com/terms)).

## Rate limits

Limits are per API key (per user and client for OAuth), counted in fixed one-minute windows.

| Class | Requests per minute |
| --- | --- |
| Writes (`POST`, `PUT`, `PATCH`, `DELETE`) | 30 |
| Reads (`GET`) | 60 |
| Upload sessions (`POST /v1/media/uploads`) | 120 |

Every response carries `X-RateLimit-Limit`, `X-RateLimit-Remaining` and `X-RateLimit-Reset` (unix seconds).
Over the limit you get `429 rate_limited` with a `Retry-After` header in seconds:

```http
HTTP/1.1 429 Too Many Requests
Retry-After: 17
X-RateLimit-Limit: 30
X-RateLimit-Remaining: 0
X-RateLimit-Reset: 1757070000
```

`GET /v1/usage` always reports the limits in force for your key, so read them from there rather than hardcoding these values.

## Errors

Non-2xx responses share one envelope:

```json
{ "error": { "code": "validation_error", "message": "content is required", "details": {} } }
```

| HTTP | `code` | When |
| --- | --- | --- |
| 400 | `validation_error` | A `media_urls` entry could not be fetched, is not public, is too large or is not an image or video |
| 401 | `unauthorized` | Missing, malformed, unknown or revoked key |
| 402 | `quota_exceeded` | A plan cap reached: X posts or X posts with a link this month (`details.resource` `x_posts` or `x_link_posts`), connected accounts, profiles, queues or automations |
| 403 | `insufficient_scope` | Key lacks the scope |
| 403 | `subscription_required` | No active plan; `details.plans_url` is where to choose one |
| 403 | `plan_upgrade_required` | The plan does not include it, such as webhooks on Starter; `details.plans` names the plans that do and `details.plans_url` is where to change |
| 403 | `workspace_forbidden` | A team workspace key whose holder is no longer on the team, or one asking for something only the owner may do, such as managing webhooks |
| 404 | `not_found` | Unknown endpoint, post, queue, upload or webhook |
| 409 | `conflict` | The post started publishing, a queue is paused or full, a retry found nothing that failed, or a profile already has an account on that platform |
| 409 | `idempotency_key_in_use` | A request with the same `Idempotency-Key` is still being handled; send it again in a moment |
| 422 | `idempotency_key_reused` | The `Idempotency-Key` was used in the last 24 hours for a different request |
| 422 | `reconnect_required` | An account the post would go to cannot post until it is connected again; `details.account_ids` names them, and `POST /v1/accounts/connect` with `account_id` gives the link |
| 422 | `validation_error` | Bad input; `details` says which field |
| 429 | `rate_limited` | Per-key limit hit; honour `Retry-After` |
| 500 | `internal_error` | Something broke on our side |
| 502 | `platform_error` | The platform failed or refused while reading or answering comments and messages, listing boards or reading TikTok's posting options; `message` says more when the platform did. Try again in a moment |

## Idempotent requests

`POST /v1/posts` takes an `Idempotency-Key` header, so a request whose answer you never saw (a timeout, a dropped connection) can be sent again without making a second post.
The key is any string of 1 to 255 printable ASCII characters that you choose, unique to the post you mean to make; a UUID is a good choice.

```bash
curl https://api.postatron.com/v1/posts \
  -H "Authorization: Bearer ptn_..." \
  -H "Idempotency-Key: 3f6c1d2e-8a4b-4f0e-9c1d-7b2a5e6f8d90" \
  -H "Content-Type: application/json" \
  -d '{"content": "Launch day!", "platforms": ["x", "linkedin"]}'
```

- The first request with a key runs as usual, and if it succeeds its answer is kept for 24 hours.
- The same request with the same key in that time gets the same answer back, with the header `Idempotent-Replayed: true`, and makes no post and uses no quota.
  The body is compared as JSON, so the order of its fields and its spacing do not matter.
- The same key with a different request is refused with `422 idempotency_key_reused`.
- The same key while the first request is still running is refused with `409 idempotency_key_in_use` and `Retry-After`; send it again then.
  If that first request never finished, the key is free again two minutes after it started.
- A request that was refused (a validation error, a quota, a reconnect) is not kept, so the same key can be used again once it is put right.
- Keys are your own: a teammate using the same key in the same account does not collide with you.

Over MCP, `create_post` takes the same key as `idempotency_key`; the CLI takes it as `create-post --idempotency-key`.

## Endpoints

### POST /v1/posts

Creates a post, now or at `scheduled_at`.

```json
{
  "content": "Launch day! https://postatron.com",
  "platforms": ["x", "instagram"],
  "profile": "Acme",
  "media_urls": ["https://example.com/launch.jpg"],
  "scheduled_at": "2026-09-10T09:00:00Z"
}
```

Choosing accounts:

- `account_ids` (ids from `GET /v1/accounts`) or `platforms`, not both.
- `platforms` picks the account on each platform in `profile`.
  Without `profile` it uses the account on each platform across all profiles, which is only allowed while each platform has one account.
  Once a platform has accounts in two profiles, the request is refused with `422` and `details.profiles` lists the candidates, so a post never goes to every brand by accident.
- With `account_ids`, `profile` is optional; when given, every account must belong to it.

Content and media:

- `content` is required; per-platform limits apply (X 280 characters, or 25,000 for X Premium accounts; Bluesky 300; Threads 500; LinkedIn 3,000; Facebook 63,206; Instagram 2,200; TikTok 2,200 for a video's caption and 4,000 for a photo post's description; Pinterest 800, as the Pin's description).
  Each platform is judged on the text it receives, so `x.content`, `instagram.caption`, `tiktok.title` on a video, `tiktok.description` on photos and `pinterest.description` are measured in place of `content`.
  TikTok counts in UTF-16, so an emoji counts as two.
- `media_urls`: public `https` links to images or one video, fetched by the server.
  Addresses inside a private network are refused.
- `media_urls` takes at most 10 links; more files go through `media_ids`.
- `media_ids`: upload ids from `POST /v1/media/uploads`, for files on someone's own device, or from `POST /v1/slides`.
- Up to 35 images or one video across both, and a post cannot mix images and video.
- A post takes no more images than every one of its platforms does: TikTok 35, LinkedIn 20, Instagram and Facebook 10, Pinterest 5, X and Bluesky 4, Threads 1.
  A post over one platform's number is refused with `422` naming it.
- `platform_media`: media a platform gets in place of the post's, by platform (`x`, `instagram`, `facebook`, `linkedin`, `tiktok`, `youtube`, `threads`, `bluesky`, `pinterest`), each `{media_urls, media_ids}`.
  Use it to send differently shaped media in one post, such as portrait slides to TikTok and feed slides to Instagram, rather than making a post per platform.
  Each platform is judged on the media it receives, so the post's own `media_ids` can be left out when every platform has its own.
  A platform the post does not go to is refused with `422`, and the post's 10 `media_urls` include these.
  Reads return it as `platform_media`, each platform's media laid out like `media`.
- Instagram and TikTok need an image or a video; YouTube needs a video.
- Pinterest needs an image, two to five images for a carousel, or one video, and a board for every Pinterest account, named in `pinterest` or the account's default (see Pinterest boards below).
- An account that cannot post until it is connected again (`status: "reconnect_required"` in `GET /v1/accounts`) is refused with `422 reconnect_required`, as the dashboard refuses it, rather than accepted only to fail when the post goes out.
- `scheduled_at` is RFC 3339 and must be at least 5 minutes ahead; omit it to publish now.
- `queue` (a name or id from `GET /v1/queues`) schedules the post for that queue's next free slot instead; it cannot be combined with `scheduled_at`.
  Every account must be in the queue's profile, and without `profile`, `platforms` means that profile's accounts.
  A paused or full queue is refused with `409`; the response's `scheduled_at` is the slot it was given.

Platform options:

`x`, `instagram`, `tiktok`, `youtube` and `pinterest` hold what only that platform has, the same settings as the dashboard composer, checked by the same rules.
Each needs an account on its platform among the post's accounts.

```json
{
  "content": "1/ Tea or coffee?",
  "platforms": ["x", "instagram"],
  "media_urls": ["https://example.com/reel.mp4"],
  "x": {
    "content": "1/ Tea or coffee? Vote below",
    "thread": [{ "content": "2/ Results on Friday", "media_urls": ["https://example.com/chart.png"] }],
    "reply_settings": "following"
  },
  "instagram": { "post_type": "reel", "first_comment": "#tea #coffee", "trial_reel": "manual" }
}
```

| Platform | Field | Meaning |
| --- | --- | --- |
| X | `content` | Text for X only, in place of `content` |
| X | `thread` | Replies under the first tweet, each `{content, media_urls, media_ids}`; each tweet counts as an X post |
| X | `community` | A Community id or link to post into; not with a thread |
| X | `share_with_followers` | Also show a Community post to followers |
| X | `reply_settings` | `following`, `mentioned_users`, `subscribers` or `verified`; left out, everyone can reply |
| X | `long_post` | Over 280 characters, up to 25,000; X accepts it from Premium accounts only |
| X | `poll` | `{options, duration_minutes}`: 2 to 4 options of up to 25 characters, 5 minutes to 7 days (default a day); no media with a poll |
| Instagram | `post_type` | `auto` (default), `feed`, `story`, `reel` or `carousel` |
| Instagram | `caption` | Text for Instagram only |
| Instagram | `first_comment` | Posted as the first comment; not on stories |
| Instagram | `collaborators` | Up to 3 usernames invited to co-author |
| Instagram | `user_tags` | `{username, x, y, media_index}` tags on images, `x` and `y` from 0 to 1 |
| Instagram | `ai_generated` | Ask Instagram to show its AI label |
| Instagram | `trial_reel` | `manual` or `performance`: share a reel with non-followers first |
| Instagram | `image_shape` | `original` (default), `square` (1:1), `portrait` (4:5) or `landscape` (1.91:1): the shape a feed image or carousel goes out in, cropped from the centre. Original keeps an image's own shape between 4:5 and 1.91:1 and crops one outside to the nearer; a carousel takes its first image's shape |
| TikTok | `title` | A video's caption, up to 2,200 characters, in place of `content`; or a photo post's title, up to 90 |
| TikTok | `description` | A photo post's text, up to 4,000 characters, in place of `content` |
| TikTok | `draft` | Send it to the creator's TikTok inbox to finish in the app, instead of publishing |
| TikTok | `privacy` | `public_to_everyone`, `mutual_follow_friends`, `follower_of_creator` or `self_only` |
| TikTok | `disable_comment`, `disable_duet`, `disable_stitch` | Turn those off |
| TikTok | `commercial_content`, `your_brand`, `branded_content` | Commercial content disclosure |
| TikTok | `music_usage_confirmed` | The person accepts TikTok's declaration: "By posting, you agree to TikTok's Music Usage Confirmation", or with `branded_content` "...TikTok's Branded Content Policy and Music Usage Confirmation". Show it to them; never agree for them |
| TikTok | `auto_add_music` | Let TikTok add recommended music to a photo post |
| TikTok | `ai_generated` | Ask TikTok to label the post as AI-generated |
| YouTube | `title` | Up to 100 characters; left out, the first line of `content` |
| YouTube | `description` | Replaces `content` as the description, up to 5000 bytes |
| YouTube | `privacy` | `public` (default), `unlisted` or `private` |
| YouTube | `made_for_kids` | The uploader's declaration that the video is made for children; ask the person |
| YouTube | `tags` | Up to 500 characters in all, counting a comma between tags and quotes around a tag with a space |
| YouTube | `category_id` | A YouTube category id, default `22` (People & Blogs); see below |
| YouTube | `first_comment` | Not available yet: refused until Google verifies the permission it needs |
| YouTube | `thumbnail_url`, `thumbnail_id` | A JPEG or PNG link, or an upload id, for a custom thumbnail |
| Pinterest | `board` | The board to save the Pin to, by id or name, for every Pinterest account in the post; left out, each account's default board |
| Pinterest | `boards` | For a post to several Pinterest accounts: each account id (from `GET /v1/accounts`) to its board, by id or name; wins over `board` for the accounts it names |
| Pinterest | `title` | The Pin's title, up to 100 characters; left out, the first line of `content`, cut to 100 |
| Pinterest | `description` | Replaces `content` as the Pin's description, up to 800 characters |
| Pinterest | `link` | Where the Pin leads when someone taps it: a full `https` or `http` address, up to 2,048 characters |

A TikTok post is published directly once it has a `privacy`, and TikTok then asks for its settings as a set: `privacy`, `disable_comment`, `commercial_content` and `music_usage_confirmed` are required, plus `disable_duet` and `disable_stitch` for a video, and `your_brand` or `branded_content` when `commercial_content` is true.
With `draft: true`, or with `tiktok` left out, the post goes to the creator's TikTok inbox instead, and they finish it in the TikTok app, which asks for the rest itself.
A draft takes only `title` and `description` on photos; a video draft carries the video alone, so it takes neither, and the other settings are refused.
A delivery to the inbox has no `url`, since nothing is public until the creator posts it.

YouTube refuses `<` and `>` in a title or description, so they are refused here too, including in `content` when it is the description.
The categories a video can be given are `1` Film & Animation, `2` Autos & Vehicles, `10` Music, `15` Pets & Animals, `17` Sports, `19` Travel & Events, `20` Gaming, `22` People & Blogs, `23` Comedy, `24` Entertainment, `25` News & Politics, `26` Howto & Style, `27` Education, `28` Science & Technology and `29` Nonprofits & Activism.
YouTube first comments are switched off for now, so `youtube.first_comment` is refused; YouTube only lets verified channels set a custom thumbnail.
A thumbnail cannot fail the post: the video is up before it is tried, so a refusal shows as the delivery's `error` on a `published` delivery, with `warning: true`.
The same goes for an Instagram first comment.

Pinterest boards:

Every Pin is saved to one of the account's boards: `pinterest.board`, or `pinterest.boards` when the post goes to more than one Pinterest account.
Left out, the account's default board is used, if one was chosen for it on the dashboard's Accounts page; `GET /v1/accounts` shows its id as `default_board_id`.
A board can be given by its id or by its name, ignoring case, and is stored as its id.
An unknown board is refused with `422 validation_error`; the message names the account and lists its boards, and `details.boards` holds their names, so ask the person which one they mean.
A Pinterest account with no board named and no default is refused the same way, which is also how to see its boards.
Pinterest only works with business accounts, so a personal account has to be switched to a (free) business account in Pinterest before it can be connected.

```json
{
  "content": "Autumn soup in 20 minutes",
  "platforms": ["pinterest"],
  "media_urls": ["https://example.com/soup.jpg"],
  "pinterest": { "board": "Recipes", "title": "Autumn soup", "link": "https://example.com/soup" }
}
```

Response `201 Created`:

```json
{
  "id": "0AbCdEfGhIjKlMnOpQrS",
  "status": "scheduled",
  "content": "Launch day! https://postatron.com",
  "media_type": "image",
  "contains_link": true,
  "scheduled_at": "2026-09-10T09:00:00Z",
  "created_at": "2026-09-05T10:12:03Z",
  "deliveries": [
    { "account_id": "1234567890", "platform": "x", "username": "acmehq", "status": "pending" },
    { "account_id": "abc-def", "platform": "instagram", "username": "acme", "status": "pending" }
  ]
}
```

`status` is `pending` for immediate posts (the worker picks them up within seconds) or `scheduled`.

Every post, here and from the other endpoints, also carries:

- `media`: its images and videos in order, each `{type, url}` on Postatron's media CDN, with a video's `thumbnail_url` and an image's `alt_text` when it has them; left out for a text post.
  Each delivery also has the account's `avatar_url`, as it was when the post was saved.
- `source`: where it was made, `dashboard`, `api` or `mcp`.
- `created_by` and `updated_by`: `{id, name}` of the person who made it and of whoever last changed it; in a team they can differ.
- `queue`: `{id, name}` of the queue that chose its time, when one did (`name` is empty once the queue is deleted).
- `x`, `instagram`, `tiktok`, `youtube`, `pinterest`: the platform options it was saved with, when it has any (a YouTube thumbnail comes back as `thumbnail_url`; Pinterest boards come back as ids in `boards`, keyed by account id, a default board included, and as `board` too when there is one Pinterest account).
- `unpublished`: `{reason, due_at}` on a draft that came due and went back to the drafts instead of out.
  The only reason is `no_plan`: the account had no plan when the post was due.
  Nothing is lost; once there is a plan, schedule or publish it again with `PATCH /v1/posts/{id}`, which clears `unpublished`.
- `warnings`: on a post just created or rescheduled, sentences saying an account would publish more in 24 hours than its platform lets an app publish for it (Instagram 50, Threads 250, TikTok about 15, LinkedIn about 50), so the posts past it would fail.
  The post is saved anyway; spread the posts out, or leave them if the person knows better.

### Deliveries

Each post has a `deliveries` entry per account:

| Field | Meaning |
| --- | --- |
| `account_id`, `platform`, `username` | The account |
| `status` | `draft` or `scheduled` while the post is (an account is not attempted until the post goes out), then `pending`, `processing`, `published` or `failed` |
| `url` | The post on the platform, once published (none for a TikTok inbox draft) |
| `error` | Why it failed, in words for the person; on a `published` delivery, what did not go with it, such as an Instagram first comment or a YouTube thumbnail |
| `error_code` | On a `failed` delivery, what kind of failure, so an agent can act without reading `error` |
| `warning` | `true` on a `published` delivery that carries an `error`: the post is live, and the error is about something after it |

What to do about each `error_code`:

| `error_code` | Meaning | What to do |
| --- | --- | --- |
| `reconnect` | The account's access has gone | `POST /v1/accounts/connect` with its `account_id`, give the person the link, then retry |
| `rate_limited` | The platform asked Postatron to slow down, or a daily limit was reached | Retry later |
| `platform_unavailable` | The platform failed or timed out | Retry |
| `postatron` | Something went wrong on Postatron's side | Retry |
| `media_rejected` | The platform would not take the image or video | A retry sends the same file; make a new post with another |
| `validation` | The post breaks a platform rule, such as a duplicate or a caption too long | Make a new post with the change |
| `policy` | The platform's rules refused it, such as TikTok posting only to private accounts for an unaudited app, or there was no plan when a retry ran | `error` says what would change it |
| `unknown` | A refusal Postatron does not recognise | `error` has the platform's words |

### POST /v1/posts/{id}/retry

Sends a `failed` or `partial` post again, to the accounts it failed on only.
An account it already published to is never posted to twice.

```json
{ "account_ids": ["1784140000000"] }
```

The body is optional: without `account_ids`, every account that failed goes again.
The response is the post, now `processing`, with the retried deliveries `pending` (`202 Accepted`); poll `GET /v1/posts/{id}` for the outcome, which also appears in `GET /v1/events`.
A retry is not counted again, so it uses none of the X caps: the post was counted when it was made.

Refusals:

- `409 conflict` when the post is not `failed` or `partial`, nothing on it failed, or a named account published (`details.reason` is `not_retryable` or `not_failed`), or the post changed while the retry was being made (`details.reason` is `conflict`; reload it and try again).
- `422 validation_error` when a named account is not on the post.
- `422 reconnect_required` when an account to retry cannot post until it is connected again, or is no longer connected; `details.account_ids` names them.
  Nothing is sent while any of them would only fail again.

### GET /v1/posts

Query parameters, all optional:

| Parameter | Values |
| --- | --- |
| `status` | `draft`, `scheduled`, `pending`, `processing`, `published`, `failed`, `partial` |
| `platform` | `x`, `linkedin`, `bluesky`, `threads`, `facebook`, `instagram`, `tiktok`, `youtube`, `pinterest` |
| `profile` | A profile id or name: only posts to its accounts |
| `from`, `to` | RFC 3339; applies to `scheduled_at` for scheduled posts and `created_at` otherwise |
| `limit` | 1 to 100, default 25; more than 100 is treated as 100 |
| `cursor` | `next_cursor` from the previous page |

Posts come newest first.
Response:

```json
{ "data": [ { "id": "...", "status": "published", "deliveries": [ ... ] } ], "next_cursor": "eyJvIjoyNX0" }
```

### GET /v1/posts/{id}

Returns the post with a `deliveries` entry per account (see [Deliveries](#deliveries)).
Unknown ids return `404`.

### DELETE /v1/posts/{id}

Deletes a post from Postatron, by the same rule as the dashboard.

- A draft, or a scheduled post more than two minutes from its time, is removed and never goes out: `deleted: true`, and for a scheduled post `cancelled: true` and `status: "cancelled"`.
- A published, failed or partly published post is removed from Postatron only.
  **Nothing is ever deleted on a platform**: the post stays live there, and `message` names where.
- A post being published right now, or due within two minutes, is left alone with `deleted: false` and the reason.

```json
{ "id": "...", "status": "published", "deleted": true, "cancelled": false, "message": "Removed from Postatron only. It is still live on X and LinkedIn; delete it there if it should go." }
```

### POST /v1/posts/bulk-delete

Deletes up to 100 posts, each by the rule above, eight at a time.

```json
{ "ids": ["0AbCd...", "1EfGh..."] }
```

Every id comes back in exactly one list, in the order asked:

```json
{ "deleted": ["0AbCd..."], "failed": [{ "id": "1EfGh...", "error": "Not deleted: it is about to be published." }], "message": "1 of the deleted posts had been published. They were removed from Postatron only and are still live on the platforms." }
```

### PATCH /v1/posts/{id}

Changes a draft or a scheduled post, and schedules or publishes a draft.
Every field is optional; what is left out keeps its value.

```json
{
  "content": "We're live",
  "scheduled_at": "2026-10-08T09:00:00+01:00",
  "add_platforms": ["instagram"],
  "add_account_ids": ["1234567890"],
  "remove_account_ids": ["9876543210"],
  "profile": "Acme",
  "publish_now": false
}
```

`add_platforms` picks the account on each platform the way `platforms` does on create, narrowed by `profile`.
Accounts added are counted like a new post, so an X account added counts against the X post cap, and a new text with a link counts the X accounts already on it as X link posts; nothing is refunded when accounts are removed or the text changes.
The result is checked as a whole: Instagram, TikTok and Pinterest still need the post to have an image or a video, every Pinterest account needs a board (its default board, if it has one, when none is named), and at least one account must remain.
Unless the post stays a draft, an account that cannot post until it is connected again is refused with `422 reconnect_required`.
`x`, `instagram`, `tiktok`, `youtube` and `pinterest` replace that platform's options as a whole (see `POST /v1/posts`); `{}` clears them.
A Pinterest account added without `pinterest` goes to its default board; one without a default needs `pinterest` in the same request, which then names a board for every Pinterest account the post will have.
Only `draft` and `scheduled` posts change: once a post has started publishing the API returns `409 conflict`.
A draft stays a draft until `scheduled_at` schedules it or `publish_now` publishes it; it needs at least one account by then.
`publish_now: true` publishes straight away after the other changes, for a draft or a scheduled post, and cannot be combined with `scheduled_at`; the post comes back `processing`.
A draft was counted when it was saved, so scheduling or publishing it counts nothing more unless the same request adds accounts.
Returns the updated post.

`queue` moves a scheduled post into a queue's next free slot, as `queue` on `POST /v1/posts` places a new one:

```json
{ "queue": "Weekday mornings" }
```

The queue is named by its id or name, must be active and must belong to the post's profile.
Send it on its own: moving a post changes only when it goes out, so a `queue` with any other change is `422 validation_error`.

### POST /v1/accounts/connect

Returns a link that connects one of your social accounts.

```json
{ "platform": "x", "profile": "Acme" }
```

```json
{ "platform": "x", "connect_url": "https://postatron.com/dashboard/socials?connect=x&profile=...", "profile": "acme", "hint": "Open the link..." }
```

The link opens Postatron and starts that platform's sign-in; nothing is connected until the person finishes it there.
It only works for the person whose key asked for it: signed in as someone else, the page refuses it.
A team workspace key's link also opens the dashboard in that workspace.
A plan whose account allowance is used up gets `402 quota_exceeded` instead of a link, and a profile that already has an account on that platform gets `409 conflict`.
`platform` is one of `x` (or `twitter`), `instagram`, `facebook`, `linkedin`, `linkedin_page` (a LinkedIn company Page), `tiktok`, `youtube`, `threads` or `bluesky`, and `pinterest` once Postatron's Pinterest app is approved.
`linkedin_page` is accepted only while company Pages are switched on; the answer to an unsupported platform lists the ones that are.
A Pinterest account must be a Pinterest business account; a free one will do, and a personal account can be switched in Pinterest's settings.

To sign in again an account whose access has gone (`reconnect_required`, or a delivery with `error_code: "reconnect"`), pass its `account_id`; `platform` can then be left out.

```json
{ "account_id": "1784140000000" }
```

The link signs that account in again where it is, in its own profile, and does not count against the allowance.
Asking for a `platform` whose account in `profile` needs reconnecting does the same.

### GET /v1/accounts

```json
{
  "data": [
    {
      "id": "1234567890",
      "platform": "x",
      "username": "henry",
      "display_name": "Henry",
      "status": "connected",
      "profile_id": "default",
      "profile_name": "Default",
      "connected_at": "2026-08-30T18:02:11Z"
    }
  ]
}
```

`status` is `connected` or `reconnect_required`: no sign-in stored, one the platform has refused, or one expired with nothing to renew it.
A Pinterest account with a default board also has `default_board_id`, the board its Pins go to when a post names none.
`avatar_url` is the account's picture, when it has one.
A post to a `reconnect_required` account is refused; `POST /v1/accounts/connect` with its `account_id` gives the link that fixes it.

### DELETE /v1/accounts/{id}

Disconnects an account and deletes the sign-in Postatron stored for it.

```json
{ "id": "1784140000000", "disconnected": true, "message": "2 posts still scheduled to it will fail on that account when they come due." }
```

Nothing on the platform changes, and nothing already published is deleted.
Posts still scheduled to it fail on that account when they come due, and `message` says how many there are.
It cannot be undone: connecting the account again needs the person to sign in (`POST /v1/accounts/connect`).

### PUT /v1/accounts/{id}/profile

Moves a connected account into another profile, named by its id or name.

```json
{ "profile": "Acme" }
```

Answers with the account as `GET /v1/accounts` shows it, in its new profile.
A profile holds one account per platform, so one that already has an account on the same platform is `409 conflict`.

Disconnecting and moving accounts are the owner's to do: a team workspace key gets `403 workspace_forbidden`.

### GET /v1/accounts/{id}/pinterest/boards

A Pinterest account's boards, read from Pinterest each time and never stored, with the default board marked.

```json
{
  "data": [
    { "id": "1130051731540818000", "name": "Recipes", "privacy": "PUBLIC", "pin_count": 12, "default": true },
    { "id": "1130051731540818001", "name": "Travel", "privacy": "PUBLIC", "pin_count": 4, "default": false }
  ],
  "default_board_id": "1130051731540818000"
}
```

Pass a board's `id` or `name` as `pinterest.board` on `POST /v1/posts`.
Secret boards are not offered.
An account that must be connected again is `422 reconnect_required`, and Pinterest failing is `502 platform_error`.

### POST /v1/accounts/{id}/pinterest/boards

```json
{ "name": "Autumn recipes" }
```

Makes a public board, up to 50 characters, and answers `201` with it and the account's default board:

```json
{ "board": { "id": "1130051731540818002", "name": "Autumn recipes", "privacy": "PUBLIC", "pin_count": 0, "default": true }, "default_board_id": "1130051731540818002" }
```

A name the account already has answers with that board rather than making a second one, so asking twice is safe.
A new board becomes the account's default when it had none.
Postatron never changes or deletes a board.

### PUT /v1/accounts/{id}/pinterest/default-board

```json
{ "board": "Autumn recipes" }
```

Chooses the board a post to this account is saved to when it names none, by id or name, and answers with the account and its new `default_board_id`.
An unknown board is `422 validation_error` with `details.boards` listing the account's board names.

### GET /v1/accounts/{id}/tiktok/creator-info

Asks TikTok, at that moment, what this creator's account allows a direct post to do.

```json
{
  "account_id": "7300000000000000000",
  "nickname": "Acme",
  "username": "acme",
  "privacy_level_options": ["PUBLIC_TO_EVERYONE", "MUTUAL_FOLLOW_FRIENDS", "SELF_ONLY"],
  "comment_disabled": false,
  "duet_disabled": true,
  "stitch_disabled": true,
  "max_video_duration_sec": 600
}
```

TikTok's rules for apps want this read before each direct post, and the person shown the choices: the privacy levels on offer (send one, lower-cased, as `tiktok.privacy`), the interactions they have turned off, and the longest video they may post.
`POST /v1/posts` checks a post's `tiktok` settings against the same answer.
An account that must be connected again is `422 reconnect_required`, and TikTok failing or refusing, for example because the creator has posted too often today, is `502 platform_error`.

### GET /v1/profiles

```json
{
  "data": [
    { "id": "default", "name": "Default", "is_default": true, "accounts": [ { "id": "1234567890", "platform": "x", "username": "henry", "...": "..." } ] },
    { "id": "8f2c1a9e", "name": "Acme", "is_default": false, "accounts": [] }
  ]
}
```

Default comes first, then the rest oldest first.
`accounts` has the same shape as `GET /v1/accounts`.

### POST /v1/profiles

```json
{ "name": "Acme Ltd" }
```

Returns `201` with the profile as `GET /v1/profiles` shows it, with no accounts yet.
A name is up to 40 characters and unique in the account, ignoring case: one already in use is `409 conflict`, and an empty or longer one `422 validation_error`.
Each plan has a number of profiles, Default included; past it, the answer is `402 quota_exceeded` with `details.resource` = `profiles`.

### PATCH /v1/profiles/{id}

`{id}` is the profile's id or its name.

```json
{ "name": "Acme Studio" }
```

Renames the profile, Default included, and answers with it and its accounts.
Its accounts, posts and queues stay as they are.

### DELETE /v1/profiles/{id}

Deletes a profile with no accounts in it and answers `{ "id": "8f2c1a9e", "deleted": true }`.
While it has any, the answer is `409 conflict` with `details.account_ids`: disconnect them (`DELETE /v1/accounts/{id}`) or move them to another profile (`PUT /v1/accounts/{id}/profile`) first.
The Default profile cannot be deleted (`422 validation_error`).

Profiles are the account owner's to manage: a team workspace key can list them but gets `403 workspace_forbidden` for creating, renaming or deleting one.

### GET /v1/queues

A queue is a profile's weekly posting times, set up in the dashboard under Queues or with `POST /v1/queues`.
Pass a queue's `name` or `id` as `queue` to `POST /v1/posts` to give a post its next free slot.

```json
{
  "data": [
    {
      "id": "q7k2m9xw4a",
      "name": "Weekday mornings",
      "profile_id": "default",
      "profile_name": "Default",
      "timezone": "Europe/London",
      "slots": [{ "day": 1, "time": "09:00" }, { "day": 3, "time": "09:00" }],
      "active": true,
      "next_slot": "2026-10-12T08:00:00Z",
      "queued": 3
    }
  ]
}
```

`day` is 0 for Sunday to 6 for Saturday, and `time` is in the queue's `timezone`.
A slot already taken by another scheduled post for the same profile is skipped.
`next_slot` is left out when a post added now would not be placed, with `next_slot_error` saying why (the queue is paused, has no slots, or is full for the next year).
`scheduled` is when its waiting posts go out, the soonest first, at most 20 of them, and `accounts` the accounts of its profile (`id`, `platform`, `username`, `avatar_url`), which a post added to it can go to.

### POST /v1/queues

```json
{ "name": "Weekday mornings", "profile": "Acme", "timezone": "Europe/London", "slots": [{ "day": 1, "time": "09:00" }], "paused": false }
```

`name` and `timezone` (an IANA name) are required; `profile` defaults to Default.
Slots are sorted and duplicates dropped.
Returns `201` with the queue as `GET /v1/queues` shows it.
Each plan has a number of queues, paused ones included: Starter 1, Growth 5, Scale unlimited (up to 100, a safety ceiling).
Past it, creating one returns `402 quota_exceeded` with `details.resource` = `queues`.
After a move to a smaller plan the oldest queues keep working; the rest stop taking posts (`402 quota_exceeded` on `create_post` with `queue`, and `next_slot_error` saying why), while posts they already placed still go out.

### PATCH /v1/queues/{id}

`{id}` is the queue's id or its name.
Any of `name`, `profile`, `timezone`, `slots` (replaces every slot) and `active` (`false` pauses, `true` resumes); what is left out keeps its value.
Posts the queue has already placed keep their times, unless the body has `"move_posts": true` and changes `slots` or `timezone`.
Then its upcoming posts take the new slots, soonest first, in the order they were going out, through the same check as a new post, so none lands on a slot another post already has.
A post given a time of its own (one not on the queue's old slots), or due within five minutes, keeps its time.
The response is the queue as `GET /v1/queues` shows it, plus `rescheduled` (`{moved, kept}`), or `reschedule_error` saying why the posts did not move (no slots left, or no plan); the change to the queue is saved either way.

### DELETE /v1/queues/{id}

Deletes the queue; posts it already placed stay scheduled.

```json
{ "id": "q7k2m9xw4a", "deleted": true, "message": "Posts it had already placed stay scheduled at their times." }
```

### GET /v1/automations

A comment-to-DM automation watches an Instagram account or a Facebook Page: when someone comments one of its keywords on one of the account's posts, Postatron sends them its reply by private message, once per comment.

```json
{
  "data": [
    {
      "id": "fn_8k2m9xw4",
      "account_id": "1784140000000",
      "platform": "instagram",
      "keywords": ["PRICE", "link"],
      "exclude_words": ["scam"],
      "skip_profanity": true,
      "reply": "Here's the link: https://example.com/shop",
      "enabled": true,
      "matched": 42,
      "sent": 39,
      "created_at": "2026-11-10T09:00:00Z",
      "updated_at": "2026-11-10T09:00:00Z"
    }
  ],
  "limit": 10
}
```

`matched` counts comments that contained a keyword and `sent` the DMs that went out.
The gap is the platform refusing a send (a comment more than 7 days old, one already answered privately, DMs closed), and `last_error` is the latest refusal.
`limit` is how many automations the plan includes, switched-off ones counted.
Each automation carries its account's `username` and `avatar_url` while the account is still connected.

### POST /v1/automations

```json
{ "account_id": "1784140000000", "keywords": ["PRICE", "link"], "reply": "Here's the link: https://example.com/shop", "exclude_words": ["scam", "refund"], "paused": false }
```

Answers `201` with the automation.
It sends real messages to real people, so an agent should show the person the keywords and the exact reply before creating one.
Keywords (1 to 10, each up to 80 characters) are matched anywhere in a comment, ignoring case; the reply is up to 900 characters.
A comment that also contains one of `exclude_words` (up to 50, matched the same way) gets no DM, and neither does one with swearing or a slur while `skip_profanity` is on, which it is unless the request says `false`, as on the dashboard.
Swearing is matched by whole word, through the usual disguises (`f*ck`, `sh1t`), so "class" or "cocktail" is still answered, and mild words such as "damn" are not skipped.
It answers only comments made after it was created, within a few minutes (at once where the platform tells Postatron about new comments), and the platform refuses a private reply to a comment more than 7 days old.
Only Instagram accounts and Facebook Pages take automations, since theirs are the private replies that allow it.
Past the plan's number, the answer is `402 quota_exceeded` with `details.resource` `automations`.

### PATCH /v1/automations/{id}

```json
{ "reply": "New link: https://example.com/sale", "enabled": true }
```

Changes `keywords`, `reply`, `exclude_words`, `skip_profanity` or `enabled`; what is left out keeps its value, and `"exclude_words": []` removes every excluded word.
A changed reply goes to people who comment from then on.
A switched-off automation still counts towards the plan's number, so switching one on again never needs room.

### DELETE /v1/automations/{id}

Deletes the automation and answers `{ "id": "fn_8k2m9xw4", "deleted": true }`.
It stops answering comments at once; DMs it already sent stay sent.

### The inbox

The inbox reads comments and direct messages live from the platforms, and answers them as the account.
Comments are read on Instagram, Facebook, Threads and Bluesky, and direct messages on Instagram, Facebook Pages and Bluesky.
X is never read, because X bills every read.
Nothing read is stored.

### GET /v1/inbox/posts

Recent posts on the connected accounts with their comment counts: the way into a post's comments.

| Query | Meaning |
| --- | --- |
| `account_id` | Only this connected account |
| `platform` | Only accounts on this platform |
| `range` | `7d`, `30d` (default) or `90d`, ending now |

```json
{
  "data": [
    {
      "id": "17890000000000000",
      "account_id": "1784140000000",
      "platform": "instagram",
      "username": "acme.studio",
      "text": "New season, new shoes.",
      "url": "https://www.instagram.com/p/...",
      "published_at": "2026-12-01T09:00:00Z",
      "comments": 4,
      "likes": 87
    }
  ],
  "accounts": [
    { "account_id": "1784140000000", "platform": "instagram", "username": "acme.studio", "supported": true, "reconnect_required": false },
    { "account_id": "1234567890", "platform": "x", "username": "acmehq", "supported": false, "reason": "X is never read.", "reconnect_required": false }
  ]
}
```

`id` is the platform's id for the post, not a Postatron post id.
`thumbnail_url` is a still of the post on the platform's own image host, when the platform gives one, and `avatar_url` the account's picture; a platform's link can expire, so show it and never store it.
`accounts` says, for each account asked about, whether it could be read, and if not why: `reason` for a platform Postatron does not read, `error` for a read that failed, and `reconnect_required` for an account that must be connected again.
One account failing does not fail the request.

### GET /v1/inbox/comments

`account_id` and `post_id` (from `GET /v1/inbox/posts`) are required query parameters.

```json
{
  "data": [
    {
      "id": "17900000000000000",
      "author": { "id": "17841400000000001", "name": "Ana", "username": "ana" },
      "text": "How much?",
      "created_at": "2026-12-01T10:12:00Z",
      "likes": 1,
      "is_own": false,
      "replies": [
        { "id": "17900000000000001", "parent_id": "17900000000000000", "author": { "id": "1784140000000", "name": "Acme", "username": "acme.studio" }, "text": "It's £20", "created_at": "2026-12-01T10:30:00Z", "likes": 0, "is_own": true }
      ]
    }
  ]
}
```

`is_own` marks comments the account itself wrote.

### POST /v1/inbox/comments

```json
{ "account_id": "1784140000000", "post_id": "17890000000000000", "parent_id": "17900000000000000", "text": "It's £20, link in bio" }
```

Posts a public reply as the account, to the comment `parent_id` names, or without `parent_id` as a new comment on the post, and answers `201` with it.
It is published at once for everyone to see.
The text is up to the platform's own limit for a comment; the platform refusing it is `502 platform_error`.

### GET /v1/inbox/conversations

Direct-message conversations, newest first, narrowed by the optional `account_id` and `platform` query parameters.

```json
{
  "data": [
    {
      "id": "aWdfZAG06...",
      "account_id": "1784140000000",
      "platform": "instagram",
      "username": "acme.studio",
      "participant": { "id": "17841400000000001", "name": "Ana", "username": "ana" },
      "last_message": "Is it in stock?",
      "last_message_at": "2026-12-02T09:00:00Z",
      "unread": 1
    }
  ],
  "accounts": [ { "account_id": "1784140000000", "platform": "instagram", "username": "acme.studio", "supported": true, "reconnect_required": false } ]
}
```

`accounts` works as on `GET /v1/inbox/posts`.

### GET /v1/inbox/messages

`account_id` and `conversation_id` are required query parameters.

```json
{
  "data": [
    { "id": "m_1", "text": "Is it in stock?", "sent_at": "2026-12-02T09:00:00Z", "from_me": false },
    { "id": "m_2", "text": "Here's the link: https://example.com/shop", "sent_at": "2026-12-02T09:01:00Z", "from_me": true, "automated": true }
  ]
}
```

Oldest first.
`from_me` marks the account's own messages, `automated` the ones a Postatron automation sent, and `notice` a line the platform itself put in the thread.

### POST /v1/inbox/messages

```json
{ "account_id": "1784140000000", "conversation_id": "aWdfZAG06...", "recipient_id": "17841400000000001", "text": "Yes, it's in stock" }
```

Sends a direct message as the account in a conversation that already exists, and answers `201` with it.
`recipient_id` is the other person (`participant.id`), for platforms that need it named.
Instagram and Facebook allow a reply only within 24 hours of the person's last message, and refuse one after that with `502 platform_error`.

### GET /v1/usage

```json
{
  "period": { "start": "2026-09-01T00:00:00Z", "end": "2026-10-01T00:00:00Z" },
  "plan": { "code": "GROWTH", "name": "Growth", "interval": "month", "status": "ACTIVE", "connected_accounts": 6, "max_connected_accounts": 15 },
  "destination_posts": { "used": 412, "limit": null, "remaining": null },
  "x_posts": { "used": 128, "limit": 1500, "remaining": 1372 },
  "link_posts": { "used": 96 },
  "x_link_posts": { "used": 11, "limit": 80, "remaining": 69 },
  "by_platform": { "x": 128, "linkedin": 104, "bluesky": 71, "threads": 58, "facebook": 51 },
  "rate_limits": { "writes_per_minute": 30, "reads_per_minute": 60, "uploads_per_minute": 120, "writes_per_hour": 1800 }
}
```

`limit` is what the plan includes each month, and the hard stop: the counters reset on the 1st (UTC).
`limit` and `remaining` are `null` for a counter the plan does not cap, which `destination_posts` always is: posts are unlimited, and only `x_posts` and `x_link_posts` have caps.
`rate_limits.writes_per_hour` is kept for older clients; use `writes_per_minute`.

### GET /v1/analytics

The numbers behind the dashboard's Analytics page.

| Parameter | Values |
| --- | --- |
| `range` | `7d`, `30d` (default), `90d` or `365d` |
| `platform` | Only this platform |
| `account_id` | Only this connected account |
| `profile` | Only accounts in this profile (id or name) |
| `source` | `all` (default) or `postatron` for posts made with Postatron only |

```json
{
  "range": { "key": "30d", "start": "2026-09-06T00:00:00Z", "end": "2026-10-06T00:00:00Z" },
  "summary": { "engagement_rate_percent": 3.4, "engagement_rate_basis": "reach", "engagements": 1290, "reach": 37900, "followers": 4210, "posts_this_period": 24 },
  "per_platform": [ { "platform": "instagram", "posts": 10, "likes": 820, "comments": 64, "shares": 31, "views": 15200 } ],
  "top_posts": [ { "platform": "instagram", "url": "https://instagram.com/p/...", "likes": 210, "clicks": null, "engagement": 260, "posted_with_postatron": true, "...": "..." } ],
  "accounts": [ { "id": "abc", "platform": "instagram", "username": "acme", "followers": 3900, "supported": true, "status": "ok" } ],
  "generated_at": "2026-10-06T08:00:00Z",
  "last_sync_at": "2026-10-06T07:31:00Z",
  "next_sync_at": "2026-10-06T08:31:00Z",
  "notes": ["X is not included: X bills per read, so Postatron does not fetch X analytics."]
}
```

A metric a platform does not report is `null`, never a negative number.
`top_posts` holds at most ten posts.
Each has a `thumbnail_url` when its platform gives a still, on the platform's own image host, whose link can expire.
`trend` is the period in order, for a chart: a point a day up to 30 days, a week for 90 days and a month for a year, each with the `posts` published then and the `likes`, `comments`, `shares` and `views` they have earned since.
Each account in `accounts` has its `name` and `avatar_url` when it has them.
YouTube's numbers are in `per_platform` as YouTube reports them, but YouTube's API policies keep them out of engagement totals, engagement rates and `top_posts`.
X and Pinterest are not included; their accounts come back with `status: "unsupported"` and the reason.
Each account is read from its platform at most once an hour: `last_sync_at` is when the oldest numbers were read and `next_sync_at` when they will be read again, so asking sooner returns the same report.

### GET /v1/events

The account's event log, newest first: the dashboard's Logs page.
Each post's outcome on every account it went to, accounts connected, disconnected or needing a reconnect, and calls to the API or MCP that changed something or were refused.
Events are kept for 90 days.

| Parameter | Values |
| --- | --- |
| `range` | `24h`, `7d` (default), `30d` or `90d`, ending now |
| `status` | `ok`, `warning` or `error`; several separated by commas |
| `type` | `posts`, `accounts` or `api`; several separated by commas |
| `platform` | Only events about an account on this platform; several may be given, separated by commas |
| `limit` | 1 to 100, default 25; more than 100 is treated as 100 |
| `cursor` | `next_cursor` from the previous page |

```json
{
  "data": [
    {
      "id": "0001792922400123456789ab12cd34",
      "at": "2026-10-22T09:00:00Z",
      "kind": "post.partial",
      "status": "error",
      "source": "mcp",
      "post_id": "0AbCdEfGhIjKlMnOpQrS",
      "excerpt": "Launch day",
      "message": "Failed on 1 of 2 accounts.",
      "accounts": [
        { "id": "1234567890", "platform": "x", "username": "acmehq", "status": "ok", "url": "https://x.com/acmehq/status/1" },
        { "id": "1784140000000", "platform": "instagram", "username": "acme", "status": "error", "message": "Instagram no longer accepts Postatron's access...", "error_code": "reconnect" }
      ]
    }
  ],
  "next_cursor": "0001792922300..."
}
```

`kind` is `post.published`, `post.partial`, `post.failed`, `post.unpublished` (came due without a plan), `account.connected`, `account.disconnected` (with `reason`: `user`, `expired` or `revoked`), `account.needs_attention` (with `at_risk` and `at_risk_count`, the scheduled posts it will fail) or `api.request` (with `request`: `method`, `path`, `status_code`, `code`, `duration_ms`, `tool`, `key_name`).
A failed account carries `error_code`, as a delivery does.
An account still connected carries its `avatar_url`, and an event about a post that still exists its first image or video as `media` (`{type, url}`, with a video's `thumbnail_url`).
A team workspace key sees what the Logs page shows that member: events about their profiles, and what they did themselves.
It takes the `posts:read` scope.

### POST /v1/media/uploads

For an agent that cannot send a file itself: it gets a link, the person opens it while signed in to Postatron and picks the file.

```json
{ "purpose": "photo for Tuesday's post" }
```

Response `201 Created`:

```json
{ "id": "u_...", "status": "PENDING", "upload_url": "https://postatron.com/dashboard/upload?u=u_...", "expires_at": "2026-10-07T08:00:00Z" }
```

The link carries no credential; someone who intercepts it gets a sign-in page.

**Direct upload.** A caller that holds the file itself (a script, or an agent that can run commands) sends its `filename` and exact `size` in bytes as well, and gets a `put_url` and `put_headers` beside the link:

```json
{ "filename": "slide-1.jpg", "size": 284113 }
```

```json
{ "id": "u_...", "status": "PENDING", "upload_url": "https://postatron.com/dashboard/upload?u=u_...",
  "put_url": "https://postatron-post-media.s3.us-east-1.amazonaws.com/uploads/...", "put_headers": { "Content-Type": "image/jpeg", "Cache-Control": "...", "If-None-Match": "*" },
  "expires_at": "2026-10-07T08:00:00Z" }
```

Send the file's bytes in one `PUT` to `put_url` with exactly those headers, then call `GET /v1/media/uploads/{id}`, which checks the file is all there and is the image or video its name says, and answers `READY`:

```bash
curl -X PUT -H "Content-Type: image/jpeg" -H "Cache-Control: ..." -H "If-None-Match: *" --data-binary @slide-1.jpg "$PUT_URL"
```

The address writes once, only a file of that size and type, and stops working after 30 minutes. The extension decides the type: JPEG, PNG, GIF, WebP, HEIC, MP4, MOV, M4V, 3GP or WebM, up to 5 GiB.
The CLI does all of it in one command: `postatron upload slide-1.jpg slide-2.jpg`.

### GET /v1/media/uploads/{id}

`status` is `PENDING` until the file arrives and `READY` afterwards; for a direct upload, this is the call that checks the file and makes it ready.
A ready upload carries the file as `media` (`{type, url}` on Postatron's media CDN).
Pass a ready id to `POST /v1/posts` in `media_ids`.

### POST /v1/slides

Draws the slides of a slideshow, a TikTok photo post or an Instagram carousel, from text, and stores each as an upload, ready for `media_ids`.
Each slide is its words set in large type (Inter ExtraBold) on a photo or a plain colour, as large as they fit.
Every slide of a request shares its size, style and position, so the set matches.

```json
{
  "style": "outline",
  "slides": [
    { "text": "5 habits that changed my mornings", "image_id": "u_..." },
    { "text": "1. Phone stays in the kitchen until 8am" },
    { "text": "2. Ten minutes outside before coffee", "image_url": "https://example.com/walk.jpg" }
  ]
}
```

- `slides`: 1 to 35, in order.
  Each has `text` (up to 300 characters; a line break starts a new line), and may have `image_url` (a public `https` JPEG, PNG, GIF or WebP, at most 25 MB), `image_id` (a `READY` upload) or `photo` (a stock photo search for this slide alone) for its background, cropped from the centre to fill the slide, and `background` (`#rrggbb`) for its own colour.
  A slide needs text, a photo, or both.
- `photos`: a search for free stock photos, such as `cosy morning coffee`, for every slide with no photo of its own and no `background` of its own (so a closing call to action can stay a plain colour).
  Postatron searches Pixabay for upright photos (any shape for `square`), takes a set from one photographer where it can so the slides look like one shoot, and repeats a photo only when the search found too few, each at most three times.
  Up to 100 characters, and up to 10 different searches a request with the slides' own `photo`.
  Each slide with a stock photo carries `photo` in the response (`source`, `photographer`, `url`, the photo's page): show it with the slides, since Pixabay asks that people can see where its photos come from.
- `size`: `portrait` (1080 by 1920, TikTok and Reels; the default), `feed` (1080 by 1350, the Instagram feed) or `square` (1080 by 1080).
  A portrait slide keeps its words clear of what TikTok and Reels draw over the picture.
- `style`: `outline` (white words edged in black; the default), `box` (black words on white boxes) or `plain` (white words with a soft shadow, the photo dimmed a little; dark words on a light colour).
- `position`: `auto` (the default: centred on a plain colour, and on a photo wherever the photo is calmest, so the words land on sky or a wall rather than across a busy pattern; it cannot see faces, so choose `top` or `bottom` when a photo has one mid-frame), `center`, `top` or `bottom`.
- `background`: the colour of slides with no photo, by default near-black `#111113`.
- `brand`: a maker's mark drawn small and centred at the foot of every slide, below the words: `text` (a short line such as a web address, up to 40 characters, in the slides' style), and `logo_url` (a public `https` image, at most 25 MB) or `logo_id` (a `READY` upload) for a logo beside it.
  Give a logo, a line, or both.
  The logo is drawn at the line's height, keeping its shape: a PNG with a transparent background as it is, and an opaque logo, such as an app icon, with rounded corners.
  On a portrait slide it stays above the caption TikTok and Reels draw, and the words fit in the space above it.

Latin, Cyrillic, Greek and Vietnamese text draws; emoji cannot, and are left out and named in `warnings`.
A slide with too much text to fit is refused with `422`, and so is a photo that cannot be read (an iPhone's HEIC needs converting to JPEG) or a photo search that finds nothing.
`503` means the photo search is busy or not switched on; send the request again later, or with photos of its own.

Response `201 Created`:

```json
{
  "media_ids": ["u_...", "u_...", "u_..."],
  "slides": [
    {
      "id": "u_...",
      "url": "https://d3rqkc4kz5xcpv.cloudfront.net/uploads/.../slide-01.jpg",
      "photo": { "source": "pixabay", "photographer": "jill111", "url": "https://pixabay.com/photos/coffee-cup-...-1234567/" }
    }
  ],
  "width": 1080,
  "height": 1920,
  "hint": "Show the person the slides (each url) and post them only once they are happy: pass media_ids to create_post in this order. They work as media ids for 24 hours."
}
```

The ids work in `media_ids` for 24 hours.
Nothing is published, and drawing slides costs no quota.
It takes the `posts:write` scope and the write rate limit.

## Webhooks

A webhook sends the account's events to your own server as they happen: Postatron POSTs a signed JSON body to its URL.
An account can have five, each receiving every event or only those it chooses.
Add them in the dashboard under **API & MCP** or with the endpoints below.
Webhooks are included on Growth and Scale.
On Starter, creating, changing, testing or rotating one is `403 plan_upgrade_required`, listing and deleting still work, and nothing is sent to a webhook while the plan does not include them.

### Events

| `type` | When | `data` |
| --- | --- | --- |
| `post.published` | A post went out on every account it was for | `post` |
| `post.partial` | A post went out on some accounts and failed on others | `post` |
| `post.failed` | A post failed on every account | `post` |
| `post.unpublished` | A scheduled post came due while the account had no plan, and went back to the drafts | `post` |
| `account.connected` | A social account was connected | `account` |
| `account.disconnected` | A social account was removed; `reason` is `user`, `expired` or `revoked` | `account`, `reason`, `message`, `at_risk` |
| `account.needs_attention` | An account must be connected again before its scheduled posts can go out | `account`, `message`, `at_risk` |
| `webhook.test` | Sent by `POST /v1/webhooks/{id}/test` | `webhook_id`, `message` |

`post` is the post exactly as `GET /v1/posts/{id}` describes it, with every delivery and its `error_code`.
`account` is the account as `GET /v1/accounts` describes it; on `account.disconnected` its `status` is `disconnected`.
`at_risk` lists up to ten scheduled posts that will fail until the account is connected again, and `at_risk_count` counts them all.
No token or secret is ever in a payload.

```json
{
  "id": "whd_9f2c4e1b7a3d5e6f8091a2b3c4d5e6f7",
  "type": "post.partial",
  "created_at": "2026-11-01T09:00:00Z",
  "data": {
    "post": {
      "id": "0AbCdEfGhIjKlMnOpQrS",
      "status": "partial",
      "content": "Launch day!",
      "media_type": "text",
      "contains_link": false,
      "created_at": "2026-11-01T08:59:58Z",
      "source": "api",
      "deliveries": [
        { "account_id": "1234567890", "platform": "x", "username": "acmehq", "status": "published", "url": "https://x.com/acmehq/status/1" },
        { "account_id": "1784140000000", "platform": "instagram", "username": "acme", "status": "failed", "error": "Instagram needs an image or a video.", "error_code": "validation" }
      ]
    }
  }
}
```

Every request carries these headers:

| Header | Value |
| --- | --- |
| `Content-Type` | `application/json` |
| `User-Agent` | `Postatron-Webhooks/1` |
| `Postatron-Event` | The event's `type` |
| `Postatron-Delivery` | The delivery's id, the same as the body's `id` |
| `Postatron-Signature` | `t=<unix seconds>,v1=<signature>` |

### Checking the signature

Every request is signed with the webhook's secret, which starts `whsec_` and is shown once, when the webhook is made or its secret rotated.
The signature is the hex HMAC-SHA256 of `<t>.<raw body>`, keyed with the whole secret, `whsec_` included, where `t` is the header's timestamp.
Check it on the raw body exactly as it arrived, before parsing the JSON, and refuse a timestamp more than five minutes from now, so a captured request cannot be replayed later.
For a day after the secret is rotated the header carries two `v1` signatures, one made with each secret; accept the request if either matches.

Go, with this module:

```go
import "github.com/henrwal/postatron-cli/apiv1"

func handle(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err := apiv1.VerifyWebhook(os.Getenv("POSTATRON_WEBHOOK_SECRET"), r.Header.Get("Postatron-Signature"), body, 0, time.Now()); err != nil {
		http.Error(w, "bad signature", http.StatusBadRequest)
		return
	}
	var event apiv1.WebhookEvent
	_ = json.Unmarshal(body, &event)
	w.WriteHeader(http.StatusNoContent) // answer first, then do the work
}
```

Node:

```js
import crypto from 'node:crypto';

export function verifyPostatron(secret, header, rawBody, toleranceSeconds = 300) {
  let t = '';
  const signatures = [];
  for (const part of (header || '').split(',')) {
    const [key, value] = part.trim().split('=');
    if (key === 't') t = value;
    if (key === 'v1') signatures.push(value);
  }
  if (!/^\d+$/.test(t) || Math.abs(Date.now() / 1000 - Number(t)) > toleranceSeconds) return false;
  const expected = crypto.createHmac('sha256', secret).update(`${t}.`).update(rawBody).digest('hex');
  return signatures.some(s => s.length === expected.length && crypto.timingSafeEqual(Buffer.from(s), Buffer.from(expected)));
}

// Express: keep the raw body for the check.
app.post('/webhooks/postatron', express.raw({ type: 'application/json' }), (req, res) => {
  if (!verifyPostatron(process.env.POSTATRON_WEBHOOK_SECRET, req.get('Postatron-Signature'), req.body)) return res.sendStatus(400);
  const event = JSON.parse(req.body);
  res.sendStatus(204);
});
```

Python:

```python
import hashlib
import hmac
import time


def verify_postatron(secret: str, header: str, raw_body: bytes, tolerance: int = 300) -> bool:
    t, signatures = "", []
    for part in (header or "").split(","):
        key, _, value = part.strip().partition("=")
        if key == "t":
            t = value
        elif key == "v1":
            signatures.append(value)
    if not t.isdigit() or abs(time.time() - int(t)) > tolerance:
        return False
    expected = hmac.new(secret.encode(), t.encode() + b"." + raw_body, hashlib.sha256).hexdigest()
    return any(hmac.compare_digest(expected, s) for s in signatures)
```

### Delivery and retries

- Answer with any 2xx status within 10 seconds; anything else, including a redirect, counts as a failure.
  Do slow work after answering.
- Redirects are never followed, so give the final address.
- A failed delivery is tried six times in all: at once, then after about 1 minute, 10 minutes, 1 hour, 6 hours and 12 hours.
- Every attempt, and any repeat, carries the same delivery id, so use `Postatron-Delivery` to ignore one you have already handled.
  Deliveries are not guaranteed to arrive in order; use `created_at`.
- After 20 deliveries in a row fail every attempt, the webhook is switched off, with `disabled_reason` saying so; switch it back on with `PATCH` and `"enabled": true`, which also clears the count.
- A webhook that is switched off, deleted or no longer subscribed to an event is sent nothing more, including deliveries already waiting.
- Nothing is sent while the account has no plan.
- A payload is a few kilobytes; one over 256 KiB is not sent, and the webhook's `last_attempt` says so.

### Addresses

A webhook's URL must be `https`, on port 443 or another port given in the URL, with no user name, password or `#fragment`.
Its host must resolve only to public addresses: private, loopback, link-local, carrier-grade NAT, cloud metadata and other reserved ranges, IPv4 and IPv6, are refused.
This is checked when the webhook is saved and again before every request, on the address actually connected to.

### GET /v1/webhooks

```json
{
  "data": [
    {
      "id": "wh_5c0f3a9e2b7d4c1e8f6a0b9d",
      "url": "https://example.com/webhooks/postatron",
      "events": ["*"],
      "enabled": true,
      "created_at": "2026-11-01T08:00:00Z",
      "last_attempt": { "at": "2026-11-01T09:00:01Z", "event": "post.partial", "succeeded": true, "status_code": 200, "duration_ms": 182 },
      "consecutive_failures": 0
    }
  ]
}
```

`events` is `["*"]` for every event, including ones added later.
`last_attempt` is the latest attempt, a test or a real event, with `error` when it failed.
`consecutive_failures` counts deliveries in a row that failed every attempt.
The secret is never listed.

### POST /v1/webhooks

```json
{ "url": "https://example.com/webhooks/postatron", "events": ["post.failed", "post.partial", "account.needs_attention"] }
```

Leave `events` out for every event.
The answer, `201 Created`, is the webhook with its `secret`, which is not shown again.
Choosing what a webhook receives also needs the `posts:read` scope, since it will receive the account's posts.

### PATCH /v1/webhooks/{id}

Any of `url`, `events` and `enabled`; what is left out is kept.
A new `url` is checked like a first one, and changing `url` or `events` also needs `posts:read`.

### DELETE /v1/webhooks/{id}

Answers `{ "id": "wh_...", "deleted": true }`.

### POST /v1/webhooks/{id}/test

Sends a signed `webhook.test` event there and then, even to a webhook that is switched off, and answers with what the endpoint said:

```json
{ "delivery_id": "whd_...", "delivered": false, "status_code": 500, "error": "The endpoint answered 500 Internal Server Error.", "duration_ms": 87 }
```

### POST /v1/webhooks/{id}/rotate-secret

Answers with the webhook and its new `secret`, shown once.
The old secret keeps signing beside the new one for 24 hours, so you can switch your server over without refusing events.

Webhooks belong to the account's owner, because they carry every post in it, across every profile: a team workspace key is refused with `403 workspace_forbidden`.

## Connect your customers' accounts

An app built on Postatron can let its own customers connect their social accounts, with no Postatron login of their own.
Each customer gets a profile in your account, and a connect session gives you a link to send them to.
The link opens a page on postatron.com that says which site is asking (the host of your `redirect_url`) and that it is through Postatron.
It runs the platform's own sign-in, puts the account in the customer's profile, and sends the customer back to your `redirect_url`.
From then on the account is one of yours: post to it with `POST /v1/posts` and its `account_ids`, or with `platforms` and the customer's `profile`.

The page is Postatron's, not white-label: it carries Postatron's name, and the platforms' screens ask the customer to allow Postatron.
It uses Postatron's own platform apps, so a customer can connect any platform those apps are approved for; Pinterest and LinkedIn company Pages still wait on those platforms' wider access.
For Bluesky the page asks for the customer's handle and an app password, never their main password.

### A worked example

A customer of `app.example.com`, Acme Ltd, wants to connect their Instagram account.
Your server makes them a profile once:

```bash
curl https://api.postatron.com/v1/profiles \
  -H "Authorization: Bearer ptn_..." \
  -H "Content-Type: application/json" \
  -d '{"name": "Acme Ltd"}'
```

```json
{ "id": "8f2c1a9e", "name": "Acme Ltd", "is_default": false, "accounts": [] }
```

When they click Connect Instagram in your app, your server creates a session and sends their browser to its `url`:

```bash
curl https://api.postatron.com/v1/connect/sessions \
  -H "Authorization: Bearer ptn_..." \
  -H "Content-Type: application/json" \
  -d '{"profile": "8f2c1a9e", "platforms": ["instagram"], "redirect_url": "https://app.example.com/integrations/social/done?customer=42"}'
```

```json
{
  "id": "cs_5f0c2a9e4b7d1c3e8a6f2b0d",
  "url": "https://postatron.com/connect/ptc_Jx3m0Qf8v2Kd9LwYc1Hn5Rt7Bz4Ua6Ps0Ge2Vi8Ok1Mq",
  "status": "pending",
  "profile_id": "8f2c1a9e",
  "profile_name": "Acme Ltd",
  "platforms": ["instagram"],
  "redirect_url": "https://app.example.com/integrations/social/done?customer=42",
  "created_at": "2026-11-02T09:10:00Z",
  "expires_at": "2026-11-02T10:10:00Z"
}
```

Keep the session's `id` beside the customer, and redirect them to `url`.
They sign in to Instagram, and Postatron sends them to:

```text
https://app.example.com/integrations/social/done?customer=42&status=connected&account_id=17841400000000000&platform=instagram&profile=8f2c1a9e&session=cs_5f0c2a9e4b7d1c3e8a6f2b0d
```

or, if they said no on Instagram's screen or went back without connecting:

```text
https://app.example.com/integrations/social/done?customer=42&status=error&error=access_denied&session=cs_5f0c2a9e4b7d1c3e8a6f2b0d
```

Anyone can type a query string, so check the session before you rely on it:

```bash
curl https://api.postatron.com/v1/connect/sessions/cs_5f0c2a9e4b7d1c3e8a6f2b0d \
  -H "Authorization: Bearer ptn_..."
```

```json
{
  "id": "cs_5f0c2a9e4b7d1c3e8a6f2b0d",
  "status": "connected",
  "profile_id": "8f2c1a9e",
  "profile_name": "Acme Ltd",
  "platforms": ["instagram"],
  "redirect_url": "https://app.example.com/integrations/social/done?customer=42",
  "created_at": "2026-11-02T09:10:00Z",
  "expires_at": "2026-11-02T10:10:00Z",
  "connected_at": "2026-11-02T09:12:40Z",
  "account": { "id": "17841400000000000", "platform": "instagram", "username": "acme.studio", "display_name": "Acme Studio", "status": "connected", "profile_id": "8f2c1a9e", "profile_name": "Acme Ltd", "connected_at": "2026-11-02T09:12:40Z" }
}
```

A webhook subscribed to `account.connected` hears about the account as well, with the account in `data.account` and its `profile_id`, so a server that already takes webhooks need not ask.
Later, when `GET /v1/accounts` says the account is `reconnect_required` (or a delivery fails with `error_code: "reconnect"`), create a session with its `account_id` and send the customer to that link to sign it in again.

### The redirect

The customer's browser goes to `redirect_url` with these set in its query; anything else already there is kept.

| Parameter | When | Value |
| --- | --- | --- |
| `status` | always | `connected`, or `error` |
| `session` | always | the session's `id` |
| `account_id` | `connected` | the account's id, as `GET /v1/accounts` gives it |
| `platform` | `connected` | the account's platform: `linkedin` for a LinkedIn company Page |
| `profile` | `connected` | the profile's id |
| `error` | `error` | `access_denied` (they said no, or went back without connecting), `account_limit` (the plan's connected accounts are all in use), `conflict` (the profile already has an account on that platform, or the account is already in another of your profiles) or `failed` (anything else) |

`redirect_url` must be `https`, or `http` on `localhost`, `127.0.0.1` or `[::1]` while you develop, with no `#fragment`.

### How long a link works

A link works until an account is connected through it, then never again.
Unused, it expires an hour after it was made, or after `expires_in` seconds, from 300 to 86400.
Opening it again in another tab or browser takes over from the first, which then stops working.
The link is in the answer to `POST /v1/connect/sessions` only: Postatron keeps a hash of it, not the link, so treat it like a password until it is used.

### The rules that apply

The plan's connected-account allowance applies: with every account in use, creating a session is `402 quota_exceeded` with `details.resource` = `connected_accounts`.
If the last place goes after the session was made, the page refuses the customer too, and going back from it says `error=account_limit`.
A session with `account_id` signs that account in again where it is, so it does not count against the allowance.
A profile holds one account per platform: naming a platform that already has an account in the profile, or asking for a profile that has an account on every platform you named, is `409 conflict`, with `details.platforms` and `details.account_ids`.
An account the customer signs in with that is already in another of your profiles is refused rather than moved, and going back from the page then says `error=conflict`.

### POST /v1/connect/sessions

```json
{ "profile": "Acme Ltd", "platforms": ["instagram", "facebook", "linkedin_page"], "redirect_url": "https://app.example.com/integrations/social/done", "expires_in": 3600 }
```

- `profile`: the profile (id or name) the account joins, required unless `account_id` is given.
- `platforms`: the platforms the customer may choose from: `x`, `instagram`, `facebook`, `linkedin`, `linkedin_page` (a LinkedIn company Page), `tiktok`, `youtube`, `threads`, `bluesky` or `pinterest`.
  Left out, every platform the profile has no account on yet.
  With one, the page offers only that one.
- `account_id`: a connected account to sign in again, in its own profile, instead of connecting a new one.
- `redirect_url`: required; see [The redirect](#the-redirect).
- `expires_in`: seconds, 300 to 86400; 3600 when left out.

Returns `201` with the session and its `url`.
It needs `accounts:read` as well as `posts:write`.
A team workspace key can make links only for the profiles its holder was granted; any other profile is `422 validation_error`, like an unknown one.
An `account_id` that is not connected, or not in the key's profiles, is `404 not_found`.

### GET /v1/connect/sessions/{id}

Returns the session without its `url`.
`status` is `pending` until an account is connected through the link, `connected` after (with `connected_at`, and `account` while that account is still connected), or `expired` once it ran out unused.
Sessions are kept for 7 days after they are made, then answer `404 not_found`.

## Plans

| Plan | Price | Posts | X posts / month | X posts with a link / month | Accounts | Profiles |
| --- | --- | --- | --- | --- | --- | --- |
| Starter | $15/mo or $150/yr | Unlimited | 300 | 30 | 5 | 2 |
| Growth | $39/mo or $390/yr | Unlimited | 1,000 | 80 | 15 | 5 |
| Scale | $99/mo or $990/yr | Unlimited | 2,500 | 200 | 50 | 20 |

Prices are fixed: nothing is billed beyond the plan, monthly or yearly.
