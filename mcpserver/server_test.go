package mcpserver_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/henrwal/postatron-cli/apiv1"
	"github.com/henrwal/postatron-cli/mcpserver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeOps struct {
	slides   []apiv1.RenderSlidesRequest
	updated  []apiv1.UpdatePostRequest
	connects []apiv1.ConnectAccountRequest
	created  []apiv1.CreatePostRequest
	listed   []apiv1.ListPostsQuery
	deleted  []string
	fetched  []string
	analysed []apiv1.AnalyticsQuery
	usageErr error
	bulk     []apiv1.DeletePostsRequest
	queues   []apiv1.CreateQueueRequest
	edits    map[string]apiv1.UpdateQueueRequest
	dropped  []string
	retried  map[string][]string
	events   []apiv1.ListEventsQuery
	profiles []apiv1.CreateProfileRequest
	renames  map[string]apiv1.UpdateProfileRequest
	removed  []string
	sessions []apiv1.CreateConnectSessionRequest
	checked  []string

	automations        []apiv1.CreateAutomationRequest
	automationEdits    map[string]apiv1.UpdateAutomationRequest
	automationsDeleted []string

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
	f.profiles = append(f.profiles, req)
	return &apiv1.Profile{ID: "8f2c1a9e", Name: req.Name, Accounts: []apiv1.Account{}}, nil
}

func (f *fakeOps) UpdateProfile(_ context.Context, id string, req apiv1.UpdateProfileRequest) (*apiv1.Profile, error) {
	if f.renames == nil {
		f.renames = map[string]apiv1.UpdateProfileRequest{}
	}
	f.renames[id] = req
	return &apiv1.Profile{ID: "8f2c1a9e", Name: req.Name, Accounts: []apiv1.Account{}}, nil
}

func (f *fakeOps) DeleteProfile(_ context.Context, id string) (*apiv1.DeleteProfileResponse, error) {
	f.removed = append(f.removed, id)
	if id == "Busy" {
		return nil, &apiv1.APIError{Status: http.StatusConflict, Code: apiv1.CodeConflict, Message: "the Busy profile still has accounts",
			Details: map[string]any{"account_ids": []string{"ig1"}}}
	}
	return &apiv1.DeleteProfileResponse{ID: "8f2c1a9e", Deleted: true}, nil
}

func (f *fakeOps) CreateConnectSession(_ context.Context, req apiv1.CreateConnectSessionRequest) (*apiv1.ConnectSession, error) {
	f.sessions = append(f.sessions, req)
	return &apiv1.ConnectSession{ID: "cs_0123456789abcdef01234567", URL: "https://postatron.com/connect/ptc_secret", Status: apiv1.ConnectSessionPending,
		ProfileID: "8f2c1a9e", ProfileName: "Acme", Platforms: req.Platforms, RedirectURL: req.RedirectURL}, nil
}

func (f *fakeOps) GetConnectSession(_ context.Context, id string) (*apiv1.ConnectSession, error) {
	f.checked = append(f.checked, id)
	return &apiv1.ConnectSession{ID: id, Status: apiv1.ConnectSessionConnected, ProfileID: "8f2c1a9e", ProfileName: "Acme",
		Platforms: []string{"instagram"}, RedirectURL: "https://app.example.com/connected",
		Account: &apiv1.Account{ID: "ig1", Platform: "instagram", Username: "acme.studio", ProfileID: "8f2c1a9e", ProfileName: "Acme"}}, nil
}

func (f *fakeOps) RetryPost(_ context.Context, id string, req apiv1.RetryPostRequest) (*apiv1.Post, error) {
	if f.retried == nil {
		f.retried = map[string][]string{}
	}
	f.retried[id] = req.AccountIDs
	return &apiv1.Post{ID: id, Status: apiv1.StatusProcessing, Deliveries: []apiv1.Delivery{{Platform: "instagram", Status: apiv1.StatusPending}}}, nil
}

func (f *fakeOps) ListEvents(_ context.Context, q apiv1.ListEventsQuery) (*apiv1.EventList, error) {
	f.events = append(f.events, q)
	return &apiv1.EventList{Data: []apiv1.Event{{ID: "e1", Kind: "post.failed", Status: apiv1.EventStatusError, PostID: "p1",
		Accounts: []apiv1.EventAccount{{ID: "ig1", Platform: "instagram", Status: apiv1.EventStatusError, Message: "Reconnect it.", ErrorCode: apiv1.ErrorReconnect}}}}}, nil
}

func (f *fakeOps) DeletePosts(_ context.Context, req apiv1.DeletePostsRequest) (*apiv1.DeletePostsResponse, error) {
	f.bulk = append(f.bulk, req)
	return &apiv1.DeletePostsResponse{Deleted: req.IDs, Failed: []apiv1.DeletePostsError{}}, nil
}

func (f *fakeOps) CreateQueue(_ context.Context, req apiv1.CreateQueueRequest) (*apiv1.Queue, error) {
	f.queues = append(f.queues, req)
	return &apiv1.Queue{ID: "q2", Name: req.Name, Timezone: req.Timezone, Slots: req.Slots, Active: !req.Paused}, nil
}

func (f *fakeOps) UpdateQueue(_ context.Context, id string, req apiv1.UpdateQueueRequest) (*apiv1.Queue, error) {
	if f.edits == nil {
		f.edits = map[string]apiv1.UpdateQueueRequest{}
	}
	f.edits[id] = req
	return &apiv1.Queue{ID: id, Name: "Weekday mornings", Slots: []apiv1.QueueSlot{}}, nil
}

func (f *fakeOps) DeleteQueue(_ context.Context, id string) (*apiv1.DeleteQueueResponse, error) {
	f.dropped = append(f.dropped, id)
	return &apiv1.DeleteQueueResponse{ID: id, Deleted: true}, nil
}

