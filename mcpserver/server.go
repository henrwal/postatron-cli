// Package mcpserver exposes the public API operations as MCP tools: one tool
// per endpoint, with the same names, arguments, descriptions and hints as the
// remote server at https://api.postatron.com/mcp (cmd/api/v1/mcp.go in the
// backend). Change both together.
package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/henrwal/postatron-cli/apiv1"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Version is reported to MCP clients in serverInfo.
// Overridden at release time with -ldflags "-X ...mcpserver.Version=v1.2.3".
var Version = "1.0.0"

// Tool names, kept identical to the CLI commands (with underscores).
const (
	ToolCreatePost     = "create_post"
	ToolListPosts      = "list_posts"
	ToolGetPost        = "get_post"
	ToolDeletePost     = "delete_post"
	ToolDeletePosts    = "delete_posts"
	ToolUpdatePost     = "update_post"
	ToolRetryPost      = "retry_post"
	ToolListEvents     = "list_events"
	ToolConnectAccount = "connect_account"
	ToolListAccounts   = "list_accounts"
	ToolListProfiles   = "list_profiles"
	ToolListQueues     = "list_queues"
	ToolCreateQueue    = "create_queue"
	ToolUpdateQueue    = "update_queue"
	ToolDeleteQueue    = "delete_queue"
	ToolGetUsage       = "get_usage"
	ToolGetAnalytics   = "get_analytics"
	ToolCreateUpload   = "create_upload"
	ToolGetUpload      = "get_upload"
	ToolRenderSlides   = "render_slides"

	ToolCreateProfile        = "create_profile"
	ToolUpdateProfile        = "update_profile"
	ToolDeleteProfile        = "delete_profile"
	ToolCreateConnectSession = "create_connect_session"
	ToolGetConnectSession    = "get_connect_session"

	ToolListAutomations  = "list_automations"
	ToolCreateAutomation = "create_automation"
	ToolUpdateAutomation = "update_automation"
	ToolDeleteAutomation = "delete_automation"

	ToolListInboxPosts    = "list_inbox_posts"
	ToolListComments      = "list_comments"
	ToolReplyToComment    = "reply_to_comment"
	ToolListConversations = "list_conversations"
	ToolListMessages      = "list_messages"
	ToolSendMessage       = "send_message"

	ToolListPinterestBoards      = "list_pinterest_boards"
	ToolCreatePinterestBoard     = "create_pinterest_board"
	ToolSetDefaultPinterestBoard = "set_default_pinterest_board"
	ToolGetTikTokCreatorInfo     = "get_tiktok_creator_info"
	ToolMoveAccount              = "move_account"
	ToolDisconnectAccount        = "disconnect_account"
)

// Descriptions, word for word the remote server's.
const (
	descListAccounts = "List the social accounts connected to this Postatron account, with the id needed to post to each one and the profile it belongs to."
	descListProfiles = "List profiles and the accounts in each. A profile groups connected accounts, usually one per brand or client, " +
		"with at most one account per platform. Pass a profile's name to create_post, list_posts or get_analytics to work with that brand only."
	descListQueues = "List posting queues: weekly time slots per profile, each with its next free slot (next_slot). " +
		"Pass a queue's name to create_post as queue to schedule a post into that slot instead of choosing a time."
	descCreatePost = "Publish a post now, schedule it, or add it to a queue. Omit scheduled_at and queue to publish immediately. " +
		"Instagram and TikTok need an image or a video, YouTube a video, and Pinterest an image or a video and a board. Posts are not capped, except on X: each tweet counts against the plan's monthly X post cap, and one with a link against its smaller X link cap. " +
		"To give platforms differently shaped media, such as portrait slides for TikTok and feed slides for Instagram, make one post with platform_media rather than a post per platform. " +
		"An account that needs reconnecting is refused with reconnect_required; give the person connect_account's link for it."
	descListPosts = "List posts, most recent first, filtered by status, platform, profile or date. A draft with unpublished.reason no_plan came due while the account " +
		"had no plan and went back to the drafts; once there is a plan, schedule or publish it with update_post."
	descGetPost = "Fetch one post by id, with each account's status and link. A failed delivery has error and error_code (reconnect, rate_limited, platform_unavailable, " +
		"media_rejected, policy, validation, postatron or unknown); a published one with warning true went out, and error says what did not go with it."
	descDeletePosts = "Delete up to 100 posts at once, as delete_post does each: published posts are only removed from Postatron and stay on the platforms. " +
		"Every id comes back in deleted or failed, with the reason."
	descCreateQueue = "Create a posting queue: weekly time slots for one profile. Posts added to it with create_post's queue go out in its next free slot."
	descUpdateQueue = "Change a queue's name, slots, timezone or profile, or pause or resume it. Posts it has already placed keep their times, " +
		"unless move_posts is true with new slots or a new timezone: then its upcoming posts take the new slots in order, except ones given a time of their own."
	descDeleteQueue = "Delete a queue. Posts it has already placed stay scheduled at their times."
	descDeletePost  = "Delete a post from Postatron. A scheduled post or draft is cancelled and never goes out. A published post is only removed from Postatron: " +
		"it stays live on the platforms and the person has to delete it there, so tell them. A post publishing now, or due within two minutes, cannot be deleted."
	descUpdatePost = "Change a draft or scheduled post: its text, its time, or the accounts it goes to. Use add_platforms (e.g. [\"instagram\"]) when the person wants a post they already have on another platform too, " +
		"rather than a second create_post, so it stays one post. A draft (list_posts with status draft) goes out with scheduled_at or publish_now; otherwise it stays a draft. " +
		"queue moves a scheduled post into another queue's next free slot. publish_now posts to the person's real accounts at once, so confirm first. X accounts added, or a link added to a post to X, count against the monthly X caps like a new post. Instagram, TikTok and Pinterest need the post to have an image or a video, and Pinterest a board."
	descRetryPost = "Send a failed or partial post again to the accounts it failed on. An account it already published to is never posted to twice. " +
		"Check each failed delivery's error_code (get_post) first: reconnect needs connect_account with that account_id before a retry, rate_limited may need a wait, " +
		"and media_rejected or validation will fail the same way, since a retry sends the same post. It posts to the person's real accounts, so confirm first. " +
		"Retries do not count against the monthly X caps again."
	descConnectAccount = "Get a link that connects one of the person's social accounts to Postatron, or signs one in again whose access has gone. Give them the connect_url: " +
		"it opens Postatron and starts that platform's sign-in. Nothing changes until they finish there, so wait for them to say it is done, then call list_accounts. " +
		"Use it when they ask to post somewhere that is not connected yet, and with account_id when an account says reconnect_required or a delivery failed with error_code reconnect."
	descCreateUpload = "Get somewhere to put a photo or video that is not already on the public internet. " +
		"If the file is on a computer where you can run commands, pass filename and size (its exact length in bytes): the answer has put_url and put_headers, and one PUT of the file's bytes uploads it (curl -X PUT, an -H for each header, --data-binary @file, put_url); then call get_upload, which checks the file and answers READY. Do this for each file, rather than opening a browser. " +
		"Otherwise give the person the upload_url, wait for them to say they have uploaded it, and check with get_upload. Either way, pass the id to create_post as media_ids."
	descRenderSlides = "Draw slides for a slideshow, a TikTok photo post or an Instagram carousel: each slide is its words in large type on a photo or a plain colour, sized to fit. " +
		"Write short slides with the person (a hook first, then one point a slide, a line or two each, at most 300 characters). " +
		"For photos, use the person's own (image_url, or image_id from attach_file or create_upload) or find free stock photos: photos is a search for the whole slideshow, such as \"cosy morning coffee\", which finds a set that looks like one shoot, and a slide's photo is a search for that slide alone; a slide with its own background stays a plain colour, as suits a closing call to action. " +
		"brand puts a logo (logo_url, or logo_id from attach_file or create_upload), a short line such as the web address, or both, small at the foot of every slide below the words; use it when the person wants their logo or address on the slides. " +
		"It returns media_ids in order and a url for each slide: show the person the slides, saying stock photos are from Pixabay, and once they are happy pass media_ids to create_post. " +
		"A post takes up to 35 slides on TikTok, 20 on LinkedIn, 10 on Instagram and Facebook, 5 on Pinterest, and 4 on X and Bluesky. For TikTok and the Instagram feed together, draw the slides twice (size portrait, then feed) and pass each set to its platform in one create_post's platform_media. Emoji can't be drawn, so put them in the caption. Nothing is posted."
	descGetUpload  = "Report whether the person has uploaded their file yet. Status is PENDING until they do and READY afterwards. Do not poll in a tight loop: ask them to tell you when they are done."
	descListEvents = "The account's event log, newest first, as the dashboard's Logs page shows it: each post's outcome on every account (a failure with its error_code), " +
		"accounts connected, disconnected or needing a reconnect, and API or MCP calls that changed something or were refused. " +
		"Use it to find what failed recently and why; retry_post sends a failed post again."
	descGetAnalytics = "How the user's posts and accounts are performing over the last 7, 30, 90 or 365 days: engagement rate, " +
		"reach, followers, totals per platform, the best posts, and any account that needs reconnecting. " +
		"Metrics a platform does not report come back as null. X and Pinterest are not included. YouTube's numbers are in the per-platform totals as YouTube reports them, " +
		"but YouTube's policies keep them out of engagement totals, rates and top_posts. Each account is read at most once an hour (last_sync_at, next_sync_at)."
	descGetUsage = "This month's usage: posts per platform, which are not capped, and how much of the plan's monthly X post and X link post caps is used (x_posts, x_link_posts), with the account allowance and rate limits."

	descCreateProfile = "Create a profile: a group of connected accounts for one brand or client, holding at most one account per platform. " +
		"An app that lets its own customers connect their accounts makes one per customer, then calls create_connect_session for it. " +
		"Plans limit how many profiles an account can have."
	descUpdateProfile        = "Rename a profile. Its accounts, posts and queues stay as they are."
	descDeleteProfile        = "Delete a profile with no accounts in it. Disconnect or move its accounts in the dashboard first; the Default profile cannot be deleted."
	descCreateConnectSession = "Create a hosted connect link, so someone with no Postatron login, such as a customer of the person's own app, can connect one of their social accounts into a profile. " +
		"Send them to the url: Postatron's page says who is asking, runs the platform's sign-in, then sends them to redirect_url with status=connected and account_id (or status=error) in the query. " +
		"The link works until an account is connected through it, or it expires (an hour by default). To connect the person's own account, use connect_account instead."
	descGetConnectSession = "Check a hosted connect link from create_connect_session: pending until an account is connected through it, then connected with that account, or expired. " +
		"Use it to confirm what a redirect said, since anyone can type a query string."

	descListAutomations = "List comment-to-DM automations: when someone comments a keyword on a post of an Instagram account or Facebook Page, Postatron sends them the reply by private message, once per comment. " +
		"Each shows its keywords, what it skips (exclude_words, skip_profanity), reply, whether it is on, how many comments matched and how many DMs went out, and limit is how many the plan includes."
	descCreateAutomation = "Create a comment-to-DM automation on an Instagram account or Facebook Page: anyone who comments one of the keywords on its posts is sent the reply by private message, once per comment, " +
		"for comments made from now on. It sends real messages to real people, so show the person the keywords and the exact reply and get their yes first. " +
		"A comment containing any of exclude_words, or swearing or a slur while skip_profanity is on (the default), gets no DM even with a keyword in it. " +
		"The plan caps how many an account has, paused ones counted; list_automations gives the limit."
	descUpdateAutomation = "Change an automation's keywords, reply or what it skips (exclude_words, skip_profanity), or switch it on or off (enabled). Anything left out keeps its value. A changed reply goes to people who comment from now on, so confirm the new words with the person."
	descDeleteAutomation = "Delete an automation. It stops answering comments at once; DMs it already sent stay sent."

	descListInboxPosts = "List recent posts on the connected accounts with their comment counts, read live from the platforms: the way into list_comments. " +
		"Comments can be read on Instagram, Facebook, Threads and Bluesky; accounts says which accounts could not be read, and why. X is never read."
	descListComments   = "Read the comments on one post, with their replies, live from the platform. is_own marks comments the account itself wrote."
	descReplyToComment = "Reply publicly to a comment, or comment on the post, as the account. It is published at once for everyone to see, so show the person the exact reply and get their yes before sending. " +
		"Works on Instagram, Facebook, Threads and Bluesky."
	descListConversations = "List direct-message conversations on the connected accounts, newest first, read live: Instagram, Facebook Pages and Bluesky. accounts says which could not be read, and why."
	descListMessages      = "Read the messages in one conversation, oldest first. from_me marks the account's own messages and automated the ones a Postatron automation sent."
	descSendMessage       = "Reply in a direct-message conversation as the account. It is delivered at once, so show the person the exact message and get their yes before sending. " +
		"Instagram and Facebook let a business reply only within 24 hours of the other person's last message."

	descListPinterestBoards      = "List a Pinterest account's boards, read from Pinterest, with the default board marked. Pass a board's name or id to create_post's pinterest.board."
	descCreatePinterestBoard     = "Create a public board on a Pinterest account. A name the account already has answers with that board. A new board becomes the account's default when it has none."
	descSetDefaultPinterestBoard = "Choose the board a Pinterest account's Pins are saved to when a post names none."
	descGetTikTokCreatorInfo     = "What TikTok lets this creator do right now: the privacy levels they may choose, the interactions (comments, duet, stitch) they have turned off, and the longest video they may post. " +
		"Show these to the person and let them choose before create_post publishes to TikTok directly."
	descMoveAccount       = "Move a connected account into another profile (brand). A profile holds one account per platform. Queues and scheduled posts follow profiles, so confirm with the person first. Only the account's owner can do this."
	descDisconnectAccount = "Disconnect a social account from Postatron. Nothing on the platform changes, but posts still scheduled to it will fail when they come due, and connecting it again needs the person to sign in (connect_account). " +
		"Confirm with the person first. Only the account's owner can do this."
)

