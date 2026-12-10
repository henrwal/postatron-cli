package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/henrwal/postatron-cli/apiv1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeOps struct {
	putURL         string
	directRequests []apiv1.CreateUploadRequest
	updated        []apiv1.UpdatePostRequest
	connects       []apiv1.ConnectAccountRequest
	created        []apiv1.CreatePostRequest
	listed         []apiv1.ListPostsQuery
	deleted        []string
	analysed       []apiv1.AnalyticsQuery
	purposes       []string
	slides         []apiv1.RenderSlidesRequest
	bulkDeleted    []string
	queueCreates   []apiv1.CreateQueueRequest
	queueUpdates   []apiv1.UpdateQueueRequest
	queueDeletes   []string
	retried        map[string][]string
	eventQueries   []apiv1.ListEventsQuery
	profileNames   []string
	renames        map[string]string
	profileDrops   []string
	sessions       []apiv1.CreateConnectSessionRequest
	sessionGets    []string

	automations     []apiv1.CreateAutomationRequest
	automationEdits []apiv1.UpdateAutomationRequest
	automationDrops []string

	inboxQueries        []apiv1.InboxPostsQuery
	commentReads        []string
	replies             []apiv1.ReplyToCommentRequest
	conversationQueries []apiv1.InboxQuery
	messageReads        []string
	messages            []apiv1.SendMessageRequest

	boardReads    []string
	boards        []string
	defaultBoards []string
	creatorReads  []string
	moves         []string
	disconnects   []string
}

func (f *fakeOps) CreateProfile(_ context.Context, req apiv1.CreateProfileRequest) (*apiv1.Profile, error) {
	f.profileNames = append(f.profileNames, req.Name)
	return &apiv1.Profile{ID: "8f2c1a9e", Name: req.Name, Accounts: []apiv1.Account{}}, nil
}

func (f *fakeOps) UpdateProfile(_ context.Context, id string, req apiv1.UpdateProfileRequest) (*apiv1.Profile, error) {
	if f.renames == nil {
		f.renames = map[string]string{}
	}
	f.renames[id] = req.Name
	return &apiv1.Profile{ID: "8f2c1a9e", Name: req.Name, Accounts: []apiv1.Account{{ID: "ig1", Platform: "instagram", Username: "acme.studio"}}}, nil
}

func (f *fakeOps) DeleteProfile(_ context.Context, id string) (*apiv1.DeleteProfileResponse, error) {
	f.profileDrops = append(f.profileDrops, id)
	return &apiv1.DeleteProfileResponse{ID: "8f2c1a9e", Deleted: true}, nil
}

func (f *fakeOps) CreateConnectSession(_ context.Context, req apiv1.CreateConnectSessionRequest) (*apiv1.ConnectSession, error) {
	f.sessions = append(f.sessions, req)
	return &apiv1.ConnectSession{ID: "cs_0123456789abcdef01234567", URL: "https://postatron.com/connect/ptc_secret", Status: apiv1.ConnectSessionPending,
		ProfileName: "Acme Ltd", Platforms: req.Platforms, AccountID: req.AccountID, RedirectURL: req.RedirectURL,
		ExpiresAt: time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC)}, nil
}

func (f *fakeOps) GetConnectSession(_ context.Context, id string) (*apiv1.ConnectSession, error) {
	f.sessionGets = append(f.sessionGets, id)
	at := time.Date(2026, 11, 2, 9, 12, 0, 0, time.UTC)
	return &apiv1.ConnectSession{ID: id, Status: apiv1.ConnectSessionConnected, ProfileName: "Acme Ltd", Platforms: []string{"instagram"},
		RedirectURL: "https://app.example.com/connected", ConnectedAt: &at,
		Account: &apiv1.Account{ID: "ig1", Platform: "instagram", Username: "acme.studio"}}, nil
}

func (f *fakeOps) RetryPost(_ context.Context, id string, req apiv1.RetryPostRequest) (*apiv1.Post, error) {
	if f.retried == nil {
		f.retried = map[string][]string{}
	}
	f.retried[id] = req.AccountIDs
	return &apiv1.Post{ID: id, Status: apiv1.StatusProcessing, Deliveries: []apiv1.Delivery{
		{Platform: "x", Username: "henry", Status: apiv1.StatusPublished, URL: "https://x.com/henry/status/1"},
		{Platform: "instagram", Username: "henrygram", Status: apiv1.StatusPending},
	}}, nil
}

func (f *fakeOps) ListEvents(_ context.Context, q apiv1.ListEventsQuery) (*apiv1.EventList, error) {
	f.eventQueries = append(f.eventQueries, q)
	return &apiv1.EventList{NextCursor: "e0", Data: []apiv1.Event{{
		ID: "e1", At: time.Date(2026, 10, 22, 9, 0, 0, 0, time.UTC), Kind: "post.partial", Status: apiv1.EventStatusError, PostID: "p1",
		Message: "Failed on 1 of 2 accounts.",
		Accounts: []apiv1.EventAccount{
			{ID: "x1", Platform: "x", Status: apiv1.EventStatusOK},
			{ID: "ig1", Platform: "instagram", Status: apiv1.EventStatusError, Message: "Reconnect it.", ErrorCode: apiv1.ErrorReconnect},
		},
	}}}, nil
}

func (f *fakeOps) CreatePost(_ context.Context, req apiv1.CreatePostRequest) (*apiv1.Post, error) {
	f.created = append(f.created, req)
	return &apiv1.Post{ID: "p1", Status: "pending", Content: req.Content, CreatedAt: time.Date(2026, 9, 5, 10, 0, 0, 0, time.UTC),
		Deliveries: []apiv1.Delivery{{Platform: "x", Username: "henry", Status: "pending"}}}, nil
}

func (f *fakeOps) ListPosts(_ context.Context, q apiv1.ListPostsQuery) (*apiv1.PostList, error) {
	f.listed = append(f.listed, q)
	return &apiv1.PostList{Data: []apiv1.Post{{ID: "p1", Status: "published", Content: "hello world", CreatedAt: time.Date(2026, 9, 5, 10, 0, 0, 0, time.UTC),
		Deliveries: []apiv1.Delivery{{Platform: "x"}, {Platform: "linkedin"}}}}, NextCursor: "abc"}, nil
}

func (f *fakeOps) GetPost(_ context.Context, id string) (*apiv1.Post, error) {
	return &apiv1.Post{ID: id, Status: "failed", Content: "x", CreatedAt: time.Unix(0, 0), Deliveries: []apiv1.Delivery{{Platform: "linkedin", Username: "h", Status: "failed", Error: "token expired"}}}, nil
}

func (f *fakeOps) UpdatePost(_ context.Context, id string, req apiv1.UpdatePostRequest) (*apiv1.Post, error) {
	f.updated = append(f.updated, req)
	return &apiv1.Post{ID: id, Status: "scheduled", Deliveries: []apiv1.Delivery{{Platform: "instagram", Username: "henry", Status: "pending"}}}, nil
}

func (f *fakeOps) ConnectAccount(_ context.Context, req apiv1.ConnectAccountRequest) (*apiv1.ConnectLink, error) {
	f.connects = append(f.connects, req)
	return &apiv1.ConnectLink{Platform: req.Platform, ConnectURL: "https://postatron.com/dashboard/socials?connect=" + req.Platform, Hint: "Open the link to connect."}, nil
}