func (f *fakeOps) CreatePost(_ context.Context, req apiv1.CreatePostRequest) (*apiv1.Post, error) {
	f.created = append(f.created, req)
	return &apiv1.Post{ID: "p1", Status: "scheduled", Content: req.Content, Deliveries: []apiv1.Delivery{}}, nil
}

func (f *fakeOps) ListPosts(_ context.Context, q apiv1.ListPostsQuery) (*apiv1.PostList, error) {
	f.listed = append(f.listed, q)
	return &apiv1.PostList{Data: []apiv1.Post{{ID: "p1", Deliveries: []apiv1.Delivery{}}}, NextCursor: "n"}, nil
}

func (f *fakeOps) GetPost(_ context.Context, id string) (*apiv1.Post, error) {
	f.fetched = append(f.fetched, id)
	if id == "missing" {
		return nil, &apiv1.APIError{Status: http.StatusNotFound, Code: apiv1.CodeNotFound, Message: "post not found"}
	}
	return &apiv1.Post{ID: id, Deliveries: []apiv1.Delivery{}}, nil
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
	return &apiv1.DeletePostResponse{ID: id, Status: "cancelled", Cancelled: true}, nil
}

func (f *fakeOps) ListAccounts(_ context.Context) (*apiv1.AccountList, error) {
	return &apiv1.AccountList{Data: []apiv1.Account{{ID: "a1", Platform: "x", Username: "henry"}}}, nil
}

func (f *fakeOps) ListQueues(_ context.Context) (*apiv1.QueueList, error) {
	return &apiv1.QueueList{Data: []apiv1.Queue{{ID: "q1", Name: "Weekday mornings", ProfileID: "default", ProfileName: "Default",
		Timezone: "UTC", Slots: []apiv1.QueueSlot{{Day: 1, Time: "09:00"}}, Active: true}}}, nil
}

func (f *fakeOps) ListProfiles(_ context.Context) (*apiv1.ProfileList, error) {
	return &apiv1.ProfileList{Data: []apiv1.Profile{{ID: "default", Name: "Default", IsDefault: true,
		Accounts: []apiv1.Account{{ID: "a1", Platform: "x", Username: "henry", ProfileID: "default", ProfileName: "Default"}}}}}, nil
}

func (f *fakeOps) GetAnalytics(_ context.Context, q apiv1.AnalyticsQuery) (*apiv1.AnalyticsReport, error) {
	f.analysed = append(f.analysed, q)
	// The API always sends empty arrays, never null; the SDK validates that.
	return &apiv1.AnalyticsReport{Range: apiv1.AnalyticsRange{Key: "30d"},
		PerPlatform: []apiv1.AnalyticsPlatformRow{}, TopPosts: []apiv1.AnalyticsPost{}, Accounts: []apiv1.AnalyticsAccount{}}, nil
}

func (f *fakeOps) RenderSlides(_ context.Context, req apiv1.RenderSlidesRequest) (*apiv1.RenderedSlides, error) {
	f.slides = append(f.slides, req)
	return &apiv1.RenderedSlides{MediaIDs: []string{"s1"}, Slides: []apiv1.RenderedSlide{{ID: "s1", URL: "https://cdn.example/s1.jpg"}}, Width: 1080, Height: 1920, Hint: "Show the person."}, nil
}

func (f *fakeOps) CreateUpload(_ context.Context, _ apiv1.CreateUploadRequest) (*apiv1.Upload, error) {
	return &apiv1.Upload{ID: "u1", Status: "PENDING", UploadURL: "https://postatron.com/dashboard/upload?u=u1"}, nil
}

func (f *fakeOps) GetUpload(_ context.Context, id string) (*apiv1.Upload, error) {
	return &apiv1.Upload{ID: id, Status: "READY"}, nil
}

func (f *fakeOps) GetUsage(_ context.Context) (*apiv1.UsageReport, error) {
	if f.usageErr != nil {
		return nil, f.usageErr
	}
	return &apiv1.UsageReport{
		Plan: apiv1.UsagePlan{Code: "STARTER"}, ByPlatform: map[string]int{"x": 3},
		DestinationPosts: apiv1.UncappedCounter(3), XPosts: apiv1.CappedCounter(3, 300), XLinkPosts: apiv1.CappedCounter(0, 30),
	}, nil
}

func connect(t *testing.T, ops apiv1.Operations) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	serverTransport, clientTransport := mcp.NewInMemoryTransports()

	server := mcpserver.New(ops)
	_, err := server.Connect(ctx, serverTransport, nil)
	require.NoError(t, err)

	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })
	return session
}

// The stdio server mirrors the remote one at api.postatron.com/mcp tool for
// tool, so an agent behaves the same whichever it is connected to.
func TestExposesTheSameToolsAsTheRemoteServer(t *testing.T) {
	session := connect(t, &fakeOps{})
	tools, err := session.ListTools(context.Background(), nil)
	require.NoError(t, err)

	names := make([]string, 0, len(tools.Tools))
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
		assert.NotEmpty(t, tool.Description)
		assert.NotNil(t, tool.InputSchema)

		// Titles and hints match the remote server: Claude runs read-only
		// tools without asking and always confirms a destructive one, and the
		// Connectors Directory refuses a tool with neither.
		require.NotNil(t, tool.Annotations, tool.Name)
		assert.NotEmpty(t, tool.Title, tool.Name)
		assert.Equal(t, tool.Title, tool.Annotations.Title, tool.Name)
		isRead := strings.HasPrefix(tool.Name, "list_") || strings.HasPrefix(tool.Name, "get_")
		assert.Equal(t, isRead, tool.Annotations.ReadOnlyHint, tool.Name)
		require.NotNil(t, tool.Annotations.DestructiveHint, tool.Name)
		assert.Equal(t, destructiveTools[tool.Name], *tool.Annotations.DestructiveHint,
			"%s: destructiveHint must match the remote server, which marks tools that publish, message people, change or delete something that exists", tool.Name)
	}
	assert.Len(t, names, 41)
	assert.ElementsMatch(t, []string{
		"create_post", "list_posts", "get_post", "delete_post", "update_post", "connect_account", "list_accounts", "list_profiles",
		"list_queues", "get_usage", "get_analytics", "create_upload", "get_upload", "render_slides",
		"delete_posts", "create_queue", "update_queue", "delete_queue", "retry_post", "list_events",
		"create_profile", "update_profile", "delete_profile", "create_connect_session", "get_connect_session",
		"list_automations", "create_automation", "update_automation", "delete_automation",
		"list_inbox_posts", "list_comments", "reply_to_comment", "list_conversations", "list_messages", "send_message",
		"list_pinterest_boards", "create_pinterest_board", "set_default_pinterest_board", "get_tiktok_creator_info", "move_account", "disconnect_account",
	}, names)
}