// CreatePostInput is the create_post tool input.
type CreatePostInput struct {
	Content        string                              `json:"content" jsonschema:"The post text."`
	AccountIDs     []string                            `json:"account_ids,omitempty" jsonschema:"Social account ids from list_accounts or list_profiles."`
	Platforms      []string                            `json:"platforms,omitempty" jsonschema:"Alternative to account_ids: post to the account on each of these platforms in profile, e.g. [\"x\", \"linkedin\"]."`
	Profile        string                              `json:"profile,omitempty" jsonschema:"A profile name or id from list_profiles. Needed with platforms when a platform has accounts in more than one profile; if you are not sure which brand the person means, ask rather than guess."`
	ScheduledAt    string                              `json:"scheduled_at,omitempty" jsonschema:"RFC 3339 timestamp to publish at. Omit to publish now."`
	Queue          string                              `json:"queue,omitempty" jsonschema:"A queue name or id from list_queues: the post goes out in that queue's next free slot instead of at scheduled_at. Its accounts must be in the queue's profile, which is also what platforms means when profile is omitted."`
	MediaURLs      []string                            `json:"media_urls,omitempty" jsonschema:"Public https URLs of images or video to attach, at most 10. They must be reachable from the open internet."`
	MediaIDs       []string                            `json:"media_ids,omitempty" jsonschema:"Upload ids from create_upload, for files the person picked in their browser, or from render_slides. Use this for anything on their own device. Up to 35 images or one video across media_ids and media_urls, and no more images than each platform takes: TikTok 35, LinkedIn 20, Instagram and Facebook 10, Pinterest 5, X and Bluesky 4, Threads 1."`
	X              *apiv1.XOptions                     `json:"x,omitempty" jsonschema:"X-only options: a thread, a poll, who can reply, a Community, X-only text. content (X-only text), thread (replies under the first tweet, each with content and optional media_urls or media_ids), community (id or link), share_with_followers, reply_settings (following, mentioned_users, subscribers or verified), long_post (Premium only), poll (options and duration_minutes; no media with a poll)."`
	Instagram      *apiv1.InstagramOptions             `json:"instagram,omitempty" jsonschema:"Instagram-only options: post_type (auto, feed, story, reel or carousel), caption (Instagram-only text), first_comment, collaborators (up to 3 usernames), user_tags, ai_generated, trial_reel (manual or performance, reels only), image_shape (original, square, portrait or landscape; feed images and carousels)."`
	TikTok         *apiv1.TikTokOptions                `json:"tiktok,omitempty" jsonschema:"TikTok settings. With privacy the post is published directly, and TikTok needs disable_comment, commercial_content and music_usage_confirmed, plus disable_duet and disable_stitch for a video. Ask the person for these rather than choosing them. With draft, or with no tiktok block, it goes to the creator's TikTok inbox to finish in the app. title is a video's caption (up to 2200, replacing content) or a photo post's title (up to 90); description is a photo post's text (up to 4000); privacy is public_to_everyone, mutual_follow_friends, follower_of_creator or self_only. music_usage_confirmed is the person accepting TikTok's declaration: show them \"By posting, you agree to TikTok's Music Usage Confirmation\" (with branded_content: \"...TikTok's Branded Content Policy and Music Usage Confirmation\") and never agree for them."`
	YouTube        *apiv1.YouTubeOptions               `json:"youtube,omitempty" jsonschema:"YouTube options: title (up to 100 characters, no < or >; default the first line of content), description (replaces content, up to 5000 bytes, no < or >), privacy (public, unlisted or private; default public), made_for_kids (ask the person), tags, category_id (default 22, People & Blogs), thumbnail_url or thumbnail_id (JPEG or PNG; verified channels only). first_comment is not available yet: it is refused until Google verifies the scope it needs, so leave it out."`
	Pinterest      *apiv1.PinterestOptions             `json:"pinterest,omitempty" jsonschema:"Pinterest options: board (the board to save the Pin to, by name or id; left out, each account's default board; an unknown one, or none at all, is refused with the account's board names, so ask the person which), boards (for several Pinterest accounts, each account id from list_accounts to its board; wins over board), title (up to 100 characters; default the first line of content), description (replaces content, up to 800 characters), link (where the Pin leads, a full https address)."`
	PlatformMedia  map[string]apiv1.PlatformMediaInput `json:"platform_media,omitempty" jsonschema:"Media a platform gets instead of media_urls and media_ids, by platform name (x, instagram, facebook, linkedin, tiktok, youtube, threads, bluesky, pinterest), each with its own media_urls or media_ids. Use it when platforms need different shapes, such as a 9:16 set for TikTok (render_slides with size portrait) and a 4:5 set for the Instagram feed (size feed): one post carries both, rather than a post per platform. Platforms not named get media_urls and media_ids, and {} sends a platform the text alone."`
	IdempotencyKey string                              `json:"idempotency_key,omitempty" jsonschema:"A unique key for this post, such as a UUID, of up to 255 printable ASCII characters. If a create_post call fails or times out before you see its answer, call it again with the same key and the same arguments: you get the post the first call made, and no second post is made. Use a new key for each new post."`
}

