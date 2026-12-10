---
name: postatron
description: Schedule, publish and manage social media posts through Postatron on X, LinkedIn, Instagram, Facebook, Threads, Bluesky, TikTok, YouTube and Pinterest, and read how they performed. Use when someone asks to post or schedule something to social media ("schedule this to LinkedIn and X tomorrow at 9am"), to see or cancel scheduled posts, to check whether a post went out, to look at engagement, reach or plan usage, to read or answer comments and DMs, to set up a comment-to-DM automation, or to turn text into a slideshow for a TikTok photo post or an Instagram carousel.
---

# Postatron

Postatron publishes one post to many social accounts, now or at a set time.
Accounts are grouped into **profiles**, usually one per brand or client, with at most one account per platform in each.

## Pick a way in

Use Postatron's MCP tools, such as `list_profiles` and `create_post`, from `https://api.postatron.com/mcp` or the local `postatron-mcp`.
If the person works in a terminal where the `postatron` CLI is already set up, its commands mirror the tools (see the table below); run them with `--json` so you read the API's own response.

If neither is set up, tell the person how to connect and stop:

- Claude: Settings → Connectors → Browse connectors, find Postatron and click Connect (or open https://claude.ai/directory/postatron), then sign in. Where the directory is not offered, add a custom connector with the URL `https://api.postatron.com/mcp`.
- Claude Code: `/plugin install postatron --marketplace henrwal/postatron-cli` (or `claude mcp add --transport http postatron https://api.postatron.com/mcp`), then `/mcp` to sign in.
- Cursor: install the Postatron plugin, or add the server at https://api.postatron.com/mcp in Cursor's MCP settings, and sign in when asked.
- Gemini CLI: `gemini extensions install https://github.com/henrwal/postatron-cli`, then `/mcp auth postatron`.
- Terminal: the CLI's setup is at https://github.com/henrwal/postatron-cli, and the REST API's reference at https://postatron.com/docs/api.

Never ask for the API key in the conversation, and never print it.

## Creating a post

Work through these in order.

1. **Find the accounts.** `list_profiles` (CLI `postatron list-profiles --json`) shows each profile with its accounts.
2. **Choose the profile.**
   - The person named a brand or client: pass it as `profile` (its name or id).
   - A requested platform has an account in more than one profile and nobody said which: ask. Do not guess; the API refuses the post anyway.
   - Only one profile has the platforms: no `profile` needed.
3. **Work out the time.**
   - "Add it to my queue", "whenever there's a slot" or a queue named: call `list_queues`, pass the queue's name as `queue`, and leave out `scheduled_at`. The post takes the queue's next free slot, which `list_queues` shows as `next_slot`. All its accounts must be in the queue's profile, and `platforms` means that profile's accounts when you give no `profile`. A paused queue takes nothing.
   - "Now", or no time given: omit `scheduled_at` and the post publishes immediately.
   - Otherwise build an RFC 3339 timestamp **with the person's UTC offset**, e.g. `2026-10-07T09:00:00+01:00`; the API converts it.
     Take the offset from the conversation, or from `date +%z` on their machine. If you cannot tell their timezone, ask.
   - "Tomorrow" means tomorrow in their timezone, not in UTC.
   - It must be at least 5 minutes ahead.
4. **Check the content.** See the limits below. Instagram and TikTok need an image or video, YouTube a video, and Pinterest an image or video saved to a board.
5. **Attach media** if there is any; see Media.
6. **Add platform options** when the person asks for them; see Platform options.
7. **Confirm when anything was inferred.** If you chose the profile, account or time yourself, or the post goes out immediately, show the text, the accounts as `@handle on Platform`, and the time in the person's timezone, then wait for a yes. A fully specified request to schedule can go straight through.
8. **Create it**, then report the post id, the accounts, the time in their timezone and its status. Mention that a scheduled post can be cancelled until it publishes.

### Example: "schedule this to LinkedIn and X tomorrow at 9am"

1. `list_profiles`: LinkedIn and X are both in Default only.
2. The person is in London, on BST (+01:00), and today is 6 October 2026, so the time is `2026-10-07T09:00:00+01:00`.
3. The text is 214 characters: under X's 280.
4. Everything was specified, so create it:

```json
{ "content": "...", "platforms": ["linkedin", "x"], "scheduled_at": "2026-10-07T09:00:00+01:00" }
```

CLI:

```bash
postatron create-post --json --content "..." --platforms linkedin,x --scheduled-at 2026-10-07T09:00:00+01:00
```

5. Reply: "Scheduled for 9:00 tomorrow (Wed 7 Oct) on LinkedIn (@henry-wallis) and X (@henrwalli). Post id `0AbC...`; say if you want it cancelled."

## Content limits

| Platform | Characters | Media |
| --- | --- | --- |
| X | 280 (25,000 for X Premium accounts) | optional |
| Bluesky | 300 | optional |
| Threads | 500 | optional |
| LinkedIn | 3,000 | optional |
| Facebook | 63,206 | optional |
| Instagram | 2,200 | an image or a video, required |
| TikTok | 2,200 (a photo post's description 4,000) | an image or a video, required |
| YouTube | | a video, required |
| Pinterest | 800 (the Pin's description) | an image, two to five for a carousel, or one video, required |

When one text is too long for one platform, say which and offer a shorter version for it as a separate post, rather than cutting it silently.

## Media

- **A public https URL** (a page the person linked, a CDN file): pass it in `media_urls`. Postatron downloads it.
- **A file on this computer, where you can run commands** (slides you made, a photo in a folder): upload it yourself. With the CLI, `postatron upload <file>...` prints each id. Otherwise call `create_upload` with `filename` and `size` (its exact length in bytes), PUT the bytes to `put_url` with exactly `put_headers` (`curl -X PUT -H ... --data-binary @file "<put_url>"`), and call `get_upload`, which answers `READY`. Never drive a browser to upload a file.
- **A file on the person's device**, or one only you can see: you cannot send the bytes. Call `create_upload` (CLI `postatron create-upload --purpose "..."`), give the person the `upload_url`, and wait for them to say it is done. Then `get_upload` must show `READY`; pass its id in `media_ids`. Ask them to tell you when they have uploaded rather than polling.
- Up to 35 items per post, all images or one video; never a mix. Each platform takes its own number of images: TikTok 35, LinkedIn 20, Instagram and Facebook 10, Pinterest 5, X and Bluesky 4, Threads 1.
- **A slideshow** (a TikTok photo post or a carousel of text slides): write the slides with the person, a hook first and one point a slide, then call `render_slides` (CLI `postatron render-slides`). For photos behind the words, use theirs (`image_id` from `attach_file`, or `image_url`) or pass `photos`, a short search such as "cosy morning coffee", to find a matching set of free stock photos on Pixabay; give the last slide its own `background` to keep a call to action plain. When they want their logo or web address on the slides, pass `brand` (`text`, and `logo_url` or `logo_id`), which draws it small at the foot of every slide. Show them the slides before posting, saying stock photos are from Pixabay, and pass the returned `media_ids` to `create_post` in order. Emoji cannot be drawn, so put them in the caption.

## Platform options

`create_post` and `update_post` take `x`, `instagram`, `tiktok`, `youtube` and `pinterest` objects for what only that platform has.
Use them when the person asks; never add one they did not ask for.

- **X thread**: "make it a thread" means `x.thread`, a list of `{content}` for the tweets after the first, each within 280 characters. Each tweet counts against the plan's monthly X post cap as its own post, so say how many. A thread cannot go into a Community.
- **X poll**: `x.poll` with 2 to 4 `options` of up to 25 characters and `duration_minutes` (default a day). A poll cannot have media.
- **Who can reply on X**: `x.reply_settings` is `following`, `mentioned_users`, `subscribers` or `verified`.
- **Different wording per platform**: `x.content` replaces the text on X, `instagram.caption` on Instagram. Use these rather than separate posts.
- **Instagram**: `post_type` (`reel`, `story`, `carousel`, `feed`), `first_comment` (hashtags often go here), `collaborators` (up to 3 usernames), `trial_reel` (`manual` or `performance`), `image_shape` (`square`, `portrait` or `landscape`, cropped from the centre; left out, an image keeps its shape unless Instagram would refuse it).
- **TikTok**: before a direct post, call `get_tiktok_creator_info` for the account and offer only the privacy levels it lists, say which interactions the creator has turned off, and check the video is no longer than `max_video_duration_sec`. `title` is a video's caption (up to 2,200) or a photo post's title (up to 90), and `description` a photo post's text (up to 4,000). To publish directly, TikTok needs `privacy`, `disable_comment`, `commercial_content` and `music_usage_confirmed`, plus `disable_duet` and `disable_stitch` for a video; `auto_add_music` (photos) and `ai_generated` are optional. Ask the person for privacy and the commercial disclosure, and show them TikTok's declaration, "By posting, you agree to TikTok's Music Usage Confirmation" (with branded content, "...TikTok's Branded Content Policy and Music Usage Confirmation"), before setting `music_usage_confirmed`; never choose those for them. `draft: true`, or leaving `tiktok` out, sends the post to their TikTok inbox to finish in the app instead; a draft takes only `title` and `description` on photos, and nothing on a video.
- **YouTube**: `title` (up to 100 characters, defaults to the first line), `description` (replaces the text), `privacy` (`public` by default, `unlisted` or `private`), `made_for_kids`, `tags`, `category_id` and `thumbnail_url`. YouTube asks every uploader whether a video is made for kids: ask the person rather than choosing. No `<` or `>` in a title or description. `first_comment` is not available on YouTube yet and is refused, so leave it out. A custom thumbnail needs a verified channel; if it is refused the video still goes up, and the delivery is `published` with `warning: true` and an `error` saying why.
- **Pinterest**: every Pin is saved to a board: `pinterest.board`, by the board's name or id, or `pinterest.boards` (each account id to its board) for several Pinterest accounts. Use the board the person named. If they named none, the account's default board is used when it has one (`default_board_id` in `list_accounts`); otherwise ask. An unknown board is refused and the error lists the account's boards (`details.boards`), so offer those names rather than guessing; no board and no default gets the same list. `title` (up to 100 characters, by default the first line of the text), `description` (up to 800, replacing the text) and `link` (where the Pin leads) are optional. Only Pinterest business accounts can be connected; a free one will do.

`update_post` replaces one platform's options as a whole: send the full set you want, or `{}` to clear them.

## Queues

`create_queue` sets up weekly slots for a profile: a `name`, an IANA `timezone` (ask if you do not know it) and `slots` of `{day, time}`, day 0 for Sunday to 6 for Saturday.
`update_queue` changes a queue by name or id, and `active: false` pauses it.
New `slots` or `timezone` leave the posts already in the queue at their times; pass `move_posts: true` to move them onto the new slots, and report the `rescheduled` counts back.
`delete_queue` removes one; posts it placed stay scheduled.
To move a post that is already scheduled into a queue ("put it in my weekday queue instead"), call `update_post` with `queue` alone, the queue's name or id: it takes that queue's next free slot.
The queue must be active and in the post's profile, and `queue` goes on its own; change the text or accounts in a separate `update_post`.

## Comments and direct messages

`list_inbox_posts` lists recent posts with their comment counts, read live from Instagram, Facebook, Threads and Bluesky; `list_comments` reads one post's comments, with the account and the post's id from that list (the platform's id, not a Postatron post id).
`list_conversations` and `list_messages` read direct messages on Instagram, Facebook Pages and Bluesky.
X is never read, because X bills every read.
`accounts` in the answer says which accounts could not be read, and why; report that rather than saying an account has no comments.

`reply_to_comment` (public, as the account) and `send_message` (a direct message) reach real people the moment they run.
**Before either, show the person the exact words and where they go (the comment or the person they answer, and the account they come from), and wait for their yes.**
Draft a reply when asked, but never send one they have not seen, and never reply to several comments or people in one go without showing each.
Instagram and Facebook let a business answer a direct message only within 24 hours of the person's last one; a later reply is refused with `platform_error`.

## DM automations

A comment-to-DM automation watches an Instagram account or Facebook Page: anyone who comments one of its keywords on the account's posts is sent its reply by private message, once per comment, for comments made from then on.
`list_automations` shows each one with its keywords, what it skips, reply, whether it is on, how many comments matched and how many DMs went out, and `limit`, how many the plan includes (switched-off ones counted).
**`create_automation` sends real messages to real people, possibly many of them: show the person the account, the keywords and the exact reply, and get their yes before creating it.**
Keywords (1 to 10, each up to 80 characters) are matched anywhere in a comment, ignoring case, so a short or common word such as "hi" will match far more than they expect; say so.
The reply is up to 900 characters, in the person's own words.
A comment containing any of `exclude_words` gets no DM even with a keyword in it; use it when the person names words they never want rewarded ("not if they say scam").
`skip_profanity` (on unless set to `false`) also skips swearing and slurs; mention it when creating one, since abusive comments with the keyword will go unanswered.
`update_automation` changes the keywords, reply or exclusions, or switches it off and on with `enabled`; confirm a new reply's words first.
`delete_automation` stops it at once; DMs it already sent stay sent.

## Pinterest boards

`list_pinterest_boards` shows a Pinterest account's boards, read from Pinterest, with the default marked; use it to offer the person their boards rather than guessing a name.
`create_pinterest_board` makes a public board; a name the account already has answers with that board, and a new board becomes the default when the account has none.
`set_default_pinterest_board` chooses where a post goes when it names no board; confirm it first, since every later post without a board goes there.

## Moving or disconnecting an account

`move_account` moves a connected account into another profile, which must not already have an account on that platform.
Queues and scheduled posts follow profiles, so confirm with the person first.
`disconnect_account` removes an account from Postatron. Nothing on the platform changes, but posts still scheduled to it fail on that account when they come due, and connecting it again needs the person to sign in.
Check `list_posts` with `status: scheduled` first, tell the person what will fail, and get their yes.
Only the account's owner can do either; a team member's connection is refused with `workspace_forbidden`.

## Everything else

| Task | MCP tool | CLI |
| --- | --- | --- |
| What is connected | `list_profiles`, `list_accounts` | `list-profiles`, `list-accounts` |
| Their posting queues and next free slots | `list_queues` | `list-queues` |
| What is scheduled | `list_posts` with `status: scheduled` | `list-posts --status scheduled` |
| Did it go out | `get_post` | `get-post <id>` |
| What failed recently, and why | `list_events` with `status: error` (`range` 24h, 7d, 30d or 90d) | `list-events --status error` |
| Send a failed post again | `retry_post` | `retry-post <id>` |
| Change a draft or scheduled post (text, time, add or drop accounts) | `update_post` | `update-post <id>` |
| Their drafts | `list_posts` with `status: draft` | `list-posts --status draft` |
| Send a draft out | `update_post` with `publish_now: true` or `scheduled_at` | `update-post <id> --publish-now` |
| Cancel or delete a post | `delete_post` | `delete-post <id>` |
| Delete several posts | `delete_posts` | `delete-posts <id>...` |
| Set up or change a queue | `create_queue`, `update_queue`, `delete_queue` | `create-queue`, `update-queue`, `delete-queue` |
| Connect a social account | `connect_account` | `connect-account <platform>` |
| Sign an account in again | `connect_account` with `account_id` | `connect-account --account-id <id>` |
| Make, rename or delete a profile (one per brand or client) | `create_profile`, `update_profile`, `delete_profile` | `create-profile`, `rename-profile`, `delete-profile` |
| Let someone with no Postatron login (an app's own customer) connect an account | `create_connect_session`, then `get_connect_session` to confirm | `create-connect-session`, `get-connect-session` |
| Move a scheduled post into a queue | `update_post` with `queue` | `update-post <id> --queue <queue>` |
| Read comments on recent posts | `list_inbox_posts`, then `list_comments` | `list-inbox-posts`, `list-comments <post-id> --account-id <id>` |
| Answer a comment (confirm the words first) | `reply_to_comment` | `reply-to-comment <post-id>` |
| Read direct messages | `list_conversations`, then `list_messages` | `list-conversations`, `list-messages <conversation-id> --account-id <id>` |
| Answer a direct message (confirm the words first) | `send_message` | `send-message <conversation-id>` |
| Comment-to-DM automations | `list_automations`, `create_automation`, `update_automation`, `delete_automation` | `list-automations`, `create-automation`, `update-automation`, `delete-automation` |
| A Pinterest account's boards | `list_pinterest_boards`, `create_pinterest_board`, `set_default_pinterest_board` | `list-pinterest-boards`, `create-pinterest-board`, `set-default-pinterest-board` |
| What TikTok lets a creator post now | `get_tiktok_creator_info` | `get-tiktok-creator-info <id>` |
| Move an account to another profile | `move_account` | `move-account <id> <profile>` |
| Disconnect an account | `disconnect_account` | `disconnect-account <id>` |
| How posts are doing | `get_analytics` (`range` 7d, 30d, 90d or 365d; optional `profile`, `platform`) | `get-analytics` |
| X posts left this month (other posts are unlimited) | `get_usage` | `get-usage` |

- A post's `deliveries` hold one entry per account: `published` with a `url`, or `failed` with an `error` and an `error_code`. Report failures account by account; a post can be `partial`. A `published` delivery with `warning: true` went out, and its `error` is about something after it, such as a first comment; do not call it a failure.
- A post that comes back with `warnings` was saved, but an account would publish more that day than its platform allows an app to (Instagram 50, Threads 250, TikTok about 15, LinkedIn about 50), so some would fail. Tell the person, and offer to spread them out with `update_post`.
- A draft with `unpublished.reason` `no_plan` came due while the account had no plan and went back to the drafts. Once there is a plan, offer to schedule or publish it with `update_post`.
- Analytics: YouTube's numbers are in the per-platform totals, but YouTube's policies keep them out of engagement rates and `top_posts`. Each account is read at most once an hour, so asking again sooner gives the same numbers (`next_sync_at` says when they refresh).

## When a post failed

Read each failed delivery's `error_code`, then:

| `error_code` | What to do |
| --- | --- |
| `reconnect` | The account's access has gone. Call `connect_account` with its `account_id`, give the person the `connect_url`, wait for them to say it is done, then offer `retry_post`. |
| `rate_limited` | The platform asked to slow down. Offer `retry_post` later, not straight away. |
| `platform_unavailable`, `postatron` | Offer `retry_post`. |
| `media_rejected`, `validation` | A retry sends the same post and fails the same way. Say what the `error` asks for and offer a new post with the change. |
| `policy`, `unknown` | Read the `error` to the person; it says what would change it. |

`retry_post` sends the post again only to the accounts it failed on, never to one it already reached, and is not counted against the X caps again. Pass `account_ids` to retry some of them. It publishes at once, so confirm first.
A post or edit to an account that cannot post is refused up front with `reconnect_required`: `details.account_ids` names the accounts, and `connect_account` with each `account_id` fixes it.
- When the person adds to a post they already scheduled ("put it on Instagram too"), use `update_post` with `add_platforms`, not a second `create_post`: it stays one post, edited and cancelled as one.
- "Submit my draft to LinkedIn": find it with `list_posts` and `status: draft`, then `update_post` with `add_platforms: ["linkedin"]` and `publish_now: true` (or `scheduled_at` for later). If more than one draft could be the one, show them and ask. Confirm before publishing now: it goes to their real account.
- When a platform they ask for is not connected, call `connect_account` and give them the `connect_url`. Nothing is connected until they finish signing in there, so wait for them to say so, then check with `list_accounts`.
- `delete_post` cancels a draft or scheduled post. On a published post it only removes it from Postatron: **it stays live on the platform**. Say so plainly before deleting one, and after, so nobody thinks it has gone from X or Instagram. A post publishing now, or due within two minutes, cannot be deleted.
- `get_post` says who made a post (`created_by`), who last changed it (`updated_by`) and which queue placed it (`queue`). In a team they can be different people.
- Analytics has no X or Pinterest numbers: X charges per read, so Postatron does not fetch them, and Pinterest analytics are not available yet. A metric a platform does not report is `null`; say "not reported", not zero.

## Errors

| Code | What to do |
| --- | --- |
| `validation_error` | Read the message; it names the field. Fix it and retry, or ask. A message listing profiles means pick one, or ask. |
| `quota_exceeded` | Stop and tell the person which of their plan's limits it is. Do not retry. Posts are unlimited except on X: if `details.resource` is `x_posts`, this month's X posts are used up, so offer to post to the other platforms without X; if it is `x_link_posts`, only X posts with a link are capped, so offer to post to X without the link, or to the other platforms. |
| `rate_limited` | Wait for the seconds in `retry_after` (or the `Retry-After` header), then retry once. |
| `unauthorized`, `insufficient_scope` | The key or connection is missing a permission. Tell the person; do not retry. |
| `subscription_required` | The account has no active plan, so nothing can be posted or read. Tell the person and give them the plans link from the message; do not retry. |
| `plan_upgrade_required` | The plan does not include it (webhooks are Growth and Scale only). Tell the person which plans do, from `details.plans`, and give them the plans link; do not retry. |
| `workspace_forbidden` | The key or connection works in a team they are no longer on. Tell them to reconnect, or make a key in their own account. |
| `reconnect_required` | An account cannot post until it is signed in again. Call `connect_account` with each id in `details.account_ids`, give the person the link, and try again once they say it is done. |
| `conflict` | The post is not in a state for that: it already started publishing, or (for `retry_post`) nothing on it failed. For `move_account`, the profile already has an account on that platform. Read the message and tell the person. |
| `platform_error` | The platform failed or refused while reading or answering comments and messages, listing boards or reading TikTok's options; the message says more when the platform did. Try once more in a moment, then tell the person. |

## Do not

- Post to test anything. Every post is real and public on the person's accounts.
- Send a comment reply or a direct message, or create an automation, that the person has not seen word for word and agreed to. They reach real people at once.
- Retry a `create_post` that may have succeeded (a timeout, for example). Check `list_posts` first, or you publish twice. To send a failed post again, use `retry_post`, never a second `create_post`.
- Invent account ids or profile names. Use what `list_profiles` returns.
