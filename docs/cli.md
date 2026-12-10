# Postatron CLI

`postatron` is a single binary with one command per API endpoint.

```bash
go install github.com/henrwal/postatron-cli/cmd/postatron@latest
```

Or from a checkout: `make build` produces `bin/postatron` and `bin/postatron-mcp`.

## Authentication

Set the key once:

```bash
export POSTATRON_API_KEY=ptn_YOUR_KEY
```

or pass `--api-key ptn_...` on any command.
Create keys at `https://postatron.com/dashboard/api`.
`--api-url` (or `POSTATRON_API_URL`) points the CLI at another stack.

## Commands

| Command | Endpoint |
| --- | --- |
| `postatron create-post` | `POST /v1/posts` |
| `postatron list-posts` | `GET /v1/posts` |
| `postatron get-post <id>` | `GET /v1/posts/{id}` |
| `postatron delete-post <id>` | `DELETE /v1/posts/{id}` |
| `postatron delete-posts <id>...` | `POST /v1/posts/bulk-delete` |
| `postatron update-post <id>` | `PATCH /v1/posts/{id}` |
| `postatron retry-post <id>` | `POST /v1/posts/{id}/retry` |
| `postatron list-events` | `GET /v1/events` |
| `postatron list-accounts` | `GET /v1/accounts` |
| `postatron connect-account [<platform>]` | `POST /v1/accounts/connect` |
| `postatron move-account <account-id> <profile>` | `PUT /v1/accounts/{id}/profile` |
| `postatron disconnect-account <account-id>` | `DELETE /v1/accounts/{id}` |
| `postatron list-pinterest-boards <account-id>` | `GET /v1/accounts/{id}/pinterest/boards` |
| `postatron create-pinterest-board <account-id> <name>` | `POST /v1/accounts/{id}/pinterest/boards` |
| `postatron set-default-pinterest-board <account-id> <board>` | `PUT /v1/accounts/{id}/pinterest/default-board` |
| `postatron get-tiktok-creator-info <account-id>` | `GET /v1/accounts/{id}/tiktok/creator-info` |
| `postatron list-profiles` | `GET /v1/profiles` |
| `postatron create-profile <name>` | `POST /v1/profiles` |
| `postatron rename-profile <profile> <name>` | `PATCH /v1/profiles/{id}` |
| `postatron delete-profile <profile>` | `DELETE /v1/profiles/{id}` |
| `postatron create-connect-session` | `POST /v1/connect/sessions` |
| `postatron get-connect-session <id>` | `GET /v1/connect/sessions/{id}` |
| `postatron list-queues` | `GET /v1/queues` |
| `postatron create-queue` | `POST /v1/queues` |
| `postatron update-queue <queue>` | `PATCH /v1/queues/{id}` |
| `postatron delete-queue <queue>` | `DELETE /v1/queues/{id}` |
| `postatron list-automations` | `GET /v1/automations` |
| `postatron create-automation` | `POST /v1/automations` |
| `postatron update-automation <id>` | `PATCH /v1/automations/{id}` |
| `postatron delete-automation <id>` | `DELETE /v1/automations/{id}` |
| `postatron list-inbox-posts` | `GET /v1/inbox/posts` |
| `postatron list-comments <post-id>` | `GET /v1/inbox/comments` |
| `postatron reply-to-comment <post-id>` | `POST /v1/inbox/comments` |
| `postatron list-conversations` | `GET /v1/inbox/conversations` |
| `postatron list-messages <conversation-id>` | `GET /v1/inbox/messages` |
| `postatron send-message <conversation-id>` | `POST /v1/inbox/messages` |
| `postatron get-usage` | `GET /v1/usage` |
| `postatron get-analytics` | `GET /v1/analytics` |
| `postatron upload <file>...` | `POST /v1/media/uploads` with `filename` and `size`, a `PUT`, then `GET /v1/media/uploads/{id}` |
| `postatron create-upload` | `POST /v1/media/uploads` |
| `postatron get-upload <id>` | `GET /v1/media/uploads/{id}` |
| `postatron render-slides` | `POST /v1/slides` |
| `postatron webhooks list` | `GET /v1/webhooks` |
| `postatron webhooks create` | `POST /v1/webhooks` |
| `postatron webhooks delete <id>` | `DELETE /v1/webhooks/{id}` |
| `postatron webhooks test <id>` | `POST /v1/webhooks/{id}/test` |

