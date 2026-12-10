# Postatron MCP server

Postatron lets an AI agent post, schedule, attach media, check delivery, read analytics, answer comments and messages, and run comment-to-DM automations through the Model Context Protocol.
There are two ways to connect, with the same tools:

- **Remote** (recommended): `https://api.postatron.com/mcp`, signed in with OAuth. Nothing to install and no key to manage.
- **Local**: `postatron-mcp`, a binary that speaks MCP over stdio and calls the API with your API key, for clients that only launch local servers.

| Tool | Endpoint | Arguments |
| --- | --- | --- |
| `create_post` | `POST /v1/posts` | `content` (required), `platforms` or `account_ids`, `profile`, `media_urls`, `media_ids`, `platform_media`, `scheduled_at` or `queue`, `x`, `instagram`, `tiktok`, `youtube`, `pinterest`, `idempotency_key` |
| `list_posts` | `GET /v1/posts` | `status`, `platform`, `profile`, `from`, `to`, `limit`, `cursor` |
| `get_post` | `GET /v1/posts/{id}` | `post_id` (required) |
| `update_post` | `PATCH /v1/posts/{id}` | `post_id` (required), `content`, `scheduled_at`, `add_platforms`, `add_account_ids`, `remove_account_ids`, `profile`, `publish_now`, `queue`, `x`, `instagram`, `tiktok`, `youtube`, `pinterest` |
| `retry_post` | `POST /v1/posts/{id}/retry` | `post_id` (required), `account_ids` |
| `delete_post` | `DELETE /v1/posts/{id}` | `post_id` (required) |
| `delete_posts` | `POST /v1/posts/bulk-delete` | `post_ids` (required, up to 100) |
| `list_events` | `GET /v1/events` | `range`, `status`, `type`, `platform`, `limit`, `cursor` |
| `list_accounts` | `GET /v1/accounts` | none |
| `connect_account` | `POST /v1/accounts/connect` | `platform`, `profile`, `account_id` (one of `platform` or `account_id`) |
| `move_account` | `PUT /v1/accounts/{id}/profile` | `account_id`, `profile` (both required) |
| `disconnect_account` | `DELETE /v1/accounts/{id}` | `account_id` (required) |
| `list_pinterest_boards` | `GET /v1/accounts/{id}/pinterest/boards` | `account_id` (required) |
| `create_pinterest_board` | `POST /v1/accounts/{id}/pinterest/boards` | `account_id`, `name` (both required) |
| `set_default_pinterest_board` | `PUT /v1/accounts/{id}/pinterest/default-board` | `account_id`, `board` (both required) |
| `get_tiktok_creator_info` | `GET /v1/accounts/{id}/tiktok/creator-info` | `account_id` (required) |
| `list_profiles` | `GET /v1/profiles` | none |
| `create_profile` | `POST /v1/profiles` | `name` (required) |
| `update_profile` | `PATCH /v1/profiles/{id}` | `profile` (required, name or id), `name` (required) |
| `delete_profile` | `DELETE /v1/profiles/{id}` | `profile` (required, name or id) |
| `create_connect_session` | `POST /v1/connect/sessions` | `redirect_url` (required), `profile` (required unless `account_id`), `platforms`, `account_id`, `expires_in` |
| `get_connect_session` | `GET /v1/connect/sessions/{id}` | `session_id` (required) |
| `list_queues` | `GET /v1/queues` | none |
| `create_queue` | `POST /v1/queues` | `name`, `timezone` (required), `profile`, `slots`, `paused` |
| `update_queue` | `PATCH /v1/queues/{id}` | `queue` (required, name or id), `name`, `profile`, `timezone`, `slots`, `active`, `move_posts` |
| `delete_queue` | `DELETE /v1/queues/{id}` | `queue` (required, name or id) |
| `list_automations` | `GET /v1/automations` | none |
| `create_automation` | `POST /v1/automations` | `account_id`, `keywords`, `reply` (all required), `exclude_words`, `skip_profanity`, `paused` |
| `update_automation` | `PATCH /v1/automations/{id}` | `automation_id` (required), `keywords`, `reply`, `exclude_words`, `skip_profanity`, `enabled` |
| `delete_automation` | `DELETE /v1/automations/{id}` | `automation_id` (required) |
| `list_inbox_posts` | `GET /v1/inbox/posts` | `account_id`, `platform`, `range` |
| `list_comments` | `GET /v1/inbox/comments` | `account_id`, `post_id` (both required) |
| `reply_to_comment` | `POST /v1/inbox/comments` | `account_id`, `post_id`, `text` (all required), `parent_id` |
| `list_conversations` | `GET /v1/inbox/conversations` | `account_id`, `platform` |
| `list_messages` | `GET /v1/inbox/messages` | `account_id`, `conversation_id` (both required) |
| `send_message` | `POST /v1/inbox/messages` | `account_id`, `conversation_id`, `text` (all required), `recipient_id` |
| `get_usage` | `GET /v1/usage` | none |
| `get_analytics` | `GET /v1/analytics` | `range`, `platform`, `account_id`, `profile`, `source` |
| `create_upload` | `POST /v1/media/uploads` | `purpose`, and `filename` with `size` for a direct upload |
| `get_upload` | `GET /v1/media/uploads/{id}` | `upload_id` |
| `render_slides` | `POST /v1/slides` | `slides` (required), `size`, `style`, `position`, `background`, `photos`, `brand` |

