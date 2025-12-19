package gitlab

import (
	"fmt"
	"net/http"
	"reflect"
	"testing"
	"time"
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
				"enabled": true,
				"created_at": "2020-02-14T00:00:00.000Z",
				"updated_at": "2020-02-15T00:00:00.000Z"
			},
			{
				"id": 2,
				"description": "Controller 2",
				"enabled": false,
				"created_at": "2020-03-14T00:00:00.000Z",
				"updated_at": "2020-03-15T00:00:00.000Z"
			}
		]`)
	})

	// WHEN listing runner controllers
	controllers, _, err := client.RunnerControllers.ListRunnerControllers(&ListRunnerControllersOptions{})

	// THEN no error should occur and the controllers should be returned
	if err != nil {
		t.Fatalf("RunnerControllers.ListRunnerControllers returned error: %v", err)
	}

	createdAt1 := time.Date(2020, time.February, 14, 0, 0, 0, 0, time.UTC)
	updatedAt1 := time.Date(2020, time.February, 15, 0, 0, 0, 0, time.UTC)
	createdAt2 := time.Date(2020, time.March, 14, 0, 0, 0, 0, time.UTC)
	updatedAt2 := time.Date(2020, time.March, 15, 0, 0, 0, 0, time.UTC)

	want := []*RunnerController{
		{
			ID:          1,
			Description: "Controller 1",
			Enabled:     true,
			CreatedAt:   &createdAt1,
			UpdatedAt:   &updatedAt1,
		},
		{
			ID:          2,
			Description: "Controller 2",
			Enabled:     false,
			CreatedAt:   &createdAt2,
			UpdatedAt:   &updatedAt2,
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
			"enabled": true,
			"created_at": "2020-02-14T00:00:00.000Z",
			"updated_at": "2020-02-15T00:00:00.000Z"
		}`)
	})

	// WHEN getting a runner controller by ID
	controller, _, err := client.RunnerControllers.GetRunnerController(1)

	// THEN no error should occur and the controller should be returned
	if err != nil {
		t.Fatalf("RunnerControllers.GetRunnerController returned error: %v", err)
	}

	createdAt := time.Date(2020, time.February, 14, 0, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2020, time.February, 15, 0, 0, 0, 0, time.UTC)

	want := &RunnerController{
		ID:          1,
		Description: "Test Controller",
		Enabled:     true,
		CreatedAt:   &createdAt,
		UpdatedAt:   &updatedAt,
	}

	if !reflect.DeepEqual(want, controller) {
		t.Errorf("RunnerControllers.GetRunnerController returned %+v, want %+v", controller, want)
	}
}

func TestCreateRunnerController(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a mock server that creates a new runner controller
	mux.HandleFunc("/api/v4/runner_controllers", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		testBodyJSON(t, r, map[string]any{
			"description": "New Controller",
			"enabled":     true,
		})
		fmt.Fprint(w, `{
			"id": 3,
			"description": "New Controller",
			"enabled": true,
			"created_at": "2020-04-14T00:00:00.000Z",
			"updated_at": "2020-04-14T00:00:00.000Z"
		}`)
	})

	// WHEN creating a new runner controller
	opt := &CreateRunnerControllerOptions{
		Description: Ptr("New Controller"),
		Enabled:     Ptr(true),
	}
	controller, _, err := client.RunnerControllers.CreateRunnerController(opt)

	// THEN no error should occur and the new controller should be returned
	if err != nil {
		t.Fatalf("RunnerControllers.CreateRunnerController returned error: %v", err)
	}

	createdAt := time.Date(2020, time.April, 14, 0, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2020, time.April, 14, 0, 0, 0, 0, time.UTC)

	want := &RunnerController{
		ID:          3,
		Description: "New Controller",
		Enabled:     true,
		CreatedAt:   &createdAt,
		UpdatedAt:   &updatedAt,
	}

	if !reflect.DeepEqual(want, controller) {
		t.Errorf("RunnerControllers.CreateRunnerController returned %+v, want %+v", controller, want)
	}
}

func TestUpdateRunnerController(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	// GIVEN a mock server that updates a runner controller
	mux.HandleFunc("/api/v4/runner_controllers/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPut)
		testBodyJSON(t, r, map[string]any{
			"description": "Updated Controller",
			"enabled":     false,
		})
		fmt.Fprint(w, `{
			"id": 1,
			"description": "Updated Controller",
			"enabled": false,
			"created_at": "2020-02-14T00:00:00.000Z",
			"updated_at": "2020-05-15T00:00:00.000Z"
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

	createdAt := time.Date(2020, time.February, 14, 0, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2020, time.May, 15, 0, 0, 0, 0, time.UTC)

	want := &RunnerController{
		ID:          1,
		Description: "Updated Controller",
		Enabled:     false,
		CreatedAt:   &createdAt,
		UpdatedAt:   &updatedAt,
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