// destructiveTools are the tools the remote server marks destructiveHint
// true: they publish, send messages to real people, or change or delete
// something that exists. Every other tool says false.
var destructiveTools = map[string]bool{
	"create_post": true, "update_post": true, "retry_post": true, "delete_post": true, "delete_posts": true,
	"update_queue": true, "delete_queue": true, "update_profile": true, "delete_profile": true,
	"create_automation": true, "update_automation": true, "delete_automation": true,
	"reply_to_comment": true, "send_message": true,
	"set_default_pinterest_board": true, "move_account": true, "disconnect_account": true,
}

// The hints that are not simply read-only or destructive, as the remote
// server writes them.
func TestAccountToolHintsMatchTheRemoteServer(t *testing.T) {
	session := connect(t, &fakeOps{})
	tools, err := session.ListTools(context.Background(), nil)
	require.NoError(t, err)
	byName := map[string]*mcp.Tool{}
	for _, tool := range tools.Tools {
		byName[tool.Name] = tool
	}

	board := byName["create_pinterest_board"].Annotations
	assert.True(t, board.IdempotentHint, "a name the account has answers with that board")
	assert.True(t, *board.OpenWorldHint)
	for _, name := range []string{"set_default_pinterest_board", "move_account"} {
		notes := byName[name].Annotations
		assert.True(t, notes.IdempotentHint, name)
		assert.False(t, *notes.OpenWorldHint, "%s changes only Postatron's own settings", name)
	}
	for name, idempotent := range map[string]bool{
		"create_automation": false, "update_automation": true, "delete_automation": true,
		"reply_to_comment": false, "send_message": false, "disconnect_account": true,
	} {
		notes := byName[name].Annotations
		assert.Equal(t, idempotent, notes.IdempotentHint, name)
		assert.True(t, *notes.OpenWorldHint, name)
	}

	// The arguments the remote server requires are required here too.
	for name, want := range map[string][]string{
		"create_automation":           {"account_id", "keywords", "reply"},
		"update_automation":           {"automation_id"},
		"delete_automation":           {"automation_id"},
		"list_comments":               {"account_id", "post_id"},
		"reply_to_comment":            {"account_id", "post_id", "text"},
		"list_messages":               {"account_id", "conversation_id"},
		"send_message":                {"account_id", "conversation_id", "text"},
		"list_pinterest_boards":       {"account_id"},
		"create_pinterest_board":      {"account_id", "name"},
		"set_default_pinterest_board": {"account_id", "board"},
		"get_tiktok_creator_info":     {"account_id"},
		"move_account":                {"account_id", "profile"},
		"disconnect_account":          {"account_id"},
		"list_automations":            nil,
		"list_inbox_posts":            nil,
		"list_conversations":          nil,
	} {
		raw, err := json.Marshal(byName[name].InputSchema)
		require.NoError(t, err)
		var schema struct {
			Required []string `json:"required"`
		}
		require.NoError(t, json.Unmarshal(raw, &schema))
		assert.ElementsMatch(t, want, schema.Required, name)
	}
}

// An app making a profile per customer, a hosted connect link for each, and
// checking what came of it: each tool reaches its route with its arguments.
func TestProfileAndConnectSessionTools(t *testing.T) {
	ops := &fakeOps{}
	session := connect(t, ops)
	ctx := context.Background()

	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "create_profile", Arguments: map[string]any{"name": " Acme "}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, []apiv1.CreateProfileRequest{{Name: "Acme"}}, ops.profiles)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "update_profile", Arguments: map[string]any{"profile": "Acme", "name": "Acme Ltd"}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, apiv1.UpdateProfileRequest{Name: "Acme Ltd"}, ops.renames["Acme"])

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "delete_profile", Arguments: map[string]any{"profile": "Acme Ltd"}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "delete_profile", Arguments: map[string]any{"profile": "Busy"}})
	require.NoError(t, err)
	assert.True(t, res.IsError)
	assert.Contains(t, toolText(res), "conflict: the Busy profile still has accounts")
	assert.Equal(t, []string{"Acme Ltd", "Busy"}, ops.removed)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "create_connect_session", Arguments: map[string]any{
		"profile": "Acme", "platforms": []any{"instagram", "linkedin_page"}, "redirect_url": "https://app.example.com/connected", "expires_in": 1800,
	}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, []apiv1.CreateConnectSessionRequest{{
		Profile: "Acme", Platforms: []string{"instagram", "linkedin_page"}, RedirectURL: "https://app.example.com/connected", ExpiresIn: 1800,
	}}, ops.sessions)
	assert.Contains(t, toolText(res), "https://postatron.com/connect/ptc_secret")

	// A reconnect names the account and needs no profile.
	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "create_connect_session", Arguments: map[string]any{
		"account_id": "ig1", "redirect_url": "http://localhost:3000/back",
	}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, apiv1.CreateConnectSessionRequest{AccountID: "ig1", RedirectURL: "http://localhost:3000/back"}, ops.sessions[1])

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "get_connect_session", Arguments: map[string]any{"session_id": "cs_0123456789abcdef01234567"}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, []string{"cs_0123456789abcdef01234567"}, ops.checked)
	assert.Contains(t, toolText(res), `"status":"connected"`)

	// The required arguments are required, as the remote server says.
	for name, args := range map[string]map[string]any{
		"create_connect_session": {"profile": "Acme"},
		"get_connect_session":    {},
		"update_profile":         {"profile": "Acme"},
	} {
		res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err == nil {
			assert.True(t, res.IsError, "%s without its required arguments", name)
		}
	}
}