The forty-one tools, their arguments, descriptions and hints are the same on both servers.
The per-platform options (`x`, `instagram`, `tiktok`, `youtube`, `pinterest`) take the fields `docs/api.md` lists under Platform options; for example `{"instagram": {"image_shape": "square"}}` sends a feed image or carousel to Instagram cropped square from the centre.
The local server also takes `id` in place of `post_id` on `get_post` and `delete_post`, the name it used before.
Tool calls are metered and rate limited exactly like the API (see `docs/api.md`).
API errors come back as tool errors with the API's `code` and message, so the model can explain a quota or scope problem, or ask which profile you meant, instead of failing silently.

When a post fails, each failed delivery carries an `error_code` that says what to do (the table is in `docs/api.md` under Deliveries).
`reconnect` means the account's access has gone: `connect_account` with its `account_id` gives the person a link that signs it in again, and `retry_post` then sends the post to the accounts that failed, never to one it already reached.
A post or edit to such an account is refused up front with `reconnect_required`.
`list_events` reads the Logs page, for "what failed this week, and why".
A draft whose `unpublished.reason` is `no_plan` came due while the account had no plan; once there is one, `update_post` schedules or publishes it.
`connect_account` is for the person's own accounts: its link only works signed in to their Postatron account.
For someone with no Postatron login, such as a customer of an app built on Postatron, `create_profile` makes them a profile and `create_connect_session` a hosted link that connects an account into it; `get_connect_session` confirms what came of it (see `docs/api.md`, Connect your customers' accounts).

`create_post` takes an `idempotency_key`, sent as the API's `Idempotency-Key` header: a call that timed out or failed before the agent saw its answer can be made again with the same key and arguments, and it gets back the post the first call made instead of making a second.
The same key with different arguments is refused with `idempotency_key_reused`, and one sent while the first is still running with `idempotency_key_in_use`.

`update_post` with `queue` (a name or id) on its own moves a scheduled post into that queue's next free slot.

Webhooks are not MCP tools: they are set up once, in the dashboard, the API or the CLI (`postatron webhooks`).

A post to Pinterest is saved to a board: `pinterest.board`, by id or by name, or `pinterest.boards`, one per Pinterest account, for a post to several.
Left out, the account's default board is used (`default_board_id` in `list_accounts`).
An unknown board is refused, and the error lists the account's board names, so the agent can ask the person which one they meant; no board and no default gets the same list.
`list_pinterest_boards` lists them up front.
Pinterest takes `title` (up to 100 characters, by default the first line of `content`), `description` (up to 800, in place of `content`) and `link`, and needs an image, a carousel of up to five, or one video.
Only Pinterest business accounts can be connected; a free one will do.
`get_analytics` does not cover X or Pinterest.

## Comments, messages and automations

`list_inbox_posts` lists recent posts with their comment counts, read live from Instagram, Facebook, Threads and Bluesky, and `list_comments` reads one post's comments with their replies.
`list_conversations` and `list_messages` read direct messages on Instagram, Facebook Pages and Bluesky.
X is never read, because X bills every read; `accounts` in the answer says which accounts could not be read, and why.
`reply_to_comment` answers in public and `send_message` in a direct message, as the account, at once.
`create_automation` makes a comment-to-DM automation on an Instagram account or Facebook Page: anyone who comments one of its keywords is sent its reply by private message, once per comment, from then on.
It skips comments with swearing or slurs unless `skip_profanity` is `false`, and any comment containing one of its `exclude_words`.
All three reach real people, so the tool descriptions tell the agent to show the person the exact words and get their yes first, and they are marked destructive, so Claude asks before running them.
Instagram and Facebook let a business answer a direct message only within 24 hours of the person's last one.

## Account tools

`list_pinterest_boards` reads a Pinterest account's boards with the default marked, `create_pinterest_board` makes a public one (a name the account already has answers with that board), and `set_default_pinterest_board` chooses the board a post is saved to when it names none.
`get_tiktok_creator_info` asks TikTok what the creator may do right now (privacy levels, interactions turned off, the longest video), which the person should see and choose from before a direct post.
`move_account` moves an account into another profile, and `disconnect_account` disconnects it: posts still scheduled to it then fail on that account.
Only the account's owner can move or disconnect an account.

## Remote

Claude: Postatron is in Claude's connector directory. Open **Settings → Connectors → Browse connectors**, find Postatron and click **Connect**, or open https://claude.ai/directory/postatron.
Where the directory is not offered, use **Add custom connector** with the URL `https://api.postatron.com/mcp`.
Then sign in to Postatron and approve the connection.

Claude Code: the plugin connects the server and adds the Postatron skill, which teaches the agent the workflow (profiles, timezones, platform limits, confirming before publishing).

```
/plugin install postatron --marketplace henrwal/postatron-cli
```

Run it inside Claude Code in a terminal (v2.1.275 or later); it asks to add the Postatron marketplace, then installs.
The Claude desktop app has no `/plugin` command: there, add the connector URL above instead.

Or connect the server alone:

```bash
claude mcp add --transport http postatron https://api.postatron.com/mcp
```

Cursor: install the Postatron plugin from the Cursor Marketplace once it is listed, or add the server with one click:
[Add to Cursor](cursor://anysphere.cursor-deeplink/mcp/install?name=postatron&config=eyJ1cmwiOiJodHRwczovL2FwaS5wb3N0YXRyb24uY29tL21jcCJ9).
Cursor signs you in to Postatron the first time it uses it.

Gemini CLI: install the extension, which connects the server and adds the Postatron skill, then sign in.

```bash
gemini extensions install https://github.com/henrwal/postatron-cli
```

Then run `/mcp auth postatron` in Gemini CLI.

Either way, run `/mcp` in a session to sign in.

Any other client that supports remote MCP servers with OAuth 2.1 and dynamic client registration connects the same way.

## Local

### Install

Install from source with Go 1.23 or later:

```bash
go install github.com/henrwal/postatron-cli/cmd/postatron-mcp@latest
```

The binary lands in `$(go env GOPATH)/bin`; make sure that directory is on your `PATH`.
Or build from a checkout: `make build` produces `bin/postatron-mcp` and `bin/postatron`.

### Create an API key

1. Sign in at `https://postatron.com/dashboard/api`.
2. **New key**, name it (for example `Claude Desktop`), keep all four scopes or drop `posts:write` for a read-only agent.
3. Copy the key. It is shown once.

### Claude Desktop

1. Open Claude Desktop, then **Settings → Developer → Edit Config**.
   This opens `claude_desktop_config.json` (macOS: `~/Library/Application Support/Claude/claude_desktop_config.json`).
2. Add the server:

   ```json
   {
     "mcpServers": {
       "postatron": {
         "command": "postatron-mcp",
         "env": {
           "POSTATRON_API_KEY": "ptn_YOUR_KEY"
         }
       }
     }
   }
   ```

   If `postatron-mcp` is not on Claude's `PATH`, use the absolute path, for example `/Users/you/go/bin/postatron-mcp`.
3. Restart Claude Desktop.
   The tools icon shows `postatron` with forty-one tools.

### Claude Code

```bash
claude mcp add postatron -e POSTATRON_API_KEY=ptn_YOUR_KEY -- postatron-mcp
```

`claude mcp list` shows the server and `claude mcp remove postatron` drops it.

### Other clients

Any client that launches stdio MCP servers works the same way (Cursor, Windsurf, VS Code, Zed): command `postatron-mcp`, environment `POSTATRON_API_KEY`.

### Environment variables

| Variable | Purpose |
| --- | --- |
| `POSTATRON_API_KEY` | Required. The API key. |
| `POSTATRON_API_URL` | Optional. Overrides `https://api.postatron.com` (useful against a staging stack). |

Logs go to stderr; stdout carries the protocol and must stay clean.

## Worked example

> **You:** What have I got connected, and how many X posts have I got left?
>
> **Claude** calls `list_profiles` and `get_usage`, then answers: "Your Default profile has X (@henry) and LinkedIn; Acme has X (@acmehq) and Instagram. This month you've posted 42 times, 12 of them to X, so 288 of your 300 X posts are left; posts to the other platforms are unlimited."
>
> **You:** Schedule "New season, new shoes." with this photo to Acme's Instagram and X for Wednesday at 9am UK time.
>
> **Claude** calls `create_upload`, gives you the link, and once you say the photo is up, calls `create_post` with `{"content": "...", "platforms": ["instagram", "x"], "profile": "Acme", "media_ids": ["u_..."], "scheduled_at": "2026-09-09T08:00:00Z"}`.
>
> **You:** Actually cancel that.
>
> **Claude** calls `delete_post` with the id and reports `cancelled: true`.
>
> **You:** Turn our five spring care tips into a TikTok slideshow.
>
> **Claude** writes a hook and one tip a slide with you, calls `render_slides` with `{"photos": "spring flowers in a vase", "slides": [{"text": "5 ways to keep spring flowers fresh"}, {"text": "1. Cut the stems at an angle"}, ...]}`, which finds a matching set of free stock photos on Pixabay, shows you the slides, and once you are happy calls `create_post` with the returned `media_ids`.
>
> **You:** Post those to TikTok and Instagram too.
>
> **Claude** draws the slides again in the feed's 4:5 (`size: "feed"`) and makes one post, giving TikTok the portrait set and Instagram the feed set through `platform_media`: `{"platforms": ["tiktok", "instagram"], "platform_media": {"tiktok": {"media_ids": [...]}, "instagram": {"media_ids": [...]}}}`.
>
> **You:** Did yesterday's launch post go out everywhere?
>
> **Claude** calls `list_events` with `{"range": "24h", "status": "error"}`, finds the post failed on Instagram with `error_code` `reconnect`, calls `connect_account` with that `account_id` and gives you the link. Once you say it is done, it asks before calling `retry_post`, which sends the post to Instagram only.

Claude asks before running tools that publish, message people, change or delete (`create_post`, `update_post`, `retry_post`, `delete_post`, `delete_posts`, `update_queue`, `delete_queue`, `update_profile`, `delete_profile`, `create_automation`, `update_automation`, `delete_automation`, `reply_to_comment`, `send_message`, `set_default_pinterest_board`, `move_account`, `disconnect_account`) unless you have allowed them for the session.

Deleting a post that has already been published only removes it from Postatron: it stays live on the platforms, and the tool's answer says where.

## Team workspaces

On a team, the sign-in page asks whether to connect the agent to your own account or to the team's workspace.
In the workspace it sees only the profiles you were given, posts on the owner's plan, and what it does appears in the team's activity under your name.
It stops working if you leave the team; reconnect it to your own account then.

## Security notes

- With the remote server, no long-lived secret sits in a config file: access tokens expire and refresh tokens rotate on every use.
- With the local server, the key never leaves your machine except in the `Authorization` header to `api.postatron.com`.
- Give agents the narrowest scopes they need; a research agent only needs `posts:read`, `accounts:read` and `usage:read`.
- Revoke keys from the dashboard the moment a laptop or config file is lost.
- Scheduled posts need `scheduled_at` at least five minutes ahead; an agent that keeps proposing "now" gets a `validation_error` it can read and fix.