// UpdatePostInput is the update_post tool input.
type UpdatePostInput struct {
	PostID           string                  `json:"post_id" jsonschema:"The id of a draft or scheduled post, from create_post or list_posts."`
	Content          string                  `json:"content,omitempty" jsonschema:"New text for the post. Omit to keep it."`
	ScheduledAt      string                  `json:"scheduled_at,omitempty" jsonschema:"New RFC 3339 time to publish at, at least 5 minutes ahead; on a draft, this schedules it. Omit to keep it."`
	PublishNow       bool                    `json:"publish_now,omitempty" jsonschema:"Publish the post now, after the other changes. Not with scheduled_at."`
	AddPlatforms     []string                `json:"add_platforms,omitempty" jsonschema:"Platforms to add: the account on each in profile, e.g. [\"instagram\"]."`
	AddAccountIDs    []string                `json:"add_account_ids,omitempty" jsonschema:"Specific connected account ids to add, from list_accounts."`
	RemoveAccountIDs []string                `json:"remove_account_ids,omitempty" jsonschema:"Account ids to take off the post. At least one must remain."`
	Profile          string                  `json:"profile,omitempty" jsonschema:"A profile name or id from list_profiles, saying which brand add_platforms means."`
	Queue            string                  `json:"queue,omitempty" jsonschema:"A queue name or id from list_queues: moves a scheduled post into that queue's next free slot. Pass it on its own; the queue must be active and in the post's profile."`
	X                *apiv1.XOptions         `json:"x,omitempty" jsonschema:"Replaces the post's X options as a whole (see create_post); {} clears them."`
	Instagram        *apiv1.InstagramOptions `json:"instagram,omitempty" jsonschema:"Replaces the post's Instagram options as a whole; {} clears them."`
	TikTok           *apiv1.TikTokOptions    `json:"tiktok,omitempty" jsonschema:"Replaces the post's TikTok settings as a whole; {} clears them."`
	YouTube          *apiv1.YouTubeOptions   `json:"youtube,omitempty" jsonschema:"Replaces the post's YouTube options as a whole; {} clears them."`
	Pinterest        *apiv1.PinterestOptions `json:"pinterest,omitempty" jsonschema:"Replaces the post's Pinterest options as a whole, boards included (see create_post); {} clears them, and each Pinterest account then uses its default board."`
}

// RetryPostInput is the retry_post tool input.
type RetryPostInput struct {
	PostID     string   `json:"post_id" jsonschema:"The id of a failed or partial post, from list_posts or get_post."`
	AccountIDs []string `json:"account_ids,omitempty" jsonschema:"Account ids of failed deliveries to send again. Omit to retry every account that failed."`
}

// DeletePostsInput is the delete_posts tool input.
type DeletePostsInput struct {
	IDs []string `json:"post_ids" jsonschema:"Up to 100 post ids."`
}

// CreateQueueInput is the create_queue tool input.
type CreateQueueInput struct {
	Name     string            `json:"name" jsonschema:"What to call it, e.g. Weekday mornings."`
	Profile  string            `json:"profile,omitempty" jsonschema:"The profile (name or id from list_profiles) it posts for. Omit for Default."`
	Timezone string            `json:"timezone" jsonschema:"IANA timezone the slot times are in, e.g. Europe/London. Ask the person if you do not know it."`
	Slots    []apiv1.QueueSlot `json:"slots,omitempty" jsonschema:"Weekly slots: day 0 (Sunday) to 6 (Saturday) and time as HH:MM, 24 hour, in the queue's timezone."`
	Paused   bool              `json:"paused,omitempty" jsonschema:"Create it paused, taking no posts until resumed."`
}

// UpdateQueueInput is the update_queue tool input.
type UpdateQueueInput struct {
	Queue    string             `json:"queue" jsonschema:"The queue's name or id from list_queues."`
	Name     *string            `json:"name,omitempty" jsonschema:"A new name."`
	Profile  *string            `json:"profile,omitempty" jsonschema:"Move the queue to another profile."`
	Timezone *string            `json:"timezone,omitempty" jsonschema:"A new IANA timezone."`
	Slots    *[]apiv1.QueueSlot `json:"slots,omitempty" jsonschema:"Weekly slots; this replaces every slot."`
	Active   *bool              `json:"active,omitempty" jsonschema:"false pauses the queue, true resumes it."`
	// MovePosts moves the queue's upcoming posts onto new slots.
	MovePosts bool `json:"move_posts,omitempty" jsonschema:"With new slots or a new timezone, true moves the queue's upcoming posts onto them, in the order they were going out. Posts given a time of their own, and any due within five minutes, keep their times."`
}

// QueueInput is the delete_queue tool input.
type QueueInput struct {
	Queue string `json:"queue" jsonschema:"The queue's name or id from list_queues."`
}

// ConnectAccountInput is the connect_account tool input.
type ConnectAccountInput struct {
	Platform  string `json:"platform,omitempty" jsonschema:"The network to connect: x, instagram, facebook, linkedin, tiktok, youtube, threads, bluesky or pinterest (a Pinterest business account). Optional with account_id."`
	Profile   string `json:"profile,omitempty" jsonschema:"A profile name or id from list_profiles to put the account in. Omit for the Default profile."`
	AccountID string `json:"account_id,omitempty" jsonschema:"A connected account's id, to sign that account in again where it is, instead of connecting a new one."`
}

// CreateProfileInput is the create_profile tool input.
type CreateProfileInput struct {
	Name string `json:"name" jsonschema:"What to call it, such as the customer's name: up to 40 characters, unique in the account."`
}

// UpdateProfileInput is the update_profile tool input.
type UpdateProfileInput struct {
	Profile string `json:"profile" jsonschema:"The profile's name or id from list_profiles."`
	Name    string `json:"name" jsonschema:"Its new name, up to 40 characters."`
}

// ProfileInput is the delete_profile tool input.
type ProfileInput struct {
	Profile string `json:"profile" jsonschema:"The profile's name or id from list_profiles."`
}

// CreateConnectSessionInput is the create_connect_session tool input.
type CreateConnectSessionInput struct {
	Profile     string   `json:"profile,omitempty" jsonschema:"The profile (a name or id from list_profiles, or one made with create_profile) the account joins. Required unless account_id is given."`
	Platforms   []string `json:"platforms,omitempty" jsonschema:"Platforms the person may choose from: x, instagram, facebook, linkedin, linkedin_page, tiktok, youtube, threads, bluesky or pinterest. Omit to offer every platform the profile has no account on yet."`
	AccountID   string   `json:"account_id,omitempty" jsonschema:"A connected account's id, so its owner can sign it in again where it is (for reconnect_required) instead of connecting a new one."`
	RedirectURL string   `json:"redirect_url" jsonschema:"Where the person's browser goes afterwards: an https address of the app, or http on localhost while developing."`
	ExpiresIn   int      `json:"expires_in,omitempty" jsonschema:"Seconds the link works for, 300 to 86400. Default 3600."`
}