// A key lets an agent that lost a create_post answer call it again safely;
// it goes to the API as the Idempotency-Key header, never the body.
func TestCreatePostToolPassesTheIdempotencyKey(t *testing.T) {
	ops := &fakeOps{}
	session := connect(t, ops)
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "create_post",
		Arguments: map[string]any{"content": "hello", "platforms": []string{"x"}, "idempotency_key": " run-7 "},
	})
	require.NoError(t, err)
	assert.False(t, res.IsError)
	require.Len(t, ops.created, 1)
	assert.Equal(t, "run-7", ops.created[0].IdempotencyKey)
}

func TestCreatePostTool(t *testing.T) {
	ops := &fakeOps{}
	session := connect(t, ops)

	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "create_post",
		Arguments: map[string]any{"content": "hello", "platforms": []string{"x", "linkedin"}, "scheduled_at": "2026-09-10T09:00:00Z"},
	})
	require.NoError(t, err)
	assert.False(t, res.IsError)

	require.Len(t, ops.created, 1)
	assert.Equal(t, "hello", ops.created[0].Content)
	assert.Equal(t, []string{"x", "linkedin"}, ops.created[0].Platforms)
	require.NotNil(t, ops.created[0].ScheduledAt)
	assert.Equal(t, time.Date(2026, 9, 10, 9, 0, 0, 0, time.UTC), ops.created[0].ScheduledAt.UTC())

	structured, err := json.Marshal(res.StructuredContent)
	require.NoError(t, err)
	var post apiv1.Post
	require.NoError(t, json.Unmarshal(structured, &post))
	assert.Equal(t, "p1", post.ID)
	require.Len(t, res.Content, 1)
	assert.Contains(t, res.Content[0].(*mcp.TextContent).Text, `"id":"p1"`)

	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "create_post",
		Arguments: map[string]any{"content": "hello", "platforms": []string{"x"}, "scheduled_at": "tomorrow"},
	})
	require.NoError(t, err)
	assert.True(t, res.IsError, "bad timestamps are reported to the model, not raised")
	assert.Contains(t, res.Content[0].(*mcp.TextContent).Text, "scheduled_at must be RFC 3339")
	assert.Len(t, ops.created, 1)

	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "create_post",
		Arguments: map[string]any{"content": "for acme", "platforms": []string{"instagram"}, "profile": "Acme",
			"media_urls": []string{"https://example.com/a.jpg"}, "media_ids": []string{"u1"}},
	})
	require.NoError(t, err)
	assert.False(t, res.IsError)
	require.Len(t, ops.created, 2)
	assert.Equal(t, "Acme", ops.created[1].Profile)
	assert.Equal(t, []string{"https://example.com/a.jpg"}, ops.created[1].MediaURLs)
	assert.Equal(t, []string{"u1"}, ops.created[1].MediaIDs)
}

func TestRenderSlidesTool(t *testing.T) {
	ops := &fakeOps{}
	session := connect(t, ops)
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "render_slides", Arguments: map[string]any{
		"style":  "box",
		"slides": []any{map[string]any{"text": "5 habits"}, map[string]any{"text": "On a photo", "image_id": "u1"}},
		"brand":  map[string]any{"text": "etuda.app", "logo_url": "https://example.com/logo.png"},
	}})
	require.NoError(t, err)
	require.False(t, res.IsError)
	require.Len(t, ops.slides, 1)
	assert.Equal(t, "box", ops.slides[0].Style)
	assert.Equal(t, []apiv1.SlideInput{{Text: "5 habits"}, {Text: "On a photo", ImageID: "u1"}}, ops.slides[0].Slides)
	assert.Equal(t, &apiv1.SlideBrand{Text: "etuda.app", LogoURL: "https://example.com/logo.png"}, ops.slides[0].Brand)
	assert.Contains(t, res.Content[0].(*mcp.TextContent).Text, `"media_ids":["s1"]`)
}

func TestProfileAnalyticsAndUploadTools(t *testing.T) {
	ops := &fakeOps{}
	session := connect(t, ops)
	ctx := context.Background()

	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_profiles", Arguments: map[string]any{}})
	require.NoError(t, err)
	assert.Contains(t, res.Content[0].(*mcp.TextContent).Text, `"profile_name":"Default"`)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "get_analytics", Arguments: map[string]any{"range": "7d", "profile": "Acme", "platform": "instagram"}})
	require.NoError(t, err)
	assert.False(t, res.IsError)
	require.Len(t, ops.analysed, 1)
	assert.Equal(t, apiv1.AnalyticsQuery{Range: "7d", Profile: "Acme", Platform: "instagram"}, ops.analysed[0])

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "create_upload", Arguments: map[string]any{"purpose": "launch photo"}})
	require.NoError(t, err)
	assert.Contains(t, res.Content[0].(*mcp.TextContent).Text, "dashboard/upload?u=u1")

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "get_upload", Arguments: map[string]any{"upload_id": "u1"}})
	require.NoError(t, err)
	assert.Contains(t, res.Content[0].(*mcp.TextContent).Text, `"READY"`)
}