func (f *fakeOps) DeletePost(_ context.Context, id string) (*apiv1.DeletePostResponse, error) {
	f.deleted = append(f.deleted, id)
	if id == "published" {
		return &apiv1.DeletePostResponse{ID: id, Status: "published", Cancelled: false, Message: "already out"}, nil
	}
	return &apiv1.DeletePostResponse{ID: id, Status: "cancelled", Cancelled: true}, nil
}

func (f *fakeOps) ListAccounts(_ context.Context) (*apiv1.AccountList, error) {
	connected := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	return &apiv1.AccountList{Data: []apiv1.Account{
		{ID: "a1", Platform: "x", Username: "henry", Status: "connected", ProfileID: "default", ProfileName: "Default", ConnectedAt: connected},
		{ID: "a2", Platform: "x", Username: "acmehq", Status: "connected", ProfileID: "p-acme", ProfileName: "Acme", ConnectedAt: connected},
	}}, nil
}

func (f *fakeOps) ListQueues(_ context.Context) (*apiv1.QueueList, error) {
	next := time.Date(2026, 10, 12, 9, 0, 0, 0, time.UTC)
	return &apiv1.QueueList{Data: []apiv1.Queue{
		{ID: "q1", Name: "Weekday mornings", ProfileName: "Default", Timezone: "UTC", Slots: []apiv1.QueueSlot{{Day: 1, Time: "09:00"}, {Day: 2, Time: "09:00"}}, Active: true, NextSlot: &next, Queued: 3},
		{ID: "q2", Name: "Weekends", ProfileName: "Acme", Timezone: "UTC", NextSlotError: "This queue is paused."},
	}}, nil
}

func (f *fakeOps) ListProfiles(_ context.Context) (*apiv1.ProfileList, error) {
	return &apiv1.ProfileList{Data: []apiv1.Profile{
		{ID: "default", Name: "Default", IsDefault: true, Accounts: []apiv1.Account{{Platform: "x", Username: "henry"}}},
		{ID: "p-acme", Name: "Acme", Accounts: []apiv1.Account{}},
	}}, nil
}

func (f *fakeOps) GetAnalytics(_ context.Context, q apiv1.AnalyticsQuery) (*apiv1.AnalyticsReport, error) {
	f.analysed = append(f.analysed, q)
	likes := int64(4)
	return &apiv1.AnalyticsReport{
		Range:       apiv1.AnalyticsRange{Key: "7d", Start: "2026-09-29T00:00:00Z", End: "2026-10-06T00:00:00Z"},
		Summary:     apiv1.AnalyticsSummary{EngagementRate: 3.25, EngagementRateBasis: "reach", Engagements: 40, PostsThisPeriod: 3},
		PerPlatform: []apiv1.AnalyticsPlatformRow{{Platform: "instagram", Posts: 3, Likes: 30}},
		TopPosts:    []apiv1.AnalyticsPost{{Platform: "instagram", PublishedAt: "2026-10-01T09:00:00Z", Text: "Launch", Likes: &likes, Engagement: 12}},
	}, nil
}

func (f *fakeOps) RenderSlides(_ context.Context, req apiv1.RenderSlidesRequest) (*apiv1.RenderedSlides, error) {
	f.slides = append(f.slides, req)
	out := &apiv1.RenderedSlides{Width: 1080, Height: 1920, Warnings: []string{"Slide 1: 🔥 can't be drawn on a slide, so it was left out."}}
	for i := range req.Slides {
		id := fmt.Sprintf("s%d", i+1)
		out.MediaIDs = append(out.MediaIDs, id)
		out.Slides = append(out.Slides, apiv1.RenderedSlide{ID: id, URL: "https://cdn.example/" + id + ".jpg"})
	}
	return out, nil
}

func (f *fakeOps) CreateUpload(_ context.Context, req apiv1.CreateUploadRequest) (*apiv1.Upload, error) {
	f.purposes = append(f.purposes, req.Purpose)
	up := &apiv1.Upload{ID: "u1", Status: "PENDING", UploadURL: "https://postatron.com/dashboard/upload?u=u1", ExpiresAt: "2026-10-07T09:00:00Z"}
	if req.Filename != "" && f.putURL != "" {
		f.directRequests = append(f.directRequests, req)
		up.PutURL = f.putURL
		up.PutHeaders = map[string]string{"Content-Type": "image/jpeg", "If-None-Match": "*"}
	}
	return up, nil
}

func (f *fakeOps) GetUpload(_ context.Context, id string) (*apiv1.Upload, error) {
	return &apiv1.Upload{ID: id, Status: "READY", Filename: "shoe.jpg", ExpiresAt: "2026-10-07T09:00:00Z"}, nil
}

func (f *fakeOps) GetUsage(_ context.Context) (*apiv1.UsageReport, error) {
	return &apiv1.UsageReport{
		Period:           apiv1.UsagePeriod{Start: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC), End: time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)},
		Plan:             apiv1.UsagePlan{Code: "STARTER", Name: "Starter", Interval: "month", Status: "ACTIVE", ConnectedAccounts: 2, MaxConnectedAccounts: 5},
		DestinationPosts: apiv1.UncappedCounter(12),
		XPosts:           apiv1.CappedCounter(7, 300),
		XLinkPosts:       apiv1.CappedCounter(1, 10),
		ByPlatform:       map[string]int{"x": 7, "linkedin": 5},
		RateLimits:       apiv1.UsageRateLimits{WritesPerMinute: 30, ReadsPerMinute: 60, UploadsPerMinute: 120, WritesPerHour: 1800},
	}, nil
}

func (f *fakeOps) DeletePosts(_ context.Context, req apiv1.DeletePostsRequest) (*apiv1.DeletePostsResponse, error) {
	f.bulkDeleted = append(f.bulkDeleted, req.IDs...)
	return &apiv1.DeletePostsResponse{Deleted: req.IDs, Failed: []apiv1.DeletePostsError{}}, nil
}

func (f *fakeOps) CreateQueue(_ context.Context, req apiv1.CreateQueueRequest) (*apiv1.Queue, error) {
	f.queueCreates = append(f.queueCreates, req)
	return &apiv1.Queue{ID: "q2", Name: req.Name, Timezone: req.Timezone, Slots: req.Slots, Active: !req.Paused}, nil
}

func (f *fakeOps) UpdateQueue(_ context.Context, id string, req apiv1.UpdateQueueRequest) (*apiv1.Queue, error) {
	f.queueUpdates = append(f.queueUpdates, req)
	return &apiv1.Queue{ID: id, Name: id, Timezone: "UTC", Active: req.Active == nil || *req.Active}, nil
}

func (f *fakeOps) DeleteQueue(_ context.Context, id string) (*apiv1.DeleteQueueResponse, error) {
	f.queueDeletes = append(f.queueDeletes, id)
	return &apiv1.DeleteQueueResponse{ID: id, Deleted: true, Message: "Posts it had placed stay scheduled."}, nil
}

// uncappedUsage reports X link posts as a count with no limit, the way the
// API reports any counter a plan does not cap.
type uncappedUsage struct{ *fakeOps }

