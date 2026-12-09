package apiv1

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

// The inbox reads comments and direct messages from the platforms live, on
// the accounts and platforms that allow it: comments on Instagram, Facebook,
// Threads and Bluesky, and direct messages on Instagram, Facebook and
// Bluesky. X is never read, because X bills every read.

// InboxPerson is the other side of a comment or a conversation.
type InboxPerson struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Username  string `json:"username"`
	AvatarURL string `json:"avatar_url,omitempty"`
}

// InboxAccount says whether an account's comments or messages could be read,
// and if not, why.
type InboxAccount struct {
	AccountID string `json:"account_id"`
	Platform  string `json:"platform"`
	Username  string `json:"username"`
	Supported bool   `json:"supported"`
	// Reason says why a platform is not supported; Error why a read failed.
	Reason            string `json:"reason,omitempty"`
	Error             string `json:"error,omitempty"`
	ReconnectRequired bool   `json:"reconnect_required"`
}

// InboxPost is a recent post with its comment count, the way into its comments.
type InboxPost struct {
	// ID is the platform's id for the post, which list_comments takes.
	ID          string    `json:"id"`
	AccountID   string    `json:"account_id"`
	Platform    string    `json:"platform"`
	Username    string    `json:"username"`
	Text        string    `json:"text"`
	URL         string    `json:"url,omitempty"`
	PublishedAt time.Time `json:"published_at"`
	Comments    int64     `json:"comments"`
	Likes       int64     `json:"likes"`
	// ThumbnailURL is a still of the post on the platform's own image host and
	// AvatarURL the account's picture, when there is one. A platform's link
	// can expire, so show it, never store it.
	ThumbnailURL string `json:"thumbnail_url,omitempty"`
	AvatarURL    string `json:"avatar_url,omitempty"`
}

// InboxPostList is the response of GET /v1/inbox/posts.
type InboxPostList struct {
	Data     []InboxPost    `json:"data"`
	Accounts []InboxAccount `json:"accounts"`
}

// InboxPostsQuery filters GET /v1/inbox/posts.
type InboxPostsQuery struct {
	AccountID string
	Platform  string
	// Range is 7d, 30d (the default) or 90d.
	Range string
}

// Comment is a comment on a post, with its replies.
type Comment struct {
	ID        string      `json:"id"`
	ParentID  string      `json:"parent_id,omitempty"`
	Author    InboxPerson `json:"author"`
	Text      string      `json:"text"`
	CreatedAt time.Time   `json:"created_at"`
	Likes     int64       `json:"likes"`
	// IsOwn marks comments the connected account wrote.
	IsOwn   bool      `json:"is_own"`
	Replies []Comment `json:"replies,omitempty"`
}

// CommentList is the response of GET /v1/inbox/comments.
type CommentList struct {
	Data []Comment `json:"data"`
}

// ReplyToCommentRequest is the body of POST /v1/inbox/comments: a public
// reply on the post, as the account.
type ReplyToCommentRequest struct {
	AccountID string `json:"account_id"`
	PostID    string `json:"post_id"`
	// ParentID is the comment being answered; left out, it is a new comment
	// on the post.
	ParentID string `json:"parent_id,omitempty"`
	Text     string `json:"text"`
}

// Conversation is a direct-message thread with one other person.
type Conversation struct {
	ID            string      `json:"id"`
	AccountID     string      `json:"account_id"`
	Platform      string      `json:"platform"`
	Username      string      `json:"username"`
	Participant   InboxPerson `json:"participant"`
	LastMessage   string      `json:"last_message"`
	LastMessageAt time.Time   `json:"last_message_at"`
	Unread        int64       `json:"unread"`
}

// ConversationList is the response of GET /v1/inbox/conversations.
type ConversationList struct {
	Data     []Conversation `json:"data"`
	Accounts []InboxAccount `json:"accounts"`
}

// InboxQuery narrows GET /v1/inbox/conversations to an account or platform.
type InboxQuery struct {
	AccountID string
	Platform  string
}

// Message is one direct message.
type Message struct {
	ID     string    `json:"id"`
	Text   string    `json:"text"`
	SentAt time.Time `json:"sent_at"`
	// FromMe marks messages the connected account sent; Automated, the ones
	// a Postatron automation sent.
	FromMe    bool `json:"from_me"`
	Automated bool `json:"automated,omitempty"`
	// Notice marks a line the platform itself put in the thread.
	Notice      bool     `json:"notice,omitempty"`
	SenderName  string   `json:"sender_name,omitempty"`
	Attachments []string `json:"attachments,omitempty"`
}

// MessageList is the response of GET /v1/inbox/messages.
type MessageList struct {
	Data []Message `json:"data"`
}

// SendMessageRequest is the body of POST /v1/inbox/messages: a reply in an
// existing conversation, as the account. Instagram and Facebook allow a
// reply only within 24 hours of the person's last message.
type SendMessageRequest struct {
	AccountID      string `json:"account_id"`
	ConversationID string `json:"conversation_id"`
	// RecipientID is the other person, when the platform needs it named.
	RecipientID string `json:"recipient_id,omitempty"`
	Text        string `json:"text"`
}

// ListInboxPosts calls GET /v1/inbox/posts.
func (c *Client) ListInboxPosts(ctx context.Context, query InboxPostsQuery) (*InboxPostList, error) {
	params := url.Values{}
	setIf(params, "account_id", query.AccountID)
	setIf(params, "platform", query.Platform)
	setIf(params, "range", query.Range)
	var out InboxPostList
	if err := c.do(ctx, http.MethodGet, "/v1/inbox/posts", params, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListComments calls GET /v1/inbox/comments for one post of one account.
func (c *Client) ListComments(ctx context.Context, accountID, postID string) (*CommentList, error) {
	params := url.Values{"account_id": {accountID}, "post_id": {postID}}
	var out CommentList
	if err := c.do(ctx, http.MethodGet, "/v1/inbox/comments", params, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ReplyToComment calls POST /v1/inbox/comments.
func (c *Client) ReplyToComment(ctx context.Context, req ReplyToCommentRequest) (*Comment, error) {
	var out Comment
	if err := c.do(ctx, http.MethodPost, "/v1/inbox/comments", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListConversations calls GET /v1/inbox/conversations.
func (c *Client) ListConversations(ctx context.Context, query InboxQuery) (*ConversationList, error) {
	params := url.Values{}
	setIf(params, "account_id", query.AccountID)
	setIf(params, "platform", query.Platform)
	var out ConversationList
	if err := c.do(ctx, http.MethodGet, "/v1/inbox/conversations", params, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListMessages calls GET /v1/inbox/messages for one conversation.
func (c *Client) ListMessages(ctx context.Context, accountID, conversationID string) (*MessageList, error) {
	params := url.Values{"account_id": {accountID}, "conversation_id": {conversationID}}
	var out MessageList
	if err := c.do(ctx, http.MethodGet, "/v1/inbox/messages", params, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SendMessage calls POST /v1/inbox/messages.
func (c *Client) SendMessage(ctx context.Context, req SendMessageRequest) (*Message, error) {
	var out Message
	if err := c.do(ctx, http.MethodPost, "/v1/inbox/messages", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func setIf(params url.Values, key, value string) {
	if value != "" {
		params.Set(key, value)
	}
}
