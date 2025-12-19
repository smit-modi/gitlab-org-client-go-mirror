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
	runnerController, err := parseID(rid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("runner_controllers/%s/tokens", PathEscape(runnerController))

	req, err := s.client.NewRequest(http.MethodGet, u, opt, options)
	if err != nil {
		return nil, nil, err
	}

	var rcts []*RunnerControllerToken
	resp, err := s.client.Do(req, &rcts)
	if err != nil {
		return nil, resp, err
	}

	return rcts, resp, nil
}

// GetRunnerControllerToken gets a single runner controller token. This is an
// admin-only endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
func (s *RunnerControllerTokensService) GetRunnerControllerToken(rid any, tokenID int64, options ...RequestOptionFunc) (*RunnerControllerToken, *Response, error) {
	runnerController, err := parseID(rid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("runner_controllers/%s/tokens/%d", PathEscape(runnerController), tokenID)

	req, err := s.client.NewRequest(http.MethodGet, u, nil, options)
	if err != nil {
		return nil, nil, err
	}

	var rct *RunnerControllerToken
	resp, err := s.client.Do(req, &rct)
	if err != nil {
		return nil, resp, err
	}

	return rct, resp, nil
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
	runnerController, err := parseID(rid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("runner_controllers/%s/tokens", PathEscape(runnerController))

	req, err := s.client.NewRequest(http.MethodPost, u, opt, options)
	if err != nil {
		return nil, nil, err
	}

	var rct *RunnerControllerToken
	resp, err := s.client.Do(req, &rct)
	if err != nil {
		return nil, resp, err
	}

	return rct, resp, nil
}

// RevokeRunnerControllerToken revokes a runner controller token. This is an
// admin-only endpoint.
//
// GitLab API docs: Documentation not yet available, see
// https://gitlab.com/gitlab-org/gitlab/-/issues/581275
func (s *RunnerControllerTokensService) RevokeRunnerControllerToken(rid any, tokenID int64, options ...RequestOptionFunc) (*Response, error) {
	runnerController, err := parseID(rid)
	if err != nil {
		return nil, err
	}
	u := fmt.Sprintf("runner_controllers/%s/tokens/%d", PathEscape(runnerController), tokenID)

	req, err := s.client.NewRequest(http.MethodDelete, u, nil, options)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}