Add `--json` to any command to print the raw API response, which is the recommended mode for scripts.

### create-post

```bash
postatron create-post --content "Launch day!" --platforms x,linkedin
postatron create-post --content "Tomorrow 9am" --platforms bluesky --scheduled-at 2026-09-10T09:00:00Z
postatron create-post --content "Only this account" --account-ids 1234567890
postatron create-post --content "New in store" --platforms x,instagram --profile Acme --media-urls https://example.com/shoe.jpg
```

| Flag | Meaning |
| --- | --- |
| `--content` | Required. The post text. |
| `--platforms` | Platforms to post to; the account on each in `--profile`. |
| `--account-ids` | Specific accounts from `list-accounts`, instead of `--platforms`. |
| `--profile` | Profile name or id. Needed with `--platforms` once a platform has accounts in more than one profile. |
| `--media-urls` | Public `https` links to images or one video, up to 10. Instagram, TikTok and Pinterest need one; YouTube needs a video. |
| `--media-ids` | Upload ids from the API's upload endpoint. |
| `--scheduled-at` | RFC 3339, at least 5 minutes ahead. Omit to publish now. |
| `--queue` | A queue name or id: the post takes its next free slot. |
| `--idempotency-key` | A key unique to this post, such as a UUID. Running the same command with the same key within 24 hours prints the post the first run made and makes no second one, so a run that timed out can be repeated safely. |
| `--thread` | An X reply under the first tweet; repeat for each. |
| `--poll` | Make the X post a poll with these 2 to 4 options; `--poll-minutes` for how long. |
| `--reply-settings` | Who can reply on X: `following`, `mentioned_users`, `subscribers` or `verified`. |
| `--community` | An X Community id or link. |
| `--instagram-type` | `auto`, `feed`, `story`, `reel` or `carousel`. |
| `--first-comment` | Instagram first comment. |
| `--options` | Every platform option as JSON, or `@file.json`; see the API reference. The flags above win over it. |

```bash
postatron create-post --content "Tea or coffee?" --platforms x --poll "Tea,Coffee" --reply-settings following
postatron create-post --content "1/ A thread" --platforms x --thread "2/ More" --thread "3/ The end"
postatron create-post --content "New reel" --platforms instagram --media-urls https://example.com/r.mp4 \
  --options '{"instagram":{"post_type":"reel","trial_reel":"manual"}}'
postatron create-post --content "Autumn soup in 20 minutes" --platforms pinterest --media-urls https://example.com/soup.jpg \
  --options '{"pinterest":{"board":"Recipes","title":"Autumn soup","link":"https://example.com/soup"}}'
```

A post to Pinterest goes to the account's default board, set on the dashboard's Accounts page or with `set-default-pinterest-board`, unless `--options` names another: `pinterest.board` by id or by name, or `pinterest.boards` (account id to board) for several Pinterest accounts.
An unknown board is refused with the account's board names listed, and so is a post with no board and no default; `list-pinterest-boards` shows them up front.
`pinterest.title` takes up to 100 characters (by default the first line of `--content`), `pinterest.description` up to 800 in place of `--content`, and `pinterest.link` is where the Pin leads.

An account that needs reconnecting is refused with `reconnect_required`; `connect-account --account-id` gives the link that fixes it.

### update-post

Changes a draft or scheduled post, schedules or publishes a draft, or moves a scheduled post into a queue.

