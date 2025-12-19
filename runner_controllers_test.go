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
)

func TestListRunnerControllers(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a mock server that returns a list of runner controllers
	mux.HandleFunc("/api/v4/runner_controllers", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `[
			{
				"id": 1,
				"description": "Controller 1",
				"enabled": true
			},
			{
				"id": 2,
				"description": "Controller 2",
				"enabled": false
			}
		]`)
	})

	// WHEN listing runner controllers
	controllers, _, err := client.RunnerControllers.ListRunnerControllers(&ListRunnerControllersOptions{})

	// THEN no error should occur and the controllers should be returned
	if err != nil {
		t.Fatalf("RunnerControllers.ListRunnerControllers returned error: %v", err)
	}

	want := []*RunnerController{
		{
			ID:          1,
			Description: "Controller 1",
			Enabled:     true,
		},
		{
			ID:          2,
			Description: "Controller 2",
			Enabled:     false,
		},
	}

	if !reflect.DeepEqual(want, controllers) {
		t.Errorf("RunnerControllers.ListRunnerControllers returned %+v, want %+v", controllers, want)
	}
}

func TestGetRunnerController(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a mock server that returns a single runner controller
	mux.HandleFunc("/api/v4/runner_controllers/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id": 1,
			"description": "Test Controller",
			"enabled": true
		}`)
	})

	// WHEN getting a runner controller by ID
	controller, _, err := client.RunnerControllers.GetRunnerController(1)

	// THEN no error should occur and the controller should be returned
	if err != nil {
		t.Fatalf("RunnerControllers.GetRunnerController returned error: %v", err)
	}

	want := &RunnerController{
		ID:          1,
		Description: "Test Controller",
		Enabled:     true,
	}

	if !reflect.DeepEqual(want, controller) {
		t.Errorf("RunnerControllers.GetRunnerController returned %+v, want %+v", controller, want)
	}
}

func TestRegisterRunnerController(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a mock server that registers a new runner controller
	mux.HandleFunc("/api/v4/runner_controllers", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		fmt.Fprint(w, `{
			"id": 3,
			"description": "New Controller",
			"enabled": true
		}`)
	})

	// WHEN registering a new runner controller
	opt := &RegisterRunnerControllerOptions{
		Description: Ptr("New Controller"),
		Enabled:     Ptr(true),
	}
	controller, _, err := client.RunnerControllers.RegisterRunnerController(opt)

	// THEN no error should occur and the new controller should be returned
	if err != nil {
		t.Fatalf("RunnerControllers.RegisterRunnerController returned error: %v", err)
	}

	want := &RunnerController{
		ID:          3,
		Description: "New Controller",
		Enabled:     true,
	}

	if !reflect.DeepEqual(want, controller) {
		t.Errorf("RunnerControllers.RegisterRunnerController returned %+v, want %+v", controller, want)
	}
}

func TestUpdateRunnerController(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a mock server that updates a runner controller
	mux.HandleFunc("/api/v4/runner_controllers/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		fmt.Fprint(w, `{
			"id": 1,
			"description": "Updated Controller",
			"enabled": false
		}`)
	})

	// WHEN updating a runner controller
	opt := &UpdateRunnerControllerOptions{
		Description: Ptr("Updated Controller"),
		Enabled:     Ptr(false),
	}
	controller, _, err := client.RunnerControllers.UpdateRunnerController(1, opt)

	// THEN no error should occur and the updated controller should be returned
	if err != nil {
		t.Fatalf("RunnerControllers.UpdateRunnerController returned error: %v", err)
	}

	want := &RunnerController{
		ID:          1,
		Description: "Updated Controller",
		Enabled:     false,
	}

	if !reflect.DeepEqual(want, controller) {
		t.Errorf("RunnerControllers.UpdateRunnerController returned %+v, want %+v", controller, want)
	}
}

func TestDeleteRunnerController(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a mock server that deletes a runner controller
	mux.HandleFunc("/api/v4/runner_controllers/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
		w.WriteHeader(http.StatusNoContent)
	})

	// WHEN deleting a runner controller
	resp, err := client.RunnerControllers.DeleteRunnerController(1)

	// THEN no error should occur and status should be 204
	if err != nil {
		t.Fatalf("RunnerControllers.DeleteRunnerController returned error: %v", err)
	}

	want := http.StatusNoContent
	got := resp.StatusCode

	if want != got {
		t.Errorf("RunnerControllers.DeleteRunnerController returned status %d, want %d", got, want)
	}
}
