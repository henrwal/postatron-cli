package apiv1

import (
	"context"
	"net/http"
	"net/url"
)

// PinterestBoard is a board on a Pinterest account. Postatron makes public
// boards and never changes or deletes one.
type PinterestBoard struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// Privacy is PUBLIC, PROTECTED or SECRET.
	Privacy  string `json:"privacy"`
	PinCount int64  `json:"pin_count"`
	ImageURL string `json:"image_url,omitempty"`
	// Default marks the account's default board, used when a post names none.
	Default bool `json:"default"`
}

// PinterestBoardList is the response of GET /v1/accounts/{id}/pinterest/boards.
type PinterestBoardList struct {
	Data           []PinterestBoard `json:"data"`
	DefaultBoardID string           `json:"default_board_id,omitempty"`
}

// CreatePinterestBoardRequest is the body of POST /v1/accounts/{id}/pinterest/boards.
type CreatePinterestBoardRequest struct {
	// Name, up to 50 characters. A name the account already has answers with
	// that board.
	Name string `json:"name"`
}

// CreatePinterestBoardResponse is the board made, and the default board,
// which a new board becomes when the account had none.
type CreatePinterestBoardResponse struct {
	Board          PinterestBoard `json:"board"`
	DefaultBoardID string         `json:"default_board_id,omitempty"`
}

// SetDefaultBoardRequest is the body of PUT /v1/accounts/{id}/pinterest/default-board.
type SetDefaultBoardRequest struct {
	// Board is one of the account's boards, by id or name.
	Board string `json:"board"`
}

// TikTokCreatorInfo is what TikTok lets this creator do right now, which a
// direct post must respect: the privacy levels on offer, the interactions
// they have turned off, and the longest video they may post.
type TikTokCreatorInfo struct {
	AccountID           string   `json:"account_id"`
	Nickname            string   `json:"nickname"`
	Username            string   `json:"username"`
	AvatarURL           string   `json:"avatar_url,omitempty"`
	PrivacyLevelOptions []string `json:"privacy_level_options"`
	CommentDisabled     bool     `json:"comment_disabled"`
	DuetDisabled        bool     `json:"duet_disabled"`
	StitchDisabled      bool     `json:"stitch_disabled"`
	MaxVideoDurationSec int      `json:"max_video_duration_sec"`
}

// MoveAccountRequest is the body of PUT /v1/accounts/{id}/profile.
type MoveAccountRequest struct {
	// Profile is where the account goes, by id or name. It must have no
	// account on the same platform yet.
	Profile string `json:"profile"`
}

// DisconnectAccountResponse is the response of DELETE /v1/accounts/{id}.
type DisconnectAccountResponse struct {
	ID           string `json:"id"`
	Disconnected bool   `json:"disconnected"`
	// Message says what happens to posts still scheduled to it.
	Message string `json:"message,omitempty"`
}

// ListPinterestBoards calls GET /v1/accounts/{id}/pinterest/boards.
func (c *Client) ListPinterestBoards(ctx context.Context, accountID string) (*PinterestBoardList, error) {
	var out PinterestBoardList
	if err := c.do(ctx, http.MethodGet, "/v1/accounts/"+url.PathEscape(accountID)+"/pinterest/boards", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreatePinterestBoard calls POST /v1/accounts/{id}/pinterest/boards.
func (c *Client) CreatePinterestBoard(ctx context.Context, accountID string, req CreatePinterestBoardRequest) (*CreatePinterestBoardResponse, error) {
	var out CreatePinterestBoardResponse
	if err := c.do(ctx, http.MethodPost, "/v1/accounts/"+url.PathEscape(accountID)+"/pinterest/boards", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetDefaultPinterestBoard calls PUT /v1/accounts/{id}/pinterest/default-board.
func (c *Client) SetDefaultPinterestBoard(ctx context.Context, accountID string, req SetDefaultBoardRequest) (*Account, error) {
	var out Account
	if err := c.do(ctx, http.MethodPut, "/v1/accounts/"+url.PathEscape(accountID)+"/pinterest/default-board", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetTikTokCreatorInfo calls GET /v1/accounts/{id}/tiktok/creator-info.
func (c *Client) GetTikTokCreatorInfo(ctx context.Context, accountID string) (*TikTokCreatorInfo, error) {
	var out TikTokCreatorInfo
	if err := c.do(ctx, http.MethodGet, "/v1/accounts/"+url.PathEscape(accountID)+"/tiktok/creator-info", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MoveAccount calls PUT /v1/accounts/{id}/profile.
func (c *Client) MoveAccount(ctx context.Context, accountID string, req MoveAccountRequest) (*Account, error) {
	var out Account
	if err := c.do(ctx, http.MethodPut, "/v1/accounts/"+url.PathEscape(accountID)+"/profile", nil, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DisconnectAccount calls DELETE /v1/accounts/{id}.
func (c *Client) DisconnectAccount(ctx context.Context, accountID string) (*DisconnectAccountResponse, error) {
	var out DisconnectAccountResponse
	if err := c.do(ctx, http.MethodDelete, "/v1/accounts/"+url.PathEscape(accountID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