```bash
postatron update-post 0AbCdEfGhIjKlMnOpQrS --add-platforms instagram --profile Acme
postatron update-post 0AbCdEfGhIjKlMnOpQrS --scheduled-at 2026-09-10T10:00:00Z
postatron update-post 0AbCdEfGhIjKlMnOpQrS --content "New wording" --remove-account-ids 1234567890
postatron update-post 0AbCdEfGhIjKlMnOpQrS --add-platforms linkedin --publish-now
postatron update-post 0AbCdEfGhIjKlMnOpQrS --queue "Weekday mornings"
```

| Flag | Meaning |
| --- | --- |
| `--content`, `-c` | New text. |
| `--scheduled-at` | New RFC 3339 time, at least 5 minutes ahead; schedules a draft. |
| `--publish-now` | Publish now, after the other changes; not with `--scheduled-at`. |
| `--add-platforms` | Platforms to add: the account on each in `--profile`. |
| `--add-account-ids`, `--remove-account-ids` | Specific accounts to add or take off; at least one must remain. |
| `--profile` | Which profile `--add-platforms` means. |
| `--queue` | Move a scheduled post into this queue's next free slot (name or id). On its own: the queue must be active and in the post's profile. |

It takes the same platform flags as `create-post`; each replaces that platform's options as a whole.
Accounts added are counted like a new post, so an X account added counts against the monthly X post cap.

### retry-post

Sends a failed or partly published post again, to the accounts it failed on only.

```bash
postatron retry-post 0AbCdEfGhIjKlMnOpQrS
postatron retry-post 0AbCdEfGhIjKlMnOpQrS --account-ids 1784140000000
```

An account it already published to is never posted to twice, and a retry is not counted against the X caps again.
`get-post` shows each failure's code in brackets, which says whether a retry can work: `reconnect` needs `connect-account --account-id` first, `media_rejected` and `validation` need a new post (see the API reference's Deliveries section).
An account that still needs reconnecting is refused, and nothing is sent.

### list-events

The account's event log, newest first: each post's outcome on every account, accounts connected, disconnected or needing a reconnect, and API calls that changed something or were refused.

```bash
postatron list-events
postatron list-events --range 24h --status error
postatron list-events --type posts --platform instagram --range 30d
```

Flags: `--range` (`24h`, `7d` (default), `30d` or `90d`), `--status` (`ok`, `warning`, `error`), `--type` (`posts`, `accounts`, `api`), `--platform`, `--limit`, `--cursor`.
`--status` and `--type` take several values separated by commas.

### connect-account

```bash
postatron connect-account instagram --profile Acme
postatron connect-account --account-id 1784140000000
```

Prints a link that connects an account; the person opens it while signed in to Postatron.
The platform is `x`, `instagram`, `facebook`, `linkedin`, `tiktok`, `youtube`, `threads`, `bluesky` or `pinterest`; a Pinterest account must be a business account, and a free one will do.
With `--account-id` it signs a connected account in again instead, in its own profile, for one whose access has gone.

### list-posts

```bash
postatron list-posts --status scheduled
postatron list-posts --profile Acme --platform instagram
postatron list-posts --platform x --from 2026-09-01T00:00:00Z --to 2026-09-30T23:59:59Z --limit 50
postatron list-posts --cursor eyJvIjo1MH0
```

### get-post, delete-post, delete-posts

```bash
postatron get-post 0AbCdEfGhIjKlMnOpQrS
postatron delete-post 0AbCdEfGhIjKlMnOpQrS
postatron delete-posts 0AbCdEfGhIjKlMnOpQrS 1EfGhIjKlMnOpQrStUvW
```

`get-post` shows who created and last changed the post, and the queue it came from.
A failed account shows its error code in brackets, a published one with a warning says `published (warning)`, and a failed post ends with the `retry-post` command that sends it again.
A draft that came due without a plan says so, with when it was due.
`delete-post` cancels a draft or scheduled post.
A published post is only removed from Postatron and stays live on the platforms; the command says where.
A post that is publishing, or due within two minutes, prints `Not deleted` with the reason and exits 0.
`delete-posts` does the same for up to 100 posts and lists any it could not delete.

