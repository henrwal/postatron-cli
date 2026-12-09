package apiv1

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

// Automation is a comment-to-DM automation: when someone comments a keyword on
// a post of the account, Postatron sends them the reply by private message,
// once per comment. It runs on Instagram accounts and Facebook Pages.
type Automation struct {
	ID        string `json:"id"`
	AccountID string `json:"account_id"`
	Platform  string `json:"platform"`
	// Username is the account's handle and AvatarURL its picture, while it is
	// still connected.
	Username  string `json:"username,omitempty"`
	AvatarURL string `json:"avatar_url,omitempty"`
	// Keywords are matched anywhere in a comment, ignoring case.
	Keywords []string `json:"keywords"`
	// ExcludeWords stop a reply: a comment containing any of them gets no DM
	// even with a keyword in it. Matched like keywords.
	ExcludeWords []string `json:"exclude_words"`
	// SkipProfanity also skips comments with swearing or slurs, matched by
	// whole word, so "class" or "cocktail" is still answered.
	SkipProfanity bool `json:"skip_profanity"`
	// Reply is the private message sent to whoever commented a keyword.
	Reply   string `json:"reply"`
	Enabled bool   `json:"enabled"`
	// Matched counts comments that contained a keyword; Sent counts the DMs
	// that went out. The gap is the platform refusing a send (a comment older
	// than 7 days, one already answered privately, DMs closed).
	Matched int64 `json:"matched"`
	Sent    int64 `json:"sent"`
	// LastError is the most recent send the platform refused.
	LastError string    `json:"last_error,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AutomationList is the response of GET /v1/automations.
type AutomationList struct {
	Data []Automation `json:"data"`
	// Limit is how many automations the plan includes, paused ones counted.
	Limit int `json:"limit"`
}

// CreateAutomationRequest is the body of POST /v1/automations.
type CreateAutomationRequest struct {
	// AccountID is the Instagram account or Facebook Page it watches.
	AccountID string `json:"account_id"`
	// Keywords: 1 to 10, each up to 80 characters.
	Keywords []string `json:"keywords"`
	// Reply: the DM, up to 900 characters.
	Reply string `json:"reply"`
	// ExcludeWords: up to 50, each up to 80 characters; a comment containing
	// any of them gets no DM.
	ExcludeWords []string `json:"exclude_words,omitempty"`
	// SkipProfanity skips comments with swearing or slurs. Left out, it is
	// true, as the dashboard's default.
	SkipProfanity *bool `json:"skip_profanity,omitempty"`
	// Paused creates it switched off.
	Paused bool `json:"paused,omitempty"`
}

// UpdateAutomationRequest is the body of PATCH /v1/automations/{id}. Every
// field is optional and anything left out keeps its value.
type UpdateAutomationRequest struct {
	Keywords []string `json:"keywords,omitempty"`
	Reply    *string  `json:"reply,omitempty"`
	// ExcludeWords replaces the excluded words; an empty list removes them.
	ExcludeWords  *[]string `json:"exclude_words,omitempty"`
	SkipProfanity *bool     `json:"skip_profanity,omitempty"`
	// Enabled switches it on or off.
	Enabled *bool `json:"enabled,omitempty"`
}

// DeleteAutomationResponse is the response of DELETE /v1/automations/{id}.
type DeleteAutomationResponse struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

// ListAutomations calls GET /v1/automations.
func (c *Client) ListAutomations(ctx context.Context) (*AutomationList, error) {
	var out AutomationList
	if err := c.do(ctx, http.MethodGet, "/v1/automations", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateAutomation calls POST /v1/automations.
func (c *Client) CreateAutomation(ctx context.Context, req CreateAutomationRequest) (*Automation, error) {
	var out Automation
	if err := c.do(ctx, http.MethodPost, "/v1/automations", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateAutomation calls PATCH /v1/automations/{id}.
func (c *Client) UpdateAutomation(ctx context.Context, id string, req UpdateAutomationRequest) (*Automation, error) {
	var out Automation
	if err := c.do(ctx, http.MethodPatch, "/v1/automations/"+url.PathEscape(id), nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteAutomation calls DELETE /v1/automations/{id}.
func (c *Client) DeleteAutomation(ctx context.Context, id string) (*DeleteAutomationResponse, error) {
	var out DeleteAutomationResponse
	if err := c.do(ctx, http.MethodDelete, "/v1/automations/"+url.PathEscape(id), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