func (u *uncappedUsage) GetUsage(ctx context.Context) (*apiv1.UsageReport, error) {
	report, err := u.fakeOps.GetUsage(ctx)
	if err != nil {
		return nil, err
	}
	report.XLinkPosts = apiv1.UncappedCounter(1)
	return report, nil
}

func run(t *testing.T, ops apiv1.Operations, args ...string) (string, error) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	root, g := newRootCommand(&stdout, &stderr)
	g.client = ops
	root.SetArgs(args)
	err := root.Execute()
	return stdout.String(), err
}

func TestCommands(t *testing.T) {
	root, _ := newRootCommand(&bytes.Buffer{}, &bytes.Buffer{})
	names := make([]string, 0)
	for _, cmd := range root.Commands() {
		if cmd.Name() == "help" || cmd.Name() == "completion" {
			continue
		}
		names = append(names, cmd.Name())
	}
	assert.ElementsMatch(t, []string{
		"create-post", "list-posts", "get-post", "delete-post", "list-accounts", "list-profiles", "list-queues", "get-usage", "get-analytics",
		"upload", "create-upload", "get-upload", "render-slides", "update-post", "connect-account",
		"delete-posts", "create-queue", "update-queue", "delete-queue", "retry-post", "list-events", "webhooks",
		"create-profile", "rename-profile", "delete-profile", "create-connect-session", "get-connect-session",
		"list-automations", "create-automation", "update-automation", "delete-automation",
		"list-inbox-posts", "list-comments", "reply-to-comment", "list-conversations", "list-messages", "send-message",
		"list-pinterest-boards", "create-pinterest-board", "set-default-pinterest-board", "get-tiktok-creator-info", "move-account", "disconnect-account",
	}, names)
}

// fakeHooks stands in for the client's webhook calls.
type fakeHooks struct {
	created []apiv1.CreateWebhookRequest
	deleted []string
	tested  []string
	result  apiv1.WebhookTestResult
}

func (f *fakeHooks) ListWebhooks(context.Context) (*apiv1.WebhookList, error) {
	return &apiv1.WebhookList{Data: []apiv1.Webhook{
		{ID: "wh_1", URL: "https://example.com/hooks", Events: []string{"*"}, Enabled: true,
			LastAttempt: &apiv1.WebhookAttempt{At: time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC), Succeeded: true, StatusCode: 200}},
		{ID: "wh_2", URL: "https://example.com/off", Events: []string{"post.failed"}, Enabled: false,
			DisabledReason: "Switched off after 20 deliveries in a row failed."},
	}}, nil
}

func (f *fakeHooks) CreateWebhook(_ context.Context, req apiv1.CreateWebhookRequest) (*apiv1.Webhook, error) {
	f.created = append(f.created, req)
	return &apiv1.Webhook{ID: "wh_3", URL: req.URL, Events: []string{"*"}, Enabled: true, Secret: "whsec_once"}, nil
}

func (f *fakeHooks) UpdateWebhook(_ context.Context, id string, _ apiv1.UpdateWebhookRequest) (*apiv1.Webhook, error) {
	return &apiv1.Webhook{ID: id}, nil
}

func (f *fakeHooks) DeleteWebhook(_ context.Context, id string) (*apiv1.DeleteWebhookResponse, error) {
	f.deleted = append(f.deleted, id)
	return &apiv1.DeleteWebhookResponse{ID: id, Deleted: true}, nil
}

func (f *fakeHooks) TestWebhook(_ context.Context, id string) (*apiv1.WebhookTestResult, error) {
	f.tested = append(f.tested, id)
	return &f.result, nil
}

func (f *fakeHooks) RotateWebhookSecret(_ context.Context, id string) (*apiv1.Webhook, error) {
	return &apiv1.Webhook{ID: id, Secret: "whsec_new"}, nil
}

func runHooks(t *testing.T, hooks *fakeHooks, args ...string) (string, error) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	root, g := newRootCommand(&stdout, &stderr)
	g.hooks = hooks
	root.SetArgs(args)
	err := root.Execute()
	return stdout.String(), err
}

func TestWebhookCommands(t *testing.T) {
	hooks := &fakeHooks{result: apiv1.WebhookTestResult{DeliveryID: "whd_1", Delivered: true, StatusCode: 204, DurationMs: 80}}

	out, err := runHooks(t, hooks, "webhooks", "list")
	require.NoError(t, err)
	assert.Contains(t, out, "wh_1")
	assert.Contains(t, out, "every event")
	assert.Contains(t, out, "ok 200")
	assert.Contains(t, out, "wh_2: Switched off after 20 deliveries")

	out, err = runHooks(t, hooks, "webhooks", "create", "--url", "https://example.com/hooks", "--events", "post.failed,post.partial")
	require.NoError(t, err)
	assert.Equal(t, []apiv1.CreateWebhookRequest{{URL: "https://example.com/hooks", Events: []string{"post.failed", "post.partial"}}}, hooks.created)
	assert.Contains(t, out, "whsec_once", "the secret is printed the one time it exists")

	out, err = runHooks(t, hooks, "webhooks", "test", "wh_1")
	require.NoError(t, err)
	assert.Contains(t, out, "answered 204 in 80 ms")

	hooks.result = apiv1.WebhookTestResult{DeliveryID: "whd_2", Error: "The endpoint answered 500."}
	out, err = runHooks(t, hooks, "webhooks", "test", "wh_1")
	assert.Error(t, err, "a failed test exits non-zero, for scripts")
	assert.Contains(t, out, "The endpoint answered 500.")

	out, err = runHooks(t, hooks, "webhooks", "delete", "wh_1")
	require.NoError(t, err)
	assert.Equal(t, []string{"wh_1"}, hooks.deleted)
	assert.Contains(t, out, "Deleted webhook wh_1")

	_, err = runHooks(t, hooks, "webhooks", "create")
	assert.Error(t, err, "--url is required")
}

func TestCreatePostTakesAnIdempotencyKey(t *testing.T) {
	ops := &fakeOps{}
	_, err := run(t, ops, "create-post", "--content", "hi", "--platforms", "x", "--idempotency-key", "deploy-2026-11-01")
	require.NoError(t, err)
	require.Len(t, ops.created, 1)
	assert.Equal(t, "deploy-2026-11-01", ops.created[0].IdempotencyKey)
}

func TestRetryPostAndEvents(t *testing.T) {
	ops := &fakeOps{}
	out, err := run(t, ops, "retry-post", "p1", "--account-ids", "ig1")
	require.NoError(t, err)
	assert.Equal(t, []string{"ig1"}, ops.retried["p1"])
	assert.Contains(t, out, "Post p1  [processing]")
	assert.Contains(t, out, "postatron get-post p1")

	_, err = run(t, ops, "retry-post", "p2")
	require.NoError(t, err)
	assert.Nil(t, ops.retried["p2"], "no accounts named retries every one that failed")

	out, err = run(t, ops, "list-events", "--range", "24h", "--status", "error", "--limit", "5")
	require.NoError(t, err)
	assert.Equal(t, apiv1.ListEventsQuery{Range: "24h", Status: "error", Limit: 5}, ops.eventQueries[0])
	assert.Contains(t, out, "post.partial")
	assert.Contains(t, out, "[reconnect] Reconnect it.")
	assert.Contains(t, out, "--cursor e0")

	out, err = run(t, ops, "connect-account", "--account-id", "ig1")
	require.NoError(t, err)
	assert.Equal(t, "ig1", ops.connects[0].AccountID)
	assert.Empty(t, ops.connects[0].Platform)

	_, err = run(t, ops, "connect-account")
	require.Error(t, err, "a platform or an account to reconnect")
}