### list-accounts, list-profiles

```bash
postatron list-accounts
postatron list-accounts --profile Acme
postatron list-profiles
```

```text
ID        NAME     ACCOUNTS
default   Default  x:henry, linkedin:henry-wallis
8f2c1a9e  Acme     x:acmehq, instagram:acme
```

### create-profile, rename-profile, delete-profile

```bash
postatron create-profile "Acme Ltd"
postatron rename-profile "Acme Ltd" "Acme Studio"
postatron delete-profile "Acme Studio"
```

A profile is named by its id or its name, ignoring case.
Names are up to 40 characters and unique in the account; each plan allows a number of profiles, Default included.
Only a profile with no accounts in it can be deleted, and never Default.
A key made in a team workspace can list profiles but not change them.

### create-connect-session, get-connect-session

```bash
postatron create-connect-session --profile "Acme Ltd" --platforms instagram,facebook --redirect-url https://app.example.com/connected
postatron create-connect-session --account-id 1784140000000 --redirect-url https://app.example.com/connected --expires-in 900
postatron get-connect-session cs_5f0c2a9e4b7d1c3e8a6f2b0d
```

`create-connect-session` prints a hosted connect link: someone with no Postatron login, such as a customer of your own app, opens it, signs in to the platform, and the account joins the profile.
Then their browser goes to `--redirect-url` with `status=connected` and `account_id`, or `status=error`, in the query.
`--platforms` limits what they can choose from (`linkedin_page` is a LinkedIn company Page); left out, it offers every platform the profile has no account on.
`--account-id` makes a link that signs that account in again where it is, instead of connecting a new one.
The link works until an account is connected through it, or for `--expires-in` seconds (300 to 86400, an hour by default), and it is printed only once.
`get-connect-session` says whether it is `pending`, `connected` (with the account) or `expired`; check it rather than trusting the redirect's query.
See `docs/api.md`, Connect your customers' accounts.

### list-queues

A queue is a profile's weekly posting times.
`create-post --queue <name or id>` puts a post in the queue's next free slot instead of at `--scheduled-at`; its accounts must be in the queue's profile.
Set them up in the dashboard under Queues, or here.

```bash
postatron list-queues
postatron create-queue --name "Weekday mornings" --timezone Europe/London --slots "mon 09:00,tue 09:00,wed 09:00"
postatron update-queue "Weekday mornings" --slots "mon 08:30,fri 08:30"
postatron update-queue "Weekday mornings" --slots "tue 10:00" --move-posts
postatron update-queue "Weekday mornings" --pause
postatron delete-queue "Weekday mornings"
postatron create-post --content "Whenever there's room" --platforms x,linkedin --queue "Weekday mornings"
```

```text
ID          NAME              PROFILE  SLOTS      NEXT SLOT             QUEUED
q7k2m9xw4a  Weekday mornings  Default  5 a week   2026-10-12T08:00:00Z  3
```

`update-post <id> --queue <name or id>` moves a scheduled post into a queue's next free slot; it takes no other change with it.

### list-automations, create-automation, update-automation, delete-automation

A comment-to-DM automation watches an Instagram account or Facebook Page: anyone who comments one of its keywords on the account's posts is sent its reply by private message, once per comment, from the moment it is created.
It sends real messages to real people.

```bash
postatron list-automations
postatron create-automation --account-id 1784140000000 --keywords PRICE,link --reply "Here's the link: https://example.com/shop"
postatron update-automation fn_8k2m9xw4 --reply "New link: https://example.com/sale"
postatron update-automation fn_8k2m9xw4 --exclude-words scam,refund
postatron update-automation fn_8k2m9xw4 --disable
postatron delete-automation fn_8k2m9xw4
```