func TestReadToolsAndErrors(t *testing.T) {
	ops := &fakeOps{}
	session := connect(t, ops)
	ctx := context.Background()

	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_posts", Arguments: map[string]any{"status": "published", "platform": "x", "profile": "Acme", "from": "2026-09-01T00:00:00Z", "limit": 5}})
	require.NoError(t, err)
	assert.False(t, res.IsError)
	require.Len(t, ops.listed, 1)
	assert.Equal(t, "published", ops.listed[0].Status)
	assert.Equal(t, "Acme", ops.listed[0].Profile)
	assert.Equal(t, 5, ops.listed[0].Limit)
	require.NotNil(t, ops.listed[0].From)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "get_post", Arguments: map[string]any{"id": "missing"}})
	require.NoError(t, err)
	assert.True(t, res.IsError)
	assert.Contains(t, res.Content[0].(*mcp.TextContent).Text, "not_found: post not found")

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "delete_post", Arguments: map[string]any{"id": "p9"}})
	require.NoError(t, err)
	assert.False(t, res.IsError)
	assert.Equal(t, []string{"p9"}, ops.deleted)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "list_accounts", Arguments: map[string]any{}})
	require.NoError(t, err)
	assert.Contains(t, res.Content[0].(*mcp.TextContent).Text, `"platform":"x"`)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "get_usage", Arguments: map[string]any{}})
	require.NoError(t, err)
	assert.False(t, res.IsError)
	assert.Contains(t, res.Content[0].(*mcp.TextContent).Text, `"STARTER"`)
	assert.Contains(t, res.Content[0].(*mcp.TextContent).Text, `"destination_posts":{"limit":null,"remaining":null,"used":3}`, "posts have no cap")
	assert.Contains(t, res.Content[0].(*mcp.TextContent).Text, `"x_posts":{"limit":300,"remaining":297,"used":3}`)

	ops.usageErr = errors.New("network down")
	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "get_usage", Arguments: map[string]any{}})
	require.NoError(t, err)
	assert.True(t, res.IsError, "transport failures surface as tool errors")
	assert.Contains(t, res.Content[0].(*mcp.TextContent).Text, "network down")

	// post_id is the remote server's name; id, the old name here, still works.
	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "get_post", Arguments: map[string]any{"post_id": "p3"}})
	require.NoError(t, err)
	assert.False(t, res.IsError)
	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "delete_post", Arguments: map[string]any{"post_id": "p10"}})
	require.NoError(t, err)
	assert.False(t, res.IsError)
	assert.Equal(t, []string{"p9", "p10"}, ops.deleted)
	assert.Equal(t, []string{"missing", "p3"}, ops.fetched)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "get_post", Arguments: map[string]any{}})
	require.NoError(t, err)
	assert.True(t, res.IsError, "a post id is required by one name or the other")
	assert.Contains(t, res.Content[0].(*mcp.TextContent).Text, "post_id is required")
}

func TestRetryPostAndListEvents(t *testing.T) {
	ops := &fakeOps{}
	session := connect(t, ops)
	ctx := context.Background()

	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "retry_post", Arguments: map[string]any{"post_id": "p1", "account_ids": []any{"ig1"}}})
	require.NoError(t, err)
	assert.False(t, res.IsError)
	assert.Equal(t, map[string][]string{"p1": {"ig1"}}, ops.retried)
	assert.Contains(t, res.Content[0].(*mcp.TextContent).Text, `"status":"processing"`)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "list_events", Arguments: map[string]any{"range": "24h", "status": "error", "limit": 10}})
	require.NoError(t, err)
	assert.False(t, res.IsError)
	assert.Equal(t, []apiv1.ListEventsQuery{{Range: "24h", Status: "error", Limit: 10}}, ops.events)
	assert.Contains(t, res.Content[0].(*mcp.TextContent).Text, `"error_code":"reconnect"`)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "connect_account", Arguments: map[string]any{"account_id": "ig1"}})
	require.NoError(t, err)
	assert.False(t, res.IsError)
	assert.Equal(t, "ig1", ops.connects[0].AccountID)
}

func TestUpdatePostPublishesADraft(t *testing.T) {
	ops := &fakeOps{}
	session := connect(t, ops)

	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "update_post", Arguments: map[string]any{
		"post_id": "draft_1", "add_platforms": []any{"linkedin"}, "publish_now": true,
	}})
	require.NoError(t, err)
	assert.False(t, res.IsError)
	require.Len(t, ops.updated, 1)
	assert.True(t, ops.updated[0].PublishNow)
	assert.Equal(t, []string{"linkedin"}, ops.updated[0].AddPlatforms)
	assert.Nil(t, ops.updated[0].ScheduledAt)
}

func TestQueueTools(t *testing.T) {
	ops := &fakeOps{}
	session := connect(t, ops)
	ctx := context.Background()

	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_queues", Arguments: map[string]any{}})
	require.NoError(t, err)
	require.False(t, res.IsError)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "create_post", Arguments: map[string]any{
		"content": "Whenever there's room", "platforms": []string{"x"}, "queue": " Weekday mornings ",
	}})
	require.NoError(t, err)
	require.False(t, res.IsError)
	require.Len(t, ops.created, 1)
	assert.Equal(t, "Weekday mornings", ops.created[0].Queue)
}