// ConnectSessionIDInput is the get_connect_session tool input.
type ConnectSessionIDInput struct {
	SessionID string `json:"session_id" jsonschema:"The id from create_connect_session."`
}

// CreateAutomationInput is the create_automation tool input.
type CreateAutomationInput struct {
	AccountID     string   `json:"account_id" jsonschema:"The Instagram account or Facebook Page to watch, from list_accounts."`
	Keywords      []string `json:"keywords" jsonschema:"1 to 10 keywords, each up to 80 characters, matched anywhere in a comment, ignoring case, e.g. [\"PRICE\", \"link\"]."`
	Reply         string   `json:"reply" jsonschema:"The private message to send, up to 900 characters, in the person's own words."`
	ExcludeWords  []string `json:"exclude_words,omitempty" jsonschema:"Optional: up to 50 words or phrases, each up to 80 characters. A comment containing any of them gets no DM even with a keyword in it, matched like keywords, e.g. [\"scam\", \"refund\"]."`
	SkipProfanity *bool    `json:"skip_profanity,omitempty" jsonschema:"Skip comments with swearing or slurs, matched by whole word so \"class\" is still answered. Defaults to true; false answers them too."`
	Paused        bool     `json:"paused,omitempty" jsonschema:"true creates it switched off."`
}

// UpdateAutomationInput is the update_automation tool input.
type UpdateAutomationInput struct {
	AutomationID  string    `json:"automation_id" jsonschema:"The automation's id from list_automations."`
	Keywords      []string  `json:"keywords,omitempty" jsonschema:"Replaces the keywords: 1 to 10, each up to 80 characters."`
	Reply         *string   `json:"reply,omitempty" jsonschema:"Replaces the private message, up to 900 characters."`
	ExcludeWords  *[]string `json:"exclude_words,omitempty" jsonschema:"Replaces the excluded words: up to 50, each up to 80 characters; [] removes them all."`
	SkipProfanity *bool     `json:"skip_profanity,omitempty" jsonschema:"true skips comments with swearing or slurs, false answers them too."`
	Enabled       *bool     `json:"enabled,omitempty" jsonschema:"false switches it off, true on."`
}

// AutomationIDInput is the delete_automation tool input.
type AutomationIDInput struct {
	AutomationID string `json:"automation_id" jsonschema:"The automation's id from list_automations."`
}

// ListInboxPostsInput is the list_inbox_posts tool input.
type ListInboxPostsInput struct {
	AccountID string `json:"account_id,omitempty" jsonschema:"Only this account, from list_accounts."`
	Platform  string `json:"platform,omitempty" jsonschema:"Only this platform, e.g. instagram."`
	Range     string `json:"range,omitempty" jsonschema:"7d, 30d (default) or 90d."`
}

// ListCommentsInput is the list_comments tool input.
type ListCommentsInput struct {
	AccountID string `json:"account_id" jsonschema:"The account the post is on, from list_inbox_posts."`
	PostID    string `json:"post_id" jsonschema:"The post's id from list_inbox_posts (the platform's id, not a Postatron post id)."`
}

// ReplyToCommentInput is the reply_to_comment tool input.
type ReplyToCommentInput struct {
	AccountID string `json:"account_id" jsonschema:"The account the post is on."`
	PostID    string `json:"post_id" jsonschema:"The post's id from list_inbox_posts."`
	ParentID  string `json:"parent_id,omitempty" jsonschema:"The comment being answered, from list_comments. Left out, it is a new comment on the post."`
	Text      string `json:"text" jsonschema:"The reply, in the person's own words."`
}

// ListConversationsInput is the list_conversations tool input.
type ListConversationsInput struct {
	AccountID string `json:"account_id,omitempty" jsonschema:"Only this account, from list_accounts."`
	Platform  string `json:"platform,omitempty" jsonschema:"Only this platform, e.g. instagram."`
}

// ListMessagesInput is the list_messages tool input.
type ListMessagesInput struct {
	AccountID      string `json:"account_id" jsonschema:"The account, from list_conversations."`
	ConversationID string `json:"conversation_id" jsonschema:"The conversation's id from list_conversations."`
}

// SendMessageInput is the send_message tool input.
type SendMessageInput struct {
	AccountID      string `json:"account_id" jsonschema:"The account, from list_conversations."`
	ConversationID string `json:"conversation_id" jsonschema:"The conversation's id from list_conversations."`
	RecipientID    string `json:"recipient_id,omitempty" jsonschema:"The other person's id (participant.id), when the platform needs it named."`
	Text           string `json:"text" jsonschema:"The message, in the person's own words."`
}

// PinterestAccountInput is the list_pinterest_boards tool input.
type PinterestAccountInput struct {
	AccountID string `json:"account_id" jsonschema:"The Pinterest account's id from list_accounts."`
}

// CreatePinterestBoardInput is the create_pinterest_board tool input.
type CreatePinterestBoardInput struct {
	AccountID string `json:"account_id" jsonschema:"The Pinterest account's id from list_accounts."`
	Name      string `json:"name" jsonschema:"The board's name, up to 50 characters."`
}

// SetDefaultPinterestBoardInput is the set_default_pinterest_board tool input.
type SetDefaultPinterestBoardInput struct {
	AccountID string `json:"account_id" jsonschema:"The Pinterest account's id from list_accounts."`
	Board     string `json:"board" jsonschema:"One of the account's boards, by name or id, from list_pinterest_boards."`
}

// TikTokAccountInput is the get_tiktok_creator_info tool input.
type TikTokAccountInput struct {
	AccountID string `json:"account_id" jsonschema:"The TikTok account's id from list_accounts."`
}

// MoveAccountInput is the move_account tool input.
type MoveAccountInput struct {
	AccountID string `json:"account_id" jsonschema:"The account's id from list_accounts."`
	Profile   string `json:"profile" jsonschema:"The profile it goes to, by name or id from list_profiles."`
}

// AccountIDInput is the disconnect_account tool input.
type AccountIDInput struct {
	AccountID string `json:"account_id" jsonschema:"The account's id from list_accounts."`
}

// ListPostsInput is the list_posts tool input.
type ListPostsInput struct {
	Status   string `json:"status,omitempty" jsonschema:"One of draft, scheduled, pending, processing, published, failed, partial."`
	Platform string `json:"platform,omitempty" jsonschema:"Only posts to this platform, e.g. x or instagram."`
	Profile  string `json:"profile,omitempty" jsonschema:"Only posts to accounts in this profile (a name or id from list_profiles)."`
	From     string `json:"from,omitempty" jsonschema:"RFC 3339 start of the range (scheduled time for scheduled posts, creation time otherwise)."`
	To       string `json:"to,omitempty" jsonschema:"RFC 3339 end of the range."`
	Limit    int    `json:"limit,omitempty" jsonschema:"How many to return, 1 to 100 (default 25)."`
	Cursor   string `json:"cursor,omitempty" jsonschema:"next_cursor from a previous call."`
}

// PostIDInput is shared by get_post and delete_post. post_id is the remote
// server's name; id is the name this server took before, still accepted.
type PostIDInput struct {
	PostID string `json:"post_id,omitempty" jsonschema:"The post id."`
	ID     string `json:"id,omitempty" jsonschema:"The same as post_id, the name older clients send."`
}

// postID is the post the call names, by either name.
func (in PostIDInput) postID() (string, error) {
	if id := strings.TrimSpace(in.PostID); id != "" {
		return id, nil
	}
	if id := strings.TrimSpace(in.ID); id != "" {
		return id, nil
	}
	return "", errors.New("post_id is required")
}

// ListEventsInput is the list_events tool input.
type ListEventsInput struct {
	Range    string `json:"range,omitempty" jsonschema:"How far back, ending now: 24h, 7d, 30d or 90d. Defaults to 7d; events are kept 90 days."`
	Status   string `json:"status,omitempty" jsonschema:"ok, warning or error; several separated by commas."`
	Type     string `json:"type,omitempty" jsonschema:"posts, accounts or api; several separated by commas."`
	Platform string `json:"platform,omitempty" jsonschema:"Only events about an account on this platform, e.g. instagram."`
	Limit    int    `json:"limit,omitempty" jsonschema:"How many to return, 1 to 100 (default 25)."`
	Cursor   string `json:"cursor,omitempty" jsonschema:"next_cursor from a previous call."`
}

// AnalyticsInput is the get_analytics tool input.
type AnalyticsInput struct {
	Range     string `json:"range,omitempty" jsonschema:"One of 7d, 30d, 90d or 365d. Defaults to 30d."`
	Platform  string `json:"platform,omitempty" jsonschema:"Only this platform, e.g. instagram, facebook, threads, tiktok, bluesky, linkedin, youtube."`
	AccountID string `json:"account_id,omitempty" jsonschema:"Only this connected account (an id from list_accounts)."`
	Profile   string `json:"profile,omitempty" jsonschema:"Only accounts in this profile (a name or id from list_profiles)."`
	Source    string `json:"source,omitempty" jsonschema:"all (default) or postatron, to count only posts published with Postatron."`
}