func TestProfileCommands(t *testing.T) {
	ops := &fakeOps{}
	out, err := run(t, ops, "create-profile", "Acme Ltd")
	require.NoError(t, err)
	assert.Equal(t, []string{"Acme Ltd"}, ops.profileNames)
	assert.Contains(t, out, `Profile 8f2c1a9e  "Acme Ltd"`)
	assert.Contains(t, out, "(none)")

	out, err = run(t, ops, "rename-profile", "Acme", "Acme Studio")
	require.NoError(t, err)
	assert.Equal(t, "Acme Studio", ops.renames["Acme"])
	assert.Contains(t, out, "instagram:acme.studio")

	out, err = run(t, ops, "delete-profile", "Acme Studio")
	require.NoError(t, err)
	assert.Equal(t, []string{"Acme Studio"}, ops.profileDrops)
	assert.Contains(t, out, "Deleted profile 8f2c1a9e.")

	_, err = run(t, ops, "rename-profile", "Acme")
	assert.Error(t, err, "a new name is needed")
}

func TestConnectSessionCommands(t *testing.T) {
	ops := &fakeOps{}
	out, err := run(t, ops, "create-connect-session", "--profile", "Acme Ltd", "--platforms", "instagram,linkedin_page",
		"--redirect-url", "https://app.example.com/connected", "--expires-in", "1800")
	require.NoError(t, err)
	assert.Equal(t, apiv1.CreateConnectSessionRequest{Profile: "Acme Ltd", Platforms: []string{"instagram", "linkedin_page"},
		RedirectURL: "https://app.example.com/connected", ExpiresIn: 1800}, ops.sessions[0])
	assert.Contains(t, out, "Link:      https://postatron.com/connect/ptc_secret")
	assert.Contains(t, out, "Platforms: instagram, linkedin_page")
	assert.Contains(t, out, "Expires:   2026-11-02T10:00:00Z")

	_, err = run(t, ops, "create-connect-session", "--account-id", "ig1", "--redirect-url", "http://localhost:3000/back")
	require.NoError(t, err)
	assert.Equal(t, apiv1.CreateConnectSessionRequest{AccountID: "ig1", RedirectURL: "http://localhost:3000/back"}, ops.sessions[1])

	_, err = run(t, ops, "create-connect-session", "--redirect-url", "https://app.example.com/connected")
	assert.Error(t, err, "a profile or an account to reconnect")
	_, err = run(t, ops, "create-connect-session", "--profile", "Acme Ltd")
	assert.Error(t, err, "--redirect-url is required")
	assert.Len(t, ops.sessions, 2)

	out, err = run(t, ops, "get-connect-session", "cs_0123456789abcdef01234567")
	require.NoError(t, err)
	assert.Equal(t, []string{"cs_0123456789abcdef01234567"}, ops.sessionGets)
	assert.Contains(t, out, "[connected]")
	assert.Contains(t, out, "Connected: instagram:acme.studio (ig1)")
	assert.NotContains(t, out, "Link:", "only the answer to create carries the link")
}

func TestAFailedPostSaysWhyAndHowToRetry(t *testing.T) {
	var buf bytes.Buffer
	printPost(&buf, apiv1.Post{ID: "p1", Status: apiv1.StatusPartial, Deliveries: []apiv1.Delivery{
		{Platform: "youtube", Username: "henrytube", Status: apiv1.StatusPublished, URL: "https://youtu.be/1", Error: "The thumbnail was not set.", Warning: true},
		{Platform: "instagram", Username: "henrygram", Status: apiv1.StatusFailed, Error: "Reconnect it.", ErrorCode: apiv1.ErrorReconnect},
	}})
	out := buf.String()
	assert.Contains(t, out, "published (warning)")
	assert.Contains(t, out, "[reconnect] Reconnect it.")
	assert.Contains(t, out, "postatron retry-post p1")
}

func TestUpdatePost(t *testing.T) {
	ops := &fakeOps{}
	_, err := run(t, ops, "update-post", "p_1", "--add-platforms", "instagram", "--profile", "Acme")
	require.NoError(t, err)
	require.Len(t, ops.updated, 1)
	assert.Equal(t, []string{"instagram"}, ops.updated[0].AddPlatforms)
	assert.Equal(t, "Acme", ops.updated[0].Profile)
	assert.Nil(t, ops.updated[0].Content, "text left alone unless --content is given")

	_, err = run(t, ops, "update-post", "p_1", "--content", "")
	require.NoError(t, err)
	require.NotNil(t, ops.updated[1].Content, "an explicit --content is sent even when empty, so the API can refuse it")

	_, err = run(t, ops, "update-post", "p_1", "--scheduled-at", "soon")
	require.Error(t, err)
	_, err = run(t, ops, "update-post", "draft_1", "--add-platforms", "linkedin", "--publish-now")
	require.NoError(t, err)
	assert.True(t, ops.updated[len(ops.updated)-1].PublishNow)

	_, err = run(t, ops, "update-post", "draft_1", "--publish-now", "--scheduled-at", "2026-09-10T09:00:00Z")
	require.Error(t, err, "publishing now and at a time are contradictory")
}

func TestConnectAccount(t *testing.T) {
	ops := &fakeOps{}
	out, err := run(t, ops, "connect-account", "x")
	require.NoError(t, err)
	assert.Contains(t, out, "https://postatron.com/dashboard/socials?connect=x")
	assert.Equal(t, "x", ops.connects[0].Platform)
}

func TestCreatePost(t *testing.T) {
	ops := &fakeOps{}
	out, err := run(t, ops, "create-post", "--content", "Launch day!", "--platforms", "x,linkedin", "--scheduled-at", "2026-09-10T09:00:00Z")
	require.NoError(t, err)
	require.Len(t, ops.created, 1)
	assert.Equal(t, []string{"x", "linkedin"}, ops.created[0].Platforms)
	assert.Equal(t, time.Date(2026, 9, 10, 9, 0, 0, 0, time.UTC), ops.created[0].ScheduledAt.UTC())
	assert.Contains(t, out, "Post p1  [pending]")
	assert.Contains(t, out, "@henry")

	_, err = run(t, ops, "create-post", "--content", "For Acme", "--platforms", "instagram", "--profile", "Acme",
		"--media-urls", "https://example.com/a.jpg,https://example.com/b.jpg", "--media-ids", "u1")
	require.NoError(t, err)
	require.Len(t, ops.created, 2)
	assert.Equal(t, "Acme", ops.created[1].Profile)
	assert.Equal(t, []string{"https://example.com/a.jpg", "https://example.com/b.jpg"}, ops.created[1].MediaURLs)
	assert.Equal(t, []string{"u1"}, ops.created[1].MediaIDs)

	_, err = run(t, ops, "create-post", "--content", "x", "--scheduled-at", "soon")
	require.Error(t, err)
	assert.Equal(t, 2, exitCode(err))

	_, err = run(t, ops, "create-post")
	require.Error(t, err, "content is required")
}