func TestQueueWriteTools(t *testing.T) {
	ops := &fakeOps{}
	session := connect(t, ops)
	ctx := context.Background()

	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "create_queue", Arguments: map[string]any{
		"name": "Mornings", "timezone": "Europe/London", "profile": "Acme",
		"slots": []any{map[string]any{"day": 1, "time": "09:00"}},
	}})
	require.NoError(t, err)
	require.False(t, res.IsError)
	require.Len(t, ops.queues, 1)
	assert.Equal(t, apiv1.CreateQueueRequest{Name: "Mornings", Timezone: "Europe/London", Profile: "Acme",
		Slots: []apiv1.QueueSlot{{Day: 1, Time: "09:00"}}}, ops.queues[0])

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "update_queue", Arguments: map[string]any{"queue": "Mornings", "active": false}})
	require.NoError(t, err)
	require.False(t, res.IsError)
	edit := ops.edits["Mornings"]
	require.NotNil(t, edit.Active)
	assert.False(t, *edit.Active)
	assert.Nil(t, edit.Slots, "slots left out are kept")
	assert.False(t, edit.MovePosts)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "update_queue", Arguments: map[string]any{
		"queue": "Mornings", "slots": []any{map[string]any{"day": 2, "time": "10:00"}}, "move_posts": true,
	}})
	require.NoError(t, err)
	require.False(t, res.IsError)
	assert.True(t, ops.edits["Mornings"].MovePosts)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "delete_queue", Arguments: map[string]any{"queue": "q1"}})
	require.NoError(t, err)
	require.False(t, res.IsError)
	assert.Equal(t, []string{"q1"}, ops.dropped)
}

func TestDeletePostsAndPlatformOptions(t *testing.T) {
	ops := &fakeOps{}
	session := connect(t, ops)
	ctx := context.Background()

	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "delete_posts", Arguments: map[string]any{"post_ids": []any{"p1", "p2"}}})
	require.NoError(t, err)
	require.False(t, res.IsError)
	require.Len(t, ops.bulk, 1)
	assert.Equal(t, []string{"p1", "p2"}, ops.bulk[0].IDs)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "create_post", Arguments: map[string]any{
		"content": "Which?", "platforms": []any{"x", "instagram"},
		"x":         map[string]any{"poll": map[string]any{"options": []any{"Tea", "Coffee"}, "duration_minutes": 60}, "reply_settings": "following"},
		"instagram": map[string]any{"post_type": "reel", "trial_reel": "manual"},
	}})
	require.NoError(t, err)
	require.False(t, res.IsError)
	require.Len(t, ops.created, 1)
	require.NotNil(t, ops.created[0].X)
	assert.Equal(t, []string{"Tea", "Coffee"}, ops.created[0].X.Poll.Options)
	assert.Equal(t, "following", ops.created[0].X.ReplySettings)
	assert.Equal(t, "manual", ops.created[0].Instagram.TrialReel)
}

// A Pin's board, by name or per account, reaches the API untouched; the
// server resolves names, so the stdio server never needs to list boards.
func TestPinterestOptionsReachTheAPI(t *testing.T) {
	ops := &fakeOps{}
	session := connect(t, ops)
	ctx := context.Background()

	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "create_post", Arguments: map[string]any{
		"content": "Autumn soup", "platforms": []any{"pinterest"}, "media_urls": []any{"https://example.com/soup.jpg"},
		"pinterest": map[string]any{"board": "Recipes", "boards": map[string]any{"acc-2": "Travel"}, "title": "Soup", "link": "https://example.com/soup"},
	}})
	require.NoError(t, err)
	require.False(t, res.IsError)
	require.Len(t, ops.created, 1)
	pin := ops.created[0].Pinterest
	require.NotNil(t, pin)
	assert.Equal(t, "Recipes", pin.Board)
	assert.Equal(t, map[string]string{"acc-2": "Travel"}, pin.Boards)
	assert.Equal(t, "Soup", pin.Title)
	assert.Equal(t, "https://example.com/soup", pin.Link)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "update_post", Arguments: map[string]any{
		"post_id": "p1", "pinterest": map[string]any{"board": "Dinners", "description": "Ready in 20 minutes"},
	}})
	require.NoError(t, err)
	require.False(t, res.IsError)
	require.Len(t, ops.updated, 1)
	require.NotNil(t, ops.updated[0].Pinterest)
	assert.Equal(t, "Dinners", ops.updated[0].Pinterest.Board)
	assert.Equal(t, "Ready in 20 minutes", ops.updated[0].Pinterest.Description)
}

// Automations send real DMs, so each tool must reach its route with exactly
// what the model was given.
func TestAutomationTools(t *testing.T) {
	ops := &fakeOps{}
	session := connect(t, ops)
	ctx := context.Background()

	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_automations", Arguments: map[string]any{}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Contains(t, toolText(res), `"limit":3`)
	assert.Contains(t, toolText(res), `"keywords":["PRICE"]`)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "create_automation", Arguments: map[string]any{
		"account_id": " ig1 ", "keywords": []any{"PRICE", "link"}, "reply": "Here's the link: https://acme.example/shop",
	}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, []apiv1.CreateAutomationRequest{{AccountID: "ig1", Keywords: []string{"PRICE", "link"}, Reply: "Here's the link: https://acme.example/shop"}}, ops.automations)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "update_automation", Arguments: map[string]any{"automation_id": "fn1", "enabled": false}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	edit := ops.automationEdits["fn1"]
	require.NotNil(t, edit.Enabled)
	assert.False(t, *edit.Enabled)
	assert.Nil(t, edit.Reply, "a reply left out is kept")
	assert.Nil(t, edit.Keywords, "keywords left out are kept")
	assert.Contains(t, toolText(res), `"keywords":[]`, "keywords are a list even when the API sends none")

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "update_automation", Arguments: map[string]any{"automation_id": "fn1", "reply": "New words"}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	require.NotNil(t, ops.automationEdits["fn1"].Reply)
	assert.Equal(t, "New words", *ops.automationEdits["fn1"].Reply)
	assert.Nil(t, ops.automationEdits["fn1"].Enabled)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "delete_automation", Arguments: map[string]any{"automation_id": "fn1"}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, []string{"fn1"}, ops.automationsDeleted)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "create_automation", Arguments: map[string]any{"account_id": "ig1", "keywords": []any{"PRICE"}}})
	if err == nil {
		assert.True(t, res.IsError, "create_automation without a reply")
	}
	assert.Len(t, ops.automations, 1)
}