// CreateUploadInput is the create_upload tool input.
type CreateUploadInput struct {
	Purpose  string `json:"purpose,omitempty" jsonschema:"Optional note shown on the upload page, e.g. \"photo for your Tuesday post\", so they know what they are attaching."`
	Filename string `json:"filename,omitempty" jsonschema:"For a direct upload, with size: the file's name, such as slide-1.jpg, whose extension decides its type."`
	Size     int64  `json:"size,omitempty" jsonschema:"For a direct upload, with filename: the file's exact length in bytes."`
}

// RenderSlidesInput is the render_slides tool input.
type RenderSlidesInput struct {
	Slides     []apiv1.SlideInput `json:"slides" jsonschema:"1 to 35 slides, in order. Each has text (up to 300 characters; a line break starts a new line), and may have image_url (a public https photo), image_id (an upload id) or photo (a stock photo search for this slide) for its background, and background (#rrggbb) for its own colour, which keeps it plain."`
	Size       string             `json:"size,omitempty" jsonschema:"portrait (1080 by 1920, TikTok and Reels; the default), feed (1080 by 1350, the Instagram feed) or square (1080 by 1080)."`
	Style      string             `json:"style,omitempty" jsonschema:"outline (white words edged in black, TikTok's classic look; the default), box (black words on white boxes) or plain (white words with a soft shadow)."`
	Position   string             `json:"position,omitempty" jsonschema:"Where the words sit: auto (the default: centred, or on a photo wherever it is calmest), center, top or bottom."`
	Background string             `json:"background,omitempty" jsonschema:"The colour of slides with no photo, as #rrggbb; by default near-black."`
	Photos     string             `json:"photos,omitempty" jsonschema:"A search for free stock photos (Pixabay) for every slide with no photo or background of its own, such as \"cosy morning coffee\": a matching set, from one photographer where it can. Up to 100 characters."`
	Brand      *apiv1.SlideBrand  `json:"brand,omitempty" jsonschema:"A logo and a short line, such as the web address, drawn small at the foot of every slide below the words: text (up to 40 characters), logo_url (a public https image) or logo_id (an upload id). Give a logo, a line, or both. An opaque logo such as an app icon gets rounded corners; a PNG with a transparent background is drawn as it is."`
}

// UploadIDInput is the get_upload tool input.
type UploadIDInput struct {
	ID string `json:"upload_id" jsonschema:"The id from create_upload."`
}

// EmptyInput is used by tools that take no arguments.
type EmptyInput struct{}

