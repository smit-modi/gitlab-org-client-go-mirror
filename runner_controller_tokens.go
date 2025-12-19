package gitlab

import (
	"net/http"
	"time"
)

// RunnerControllerTokensServiceInterface handles communication with the runner
// controller token related methods of the GitLab API. This is an admin-only
// endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
type RunnerControllerTokensServiceInterface interface {
	ListRunnerControllerTokens(rid any, opt *ListRunnerControllerTokensOptions, options ...RequestOptionFunc) ([]*RunnerControllerToken, *Response, error)
	GetRunnerControllerToken(rid any, tokenID int64, options ...RequestOptionFunc) (*RunnerControllerToken, *Response, error)
	CreateRunnerControllerToken(rid any, opt *CreateRunnerControllerTokenOptions, options ...RequestOptionFunc) (*RunnerControllerToken, *Response, error)
	RevokeRunnerControllerToken(rid any, tokenID int64, options ...RequestOptionFunc) (*Response, error)
}

// RunnerControllerTokensService handles communication with the runner
// controller token related methods of the GitLab API. This is an admin-only
// endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
type RunnerControllerTokensService struct {
	client *Client
}

var _ RunnerControllerTokensServiceInterface = (*RunnerControllerTokensService)(nil)

// RunnerControllerToken represents a GitLab runner controller token.
type RunnerControllerToken struct {
	ID          int64      `json:"id"`
	Description string     `json:"description"`
	Token       string     `json:"token,omitempty"`
	CreatedAt   *time.Time `json:"created_at"`
}

// ListRunnerControllerTokensOptions represents the available
// ListRunnerControllerTokens() options.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
type ListRunnerControllerTokensOptions struct {
	ListOptions
}

// ListRunnerControllerTokens gets a list of runner controller tokens. This is
// an admin-only endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
func (s *RunnerControllerTokensService) ListRunnerControllerTokens(rid any, opt *ListRunnerControllerTokensOptions, options ...RequestOptionFunc) ([]*RunnerControllerToken, *Response, error) {
	return do[[]*RunnerControllerToken](s.client,
		withPath("runner_controllers/%s/tokens", RunnerControllerID{rid}),
		withAPIOpts(opt),
		withRequestOpts(options...),
	)
}

// GetRunnerControllerToken gets a single runner controller token. This is an
// admin-only endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
func (s *RunnerControllerTokensService) GetRunnerControllerToken(rid any, tokenID int64, options ...RequestOptionFunc) (*RunnerControllerToken, *Response, error) {
	return do[*RunnerControllerToken](s.client,
		withPath("runner_controllers/%s/tokens/%d", RunnerControllerID{rid}, tokenID),
		withRequestOpts(options...),
	)
}

// CreateRunnerControllerTokenOptions represents the available
// CreateRunnerControllerToken() options.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
type CreateRunnerControllerTokenOptions struct {
	Description *string `url:"description,omitempty" json:"description,omitempty"`
}

// CreateRunnerControllerToken creates a new runner controller token. This is
// an admin-only endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
func (s *RunnerControllerTokensService) CreateRunnerControllerToken(rid any, opt *CreateRunnerControllerTokenOptions, options ...RequestOptionFunc) (*RunnerControllerToken, *Response, error) {
	return do[*RunnerControllerToken](s.client,
		withMethod(http.MethodPost),
		withPath("runner_controllers/%s/tokens", RunnerControllerID{rid}),
		withAPIOpts(opt),
		withRequestOpts(options...),
	)
}

// RevokeRunnerControllerToken revokes a runner controller token. This is an
// admin-only endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
func (s *RunnerControllerTokensService) RevokeRunnerControllerToken(rid any, tokenID int64, options ...RequestOptionFunc) (*Response, error) {
	_, resp, err := do[none](s.client,
		withMethod(http.MethodDelete),
		withPath("runner_controllers/%s/tokens/%d", RunnerControllerID{rid}, tokenID),
		withRequestOpts(options...),
	)
	return resp, err
}