func TestInboxTools(t *testing.T) {
	ops := &fakeOps{}
	session := connect(t, ops)
	ctx := context.Background()

	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_inbox_posts", Arguments: map[string]any{"platform": "instagram", "range": "7d"}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, []apiv1.InboxPostsQuery{{Platform: "instagram", Range: "7d"}}, ops.inboxQueries)
	assert.Contains(t, toolText(res), `"accounts":[]`)

	// A comment carries its replies, which the output schema must allow.
	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "list_comments", Arguments: map[string]any{"account_id": "ig1", "post_id": "17890"}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, []string{"ig1/17890"}, ops.commentReads)
	assert.Contains(t, toolText(res), `"is_own":true`)
	assert.Contains(t, toolText(res), `"parent_id":"c1"`)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "reply_to_comment", Arguments: map[string]any{
		"account_id": "ig1", "post_id": "17890", "parent_id": "c1", "text": "It's £20, link in bio",
	}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, []apiv1.ReplyToCommentRequest{{AccountID: "ig1", PostID: "17890", ParentID: "c1", Text: "It's £20, link in bio"}}, ops.replies)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "list_conversations", Arguments: map[string]any{"account_id": "ig1"}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, []apiv1.InboxQuery{{AccountID: "ig1"}}, ops.conversationQueries)
	assert.Contains(t, toolText(res), "X is never read")

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "list_messages", Arguments: map[string]any{"account_id": "ig1", "conversation_id": "t1"}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, []string{"ig1/t1"}, ops.messageReads)
	assert.Contains(t, toolText(res), `"automated":true`)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "send_message", Arguments: map[string]any{
		"account_id": "ig1", "conversation_id": "t1", "recipient_id": "u1", "text": "Thanks Ana!",
	}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, apiv1.SendMessageRequest{AccountID: "ig1", ConversationID: "t1", RecipientID: "u1", Text: "Thanks Ana!"}, ops.messages[0])

	// A refusal reaches the model as the API's words, not a protocol error.
	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "send_message", Arguments: map[string]any{
		"account_id": "ig1", "conversation_id": "stale", "text": "Hello?",
	}})
	require.NoError(t, err)
	assert.True(t, res.IsError)
	assert.Contains(t, toolText(res), "within 24 hours")
}

func TestAccountTools(t *testing.T) {
	ops := &fakeOps{}
	session := connect(t, ops)
	ctx := context.Background()

	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_pinterest_boards", Arguments: map[string]any{"account_id": "pin1"}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, []string{"pin1"}, ops.boardReads)
	assert.Contains(t, toolText(res), `"default":true`)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "create_pinterest_board", Arguments: map[string]any{"account_id": "pin1", "name": " Dinners "}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, []string{"pin1/Dinners"}, ops.boards)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "set_default_pinterest_board", Arguments: map[string]any{"account_id": "pin1", "board": "Dinners"}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, []string{"pin1/Dinners"}, ops.defaultBoards)
	assert.Contains(t, toolText(res), `"default_board_id":"b2"`)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "get_tiktok_creator_info", Arguments: map[string]any{"account_id": "tt1"}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, []string{"tt1"}, ops.creatorReads)
	assert.Contains(t, toolText(res), `"privacy_level_options":["PUBLIC_TO_EVERYONE","SELF_ONLY"]`)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "move_account", Arguments: map[string]any{"account_id": "ig1", "profile": "Acme"}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, []string{"ig1->Acme"}, ops.moves)

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "disconnect_account", Arguments: map[string]any{"account_id": "ig1"}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	assert.Equal(t, []string{"ig1"}, ops.disconnects)
	assert.Contains(t, toolText(res), "will fail")

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "disconnect_account", Arguments: map[string]any{"account_id": "  "}})
	require.NoError(t, err)
	assert.True(t, res.IsError, "a blank account id is refused before the API is asked")
	assert.Contains(t, toolText(res), "account_id is required")
	assert.Len(t, ops.disconnects, 1)
}

// queue moves a scheduled post into a queue's next free slot, on its own.
func TestUpdatePostMovesAPostIntoAQueue(t *testing.T) {
	ops := &fakeOps{}
	session := connect(t, ops)

	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "update_post", Arguments: map[string]any{
		"post_id": "p1", "queue": " Weekday mornings ",
	}})
	require.NoError(t, err)
	require.False(t, res.IsError, toolText(res))
	require.Len(t, ops.updated, 1)
	assert.Equal(t, apiv1.UpdatePostRequest{Queue: "Weekday mornings"}, ops.updated[0])
}

// toolText is a tool result's text, for assertions and failure messages.
func toolText(res *mcp.CallToolResult) string {
	var parts []string
	for _, c := range res.Content {
		if text, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, text.Text)
		}
	}
	return strings.Join(parts, "\n")
}

func (f *fakeOps) ListAutomations(context.Context) (*apiv1.AutomationList, error) {
	return &apiv1.AutomationList{Data: []apiv1.Automation{{ID: "fn1", AccountID: "ig1", Platform: "instagram",
		Keywords: []string{"PRICE"}, Reply: "Here's the link", Enabled: true, Matched: 4, Sent: 3}}, Limit: 3}, nil
}

func (f *fakeOps) CreateAutomation(_ context.Context, req apiv1.CreateAutomationRequest) (*apiv1.Automation, error) {
	f.automations = append(f.automations, req)
	return &apiv1.Automation{ID: "fn2", AccountID: req.AccountID, Platform: "instagram", Keywords: req.Keywords, Reply: req.Reply, Enabled: !req.Paused}, nil
}

func (f *fakeOps) UpdateAutomation(_ context.Context, id string, req apiv1.UpdateAutomationRequest) (*apiv1.Automation, error) {
	if f.automationEdits == nil {
		f.automationEdits = map[string]apiv1.UpdateAutomationRequest{}
	}
	f.automationEdits[id] = req
	// The API answers with the automation as it now is; nil keywords must
	// still reach the model as a list.
	return &apiv1.Automation{ID: id, AccountID: "ig1", Platform: "instagram"}, nil
}

