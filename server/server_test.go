package server

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/karataydev/mockgatelib/rules"
)

func TestServer_MockResponse(t *testing.T) {
	mockRule := rules.Rule{
		ID:       "test-mock",
		Enabled:  true,
		Priority: 1,
		Match: rules.Match{
			Service:  "TestSvc",
			Method:   rules.POST,
			Path:     "/test",
			PathType: rules.Exact,
			Body: &rules.BodyJSONMatch{
				Conditions: []rules.Condition{
					{Field: "amount", Operator: ">", Value: 0},
				},
			},
		},
		Action: rules.Action{
			Type: rules.MOCK,
			Mock: &rules.Mock{
				Status:   200,
				Headers:  map[string]string{"Content-Type": "application/json"},
				JSONBody: map[string]any{"message": "success"},
			},
		},
	}

	srv := New(Options{
		Rules:        []rules.Rule{mockRule},
		ServiceRules: []ServiceRule{},
		UseHTTPS:     false,
	})

	req, _ := http.NewRequest("POST", "/TestSvc/test", bytes.NewBufferString(`{"amount": 100}`))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rr, req)

	if rr.Code != 200 {
		t.Errorf("Expected status 200, got %d", rr.Code)
	}

	if rr.Header().Get("X-Mock-Rule") != "test-mock" {
		t.Errorf("Expected X-Mock-Rule header to be 'test-mock', got %s", rr.Header().Get("X-Mock-Rule"))
	}

	expectedBody := `{"message":"success"}` + "\n"
	if rr.Body.String() != expectedBody {
		t.Errorf("Expected body %s, got %s", expectedBody, rr.Body.String())
	}
}

func TestServer_ProxyFallback(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("upstream response"))
	}))
	defer upstream.Close()

	srv := New(Options{
		Rules: []rules.Rule{},
		ServiceRules: []ServiceRule{
			{Service: "TestSvc", Target: upstream.URL},
		},
		UseHTTPS: false,
	})

	req, _ := http.NewRequest("GET", "/TestSvc/api/test", nil)
	rr := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rr, req)

	if rr.Code != 200 {
		t.Errorf("Expected status 200, got %d", rr.Code)
	}

	body, _ := io.ReadAll(rr.Body)
	if string(body) != "upstream response" {
		t.Errorf("Expected 'upstream response', got %s", string(body))
	}
}

func TestServer_ServiceRuleMapping(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/test" {
			t.Errorf("Expected path '/api/test', got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("mapped correctly"))
	}))
	defer upstream.Close()

	srv := New(Options{
		Rules: []rules.Rule{},
		ServiceRules: []ServiceRule{
			{Service: "TestSvc", Target: upstream.URL},
		},
		UseHTTPS: false,
	})

	req, _ := http.NewRequest("GET", "/TestSvc/api/test", nil)
	rr := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rr, req)

	if rr.Code != 200 {
		t.Errorf("Expected status 200, got %d", rr.Code)
	}

	body, _ := io.ReadAll(rr.Body)
	if string(body) != "mapped correctly" {
		t.Errorf("Expected 'mapped correctly', got %s", string(body))
	}
}