```text
ID           ACCOUNT        PLATFORM   KEYWORDS     STATE  MATCHED  SENT
fn_8k2m9xw4  1784140000000  instagram  PRICE, link  on     42       39
1 of 10 automations on your plan.
```

Keywords (1 to 10, each up to 80 characters) are matched anywhere in a comment, ignoring case, and the reply is up to 900 characters.
A comment containing any of `--exclude-words`, or with swearing or a slur, gets no DM even with a keyword in it; `create-automation --allow-profanity` answers swearing too.
`create-automation --paused` creates one switched off; `update-automation` takes `--keywords`, `--reply`, `--exclude-words` (`""` removes them all), `--skip-profanity` (or `=false`), `--enable` and `--disable`, and keeps what is left out.
The plan caps how many an account has, switched-off ones counted; `list-automations` gives the limit.

### list-inbox-posts, list-comments, reply-to-comment

Comments are read live from Instagram, Facebook, Threads and Bluesky; X is never read.

```bash
postatron list-inbox-posts --platform instagram --range 7d
postatron list-comments 17890000000000000 --account-id 1784140000000
postatron reply-to-comment 17890000000000000 --account-id 1784140000000 --parent-id 17900000000000000 --text "It's £20, link in bio"
```

`list-inbox-posts` takes `--account-id`, `--platform` and `--range` (`7d`, `30d` (default) or `90d`), and ends with any account it could not read, and why.
A post's id there is the platform's, which `list-comments` and `reply-to-comment` take, with the account it is on.
`reply-to-comment` answers the comment `--parent-id` names, or without it comments on the post, in public and at once.

### list-conversations, list-messages, send-message

Direct messages are read live from Instagram, Facebook Pages and Bluesky.

```bash
postatron list-conversations --account-id 1784140000000
postatron list-messages aWdfZAG06... --account-id 1784140000000
postatron send-message aWdfZAG06... --account-id 1784140000000 --text "Yes, it's in stock"
```

`list-messages` shows the conversation oldest first, marking your messages and those an automation sent.
`send-message` replies in the conversation at once; `--recipient-id` names the other person where the platform needs it.
Instagram and Facebook let a business reply only within 24 hours of the person's last message.

### list-pinterest-boards, create-pinterest-board, set-default-pinterest-board

```bash
postatron list-pinterest-boards 1130000000000000000
postatron create-pinterest-board 1130000000000000000 "Autumn recipes"
postatron set-default-pinterest-board 1130000000000000000 "Autumn recipes"
```

Boards are read from Pinterest each time.
`create-pinterest-board` makes a public board; a name the account already has answers with that board, and a new board becomes the default when the account has none.
The default board is where a post goes when it names none.

### get-tiktok-creator-info

```bash
postatron get-tiktok-creator-info 7300000000000000000
```

Asks TikTok what the creator may do right now: the privacy levels on offer, the interactions they have turned off, and the longest video they may post.
A direct post to TikTok must keep to them.

### move-account, disconnect-account

```bash
postatron move-account 1784140000000 "Acme Ltd"
postatron disconnect-account 1784140000000
```

`move-account` moves an account into another profile, which must not already have an account on that platform.
`disconnect-account` removes it from Postatron; nothing on the platform changes, but posts still scheduled to it fail on that account when they come due, and connecting it again needs a sign-in (`connect-account`).
Only the account's owner can do either, so a key made in a team workspace is refused.

### get-usage

```bash
postatron get-usage
```

```text
Plan: Starter (month, active)  Period: 2026-09-01 to 2026-09-30
Destination-posts: 12 (no cap)
X posts:           7 / 300 (293 remaining)
X link posts:      1 / 30 (29 remaining)
Link posts (all):  4
Accounts:          2 / 5
Rate limits:       30 writes, 60 reads, 120 uploads per minute

Posts per platform:
  linkedin  5
  x         7
```

### get-analytics

```bash
postatron get-analytics
postatron get-analytics --range 7d --profile Acme --platform instagram
postatron get-analytics --source postatron
```