func (f *fakeOps) DeleteAutomation(_ context.Context, id string) (*apiv1.DeleteAutomationResponse, error) {
	f.automationsDeleted = append(f.automationsDeleted, id)
	return &apiv1.DeleteAutomationResponse{ID: id, Deleted: true}, nil
}

func (f *fakeOps) ListInboxPosts(_ context.Context, q apiv1.InboxPostsQuery) (*apiv1.InboxPostList, error) {
	f.inboxQueries = append(f.inboxQueries, q)
	// No accounts list at all: the tool still answers with an empty one.
	return &apiv1.InboxPostList{Data: []apiv1.InboxPost{{ID: "17890", AccountID: "ig1", Platform: "instagram", Username: "acme.studio",
		Text: "New in", Comments: 2, PublishedAt: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)}}}, nil
}

func (f *fakeOps) ListComments(_ context.Context, accountID, postID string) (*apiv1.CommentList, error) {
	f.commentReads = append(f.commentReads, accountID+"/"+postID)
	return &apiv1.CommentList{Data: []apiv1.Comment{{ID: "c1", Author: apiv1.InboxPerson{ID: "u1", Username: "ana"}, Text: "How much?",
		Replies: []apiv1.Comment{{ID: "c2", ParentID: "c1", Author: apiv1.InboxPerson{ID: "ig1", Username: "acme.studio"}, Text: "£20", IsOwn: true}}}}}, nil
}

func (f *fakeOps) ReplyToComment(_ context.Context, req apiv1.ReplyToCommentRequest) (*apiv1.Comment, error) {
	f.replies = append(f.replies, req)
	return &apiv1.Comment{ID: "c3", ParentID: req.ParentID, Author: apiv1.InboxPerson{ID: "ig1", Username: "acme.studio"}, Text: req.Text, IsOwn: true}, nil
}

func (f *fakeOps) ListConversations(_ context.Context, q apiv1.InboxQuery) (*apiv1.ConversationList, error) {
	f.conversationQueries = append(f.conversationQueries, q)
	return &apiv1.ConversationList{Data: []apiv1.Conversation{{ID: "t1", AccountID: "ig1", Platform: "instagram",
		Participant: apiv1.InboxPerson{ID: "u1", Username: "ana"}, LastMessage: "Hi"}},
		Accounts: []apiv1.InboxAccount{{AccountID: "x1", Platform: "x", Supported: false, Reason: "X is never read"}}}, nil
}

func (f *fakeOps) ListMessages(_ context.Context, accountID, conversationID string) (*apiv1.MessageList, error) {
	f.messageReads = append(f.messageReads, accountID+"/"+conversationID)
	return &apiv1.MessageList{Data: []apiv1.Message{{ID: "m1", Text: "Here's the link", FromMe: true, Automated: true}}}, nil
}

func (f *fakeOps) SendMessage(_ context.Context, req apiv1.SendMessageRequest) (*apiv1.Message, error) {
	f.messages = append(f.messages, req)
	if req.ConversationID == "stale" {
		return nil, &apiv1.APIError{Status: http.StatusUnprocessableEntity, Code: apiv1.CodeValidation,
			Message: "Instagram lets a business reply only within 24 hours of the person's last message"}
	}
	return &apiv1.Message{ID: "m2", Text: req.Text, FromMe: true}, nil
}

func (f *fakeOps) ListPinterestBoards(_ context.Context, accountID string) (*apiv1.PinterestBoardList, error) {
	f.boardReads = append(f.boardReads, accountID)
	return &apiv1.PinterestBoardList{Data: []apiv1.PinterestBoard{{ID: "b1", Name: "Recipes", Privacy: "PUBLIC", Default: true}}, DefaultBoardID: "b1"}, nil
}

func (f *fakeOps) CreatePinterestBoard(_ context.Context, accountID string, req apiv1.CreatePinterestBoardRequest) (*apiv1.CreatePinterestBoardResponse, error) {
	f.boards = append(f.boards, accountID+"/"+req.Name)
	return &apiv1.CreatePinterestBoardResponse{Board: apiv1.PinterestBoard{ID: "b2", Name: req.Name, Privacy: "PUBLIC"}, DefaultBoardID: "b1"}, nil
}

func (f *fakeOps) SetDefaultPinterestBoard(_ context.Context, accountID string, req apiv1.SetDefaultBoardRequest) (*apiv1.Account, error) {
	f.defaultBoards = append(f.defaultBoards, accountID+"/"+req.Board)
	return &apiv1.Account{ID: accountID, Platform: "pinterest", Username: "acme", DefaultBoardID: "b2"}, nil
}

func (f *fakeOps) GetTikTokCreatorInfo(_ context.Context, accountID string) (*apiv1.TikTokCreatorInfo, error) {
	f.creatorReads = append(f.creatorReads, accountID)
	return &apiv1.TikTokCreatorInfo{AccountID: accountID, Nickname: "Acme", PrivacyLevelOptions: []string{"PUBLIC_TO_EVERYONE", "SELF_ONLY"},
		DuetDisabled: true, MaxVideoDurationSec: 600}, nil
}

func (f *fakeOps) MoveAccount(_ context.Context, accountID string, req apiv1.MoveAccountRequest) (*apiv1.Account, error) {
	f.moves = append(f.moves, accountID+"->"+req.Profile)
	return &apiv1.Account{ID: accountID, Platform: "instagram", Username: "acme.studio", ProfileID: "8f2c1a9e", ProfileName: req.Profile}, nil
}

func (f *fakeOps) DisconnectAccount(_ context.Context, accountID string) (*apiv1.DisconnectAccountResponse, error) {
	f.disconnects = append(f.disconnects, accountID)
	return &apiv1.DisconnectAccountResponse{ID: accountID, Disconnected: true, Message: "2 scheduled posts to it will fail."}, nil
}
