//
// Copyright 2021, Sander van Harmelen
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package gitlab

import (
	"fmt"
	"net/http"
)

// RunnerControllersServiceInterface handles communication with the runner
// controller related methods of the GitLab API. This is an admin-only endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
type RunnerControllersServiceInterface interface {
	ListRunnerControllers(opt *ListRunnerControllersOptions, options ...RequestOptionFunc) ([]*RunnerController, *Response, error)
	GetRunnerController(rid any, options ...RequestOptionFunc) (*RunnerController, *Response, error)
	RegisterRunnerController(opt *RegisterRunnerControllerOptions, options ...RequestOptionFunc) (*RunnerController, *Response, error)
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
	ID          int64  `json:"id"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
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
	req, err := s.client.NewRequest(http.MethodGet, "runner_controllers", opt, options)
	if err != nil {
		return nil, nil, err
	}

	var rcs []*RunnerController
	resp, err := s.client.Do(req, &rcs)
	if err != nil {
		return nil, resp, err
	}

	return rcs, resp, nil
}

// GetRunnerController gets a single runner controller. This is an admin-only
// endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
func (s *RunnerControllersService) GetRunnerController(rid any, options ...RequestOptionFunc) (*RunnerController, *Response, error) {
	runnerController, err := parseID(rid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("runner_controllers/%s", PathEscape(runnerController))

	req, err := s.client.NewRequest(http.MethodGet, u, nil, options)
	if err != nil {
		return nil, nil, err
	}

	var rc *RunnerController
	resp, err := s.client.Do(req, &rc)
	if err != nil {
		return nil, resp, err
	}

	return rc, resp, nil
}

// RegisterRunnerControllerOptions represents the available
// RegisterRunnerController() options.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
type RegisterRunnerControllerOptions struct {
	Description *string `url:"description,omitempty" json:"description,omitempty"`
	Enabled     *bool   `url:"enabled,omitempty" json:"enabled,omitempty"`
}

// RegisterRunnerController registers a new runner controller. This is an
// admin-only endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
func (s *RunnerControllersService) RegisterRunnerController(opt *RegisterRunnerControllerOptions, options ...RequestOptionFunc) (*RunnerController, *Response, error) {
	req, err := s.client.NewRequest(http.MethodPost, "runner_controllers", opt, options)
	if err != nil {
		return nil, nil, err
	}

	var rc *RunnerController
	resp, err := s.client.Do(req, &rc)
	if err != nil {
		return nil, resp, err
	}

	return rc, resp, nil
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
	runnerController, err := parseID(rid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("runner_controllers/%s", PathEscape(runnerController))

	req, err := s.client.NewRequest(http.MethodPut, u, opt, options)
	if err != nil {
		return nil, nil, err
	}

	var rc *RunnerController
	resp, err := s.client.Do(req, &rc)
	if err != nil {
		return nil, resp, err
	}

	return rc, resp, nil
}

// DeleteRunnerController deletes a runner controller. This is an admin-only
// endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
func (s *RunnerControllersService) DeleteRunnerController(rid any, options ...RequestOptionFunc) (*Response, error) {
	runnerController, err := parseID(rid)
	if err != nil {
		return nil, err
	}
	u := fmt.Sprintf("runner_controllers/%s", PathEscape(runnerController))

	req, err := s.client.NewRequest(http.MethodDelete, u, nil, options)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}