func TestJSONOutput(t *testing.T) {
	out, err := run(t, &fakeOps{}, "--json", "get-usage")
	require.NoError(t, err)
	var report apiv1.UsageReport
	require.NoError(t, json.Unmarshal([]byte(out), &report))
	assert.Nil(t, report.DestinationPosts.Limit, "posts are not capped")
	require.NotNil(t, report.XPosts.Remaining)
	assert.Equal(t, 293, *report.XPosts.Remaining)
	assert.Contains(t, out, `"limit": null`, "no cap is written as null")
}

func TestHumanOutput(t *testing.T) {
	ops := &fakeOps{}
	out, err := run(t, ops, "list-posts", "--status", "published", "--limit", "5")
	require.NoError(t, err)
	assert.Equal(t, "published", ops.listed[0].Status)
	assert.Equal(t, 5, ops.listed[0].Limit)
	assert.Contains(t, out, "x,linkedin")
	assert.Contains(t, out, "--cursor abc")

	out, err = run(t, ops, "get-post", "p7")
	require.NoError(t, err)
	assert.Contains(t, out, "token expired")

	out, err = run(t, ops, "delete-post", "published")
	require.NoError(t, err)
	assert.Contains(t, out, "Not deleted")

	out, err = run(t, ops, "list-accounts")
	require.NoError(t, err)
	assert.Contains(t, out, "henry")
	assert.Contains(t, out, "PROFILE")

	out, err = run(t, ops, "list-accounts", "--profile", "acme")
	require.NoError(t, err)
	assert.Contains(t, out, "acmehq", "profile names match regardless of case")
	assert.NotContains(t, out, "henry ")

	out, err = run(t, ops, "list-profiles")
	require.NoError(t, err)
	assert.Contains(t, out, "x:henry")
	assert.Contains(t, out, "(none)")

	out, err = run(t, ops, "get-analytics", "--range", "7d", "--profile", "Acme")
	require.NoError(t, err)
	assert.Equal(t, apiv1.AnalyticsQuery{Range: "7d", Profile: "Acme"}, ops.analysed[0])
	assert.Contains(t, out, "Engagement rate: 3.25% (reach)")
	assert.Contains(t, out, "Launch")

	out, err = run(t, ops, "get-usage")
	require.NoError(t, err)
	assert.Contains(t, out, "Destination-posts: 12 (no cap)")
	assert.Contains(t, out, "X posts:           7 / 300 (293 remaining)")
	assert.Contains(t, out, "30 writes, 60 reads, 120 uploads per minute")
	assert.Contains(t, out, "X link posts:      1 / 10 (9 remaining)", "a capped counter keeps its limit")

	uncapped := &uncappedUsage{fakeOps: ops}
	out, err = run(t, uncapped, "get-usage")
	require.NoError(t, err)
	assert.Contains(t, out, "X link posts:      1 (no cap)")
	assert.Contains(t, out, "linkedin  5")
}

func TestExitCodes(t *testing.T) {
	assert.Equal(t, 3, exitCode(&apiv1.APIError{Code: apiv1.CodeUnauthorized}))
	assert.Equal(t, 4, exitCode(&apiv1.APIError{Code: apiv1.CodeQuotaExceeded}))
	assert.Equal(t, 1, exitCode(&apiv1.APIError{Code: apiv1.CodeInternal}))
}

func TestUploadCommands(t *testing.T) {
	ops := &fakeOps{}
	out, err := run(t, ops, "create-upload", "--purpose", "launch photo")
	require.NoError(t, err)
	assert.Equal(t, []string{"launch photo"}, ops.purposes)
	assert.Contains(t, out, "Link:    https://postatron.com/dashboard/upload?u=u1")

	out, err = run(t, ops, "get-upload", "u1")
	require.NoError(t, err)
	assert.Contains(t, out, "Upload u1  [READY]")
	assert.Contains(t, out, "shoe.jpg")
}

// upload sends each file to the signed address with exactly the headers the
// server named, then confirms it, and prints the ids for create-post.
func TestUploadSendsFilesStraightToTheSignedAddress(t *testing.T) {
	var got []byte
	var headers http.Header
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		headers = r.Header.Clone()
		got, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	path := filepath.Join(t.TempDir(), "slide-1.jpg")
	require.NoError(t, os.WriteFile(path, []byte("\xff\xd8\xff fake jpeg"), 0o600))

	ops := &fakeOps{putURL: target.URL + "/put"}
	out, err := run(t, ops, "upload", path)
	require.NoError(t, err)
	assert.Equal(t, "\xff\xd8\xff fake jpeg", string(got))
	assert.Equal(t, "image/jpeg", headers.Get("Content-Type"))
	assert.Equal(t, "*", headers.Get("If-None-Match"))
	require.Len(t, ops.directRequests, 1)
	assert.Equal(t, "slide-1.jpg", ops.directRequests[0].Filename)
	assert.Equal(t, int64(len(got)), ops.directRequests[0].Size)
	assert.Contains(t, out, "u1  slide-1.jpg")
}

func TestUploadSaysWhenTheServerCannotTakeDirectUploads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.jpg")
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o600))
	_, err := run(t, &fakeOps{}, "upload", path)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "create-upload")
}

func TestRenderSlides(t *testing.T) {
	ops := &fakeOps{}
	out, err := run(t, ops, "render-slides", "--slide", "5 habits 🔥", "--slide", "1. Phone stays in the kitchen", "--style", "box")
	require.NoError(t, err)
	require.Len(t, ops.slides, 1)
	assert.Equal(t, "box", ops.slides[0].Style)
	assert.Equal(t, []apiv1.SlideInput{{Text: "5 habits 🔥"}, {Text: "1. Phone stays in the kitchen"}}, ops.slides[0].Slides)
	assert.Contains(t, out, "2 slides, 1080 by 1920")
	assert.Contains(t, out, "Media ids: s1,s2")
	assert.Contains(t, out, "Note: Slide 1")

	file := filepath.Join(t.TempDir(), "slides.json")
	require.NoError(t, os.WriteFile(file, []byte(`{"style": "plain", "size": "feed", "slides": [{"text": "On a photo", "image_url": "https://example.com/a.jpg"}]}`), 0o600))
	_, err = run(t, ops, "render-slides", "--from", file, "--style", "outline")
	require.NoError(t, err)
	got := ops.slides[1]
	assert.Equal(t, "outline", got.Style, "a flag beside the file wins")
	assert.Equal(t, "feed", got.Size)
	assert.Equal(t, "https://example.com/a.jpg", got.Slides[0].ImageURL)

	assert.Nil(t, got.Brand, "no brand unless asked for")

	brandFile := filepath.Join(t.TempDir(), "brand.json")
	require.NoError(t, os.WriteFile(brandFile, []byte(`{"brand": {"text": "etuda.com", "logo_id": "u9"}, "slides": [{"text": "Track it"}]}`), 0o600))
	_, err = run(t, ops, "render-slides", "--from", brandFile, "--brand-text", "etuda.app")
	require.NoError(t, err)
	assert.Equal(t, &apiv1.SlideBrand{Text: "etuda.app", LogoID: "u9"}, ops.slides[2].Brand, "a brand flag wins over the file's and keeps the rest")

	_, err = run(t, ops, "render-slides", "--slide", "Track it", "--brand-logo-url", "https://example.com/logo.png")
	require.NoError(t, err)
	assert.Equal(t, &apiv1.SlideBrand{LogoURL: "https://example.com/logo.png"}, ops.slides[3].Brand)

	_, err = run(t, ops, "render-slides")
	assert.Error(t, err)
}

