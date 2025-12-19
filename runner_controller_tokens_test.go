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
	"reflect"
	"testing"
	"time"
)

func TestListRunnerControllerTokens(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a mock server that returns a list of runner controller tokens
	mux.HandleFunc("/api/v4/runner_controllers/1/tokens", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `[
			{
				"id": 1,
				"description": "Token 1",
				"created_at": "2020-02-14T00:00:00.000Z"
			},
			{
				"id": 2,
				"description": "Token 2",
				"created_at": "2020-03-15T00:00:00.000Z"
			}
		]`)
	})

	// WHEN listing runner controller tokens
	tokens, _, err := client.RunnerControllerTokens.ListRunnerControllerTokens(1, &ListRunnerControllerTokensOptions{})

	// THEN no error should occur and the tokens should be returned
	if err != nil {
		t.Fatalf("RunnerControllerTokens.ListRunnerControllerTokens returned error: %v", err)
	}

	createdAt1 := time.Date(2020, time.February, 14, 0, 0, 0, 0, time.UTC)
	createdAt2 := time.Date(2020, time.March, 15, 0, 0, 0, 0, time.UTC)

	want := []*RunnerControllerToken{
		{
			ID:          1,
			Description: "Token 1",
			CreatedAt:   &createdAt1,
		},
		{
			ID:          2,
			Description: "Token 2",
			CreatedAt:   &createdAt2,
		},
	}

	if !reflect.DeepEqual(want, tokens) {
		t.Errorf("RunnerControllerTokens.ListRunnerControllerTokens returned %+v, want %+v", tokens, want)
	}
}

func TestGetRunnerControllerToken(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a mock server that returns a single runner controller token
	mux.HandleFunc("/api/v4/runner_controllers/1/tokens/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id": 1,
			"description": "Test Token",
			"created_at": "2020-02-14T00:00:00.000Z"
		}`)
	})

	// WHEN getting a runner controller token by ID
	token, _, err := client.RunnerControllerTokens.GetRunnerControllerToken(1, 1)

	// THEN no error should occur and the token should be returned
	if err != nil {
		t.Fatalf("RunnerControllerTokens.GetRunnerControllerToken returned error: %v", err)
	}

	createdAt := time.Date(2020, time.February, 14, 0, 0, 0, 0, time.UTC)

	want := &RunnerControllerToken{
		ID:          1,
		Description: "Test Token",
		CreatedAt:   &createdAt,
	}

	if !reflect.DeepEqual(want, token) {
		t.Errorf("RunnerControllerTokens.GetRunnerControllerToken returned %+v, want %+v", token, want)
	}
}

func TestCreateRunnerControllerToken(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a mock server that creates a new runner controller token
	mux.HandleFunc("/api/v4/runner_controllers/1/tokens", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		fmt.Fprint(w, `{
			"id": 3,
			"description": "New Token",
			"token": "glrct-abc123def456",
			"created_at": "2020-04-16T00:00:00.000Z"
		}`)
	})

	// WHEN creating a new runner controller token
	opt := &CreateRunnerControllerTokenOptions{
		Description: Ptr("New Token"),
	}
	token, _, err := client.RunnerControllerTokens.CreateRunnerControllerToken(1, opt)

	// THEN no error should occur and the new token should be returned with token value
	if err != nil {
		t.Fatalf("RunnerControllerTokens.CreateRunnerControllerToken returned error: %v", err)
	}

	createdAt := time.Date(2020, time.April, 16, 0, 0, 0, 0, time.UTC)

	want := &RunnerControllerToken{
		ID:          3,
		Description: "New Token",
		Token:       "glrct-abc123def456",
		CreatedAt:   &createdAt,
	}

	if !reflect.DeepEqual(want, token) {
		t.Errorf("RunnerControllerTokens.CreateRunnerControllerToken returned %+v, want %+v", token, want)
	}
}

func TestRevokeRunnerControllerToken(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a mock server that revokes a runner controller token
	mux.HandleFunc("/api/v4/runner_controllers/1/tokens/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
		w.WriteHeader(http.StatusNoContent)
	})

	// WHEN revoking a runner controller token
	resp, err := client.RunnerControllerTokens.RevokeRunnerControllerToken(1, 1)

	// THEN no error should occur and status should be 204
	if err != nil {
		t.Fatalf("RunnerControllerTokens.RevokeRunnerControllerToken returned error: %v", err)
	}

	want := http.StatusNoContent
	got := resp.StatusCode

	if want != got {
		t.Errorf("RunnerControllerTokens.RevokeRunnerControllerToken returned status %d, want %d", got, want)
	}
}