// New builds an MCP server whose tools call ops.
func New(ops apiv1.Operations) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:       "postatron",
		Title:      "Postatron",
		Version:    Version,
		WebsiteURL: "https://postatron.com",
	}, nil)

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolListAccounts, Description: descListAccounts}),
		func(ctx context.Context, _ *mcp.CallToolRequest, _ EmptyInput) (*mcp.CallToolResult, *apiv1.AccountList, error) {
			out, err := ops.ListAccounts(ctx)
			if err != nil {
				return handleError[*apiv1.AccountList](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolListProfiles, Description: descListProfiles}),
		func(ctx context.Context, _ *mcp.CallToolRequest, _ EmptyInput) (*mcp.CallToolResult, *apiv1.ProfileList, error) {
			out, err := ops.ListProfiles(ctx)
			if err != nil {
				return handleError[*apiv1.ProfileList](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolListQueues, Description: descListQueues}),
		func(ctx context.Context, _ *mcp.CallToolRequest, _ EmptyInput) (*mcp.CallToolResult, *apiv1.QueueList, error) {
			out, err := ops.ListQueues(ctx)
			if err != nil {
				return handleError[*apiv1.QueueList](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolCreateProfile, Description: descCreateProfile}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in CreateProfileInput) (*mcp.CallToolResult, *apiv1.Profile, error) {
			out, err := ops.CreateProfile(ctx, apiv1.CreateProfileRequest{Name: strings.TrimSpace(in.Name)})
			if err != nil {
				return handleError[*apiv1.Profile](err)
			}
			return nil, withAccounts(out), nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolUpdateProfile, Description: descUpdateProfile}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in UpdateProfileInput) (*mcp.CallToolResult, *apiv1.Profile, error) {
			id := strings.TrimSpace(in.Profile)
			if id == "" {
				return nil, nil, errors.New("profile is required")
			}
			out, err := ops.UpdateProfile(ctx, id, apiv1.UpdateProfileRequest{Name: strings.TrimSpace(in.Name)})
			if err != nil {
				return handleError[*apiv1.Profile](err)
			}
			return nil, withAccounts(out), nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolDeleteProfile, Description: descDeleteProfile}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in ProfileInput) (*mcp.CallToolResult, *apiv1.DeleteProfileResponse, error) {
			id := strings.TrimSpace(in.Profile)
			if id == "" {
				return nil, nil, errors.New("profile is required")
			}
			out, err := ops.DeleteProfile(ctx, id)
			if err != nil {
				return handleError[*apiv1.DeleteProfileResponse](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolCreateConnectSession, Description: descCreateConnectSession}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in CreateConnectSessionInput) (*mcp.CallToolResult, *apiv1.ConnectSession, error) {
			out, err := ops.CreateConnectSession(ctx, apiv1.CreateConnectSessionRequest{
				Profile:     strings.TrimSpace(in.Profile),
				Platforms:   in.Platforms,
				AccountID:   strings.TrimSpace(in.AccountID),
				RedirectURL: strings.TrimSpace(in.RedirectURL),
				ExpiresIn:   in.ExpiresIn,
			})
			if err != nil {
				return handleError[*apiv1.ConnectSession](err)
			}
			return nil, withPlatforms(out), nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolGetConnectSession, Description: descGetConnectSession}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in ConnectSessionIDInput) (*mcp.CallToolResult, *apiv1.ConnectSession, error) {
			id := strings.TrimSpace(in.SessionID)
			if id == "" {
				return nil, nil, errors.New("session_id is required")
			}
			out, err := ops.GetConnectSession(ctx, id)
			if err != nil {
				return handleError[*apiv1.ConnectSession](err)
			}
			return nil, withPlatforms(out), nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolCreatePost, Description: descCreatePost}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in CreatePostInput) (*mcp.CallToolResult, *apiv1.Post, error) {
			req := apiv1.CreatePostRequest{
				Content:       in.Content,
				Platforms:     in.Platforms,
				AccountIDs:    in.AccountIDs,
				Profile:       in.Profile,
				MediaURLs:     in.MediaURLs,
				MediaIDs:      in.MediaIDs,
				Queue:         strings.TrimSpace(in.Queue),
				X:             in.X,
				Instagram:     in.Instagram,
				TikTok:        in.TikTok,
				YouTube:       in.YouTube,
				Pinterest:     in.Pinterest,
				PlatformMedia: in.PlatformMedia,
				// Sent as the Idempotency-Key header, as the remote server does.
				IdempotencyKey: strings.TrimSpace(in.IdempotencyKey),
			}
			if strings.TrimSpace(in.ScheduledAt) != "" {
				when, err := time.Parse(time.RFC3339, strings.TrimSpace(in.ScheduledAt))
				if err != nil {
					return nil, nil, fmt.Errorf("scheduled_at must be RFC 3339, e.g. 2026-09-10T09:00:00Z (got %q)", in.ScheduledAt)
				}
				req.ScheduledAt = &when
			}
			post, err := ops.CreatePost(ctx, req)
			if err != nil {
				return handleError[*apiv1.Post](err)
			}
			return nil, post, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolListPosts, Description: descListPosts}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in ListPostsInput) (*mcp.CallToolResult, *apiv1.PostList, error) {
			query := apiv1.ListPostsQuery{Status: in.Status, Platform: in.Platform, Profile: in.Profile, Limit: in.Limit, Cursor: in.Cursor}
			if strings.TrimSpace(in.From) != "" {
				from, err := time.Parse(time.RFC3339, strings.TrimSpace(in.From))
				if err != nil {
					return nil, nil, fmt.Errorf("from must be RFC 3339 (got %q)", in.From)
				}
				query.From = &from
			}
			if strings.TrimSpace(in.To) != "" {
				to, err := time.Parse(time.RFC3339, strings.TrimSpace(in.To))
				if err != nil {
					return nil, nil, fmt.Errorf("to must be RFC 3339 (got %q)", in.To)
				}
				query.To = &to
			}
			list, err := ops.ListPosts(ctx, query)
			if err != nil {
				return handleError[*apiv1.PostList](err)
			}
			return nil, list, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolGetPost, Description: descGetPost}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in PostIDInput) (*mcp.CallToolResult, *apiv1.Post, error) {
			id, err := in.postID()
			if err != nil {
				return nil, nil, err
			}
			post, err := ops.GetPost(ctx, id)
			if err != nil {
				return handleError[*apiv1.Post](err)
			}
			return nil, post, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolDeletePosts, Description: descDeletePosts}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in DeletePostsInput) (*mcp.CallToolResult, *apiv1.DeletePostsResponse, error) {
			out, err := ops.DeletePosts(ctx, apiv1.DeletePostsRequest{IDs: in.IDs})
			if err != nil {
				return handleError[*apiv1.DeletePostsResponse](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolCreateQueue, Description: descCreateQueue}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in CreateQueueInput) (*mcp.CallToolResult, *apiv1.Queue, error) {
			out, err := ops.CreateQueue(ctx, apiv1.CreateQueueRequest{
				Name: in.Name, Profile: strings.TrimSpace(in.Profile), Timezone: strings.TrimSpace(in.Timezone), Slots: in.Slots, Paused: in.Paused,
			})
			if err != nil {
				return handleError[*apiv1.Queue](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolUpdateQueue, Description: descUpdateQueue}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in UpdateQueueInput) (*mcp.CallToolResult, *apiv1.Queue, error) {
			out, err := ops.UpdateQueue(ctx, strings.TrimSpace(in.Queue), apiv1.UpdateQueueRequest{
				Name: in.Name, Profile: in.Profile, Timezone: in.Timezone, Slots: in.Slots, Active: in.Active, MovePosts: in.MovePosts,
			})
			if err != nil {
				return handleError[*apiv1.Queue](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolDeleteQueue, Description: descDeleteQueue}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in QueueInput) (*mcp.CallToolResult, *apiv1.DeleteQueueResponse, error) {
			out, err := ops.DeleteQueue(ctx, strings.TrimSpace(in.Queue))
			if err != nil {
				return handleError[*apiv1.DeleteQueueResponse](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolDeletePost, Description: descDeletePost}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in PostIDInput) (*mcp.CallToolResult, *apiv1.DeletePostResponse, error) {
			id, err := in.postID()
			if err != nil {
				return nil, nil, err
			}
			out, err := ops.DeletePost(ctx, id)
			if err != nil {
				return handleError[*apiv1.DeletePostResponse](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolUpdatePost, Description: descUpdatePost}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in UpdatePostInput) (*mcp.CallToolResult, *apiv1.Post, error) {
			req := apiv1.UpdatePostRequest{
				AddPlatforms:     in.AddPlatforms,
				AddAccountIDs:    in.AddAccountIDs,
				RemoveAccountIDs: in.RemoveAccountIDs,
				Profile:          in.Profile,
				Queue:            strings.TrimSpace(in.Queue),
				PublishNow:       in.PublishNow,
				X:                in.X,
				Instagram:        in.Instagram,
				TikTok:           in.TikTok,
				YouTube:          in.YouTube,
				Pinterest:        in.Pinterest,
			}
			if content := strings.TrimSpace(in.Content); content != "" {
				req.Content = &content
			}
			if strings.TrimSpace(in.ScheduledAt) != "" {
				when, err := time.Parse(time.RFC3339, strings.TrimSpace(in.ScheduledAt))
				if err != nil {
					return nil, nil, fmt.Errorf("scheduled_at must be RFC 3339, e.g. 2026-09-10T09:00:00Z (got %q)", in.ScheduledAt)
				}
				req.ScheduledAt = &when
			}
			post, err := ops.UpdatePost(ctx, strings.TrimSpace(in.PostID), req)
			if err != nil {
				return handleError[*apiv1.Post](err)
			}
			return nil, post, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolRetryPost, Description: descRetryPost}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in RetryPostInput) (*mcp.CallToolResult, *apiv1.Post, error) {
			id := strings.TrimSpace(in.PostID)
			if id == "" {
				return nil, nil, errors.New("post_id is required")
			}
			post, err := ops.RetryPost(ctx, id, apiv1.RetryPostRequest{AccountIDs: in.AccountIDs})
			if err != nil {
				return handleError[*apiv1.Post](err)
			}
			return nil, post, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolConnectAccount, Description: descConnectAccount}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in ConnectAccountInput) (*mcp.CallToolResult, *apiv1.ConnectLink, error) {
			out, err := ops.ConnectAccount(ctx, apiv1.ConnectAccountRequest{
				Platform: strings.TrimSpace(in.Platform), Profile: strings.TrimSpace(in.Profile), AccountID: strings.TrimSpace(in.AccountID),
			})
			if err != nil {
				return handleError[*apiv1.ConnectLink](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolCreateUpload, Description: descCreateUpload}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in CreateUploadInput) (*mcp.CallToolResult, *apiv1.Upload, error) {
			out, err := ops.CreateUpload(ctx, apiv1.CreateUploadRequest{Purpose: in.Purpose, Filename: in.Filename, Size: in.Size})
			if err != nil {
				return handleError[*apiv1.Upload](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolGetUpload, Description: descGetUpload}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in UploadIDInput) (*mcp.CallToolResult, *apiv1.Upload, error) {
			out, err := ops.GetUpload(ctx, strings.TrimSpace(in.ID))
			if err != nil {
				return handleError[*apiv1.Upload](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolRenderSlides, Description: descRenderSlides}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in RenderSlidesInput) (*mcp.CallToolResult, *apiv1.RenderedSlides, error) {
			out, err := ops.RenderSlides(ctx, apiv1.RenderSlidesRequest{
				Slides: in.Slides, Size: in.Size, Style: in.Style, Position: in.Position, Background: in.Background, Photos: in.Photos, Brand: in.Brand,
			})
			if err != nil {
				return handleError[*apiv1.RenderedSlides](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolListEvents, Description: descListEvents}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in ListEventsInput) (*mcp.CallToolResult, *apiv1.EventList, error) {
			out, err := ops.ListEvents(ctx, apiv1.ListEventsQuery{
				Range: in.Range, Status: in.Status, Type: in.Type, Platform: in.Platform, Limit: in.Limit, Cursor: in.Cursor,
			})
			if err != nil {
				return handleError[*apiv1.EventList](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolGetAnalytics, Description: descGetAnalytics}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in AnalyticsInput) (*mcp.CallToolResult, *apiv1.AnalyticsReport, error) {
			out, err := ops.GetAnalytics(ctx, apiv1.AnalyticsQuery{
				Range: in.Range, Platform: in.Platform, AccountID: in.AccountID, Profile: in.Profile, Source: in.Source,
			})
			if err != nil {
				return handleError[*apiv1.AnalyticsReport](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolGetUsage, Description: descGetUsage}),
		func(ctx context.Context, _ *mcp.CallToolRequest, _ EmptyInput) (*mcp.CallToolResult, *apiv1.UsageReport, error) {
			out, err := ops.GetUsage(ctx)
			if err != nil {
				return handleError[*apiv1.UsageReport](err)
			}
			return nil, out, nil
		})

	addAutomationTools(server, ops)
	addInboxTools(server, ops)
	addAccountTools(server, ops)
	return server
}

// addAutomationTools adds the comment-to-DM automation tools.
func addAutomationTools(server *mcp.Server, ops apiv1.Operations) {
	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolListAutomations, Description: descListAutomations}),
		func(ctx context.Context, _ *mcp.CallToolRequest, _ EmptyInput) (*mcp.CallToolResult, *apiv1.AutomationList, error) {
			out, err := ops.ListAutomations(ctx)
			if err != nil {
				return handleError[*apiv1.AutomationList](err)
			}
			if out.Data == nil {
				out.Data = []apiv1.Automation{}
			}
			for i := range out.Data {
				withKeywords(&out.Data[i])
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolCreateAutomation, Description: descCreateAutomation}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in CreateAutomationInput) (*mcp.CallToolResult, *apiv1.Automation, error) {
			accountID, err := required("account_id", in.AccountID)
			if err != nil {
				return nil, nil, err
			}
			out, err := ops.CreateAutomation(ctx, apiv1.CreateAutomationRequest{
				AccountID: accountID, Keywords: in.Keywords, Reply: in.Reply, Paused: in.Paused,
				ExcludeWords: in.ExcludeWords, SkipProfanity: in.SkipProfanity,
			})
			if err != nil {
				return handleError[*apiv1.Automation](err)
			}
			return nil, withKeywords(out), nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolUpdateAutomation, Description: descUpdateAutomation}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in UpdateAutomationInput) (*mcp.CallToolResult, *apiv1.Automation, error) {
			id, err := required("automation_id", in.AutomationID)
			if err != nil {
				return nil, nil, err
			}
			out, err := ops.UpdateAutomation(ctx, id, apiv1.UpdateAutomationRequest{
				Keywords: in.Keywords, Reply: in.Reply, Enabled: in.Enabled,
				ExcludeWords: in.ExcludeWords, SkipProfanity: in.SkipProfanity,
			})
			if err != nil {
				return handleError[*apiv1.Automation](err)
			}
			return nil, withKeywords(out), nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolDeleteAutomation, Description: descDeleteAutomation}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in AutomationIDInput) (*mcp.CallToolResult, *apiv1.DeleteAutomationResponse, error) {
			id, err := required("automation_id", in.AutomationID)
			if err != nil {
				return nil, nil, err
			}
			out, err := ops.DeleteAutomation(ctx, id)
			if err != nil {
				return handleError[*apiv1.DeleteAutomationResponse](err)
			}
			return nil, out, nil
		})
}

// addInboxTools adds the tools that read and answer comments and direct
// messages.
func addInboxTools(server *mcp.Server, ops apiv1.Operations) {
	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolListInboxPosts, Description: descListInboxPosts}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in ListInboxPostsInput) (*mcp.CallToolResult, *apiv1.InboxPostList, error) {
			out, err := ops.ListInboxPosts(ctx, apiv1.InboxPostsQuery{
				AccountID: strings.TrimSpace(in.AccountID), Platform: strings.TrimSpace(in.Platform), Range: strings.TrimSpace(in.Range),
			})
			if err != nil {
				return handleError[*apiv1.InboxPostList](err)
			}
			if out.Data == nil {
				out.Data = []apiv1.InboxPost{}
			}
			if out.Accounts == nil {
				out.Accounts = []apiv1.InboxAccount{}
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolListComments, Description: descListComments, OutputSchema: commentListSchema}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in ListCommentsInput) (*mcp.CallToolResult, *apiv1.CommentList, error) {
			accountID, err := required("account_id", in.AccountID)
			if err != nil {
				return nil, nil, err
			}
			postID, err := required("post_id", in.PostID)
			if err != nil {
				return nil, nil, err
			}
			out, err := ops.ListComments(ctx, accountID, postID)
			if err != nil {
				return handleError[*apiv1.CommentList](err)
			}
			if out.Data == nil {
				out.Data = []apiv1.Comment{}
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolReplyToComment, Description: descReplyToComment, OutputSchema: commentSchema}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in ReplyToCommentInput) (*mcp.CallToolResult, *apiv1.Comment, error) {
			accountID, err := required("account_id", in.AccountID)
			if err != nil {
				return nil, nil, err
			}
			postID, err := required("post_id", in.PostID)
			if err != nil {
				return nil, nil, err
			}
			out, err := ops.ReplyToComment(ctx, apiv1.ReplyToCommentRequest{
				AccountID: accountID, PostID: postID, ParentID: strings.TrimSpace(in.ParentID), Text: in.Text,
			})
			if err != nil {
				return handleError[*apiv1.Comment](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolListConversations, Description: descListConversations}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in ListConversationsInput) (*mcp.CallToolResult, *apiv1.ConversationList, error) {
			out, err := ops.ListConversations(ctx, apiv1.InboxQuery{AccountID: strings.TrimSpace(in.AccountID), Platform: strings.TrimSpace(in.Platform)})
			if err != nil {
				return handleError[*apiv1.ConversationList](err)
			}
			if out.Data == nil {
				out.Data = []apiv1.Conversation{}
			}
			if out.Accounts == nil {
				out.Accounts = []apiv1.InboxAccount{}
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolListMessages, Description: descListMessages}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in ListMessagesInput) (*mcp.CallToolResult, *apiv1.MessageList, error) {
			accountID, err := required("account_id", in.AccountID)
			if err != nil {
				return nil, nil, err
			}
			conversationID, err := required("conversation_id", in.ConversationID)
			if err != nil {
				return nil, nil, err
			}
			out, err := ops.ListMessages(ctx, accountID, conversationID)
			if err != nil {
				return handleError[*apiv1.MessageList](err)
			}
			if out.Data == nil {
				out.Data = []apiv1.Message{}
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolSendMessage, Description: descSendMessage}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in SendMessageInput) (*mcp.CallToolResult, *apiv1.Message, error) {
			accountID, err := required("account_id", in.AccountID)
			if err != nil {
				return nil, nil, err
			}
			conversationID, err := required("conversation_id", in.ConversationID)
			if err != nil {
				return nil, nil, err
			}
			out, err := ops.SendMessage(ctx, apiv1.SendMessageRequest{
				AccountID: accountID, ConversationID: conversationID, RecipientID: strings.TrimSpace(in.RecipientID), Text: in.Text,
			})
			if err != nil {
				return handleError[*apiv1.Message](err)
			}
			return nil, out, nil
		})
}