func TestQueues(t *testing.T) {
	ops := &fakeOps{}
	out, err := run(t, ops, "list-queues")
	require.NoError(t, err)
	assert.Contains(t, out, "Weekday mornings")
	assert.Contains(t, out, "2026-10-12T09:00:00Z")
	assert.Contains(t, out, "This queue is paused.")

	_, err = run(t, ops, "create-post", "--content", "Whenever", "--platforms", "x", "--queue", "Weekday mornings")
	require.NoError(t, err)
	require.Len(t, ops.created, 1)
	assert.Equal(t, "Weekday mornings", ops.created[0].Queue)
	assert.Nil(t, ops.created[0].ScheduledAt)

	_, err = run(t, ops, "create-post", "--content", "Both", "--platforms", "x", "--queue", "q1", "--scheduled-at", "2026-10-12T09:00:00Z")
	assert.Error(t, err, "a queue picks the time, so a time as well is refused")
}

func TestQueueCommands(t *testing.T) {
	ops := &fakeOps{}
	out, err := run(t, ops, "create-queue", "--name", "Mornings", "--timezone", "Europe/London", "--slots", "mon 09:00,Thursday 17:30")
	require.NoError(t, err)
	require.Len(t, ops.queueCreates, 1)
	assert.Equal(t, []apiv1.QueueSlot{{Day: 1, Time: "09:00"}, {Day: 4, Time: "17:30"}}, ops.queueCreates[0].Slots)
	assert.Contains(t, out, "Mornings")

	_, err = run(t, ops, "create-queue", "--name", "Bad", "--timezone", "UTC", "--slots", "someday 09:00")
	require.Error(t, err)

	_, err = run(t, ops, "update-queue", "Mornings", "--pause")
	require.NoError(t, err)
	require.Len(t, ops.queueUpdates, 1)
	require.NotNil(t, ops.queueUpdates[0].Active)
	assert.False(t, *ops.queueUpdates[0].Active)
	assert.Nil(t, ops.queueUpdates[0].Slots)
	assert.False(t, ops.queueUpdates[0].MovePosts, "posts stay put unless asked")

	_, err = run(t, ops, "update-queue", "Mornings", "--slots", "tue 10:00", "--move-posts")
	require.NoError(t, err)
	require.Len(t, ops.queueUpdates, 2)
	assert.True(t, ops.queueUpdates[1].MovePosts)

	out, err = run(t, ops, "delete-queue", "Mornings")
	require.NoError(t, err)
	assert.Equal(t, []string{"Mornings"}, ops.queueDeletes)
	assert.Contains(t, out, "stay scheduled")
}

func TestDeletePostsAndOptions(t *testing.T) {
	ops := &fakeOps{}
	out, err := run(t, ops, "delete-posts", "p1", "p2")
	require.NoError(t, err)
	assert.Equal(t, []string{"p1", "p2"}, ops.bulkDeleted)
	assert.Contains(t, out, "Deleted 2 of 2")

	_, err = run(t, ops, "create-post", "--content", "Tea or coffee?", "--platforms", "x", "--poll", "Tea,Coffee",
		"--thread", "2/ more, with a comma", "--options", `{"instagram":{"post_type":"reel"}}`)
	require.NoError(t, err)
	require.Len(t, ops.created, 1)
	req := ops.created[0]
	require.NotNil(t, req.X)
	assert.Equal(t, []string{"Tea", "Coffee"}, req.X.Poll.Options)
	assert.Equal(t, []apiv1.XThreadTweet{{Content: "2/ more, with a comma"}}, req.X.Thread)
	assert.Equal(t, "reel", req.Instagram.PostType)

	_, err = run(t, ops, "create-post", "--content", "x", "--platforms", "x", "--options", `{"x":{"polll":{}}}`)
	require.Error(t, err, "a misspelt option is refused rather than ignored")

	_, err = run(t, ops, "create-post", "--content", "Autumn soup", "--platforms", "pinterest", "--media-urls", "https://example.com/soup.jpg",
		"--options", `{"pinterest":{"board":"Recipes","title":"Soup","link":"https://example.com/soup"}}`)
	require.NoError(t, err)
	require.Len(t, ops.created, 2)
	require.NotNil(t, ops.created[1].Pinterest)
	assert.Equal(t, "Recipes", ops.created[1].Pinterest.Board)
	assert.Equal(t, "https://example.com/soup", ops.created[1].Pinterest.Link)

	_, err = run(t, ops, "update-post", "p_123", "--options", `{"pinterest":{"boards":{"acc-pin":"Travel"}}}`)
	require.NoError(t, err)
	require.Len(t, ops.updated, 1)
	require.NotNil(t, ops.updated[0].Pinterest)
	assert.Equal(t, map[string]string{"acc-pin": "Travel"}, ops.updated[0].Pinterest.Boards)
}

func (f *fakeOps) ListAutomations(context.Context) (*apiv1.AutomationList, error) {
	return &apiv1.AutomationList{Data: []apiv1.Automation{
		{ID: "fn1", AccountID: "ig1", Platform: "instagram", Keywords: []string{"PRICE", "link"}, Reply: "Here's the link", Enabled: true, Matched: 4, Sent: 3},
		{ID: "fn2", AccountID: "fb1", Platform: "facebook", Keywords: []string{"MENU"}, Reply: "Our menu", Enabled: false},
	}, Limit: 3}, nil
}

func (f *fakeOps) CreateAutomation(_ context.Context, req apiv1.CreateAutomationRequest) (*apiv1.Automation, error) {
	f.automations = append(f.automations, req)
	return &apiv1.Automation{ID: "fn3", AccountID: req.AccountID, Platform: "instagram", Keywords: req.Keywords, Reply: req.Reply, Enabled: !req.Paused}, nil
}

func (f *fakeOps) UpdateAutomation(_ context.Context, id string, req apiv1.UpdateAutomationRequest) (*apiv1.Automation, error) {
	f.automationEdits = append(f.automationEdits, req)
	return &apiv1.Automation{ID: id, AccountID: "ig1", Platform: "instagram", Keywords: []string{"PRICE"}, Reply: "Here's the link"}, nil
}

func (f *fakeOps) DeleteAutomation(_ context.Context, id string) (*apiv1.DeleteAutomationResponse, error) {
	f.automationDrops = append(f.automationDrops, id)
	return &apiv1.DeleteAutomationResponse{ID: id, Deleted: true}, nil
}

