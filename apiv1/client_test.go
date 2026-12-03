package apiv1_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/henrwal/postatron-cli/apiv1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClientRoundTrips(t *testing.T) {
	var gotAuth, gotPath, gotQuery, gotMethod string
	var gotBody apiv1.CreatePostRequest

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/posts":
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(apiv1.Post{ID: "p1", Status: "scheduled"})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/posts":
			_ = json.NewEncoder(w).Encode(apiv1.PostList{Data: []apiv1.Post{{ID: "p1"}}, NextCursor: "c2"})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/posts/p1":
			_ = json.NewEncoder(w).Encode(apiv1.Post{ID: "p1"})
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/posts/p1":
			_ = json.NewEncoder(w).Encode(apiv1.DeletePostResponse{ID: "p1", Cancelled: true, Status: "cancelled"})
		case r.URL.Path == "/v1/accounts":
			_ = json.NewEncoder(w).Encode(apiv1.AccountList{Data: []apiv1.Account{{ID: "a1", Platform: "x"}}})
		case r.URL.Path == "/v1/profiles":
			_ = json.NewEncoder(w).Encode(apiv1.ProfileList{Data: []apiv1.Profile{{ID: "default", Name: "Default", IsDefault: true}}})
		case r.URL.Path == "/v1/analytics":
			_ = json.NewEncoder(w).Encode(apiv1.AnalyticsReport{Range: apiv1.AnalyticsRange{Key: "7d"}})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/media/uploads":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(apiv1.Upload{ID: "u1", Status: "PENDING"})
		case r.URL.Path == "/v1/media/uploads/u1":
			_ = json.NewEncoder(w).Encode(apiv1.Upload{ID: "u1", Status: "READY"})
		case r.URL.Path == "/v1/usage":
			_ = json.NewEncoder(w).Encode(apiv1.UsageReport{Plan: apiv1.UsagePlan{Code: "STARTER"}})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/posts/p1/retry":
			var in apiv1.RetryPostRequest
			_ = json.NewDecoder(r.Body).Decode(&in)
			_ = json.NewEncoder(w).Encode(apiv1.Post{ID: "p1", Status: apiv1.StatusProcessing, Deliveries: []apiv1.Delivery{{AccountID: in.AccountIDs[0], Status: apiv1.StatusPending}}})
		case r.URL.Path == "/v1/events":
			_ = json.NewEncoder(w).Encode(apiv1.EventList{Data: []apiv1.Event{{ID: "e1", Kind: "post.failed", Status: apiv1.EventStatusError}}, NextCursor: "e0"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := apiv1.NewClient(server.URL+"/", "ptn_test")
	ctx := context.Background()

	when := time.Date(2026, 9, 10, 9, 0, 0, 0, time.UTC)
	post, err := client.CreatePost(ctx, apiv1.CreatePostRequest{
		Content: "hi", Platforms: []string{"x"}, Profile: "Acme",
		MediaURLs: []string{"https://example.com/a.jpg"}, ScheduledAt: &when,
	})
	require.NoError(t, err)
	assert.Equal(t, "p1", post.ID)
	assert.Equal(t, "Bearer ptn_test", gotAuth)
	assert.Equal(t, "hi", gotBody.Content)
	assert.Equal(t, []string{"x"}, gotBody.Platforms)
	assert.Equal(t, "Acme", gotBody.Profile)
	assert.Equal(t, []string{"https://example.com/a.jpg"}, gotBody.MediaURLs)

	from := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	list, err := client.ListPosts(ctx, apiv1.ListPostsQuery{Status: "scheduled", Platform: "x", Profile: "acme", From: &from, Limit: 10, Cursor: "c1"})
	require.NoError(t, err)
	assert.Equal(t, "c2", list.NextCursor)
	assert.Equal(t, "cursor=c1&from=2026-09-01T00%3A00%3A00Z&limit=10&platform=x&profile=acme&status=scheduled", gotQuery)

	got, err := client.GetPost(ctx, "p1")
	require.NoError(t, err)
	assert.Equal(t, "p1", got.ID)
	assert.Equal(t, "/v1/posts/p1", gotPath)

	deleted, err := client.DeletePost(ctx, "p1")
	require.NoError(t, err)
	assert.True(t, deleted.Cancelled)
	assert.Equal(t, http.MethodDelete, gotMethod)

	accounts, err := client.ListAccounts(ctx)
	require.NoError(t, err)
	assert.Len(t, accounts.Data, 1)

	profiles, err := client.ListProfiles(ctx)
	require.NoError(t, err)
	assert.True(t, profiles.Data[0].IsDefault)

	report, err := client.GetAnalytics(ctx, apiv1.AnalyticsQuery{Range: "7d", Profile: "Acme"})
	require.NoError(t, err)
	assert.Equal(t, "7d", report.Range.Key)
	assert.Equal(t, "profile=Acme&range=7d", gotQuery)

	upload, err := client.CreateUpload(ctx, apiv1.CreateUploadRequest{Purpose: "launch photo"})
	require.NoError(t, err)
	assert.Equal(t, "PENDING", upload.Status)
	upload, err = client.GetUpload(ctx, "u1")
	require.NoError(t, err)
	assert.Equal(t, "READY", upload.Status)

	usage, err := client.GetUsage(ctx)
	require.NoError(t, err)
	assert.Equal(t, "STARTER", usage.Plan.Code)

	retried, err := client.RetryPost(ctx, "p1", apiv1.RetryPostRequest{AccountIDs: []string{"ig1"}})
	require.NoError(t, err)
	assert.Equal(t, apiv1.StatusProcessing, retried.Status)
	assert.Equal(t, "ig1", retried.Deliveries[0].AccountID)
	assert.Equal(t, http.MethodPost, gotMethod)

	events, err := client.ListEvents(ctx, apiv1.ListEventsQuery{Range: "24h", Status: "error", Type: "posts", Limit: 5})
	require.NoError(t, err)
	assert.Equal(t, "e0", events.NextCursor)
	assert.Equal(t, "limit=5&range=24h&status=error&type=posts", gotQuery)
}

// The fields added for failures read back as an agent sees them.
func TestDeliveryAndPostCarryWhyTheyFailed(t *testing.T) {
	due := time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC)
	raw, err := json.Marshal(apiv1.Post{ID: "p1", Unpublished: &apiv1.PostUnpublished{Reason: apiv1.UnpublishedNoPlan, DueAt: due},
		Deliveries: []apiv1.Delivery{
			{AccountID: "ig1", Status: apiv1.StatusFailed, Error: "Reconnect it.", ErrorCode: apiv1.ErrorReconnect},
			{AccountID: "yt1", Status: apiv1.StatusPublished, Error: "The thumbnail was not set.", Warning: true},
			{AccountID: "x1", Status: apiv1.StatusPublished},
		}})
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"unpublished":{"reason":"no_plan","due_at":"2026-10-20T09:00:00Z"}`)
	assert.Contains(t, string(raw), `"error_code":"reconnect"`)
	assert.Contains(t, string(raw), `"warning":true`)
	assert.Contains(t, string(raw), `{"account_id":"x1","platform":"","username":"","status":"published"}`, "a clean delivery carries neither")
}

func TestClientDecodesErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "37")
		w.WriteHeader(http.StatusTooManyRequests)
		_ = json.NewEncoder(w).Encode(apiv1.ErrorBody{Error: apiv1.ErrorDetail{Code: apiv1.CodeRateLimited, Message: "slow down", Details: map[string]any{"limit": 60}}})
	}))
	defer server.Close()

	client := apiv1.NewClient(server.URL, "ptn_test")
	_, err := client.GetUsage(context.Background())
	require.Error(t, err)

	var apiErr *apiv1.APIError
	require.True(t, errors.As(err, &apiErr))
	assert.Equal(t, http.StatusTooManyRequests, apiErr.Status)
	assert.Equal(t, apiv1.CodeRateLimited, apiErr.Code)
	assert.Equal(t, "slow down", apiErr.Message)
	assert.Equal(t, 37*time.Second, apiErr.RetryAfter)
	assert.Equal(t, "rate_limited: slow down", apiErr.Error())

	noKey := apiv1.NewClient(server.URL, "")
	_, err = noKey.GetUsage(context.Background())
	require.ErrorContains(t, err, "no API key configured")
}

// The automation, inbox and account tool methods send the method, path, query
// and body their routes expect, escaping ids that go in the path.
func TestClientAutomationInboxAndAccountTools(t *testing.T) {
	type call struct {
		method, path, query string
		body                map[string]any
	}
	var got call

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = call{method: r.Method, path: r.URL.EscapedPath(), query: r.URL.RawQuery}
		if r.ContentLength > 0 {
			require.NoError(t, json.NewDecoder(r.Body).Decode(&got.body))
		}
		w.Header().Set("Content-Type", "application/json")
		created := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
		var out any
		switch r.Method + " " + got.path {
		case "GET /v1/automations":
			out = apiv1.AutomationList{Data: []apiv1.Automation{{ID: "f1", Keywords: []string{"price"}, CreatedAt: created}}, Limit: 10}
		case "POST /v1/automations":
			w.WriteHeader(http.StatusCreated)
			out = apiv1.Automation{ID: "f1", Enabled: true}
		case "PATCH /v1/automations/f%2F1":
			out = apiv1.Automation{ID: "f1", Enabled: false}
		case "DELETE /v1/automations/f1":
			out = apiv1.DeleteAutomationResponse{ID: "f1", Deleted: true}
		case "GET /v1/inbox/posts":
			out = apiv1.InboxPostList{Data: []apiv1.InboxPost{{ID: "p1", Comments: 4}}, Accounts: []apiv1.InboxAccount{{AccountID: "x1", Platform: "x", Supported: false, Reason: "X is never read"}}}
		case "GET /v1/inbox/comments":
			out = apiv1.CommentList{Data: []apiv1.Comment{{ID: "c1", Replies: []apiv1.Comment{{ID: "c2", ParentID: "c1", IsOwn: true}}}}}
		case "POST /v1/inbox/comments":
			w.WriteHeader(http.StatusCreated)
			out = apiv1.Comment{ID: "c3", ParentID: "c1", IsOwn: true}
		case "GET /v1/inbox/conversations":
			out = apiv1.ConversationList{Data: []apiv1.Conversation{{ID: "t1", Participant: apiv1.InboxPerson{ID: "u1"}, Unread: 2}}}
		case "GET /v1/inbox/messages":
			out = apiv1.MessageList{Data: []apiv1.Message{{ID: "m1", FromMe: false}}}
		case "POST /v1/inbox/messages":
			w.WriteHeader(http.StatusCreated)
			out = apiv1.Message{ID: "m2", FromMe: true}
		case "GET /v1/accounts/pin%2F1/pinterest/boards":
			out = apiv1.PinterestBoardList{Data: []apiv1.PinterestBoard{{ID: "b1", Name: "Spring", Default: true}}, DefaultBoardID: "b1"}
		case "POST /v1/accounts/pin1/pinterest/boards":
			w.WriteHeader(http.StatusCreated)
			out = apiv1.CreatePinterestBoardResponse{Board: apiv1.PinterestBoard{ID: "b2", Name: "Summer"}, DefaultBoardID: "b1"}
		case "PUT /v1/accounts/pin1/pinterest/default-board":
			out = apiv1.Account{ID: "pin1", Platform: "pinterest", DefaultBoardID: "b2"}
		case "GET /v1/accounts/tt1/tiktok/creator-info":
			out = apiv1.TikTokCreatorInfo{AccountID: "tt1", PrivacyLevelOptions: []string{"self_only"}, MaxVideoDurationSec: 600}
		case "PUT /v1/accounts/ig%201/profile":
			out = apiv1.Account{ID: "ig 1", ProfileID: "acme", ProfileName: "Acme"}
		case "DELETE /v1/accounts/ig1":
			out = apiv1.DisconnectAccountResponse{ID: "ig1", Disconnected: true, Message: "1 post is still scheduled to it."}
		default:
			w.WriteHeader(http.StatusNotFound)
			out = apiv1.ErrorBody{Error: apiv1.ErrorDetail{Code: apiv1.CodeNotFound, Message: r.Method + " " + got.path}}
		}
		_ = json.NewEncoder(w).Encode(out)
	}))
	defer server.Close()

	client := apiv1.NewClient(server.URL, "ptn_test")
	ctx := context.Background()

	automations, err := client.ListAutomations(ctx)
	require.NoError(t, err)
	assert.Equal(t, call{method: http.MethodGet, path: "/v1/automations"}, got)
	assert.Equal(t, 10, automations.Limit)
	assert.Equal(t, []string{"price"}, automations.Data[0].Keywords)

	automation, err := client.CreateAutomation(ctx, apiv1.CreateAutomationRequest{AccountID: "ig1", Keywords: []string{"price", "link"}, Reply: "Here it is"})
	require.NoError(t, err)
	assert.True(t, automation.Enabled)
	assert.Equal(t, http.MethodPost, got.method)
	assert.Equal(t, map[string]any{"account_id": "ig1", "keywords": []any{"price", "link"}, "reply": "Here it is"}, got.body, "paused is left out unless set")

	off := false
	automation, err = client.UpdateAutomation(ctx, "f/1", apiv1.UpdateAutomationRequest{Enabled: &off})
	require.NoError(t, err)
	assert.False(t, automation.Enabled)
	assert.Equal(t, call{method: http.MethodPatch, path: "/v1/automations/f%2F1", body: map[string]any{"enabled": false}}, got, "the id is escaped, and only what changes is sent")

	removed, err := client.DeleteAutomation(ctx, "f1")
	require.NoError(t, err)
	assert.True(t, removed.Deleted)
	assert.Equal(t, call{method: http.MethodDelete, path: "/v1/automations/f1"}, got)

	posts, err := client.ListInboxPosts(ctx, apiv1.InboxPostsQuery{AccountID: "ig1", Platform: "instagram", Range: "7d"})
	require.NoError(t, err)
	assert.Equal(t, call{method: http.MethodGet, path: "/v1/inbox/posts", query: "account_id=ig1&platform=instagram&range=7d"}, got)
	assert.Equal(t, int64(4), posts.Data[0].Comments)
	assert.False(t, posts.Accounts[0].Supported)
	_, err = client.ListInboxPosts(ctx, apiv1.InboxPostsQuery{})
	require.NoError(t, err)
	assert.Empty(t, got.query, "empty filters are left out")

	comments, err := client.ListComments(ctx, "ig1", "p 1")
	require.NoError(t, err)
	assert.Equal(t, call{method: http.MethodGet, path: "/v1/inbox/comments", query: "account_id=ig1&post_id=p+1"}, got)
	assert.Equal(t, "c1", comments.Data[0].Replies[0].ParentID)

	reply, err := client.ReplyToComment(ctx, apiv1.ReplyToCommentRequest{AccountID: "ig1", PostID: "p1", ParentID: "c1", Text: "Thanks!"})
	require.NoError(t, err)
	assert.True(t, reply.IsOwn)
	assert.Equal(t, call{method: http.MethodPost, path: "/v1/inbox/comments",
		body: map[string]any{"account_id": "ig1", "post_id": "p1", "parent_id": "c1", "text": "Thanks!"}}, got)

	conversations, err := client.ListConversations(ctx, apiv1.InboxQuery{Platform: "facebook"})
	require.NoError(t, err)
	assert.Equal(t, call{method: http.MethodGet, path: "/v1/inbox/conversations", query: "platform=facebook"}, got)
	assert.Equal(t, "u1", conversations.Data[0].Participant.ID)

	messages, err := client.ListMessages(ctx, "ig1", "t&1")
	require.NoError(t, err)
	assert.Equal(t, call{method: http.MethodGet, path: "/v1/inbox/messages", query: "account_id=ig1&conversation_id=t%261"}, got)
	assert.Len(t, messages.Data, 1)

	sent, err := client.SendMessage(ctx, apiv1.SendMessageRequest{AccountID: "ig1", ConversationID: "t1", Text: "Yes, today."})
	require.NoError(t, err)
	assert.True(t, sent.FromMe)
	assert.Equal(t, call{method: http.MethodPost, path: "/v1/inbox/messages",
		body: map[string]any{"account_id": "ig1", "conversation_id": "t1", "text": "Yes, today."}}, got, "recipient_id is left out unless set")

	boards, err := client.ListPinterestBoards(ctx, "pin/1")
	require.NoError(t, err)
	assert.Equal(t, call{method: http.MethodGet, path: "/v1/accounts/pin%2F1/pinterest/boards"}, got)
	assert.Equal(t, "b1", boards.DefaultBoardID)

	board, err := client.CreatePinterestBoard(ctx, "pin1", apiv1.CreatePinterestBoardRequest{Name: "Summer"})
	require.NoError(t, err)
	assert.Equal(t, "b2", board.Board.ID)
	assert.Equal(t, call{method: http.MethodPost, path: "/v1/accounts/pin1/pinterest/boards", body: map[string]any{"name": "Summer"}}, got)

	account, err := client.SetDefaultPinterestBoard(ctx, "pin1", apiv1.SetDefaultBoardRequest{Board: "Summer"})
	require.NoError(t, err)
	assert.Equal(t, "b2", account.DefaultBoardID)
	assert.Equal(t, call{method: http.MethodPut, path: "/v1/accounts/pin1/pinterest/default-board", body: map[string]any{"board": "Summer"}}, got)

	creator, err := client.GetTikTokCreatorInfo(ctx, "tt1")
	require.NoError(t, err)
	assert.Equal(t, call{method: http.MethodGet, path: "/v1/accounts/tt1/tiktok/creator-info"}, got)
	assert.Equal(t, []string{"self_only"}, creator.PrivacyLevelOptions)
	assert.Equal(t, 600, creator.MaxVideoDurationSec)

	moved, err := client.MoveAccount(ctx, "ig 1", apiv1.MoveAccountRequest{Profile: "Acme"})
	require.NoError(t, err)
	assert.Equal(t, "Acme", moved.ProfileName)
	assert.Equal(t, call{method: http.MethodPut, path: "/v1/accounts/ig%201/profile", body: map[string]any{"profile": "Acme"}}, got)

	disconnected, err := client.DisconnectAccount(ctx, "ig1")
	require.NoError(t, err)
	assert.True(t, disconnected.Disconnected)
	assert.NotEmpty(t, disconnected.Message)
	assert.Equal(t, call{method: http.MethodDelete, path: "/v1/accounts/ig1"}, got)
}

// UpdatePostRequest carries a queue only when one is given.
func TestUpdatePostRequestQueue(t *testing.T) {
	raw, err := json.Marshal(apiv1.UpdatePostRequest{Queue: "Weekday mornings"})
	require.NoError(t, err)
	assert.JSONEq(t, `{"queue":"Weekday mornings"}`, string(raw))

	raw, err = json.Marshal(apiv1.UpdatePostRequest{})
	require.NoError(t, err)
	assert.JSONEq(t, `{}`, string(raw))
}
