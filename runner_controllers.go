package gitlab

import (
	"net/http"
	"time"
)

// RunnerControllersServiceInterface handles communication with the runner
// controller related methods of the GitLab API. This is an admin-only endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
type RunnerControllersServiceInterface interface {
	ListRunnerControllers(opt *ListRunnerControllersOptions, options ...RequestOptionFunc) ([]*RunnerController, *Response, error)
	GetRunnerController(rid any, options ...RequestOptionFunc) (*RunnerController, *Response, error)
	CreateRunnerController(opt *CreateRunnerControllerOptions, options ...RequestOptionFunc) (*RunnerController, *Response, error)
	UpdateRunnerController(rid any, opt *UpdateRunnerControllerOptions, options ...RequestOptionFunc) (*RunnerController, *Response, error)
	DeleteRunnerController(rid any, options ...RequestOptionFunc) (*Response, error)
}

// RunnerControllersService handles communication with the runner controller
// related methods of the GitLab API. This is an admin-only endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
type RunnerControllersService struct {
	client *Client
}

var _ RunnerControllersServiceInterface = (*RunnerControllersService)(nil)

// RunnerController represents a GitLab runner controller.
type RunnerController struct {
	ID          int64      `json:"id"`
	Description string     `json:"description"`
	Enabled     bool       `json:"enabled"`
	CreatedAt   *time.Time `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`
}

// ListRunnerControllersOptions represents the available
// ListRunnerControllers() options.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
type ListRunnerControllersOptions struct {
	ListOptions
}

// ListRunnerControllers gets a list of runner controllers. This is an
// admin-only endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
func (s *RunnerControllersService) ListRunnerControllers(opt *ListRunnerControllersOptions, options ...RequestOptionFunc) ([]*RunnerController, *Response, error) {
	return do[[]*RunnerController](s.client,
		withPath("runner_controllers"),
		withAPIOpts(opt),
		withRequestOpts(options...),
	)
}

// GetRunnerController gets a single runner controller. This is an admin-only
// endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
func (s *RunnerControllersService) GetRunnerController(rid any, options ...RequestOptionFunc) (*RunnerController, *Response, error) {
	return do[*RunnerController](s.client,
		withPath("runner_controllers/%s", RunnerControllerID{rid}),
		withRequestOpts(options...),
	)
}

// CreateRunnerControllerOptions represents the available
// CreateRunnerController() options.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
type CreateRunnerControllerOptions struct {
	Description *string `url:"description,omitempty" json:"description,omitempty"`
	Enabled     *bool   `url:"enabled,omitempty" json:"enabled,omitempty"`
}

// CreateRunnerController creates a new runner controller. This is an
// admin-only endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
func (s *RunnerControllersService) CreateRunnerController(opt *CreateRunnerControllerOptions, options ...RequestOptionFunc) (*RunnerController, *Response, error) {
	return do[*RunnerController](s.client,
		withMethod(http.MethodPost),
		withPath("runner_controllers"),
		withAPIOpts(opt),
		withRequestOpts(options...),
	)
}

// UpdateRunnerControllerOptions represents the available
// UpdateRunnerController() options.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
type UpdateRunnerControllerOptions struct {
	Description *string `url:"description,omitempty" json:"description,omitempty"`
	Enabled     *bool   `url:"enabled,omitempty" json:"enabled,omitempty"`
}

// UpdateRunnerController updates a runner controller. This is an admin-only
// endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
func (s *RunnerControllersService) UpdateRunnerController(rid any, opt *UpdateRunnerControllerOptions, options ...RequestOptionFunc) (*RunnerController, *Response, error) {
	return do[*RunnerController](s.client,
		withMethod(http.MethodPut),
		withPath("runner_controllers/%s", RunnerControllerID{rid}),
		withAPIOpts(opt),
		withRequestOpts(options...),
	)
}

// DeleteRunnerController deletes a runner controller. This is an admin-only
// endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
func (s *RunnerControllersService) DeleteRunnerController(rid any, options ...RequestOptionFunc) (*Response, error) {
	_, resp, err := do[none](s.client,
		withMethod(http.MethodDelete),
		withPath("runner_controllers/%s", RunnerControllerID{rid}),
		withRequestOpts(options...),
	)
	return resp, err
}

// RunnerControllerID represents a runner controller ID.
type RunnerControllerID struct {
	ID any
}

// PathEscape returns the path-escaped runner controller ID.
func (r RunnerControllerID) PathEscape() (string, error) {
	return parseID(r.ID)
}