// addAccountTools adds the tools that act on one connected account: Pinterest
// boards, TikTok's posting options, moving and disconnecting.
func addAccountTools(server *mcp.Server, ops apiv1.Operations) {
	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolListPinterestBoards, Description: descListPinterestBoards}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in PinterestAccountInput) (*mcp.CallToolResult, *apiv1.PinterestBoardList, error) {
			accountID, err := required("account_id", in.AccountID)
			if err != nil {
				return nil, nil, err
			}
			out, err := ops.ListPinterestBoards(ctx, accountID)
			if err != nil {
				return handleError[*apiv1.PinterestBoardList](err)
			}
			if out.Data == nil {
				out.Data = []apiv1.PinterestBoard{}
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolCreatePinterestBoard, Description: descCreatePinterestBoard}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in CreatePinterestBoardInput) (*mcp.CallToolResult, *apiv1.CreatePinterestBoardResponse, error) {
			accountID, err := required("account_id", in.AccountID)
			if err != nil {
				return nil, nil, err
			}
			out, err := ops.CreatePinterestBoard(ctx, accountID, apiv1.CreatePinterestBoardRequest{Name: strings.TrimSpace(in.Name)})
			if err != nil {
				return handleError[*apiv1.CreatePinterestBoardResponse](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolSetDefaultPinterestBoard, Description: descSetDefaultPinterestBoard}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in SetDefaultPinterestBoardInput) (*mcp.CallToolResult, *apiv1.Account, error) {
			accountID, err := required("account_id", in.AccountID)
			if err != nil {
				return nil, nil, err
			}
			out, err := ops.SetDefaultPinterestBoard(ctx, accountID, apiv1.SetDefaultBoardRequest{Board: strings.TrimSpace(in.Board)})
			if err != nil {
				return handleError[*apiv1.Account](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolGetTikTokCreatorInfo, Description: descGetTikTokCreatorInfo}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in TikTokAccountInput) (*mcp.CallToolResult, *apiv1.TikTokCreatorInfo, error) {
			accountID, err := required("account_id", in.AccountID)
			if err != nil {
				return nil, nil, err
			}
			out, err := ops.GetTikTokCreatorInfo(ctx, accountID)
			if err != nil {
				return handleError[*apiv1.TikTokCreatorInfo](err)
			}
			if out.PrivacyLevelOptions == nil {
				out.PrivacyLevelOptions = []string{}
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolMoveAccount, Description: descMoveAccount}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in MoveAccountInput) (*mcp.CallToolResult, *apiv1.Account, error) {
			accountID, err := required("account_id", in.AccountID)
			if err != nil {
				return nil, nil, err
			}
			out, err := ops.MoveAccount(ctx, accountID, apiv1.MoveAccountRequest{Profile: strings.TrimSpace(in.Profile)})
			if err != nil {
				return handleError[*apiv1.Account](err)
			}
			return nil, out, nil
		})

	mcp.AddTool(server, describe(&mcp.Tool{Name: ToolDisconnectAccount, Description: descDisconnectAccount}),
		func(ctx context.Context, _ *mcp.CallToolRequest, in AccountIDInput) (*mcp.CallToolResult, *apiv1.DisconnectAccountResponse, error) {
			accountID, err := required("account_id", in.AccountID)
			if err != nil {
				return nil, nil, err
			}
			out, err := ops.DisconnectAccount(ctx, accountID)
			if err != nil {
				return handleError[*apiv1.DisconnectAccountResponse](err)
			}
			return nil, out, nil
		})
}

// required trims an argument and refuses it empty, naming it as the model
// sent it.
func required(name, value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("%s is required", name)
	}
	return value, nil
}

// withKeywords gives an automation an empty keyword list rather than none,
// for the same reason as withPlatforms.
func withKeywords(automation *apiv1.Automation) *apiv1.Automation {
	if automation != nil && automation.Keywords == nil {
		automation.Keywords = []string{}
	}
	if automation != nil && automation.ExcludeWords == nil {
		automation.ExcludeWords = []string{}
	}
	return automation
}