func (f *fakeOps) ListInboxPosts(_ context.Context, q apiv1.InboxPostsQuery) (*apiv1.InboxPostList, error) {
	f.inboxQueries = append(f.inboxQueries, q)
	return &apiv1.InboxPostList{
		Data: []apiv1.InboxPost{{ID: "17890", AccountID: "ig1", Platform: "instagram", Username: "acme.studio", Text: "New in\ntoday",
			Comments: 2, PublishedAt: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)}},
		Accounts: []apiv1.InboxAccount{
			{AccountID: "ig1", Platform: "instagram", Username: "acme.studio", Supported: true},
			{AccountID: "x1", Platform: "x", Username: "acme", Supported: false, Reason: "X is never read"},
		},
	}, nil
}

func (f *fakeOps) ListComments(_ context.Context, accountID, postID string) (*apiv1.CommentList, error) {
	f.commentReads = append(f.commentReads, accountID+"/"+postID)
	return &apiv1.CommentList{Data: []apiv1.Comment{{ID: "c1", Author: apiv1.InboxPerson{ID: "u1", Username: "ana"}, Text: "How much?",
		Replies: []apiv1.Comment{{ID: "c2", ParentID: "c1", Author: apiv1.InboxPerson{ID: "ig1", Username: "acme.studio"}, Text: "£20", IsOwn: true}}}}}, nil
}

func (f *fakeOps) ReplyToComment(_ context.Context, req apiv1.ReplyToCommentRequest) (*apiv1.Comment, error) {
	f.replies = append(f.replies, req)
	return &apiv1.Comment{ID: "c3", ParentID: req.ParentID, Text: req.Text, IsOwn: true}, nil
}

func (f *fakeOps) ListConversations(_ context.Context, q apiv1.InboxQuery) (*apiv1.ConversationList, error) {
	f.conversationQueries = append(f.conversationQueries, q)
	return &apiv1.ConversationList{Data: []apiv1.Conversation{{ID: "t1", AccountID: "ig1", Platform: "instagram",
		Participant: apiv1.InboxPerson{ID: "u1", Username: "ana"}, LastMessage: "Is it in stock?", Unread: 1}},
		Accounts: []apiv1.InboxAccount{{AccountID: "fb1", Platform: "facebook", Username: "Acme", Supported: true, Error: "Facebook is not answering", ReconnectRequired: false}}}, nil
}

func (f *fakeOps) ListMessages(_ context.Context, accountID, conversationID string) (*apiv1.MessageList, error) {
	f.messageReads = append(f.messageReads, accountID+"/"+conversationID)
	return &apiv1.MessageList{Data: []apiv1.Message{
		{ID: "m1", Text: "Is it in stock?", SentAt: time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)},
		{ID: "m2", Text: "Here's the link", FromMe: true, Automated: true, SentAt: time.Date(2026, 12, 2, 9, 1, 0, 0, time.UTC)},
	}}, nil
}

func (f *fakeOps) SendMessage(_ context.Context, req apiv1.SendMessageRequest) (*apiv1.Message, error) {
	f.messages = append(f.messages, req)
	return &apiv1.Message{ID: "m3", Text: req.Text, FromMe: true}, nil
}

func (f *fakeOps) ListPinterestBoards(_ context.Context, accountID string) (*apiv1.PinterestBoardList, error) {
	f.boardReads = append(f.boardReads, accountID)
	return &apiv1.PinterestBoardList{Data: []apiv1.PinterestBoard{
		{ID: "b1", Name: "Recipes", Privacy: "PUBLIC", PinCount: 12, Default: true},
		{ID: "b2", Name: "Travel", Privacy: "PUBLIC"},
	}, DefaultBoardID: "b1"}, nil
}

func (f *fakeOps) CreatePinterestBoard(_ context.Context, accountID string, req apiv1.CreatePinterestBoardRequest) (*apiv1.CreatePinterestBoardResponse, error) {
	f.boards = append(f.boards, accountID+"/"+req.Name)
	return &apiv1.CreatePinterestBoardResponse{Board: apiv1.PinterestBoard{ID: "b3", Name: req.Name, Privacy: "PUBLIC"}, DefaultBoardID: "b3"}, nil
}

func (f *fakeOps) SetDefaultPinterestBoard(_ context.Context, accountID string, req apiv1.SetDefaultBoardRequest) (*apiv1.Account, error) {
	f.defaultBoards = append(f.defaultBoards, accountID+"/"+req.Board)
	return &apiv1.Account{ID: accountID, Platform: "pinterest", Username: "acme", DefaultBoardID: "b2"}, nil
}

func (f *fakeOps) GetTikTokCreatorInfo(_ context.Context, accountID string) (*apiv1.TikTokCreatorInfo, error) {
	f.creatorReads = append(f.creatorReads, accountID)
	return &apiv1.TikTokCreatorInfo{AccountID: accountID, Nickname: "Acme", Username: "acme", PrivacyLevelOptions: []string{"PUBLIC_TO_EVERYONE", "SELF_ONLY"},
		DuetDisabled: true, StitchDisabled: true, MaxVideoDurationSec: 600}, nil
}

func (f *fakeOps) MoveAccount(_ context.Context, accountID string, req apiv1.MoveAccountRequest) (*apiv1.Account, error) {
	f.moves = append(f.moves, accountID+"->"+req.Profile)
	return &apiv1.Account{ID: accountID, Platform: "instagram", Username: "acme.studio", ProfileName: req.Profile}, nil
}

func (f *fakeOps) DisconnectAccount(_ context.Context, accountID string) (*apiv1.DisconnectAccountResponse, error) {
	f.disconnects = append(f.disconnects, accountID)
	return &apiv1.DisconnectAccountResponse{ID: accountID, Disconnected: true, Message: "2 scheduled posts to it will fail when they come due."}, nil
}

func TestAutomationCommands(t *testing.T) {
	ops := &fakeOps{}
	out, err := run(t, ops, "list-automations")
	require.NoError(t, err)
	assert.Contains(t, out, "PRICE, link")
	assert.Contains(t, out, "2 of 3 automations on your plan.")

	out, err = run(t, ops, "create-automation", "--account-id", " ig1 ", "--keywords", "PRICE,link", "--reply", "Here's the link: https://example.com/shop")
	require.NoError(t, err)
	assert.Equal(t, []apiv1.CreateAutomationRequest{{AccountID: "ig1", Keywords: []string{"PRICE", "link"}, Reply: "Here's the link: https://example.com/shop"}}, ops.automations)
	assert.Contains(t, out, "Automation fn3  [on]")

	_, err = run(t, ops, "create-automation", "--account-id", "ig1", "--keywords", "PRICE")
	require.Error(t, err, "a reply is required")
	assert.Len(t, ops.automations, 1)

	_, err = run(t, ops, "update-automation", "fn1", "--disable")
	require.NoError(t, err)
	require.Len(t, ops.automationEdits, 1)
	require.NotNil(t, ops.automationEdits[0].Enabled)
	assert.False(t, *ops.automationEdits[0].Enabled)
	assert.Nil(t, ops.automationEdits[0].Reply, "the reply is kept unless --reply is given")
	assert.Nil(t, ops.automationEdits[0].Keywords)

	_, err = run(t, ops, "update-automation", "fn1", "--reply", "New link", "--keywords", "SALE")
	require.NoError(t, err)
	require.NotNil(t, ops.automationEdits[1].Reply)
	assert.Equal(t, "New link", *ops.automationEdits[1].Reply)
	assert.Equal(t, []string{"SALE"}, ops.automationEdits[1].Keywords)
	assert.Nil(t, ops.automationEdits[1].Enabled)

	_, err = run(t, ops, "update-automation", "fn1")
	require.Error(t, err, "nothing to change")
	_, err = run(t, ops, "update-automation", "fn1", "--enable", "--disable")
	require.Error(t, err)
	assert.Len(t, ops.automationEdits, 2)

	_, err = run(t, ops, "create-automation", "--account-id", "ig1", "--keywords", "PRICE", "--reply", "Hi", "--exclude-words", "scam,refund", "--allow-profanity")
	require.NoError(t, err)
	assert.Equal(t, []string{"scam", "refund"}, ops.automations[1].ExcludeWords)
	require.NotNil(t, ops.automations[1].SkipProfanity)
	assert.False(t, *ops.automations[1].SkipProfanity, "--allow-profanity answers swearing too")

	_, err = run(t, ops, "update-automation", "fn1", "--exclude-words", "", "--skip-profanity")
	require.NoError(t, err)
	edit := ops.automationEdits[2]
	require.NotNil(t, edit.ExcludeWords, "an empty --exclude-words removes them all")
	assert.Empty(t, *edit.ExcludeWords)
	require.NotNil(t, edit.SkipProfanity)
	assert.True(t, *edit.SkipProfanity)
	assert.Nil(t, edit.Reply)

	out, err = run(t, ops, "delete-automation", "fn1")
	require.NoError(t, err)
	assert.Equal(t, []string{"fn1"}, ops.automationDrops)
	assert.Contains(t, out, "Deleted automation fn1")
}

