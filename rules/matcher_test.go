package rules

import (
	"bytes"
	"net/http"
	"net/url"
	"testing"
)

func TestFindBestMatch_EqualityMatch(t *testing.T) {
	rules := []Rule{
		{
			ID:       "test-equality",
			Enabled:  true,
			Priority: 1,
			Match: Match{
				Service:  "TestSvc",
				Method:   POST,
				Path:     "/test",
				PathType: Exact,
				Body: &BodyJSONMatch{
					Fields: map[string]any{"status": "active"},
				},
			},
		},
	}

	req, _ := http.NewRequest("POST", "/TestSvc/test", bytes.NewBufferString(`{"status": "active"}`))
	req.Header.Set("Content-Type", "application/json")

	match, err := FindBestMatch(req, rules)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if match == nil {
		t.Fatal("Expected a match, got nil")
	}
	if match.ID != "test-equality" {
		t.Errorf("Expected rule 'test-equality', got %s", match.ID)
	}
}

func TestFindBestMatch_ConditionMatch_Greater(t *testing.T) {
	rules := []Rule{
		{
			ID:       "test-greater",
			Enabled:  true,
			Priority: 1,
			Match: Match{
				Service:  "TestSvc",
				Method:   POST,
				Path:     "/test",
				PathType: Exact,
				Body: &BodyJSONMatch{
					Conditions: []Condition{
						{Field: "amount", Operator: ">", Value: 100},
					},
				},
			},
		},
	}

	req, _ := http.NewRequest("POST", "/TestSvc/test", bytes.NewBufferString(`{"amount": 150}`))
	req.Header.Set("Content-Type", "application/json")

	match, err := FindBestMatch(req, rules)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if match == nil {
		t.Fatal("Expected a match, got nil")
	}
	if match.ID != "test-greater" {
		t.Errorf("Expected rule 'test-greater', got %s", match.ID)
	}
}

func TestFindBestMatch_ConditionMatch_LessOrEqual(t *testing.T) {
	rules := []Rule{
		{
			ID:       "test-le",
			Enabled:  true,
			Priority: 1,
			Match: Match{
				Service:  "TestSvc",
				Method:   POST,
				Path:     "/test",
				PathType: Exact,
				Body: &BodyJSONMatch{
					Conditions: []Condition{
						{Field: "amount", Operator: "<=", Value: 100},
					},
				},
			},
		},
	}

	req, _ := http.NewRequest("POST", "/TestSvc/test", bytes.NewBufferString(`{"amount": 50}`))
	req.Header.Set("Content-Type", "application/json")

	match, err := FindBestMatch(req, rules)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if match == nil {
		t.Fatal("Expected a match, got nil")
	}
	if match.ID != "test-le" {
		t.Errorf("Expected rule 'test-le', got %s", match.ID)
	}
}

func TestFindBestMatch_DisabledRuleIgnored(t *testing.T) {
	rules := []Rule{
		{
			ID:       "disabled-rule",
			Enabled:  false,
			Priority: 1,
			Match: Match{
				Service:  "TestSvc",
				Method:   GET,
				Path:     "/test",
				PathType: Exact,
			},
		},
		{
			ID:       "enabled-rule",
			Enabled:  true,
			Priority: 2,
			Match: Match{
				Service:  "TestSvc",
				Method:   GET,
				Path:     "/test",
				PathType: Exact,
			},
		},
	}

	req, _ := http.NewRequest("GET", "/TestSvc/test", nil)

	match, err := FindBestMatch(req, rules)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if match == nil {
		t.Fatal("Expected a match, got nil")
	}
	if match.ID != "enabled-rule" {
		t.Errorf("Expected rule 'enabled-rule', got %s", match.ID)
	}
}

func TestFindBestMatch_PriorityRespected(t *testing.T) {
	rules := []Rule{
		{
			ID:       "low-priority",
			Enabled:  true,
			Priority: 5,
			Match: Match{
				Service:  "TestSvc",
				Method:   GET,
				Path:     "/test",
				PathType: Exact,
			},
		},
		{
			ID:       "high-priority",
			Enabled:  true,
			Priority: 1,
			Match: Match{
				Service:  "TestSvc",
				Method:   GET,
				Path:     "/test",
				PathType: Exact,
			},
		},
	}

	req, _ := http.NewRequest("GET", "/TestSvc/test", nil)

	match, err := FindBestMatch(req, rules)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if match == nil {
		t.Fatal("Expected a match, got nil")
	}
	if match.ID != "high-priority" {
		t.Errorf("Expected rule 'high-priority', got %s", match.ID)
	}
}

func TestExtractServiceAndPath(t *testing.T) {
	tests := []struct {
		input           string
		expectedService string
		expectedPath    string
	}{
		{"/PaymentSvc/pay", "PaymentSvc", "/pay"},
		{"/PaymentSvc/api/v1/pay", "PaymentSvc", "/api/v1/pay"},
		{"/PaymentSvc", "PaymentSvc", "/"},
		{"/UserSvc/users/123", "UserSvc", "/users/123"},
	}

	for _, test := range tests {
		service, path := extractServiceAndPath(test.input)
		if service != test.expectedService {
			t.Errorf("For input %s, expected service %s, got %s", test.input, test.expectedService, service)
		}
		if path != test.expectedPath {
			t.Errorf("For input %s, expected path %s, got %s", test.input, test.expectedPath, path)
		}
	}
}

func TestMatchesQuery(t *testing.T) {
	ruleQuery := map[string]string{
		"param1": "value1",
		"param2": "value2",
	}

	reqQuery := url.Values{
		"param1": []string{"value1"},
		"param2": []string{"value2"},
		"param3": []string{"value3"},
	}

	if !matchesQuery(ruleQuery, reqQuery) {
		t.Error("Expected query to match")
	}

	reqQueryMismatch := url.Values{
		"param1": []string{"wrong"},
		"param2": []string{"value2"},
	}

	if matchesQuery(ruleQuery, reqQueryMismatch) {
		t.Error("Expected query not to match")
	}
}