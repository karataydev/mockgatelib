package runtime

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/karataydev/mockgatelib/rules"
)

func TestExecuteMock_JSONResponse(t *testing.T) {
	rule := &rules.Rule{
		ID: "test-json",
		Action: rules.Action{
			Type: rules.MOCK,
			Mock: &rules.Mock{
				Status:   201,
				Headers:  map[string]string{"Content-Type": "application/json"},
				JSONBody: map[string]any{"id": 123, "status": "created"},
			},
		},
	}

	rr := httptest.NewRecorder()

	err := ExecuteMock(rr, rule)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if rr.Code != 201 {
		t.Errorf("Expected status 201, got %d", rr.Code)
	}

	if rr.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", rr.Header().Get("Content-Type"))
	}

	if rr.Header().Get("X-Mock-Rule") != "test-json" {
		t.Errorf("Expected X-Mock-Rule header to be 'test-json', got %s", rr.Header().Get("X-Mock-Rule"))
	}

	expectedBody := `{"id":123,"status":"created"}` + "\n"
	if rr.Body.String() != expectedBody {
		t.Errorf("Expected body %s, got %s", expectedBody, rr.Body.String())
	}
}

func TestExecuteMock_StringResponse(t *testing.T) {
	body := "plain text response"
	rule := &rules.Rule{
		ID: "test-string",
		Action: rules.Action{
			Type: rules.MOCK,
			Mock: &rules.Mock{
				Status: 200,
				Body:   &body,
			},
		},
	}

	rr := httptest.NewRecorder()

	err := ExecuteMock(rr, rule)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if rr.Code != 200 {
		t.Errorf("Expected status 200, got %d", rr.Code)
	}

	if rr.Body.String() != body {
		t.Errorf("Expected body %s, got %s", body, rr.Body.String())
	}
}

func TestExecuteMock_WithDelay(t *testing.T) {
	rule := &rules.Rule{
		ID: "test-delay",
		Action: rules.Action{
			Type: rules.MOCK,
			Mock: &rules.Mock{
				Status:       200,
				FixedDelayMs: 100,
				JSONBody:     map[string]any{"delayed": true},
			},
		},
	}

	rr := httptest.NewRecorder()
	start := time.Now()

	err := ExecuteMock(rr, rule)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if elapsed < 100*time.Millisecond {
		t.Errorf("Expected delay of at least 100ms, got %v", elapsed)
	}

	if rr.Code != 200 {
		t.Errorf("Expected status 200, got %d", rr.Code)
	}
}