func TestInboxCommands(t *testing.T) {
	ops := &fakeOps{}
	out, err := run(t, ops, "list-inbox-posts", "--platform", "instagram", "--range", "7d")
	require.NoError(t, err)
	assert.Equal(t, []apiv1.InboxPostsQuery{{Platform: "instagram", Range: "7d"}}, ops.inboxQueries)
	assert.Contains(t, out, "New in today")
	assert.Contains(t, out, "Not read: x:acme (x1): X is never read")
	assert.NotContains(t, out, "Not read: instagram", "an account read without trouble is not listed")

	out, err = run(t, ops, "list-comments", "17890", "--account-id", "ig1")
	require.NoError(t, err)
	assert.Equal(t, []string{"ig1/17890"}, ops.commentReads)
	assert.Contains(t, out, "@ana")
	assert.Contains(t, out, "    c2  @acme.studio (you)", "replies sit under their comment")

	_, err = run(t, ops, "list-comments", "17890")
	require.Error(t, err, "the account is required")

	out, err = run(t, ops, "reply-to-comment", "17890", "--account-id", "ig1", "--parent-id", "c1", "--text", "It's £20")
	require.NoError(t, err)
	assert.Equal(t, []apiv1.ReplyToCommentRequest{{AccountID: "ig1", PostID: "17890", ParentID: "c1", Text: "It's £20"}}, ops.replies)
	assert.Contains(t, out, "Posted c3")

	out, err = run(t, ops, "list-conversations", "--account-id", "ig1")
	require.NoError(t, err)
	assert.Equal(t, []apiv1.InboxQuery{{AccountID: "ig1"}}, ops.conversationQueries)
	assert.Contains(t, out, "Is it in stock?")
	assert.Contains(t, out, "Not read: facebook:Acme (fb1): Facebook is not answering")

	out, err = run(t, ops, "list-messages", "t1", "--account-id", "ig1")
	require.NoError(t, err)
	assert.Equal(t, []string{"ig1/t1"}, ops.messageReads)
	assert.Contains(t, out, "them: Is it in stock?")
	assert.Contains(t, out, "you (automation): Here's the link")

	out, err = run(t, ops, "send-message", "t1", "--account-id", "ig1", "--recipient-id", "u1", "--text", "Yes, in stock")
	require.NoError(t, err)
	assert.Equal(t, []apiv1.SendMessageRequest{{AccountID: "ig1", ConversationID: "t1", RecipientID: "u1", Text: "Yes, in stock"}}, ops.messages)
	assert.Contains(t, out, "Sent m3")

	_, err = run(t, ops, "send-message", "t1", "--account-id", "ig1")
	require.Error(t, err, "the text is required")
	assert.Len(t, ops.messages, 1)
}

func TestAccountToolCommands(t *testing.T) {
	ops := &fakeOps{}
	out, err := run(t, ops, "list-pinterest-boards", "pin1")
	require.NoError(t, err)
	assert.Equal(t, []string{"pin1"}, ops.boardReads)
	assert.Contains(t, out, "Recipes")
	assert.Regexp(t, `b1\s+Recipes\s+public\s+12\s+yes`, out)

	out, err = run(t, ops, "create-pinterest-board", "pin1", "Autumn recipes")
	require.NoError(t, err)
	assert.Equal(t, []string{"pin1/Autumn recipes"}, ops.boards)
	assert.Contains(t, out, "It is the account's default board.")

	out, err = run(t, ops, "set-default-pinterest-board", "pin1", "Travel")
	require.NoError(t, err)
	assert.Equal(t, []string{"pin1/Travel"}, ops.defaultBoards)
	assert.Contains(t, out, "is now b2")

	out, err = run(t, ops, "get-tiktok-creator-info", "tt1")
	require.NoError(t, err)
	assert.Equal(t, []string{"tt1"}, ops.creatorReads)
	assert.Contains(t, out, "public_to_everyone, self_only")
	assert.Contains(t, out, "Turned off:    duet, stitch")
	assert.Contains(t, out, "600 seconds")

	out, err = run(t, ops, "move-account", "ig1", "Acme Ltd")
	require.NoError(t, err)
	assert.Equal(t, []string{"ig1->Acme Ltd"}, ops.moves)
	assert.Contains(t, out, "Moved instagram:acme.studio to profile Acme Ltd.")

	out, err = run(t, ops, "disconnect-account", "ig1")
	require.NoError(t, err)
	assert.Equal(t, []string{"ig1"}, ops.disconnects)
	assert.Contains(t, out, "will fail when they come due")

	out, err = run(t, ops, "--json", "disconnect-account", "ig2")
	require.NoError(t, err)
	assert.Contains(t, out, `"disconnected": true`)
}

func TestUpdatePostMovesAPostIntoAQueue(t *testing.T) {
	ops := &fakeOps{}
	_, err := run(t, ops, "update-post", "p_1", "--queue", " Weekday mornings ")
	require.NoError(t, err)
	require.Len(t, ops.updated, 1)
	assert.Equal(t, apiv1.UpdatePostRequest{Queue: "Weekday mornings"}, ops.updated[0])

	// The API takes a queue only on its own, so the CLI says so first.
	for _, extra := range [][]string{
		{"--scheduled-at", "2026-09-10T09:00:00Z"}, {"--publish-now"}, {"--content", "New"}, {"--add-platforms", "x"}, {"--poll", "Tea,Coffee"},
	} {
		_, err = run(t, ops, append([]string{"update-post", "p_1", "--queue", "q1"}, extra...)...)
		require.Error(t, err, "%v with --queue", extra)
		assert.Equal(t, 2, exitCode(err), "%v with --queue is a usage error", extra)
	}
	assert.Len(t, ops.updated, 1)
}