Flags: `--range` (`7d`, `30d`, `90d` or `365d`), `--platform`, `--account-id`, `--profile`, `--source` (`all` or `postatron`).
X is not included, because X bills per read, and nor is Pinterest.
YouTube's numbers are in the per-platform totals, but YouTube's policies keep them out of engagement rates and top posts.
Each account is read at most once an hour; the report says when it was last read and will be next.

### upload

```bash
postatron upload slide-1.jpg slide-2.jpg
```

Uploads photos or videos from this computer straight to Postatron and prints each one's upload id, ready for `create-post --media-ids`.
No browser or link is involved, so it is the way for a script, or an agent with a shell, to post a file it has on disk.

### create-upload, get-upload

```bash
postatron create-upload --purpose "photo for Tuesday's post"
postatron get-upload u_...
```

For a file that is not on the public internet.
`create-upload` prints a link; the person opens it while signed in to Postatron and picks the file.
Once `get-upload` reports `READY`, pass the id to `create-post --media-ids`.

### render-slides

```bash
postatron render-slides --slide "5 habits that changed my mornings" --slide "1. Phone stays in the kitchen" --style box
postatron render-slides --photos "cosy morning coffee" --slide "5 habits that changed my mornings" --slide "1. Phone stays in the kitchen"
postatron render-slides --brand-text etuda.app --brand-logo-url https://example.com/logo.png --slide "Track your practice"
postatron render-slides --from slides.json
```

Draws a slideshow from text, for a TikTok photo post or a carousel, and prints each slide's link and the ids for `create-post --media-ids`, in order.
Each `--slide` is one slide's words, on a plain colour or, with `--photos`, on free stock photos found for that search on Pixabay; for your own photos behind the words, `--from` takes a JSON file (or `-` for standard input) holding the whole `POST /v1/slides` request.
`--size`, `--style`, `--position`, `--background` and `--photos` work with either, and win over the file.

### webhooks

Webhooks are included on Growth and Scale; on Starter the commands that set one up answer `plan_upgrade_required`.

```bash
postatron webhooks create --url https://example.com/webhooks/postatron
postatron webhooks create --url https://example.com/hooks --events post.failed,post.partial,account.needs_attention
postatron webhooks list
postatron webhooks test wh_5c0f3a9e2b7d4c1e8f6a0b9d
postatron webhooks delete wh_5c0f3a9e2b7d4c1e8f6a0b9d
```

A webhook POSTs a signed JSON event to your `https` URL when a post publishes, partly publishes, fails or goes back to the drafts, and when an account is connected, disconnected or needs reconnecting.
`webhooks create` prints the signing secret, the only time it is shown; leave out `--events` for every event.
`webhooks test` sends a signed `webhook.test` event at once and prints what your endpoint answered, exiting with 1 if it was not delivered.
`webhooks list` shows each webhook's last attempt, and why one was switched off after 20 failed deliveries.
Rotating a secret and switching a webhook off or on are in the dashboard and the API.
How to check a signature, in Go, Node and Python, is in the API reference under Webhooks.
Webhooks belong to the account's owner, so a key made for a team workspace is refused.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Success |
| 1 | API or network error |
| 2 | Usage error (bad flags or timestamps) |
| 3 | Authentication: missing key, invalid key, wrong scope, no subscription |
| 4 | Quota exceeded or rate limited (the message includes when to retry) |

Errors are printed to stderr as `postatron: <code>: <message>`.

## Scripting example

Schedule a week of posts from a CSV with `content,when` columns:

```bash
tail -n +2 posts.csv | while IFS=, read -r content when; do
  postatron create-post --json --content "$content" --platforms x,linkedin --scheduled-at "$when" \
    | jq -r '"\(.id) \(.status)"'
done
```

Writes are limited to 30 a minute per key, so batch runs larger than that should sleep on exit code 4 and honour the `Retry-After` shown in the error.