// A comment holds its replies, and the SDK cannot infer a schema for a type
// that contains itself, so the comment tools carry one built here: a comment
// in full, with its replies as objects.
var commentSchema, commentListSchema = commentSchemas()

func commentSchemas() (*jsonschema.Schema, *jsonschema.Schema) {
	replies := &jsonschema.Schema{Type: "array", Items: &jsonschema.Schema{Type: "object"}}
	comment, err := jsonschema.ForType(reflect.TypeFor[apiv1.Comment](), &jsonschema.ForOptions{
		TypeSchemas: map[reflect.Type]*jsonschema.Schema{reflect.TypeFor[[]apiv1.Comment](): replies},
	})
	if err != nil {
		panic(fmt.Sprintf("comment schema: %v", err))
	}
	list, err := jsonschema.ForType(reflect.TypeFor[apiv1.CommentList](), &jsonschema.ForOptions{
		TypeSchemas: map[reflect.Type]*jsonschema.Schema{reflect.TypeFor[[]apiv1.Comment](): {Type: "array", Items: comment}},
	})
	if err != nil {
		panic(fmt.Sprintf("comment list schema: %v", err))
	}
	return comment, list
}

// toolNotes gives every tool the same title and hints as the remote server,
// so a client treats each tool alike whichever server it came from. Claude
// runs read-only tools without asking and always confirms a destructive one;
// publishing to someone's real accounts counts as destructive.
var toolNotes = map[string]mcp.ToolAnnotations{
	ToolListAccounts: readOnly("List connected accounts"),
	ToolListProfiles: readOnly("List profiles"),
	ToolListQueues:   readOnly("List queues"),
	ToolCreatePost:   destructive("Create or schedule a post", false),
	ToolListPosts:    readOnly("List posts"),
	ToolGetPost:      readOnly("Get one post"),
	ToolDeletePost:   destructive("Delete a post", true),
	ToolDeletePosts:  destructive("Delete several posts", true),
	ToolUpdatePost:   destructive("Change, schedule or publish a post", false),
	// A retry publishes to real accounts, so it is confirmed like a post.
	ToolRetryPost: destructive("Retry a failed post", false),
	// A queue changes the person's settings, not anything anyone else sees.
	ToolCreateQueue: {Title: "Create a queue", DestructiveHint: boolPtr(false), OpenWorldHint: boolPtr(false)},
	// Destructive because it changes what exists: with move_posts it moves
	// scheduled posts to new times, and the directory asks for the hint on any
	// tool that modifies data.
	ToolUpdateQueue: {Title: "Change a queue", DestructiveHint: boolPtr(true), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	ToolDeleteQueue: {Title: "Delete a queue", DestructiveHint: boolPtr(true), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	// A link only; nothing changes until the person finishes signing in.
	ToolConnectAccount: {Title: "Connect a social account", DestructiveHint: boolPtr(false), OpenWorldHint: boolPtr(true)},
	ToolCreateUpload:   {Title: "Ask the person to attach a file", DestructiveHint: boolPtr(false), OpenWorldHint: boolPtr(false)},
	ToolGetUpload:      readOnly("Check whether a file has been attached"),
	// Draws new images and stores them as uploads; nothing is posted.
	ToolRenderSlides: {Title: "Draw slides", DestructiveHint: boolPtr(false), OpenWorldHint: boolPtr(false)},
	ToolListEvents:   readOnly("List recent events"),
	ToolGetAnalytics: readOnly("Get post analytics"),
	ToolGetUsage:     readOnly("Get plan usage"),
	// Profiles are the person's own settings, like queues.
	ToolCreateProfile: {Title: "Create a profile", DestructiveHint: boolPtr(false), OpenWorldHint: boolPtr(false)},
	ToolUpdateProfile: {Title: "Rename a profile", DestructiveHint: boolPtr(true), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	ToolDeleteProfile: {Title: "Delete a profile", DestructiveHint: boolPtr(true), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	// A link only, as connect_account: nothing changes until someone signs in.
	ToolCreateConnectSession: {Title: "Create a hosted connect link", DestructiveHint: boolPtr(false), OpenWorldHint: boolPtr(true)},
	ToolGetConnectSession:    readOnly("Check a hosted connect link"),

	ToolListAutomations: readOnly("List DM automations"),
	// An automation sends real messages to real people.
	ToolCreateAutomation: destructive("Create a DM automation", false),
	ToolUpdateAutomation: destructive("Change a DM automation", true),
	ToolDeleteAutomation: destructive("Delete a DM automation", true),

	ToolListInboxPosts:    readOnly("List posts with comments"),
	ToolListComments:      readOnly("Read a post's comments"),
	ToolReplyToComment:    destructive("Reply to a comment", false),
	ToolListConversations: readOnly("List DM conversations"),
	ToolListMessages:      readOnly("Read a conversation"),
	ToolSendMessage:       destructive("Send a direct message", false),

	ToolListPinterestBoards: readOnly("List Pinterest boards"),
	// A name the account already has answers with that board, so asking twice
	// makes one board.
	ToolCreatePinterestBoard:     {Title: "Create a Pinterest board", DestructiveHint: boolPtr(false), IdempotentHint: true, OpenWorldHint: boolPtr(true)},
	ToolSetDefaultPinterestBoard: {Title: "Set the default Pinterest board", DestructiveHint: boolPtr(true), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	ToolGetTikTokCreatorInfo:     readOnly("Get TikTok posting options"),
	ToolMoveAccount:              {Title: "Move an account to another profile", DestructiveHint: boolPtr(true), IdempotentHint: true, OpenWorldHint: boolPtr(false)},
	ToolDisconnectAccount:        destructive("Disconnect an account", true),
}

// readOnly is the remote server's readOnly(): reads only, safe to repeat.
func readOnly(title string) mcp.ToolAnnotations {
	return mcp.ToolAnnotations{Title: title, ReadOnlyHint: true, DestructiveHint: boolPtr(false), IdempotentHint: true, OpenWorldHint: boolPtr(true)}
}

// destructive is the remote server's destructive(): visible to other people
// or not undoable.
func destructive(title string, idempotent bool) mcp.ToolAnnotations {
	return mcp.ToolAnnotations{Title: title, DestructiveHint: boolPtr(true), IdempotentHint: idempotent, OpenWorldHint: boolPtr(true)}
}

// describe adds the tool's title and hints from toolNotes.
func describe(tool *mcp.Tool) *mcp.Tool {
	if notes, ok := toolNotes[tool.Name]; ok {
		tool.Title = notes.Title
		tool.Annotations = &notes
	}
	return tool
}

func boolPtr(v bool) *bool { return &v }

// withAccounts gives a profile an empty account list rather than none, for
// the same reason as withPlatforms.
func withAccounts(profile *apiv1.Profile) *apiv1.Profile {
	if profile != nil && profile.Accounts == nil {
		profile.Accounts = []apiv1.Account{}
	}
	return profile
}

// withPlatforms gives a session an empty platform list rather than none: the
// tool's output schema says it is an array, and null fails the SDK's check.
func withPlatforms(session *apiv1.ConnectSession) *apiv1.ConnectSession {
	if session != nil && session.Platforms == nil {
		session.Platforms = []string{}
	}
	return session
}

// handleError renders API errors with their code, retry hint and details.
// The SDK turns any returned error into an isError tool result, so the model
// sees the message instead of a protocol failure.
func handleError[Out any](err error) (*mcp.CallToolResult, Out, error) {
	var zero Out
	var apiErr *apiv1.APIError
	if errors.As(err, &apiErr) {
		msg := fmt.Sprintf("%s: %s", apiErr.Code, apiErr.Message)
		if apiErr.RetryAfter > 0 {
			msg += fmt.Sprintf(" (retry after %s)", apiErr.RetryAfter)
		}
		if len(apiErr.Details) > 0 {
			msg += fmt.Sprintf(" details=%v", apiErr.Details)
		}
		return nil, zero, errors.New(msg)
	}
	return nil, zero, err
}

// Run serves the tools over stdio until the client disconnects.
func Run(ctx context.Context, ops apiv1.Operations) error {
	err := New(ops).Run(ctx, &mcp.StdioTransport{})
	var rpcErr *jsonrpc.Error
	if errors.Is(err, io.EOF) || (errors.As(err, &rpcErr) && rpcErr.Code == codeServerClosing) {
		// The host closed stdin: the normal way an MCP client shuts a server down.
		return nil
	}
	return err
}

// codeServerClosing is the JSON-RPC code the SDK reports when the connection
// is torn down (jsonrpc2.ErrServerClosing, wrapped around the stdin EOF).
const codeServerClosing = -32004
