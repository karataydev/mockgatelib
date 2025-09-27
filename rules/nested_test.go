package rules

import (
	"bytes"
	"net/http"
	"testing"
)

func TestNestedFieldAccess_CurrentImplementation(t *testing.T) {
	rules := []Rule{
		{
			ID:       "nested-object-test",
			Enabled:  true,
			Priority: 1,
			Match: Match{
				Service:  "TestSvc",
				Method:   POST,
				Path:     "/test",
				PathType: Exact,
				Body: &BodyJSONMatch{
					Conditions: []Condition{
						{Field: "a.b", Operator: "=", Value: 123},
						{Field: "a.c", Operator: ">", Value: 30},
						{Field: "d", Operator: "=", Value: "m"},
					},
				},
			},
		},
	}

	// Test with the exact structure you mentioned
	jsonBody := `{"a": {"b": 123, "c": 32}, "d": "m"}`
	req, _ := http.NewRequest("POST", "/TestSvc/test", bytes.NewBufferString(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	match, err := FindBestMatch(req, rules)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if match == nil {
		t.Fatal("Expected a match, got nil")
	}
	if match.ID != "nested-object-test" {
		t.Errorf("Expected rule 'nested-object-test', got %s", match.ID)
	}
}

func TestNestedFieldAccess_DeepNesting(t *testing.T) {
	rules := []Rule{
		{
			ID:       "deep-nested-test",
			Enabled:  true,
			Priority: 1,
			Match: Match{
				Service:  "TestSvc",
				Method:   POST,
				Path:     "/test",
				PathType: Exact,
				Body: &BodyJSONMatch{
					Conditions: []Condition{
						{Field: "user.profile.address.city", Operator: "=", Value: "New York"},
						{Field: "user.profile.age", Operator: ">=", Value: 18},
					},
				},
			},
		},
	}

	jsonBody := `{
		"user": {
			"profile": {
				"age": 25,
				"address": {
					"city": "New York",
					"country": "USA"
				}
			}
		}
	}`
	req, _ := http.NewRequest("POST", "/TestSvc/test", bytes.NewBufferString(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	match, err := FindBestMatch(req, rules)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if match == nil {
		t.Fatal("Expected a match, got nil")
	}
	if match.ID != "deep-nested-test" {
		t.Errorf("Expected rule 'deep-nested-test', got %s", match.ID)
	}
}

func TestArrayAccess_WithoutIndexing(t *testing.T) {
	rules := []Rule{
		{
			ID:       "array-contains-test",
			Enabled:  true,
			Priority: 1,
			Match: Match{
				Service:  "TestSvc",
				Method:   POST,
				Path:     "/test",
				PathType: Exact,
				Body: &BodyJSONMatch{
					Conditions: []Condition{
						{Field: "items", Operator: "contains", Value: "apple"},
						{Field: "items", Operator: "size", Value: 3},
					},
				},
			},
		},
	}

	jsonBody := `{"items": ["apple", "banana", "cherry"]}`
	req, _ := http.NewRequest("POST", "/TestSvc/test", bytes.NewBufferString(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	match, err := FindBestMatch(req, rules)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if match == nil {
		t.Fatal("Expected a match, got nil")
	}
}

func TestComplexNestedStructure(t *testing.T) {
	rules := []Rule{
		{
			ID:       "complex-structure-test",
			Enabled:  true,
			Priority: 1,
			Match: Match{
				Service:  "TestSvc",
				Method:   POST,
				Path:     "/test",
				PathType: Exact,
				Body: &BodyJSONMatch{
					Conditions: []Condition{
						{Field: "order.customer.email", Operator: "contains", Value: "@"},
						{Field: "order.total", Operator: ">", Value: 100},
						{Field: "order.items", Operator: "size", Value: 2},
					},
				},
			},
		},
	}

	jsonBody := `{
		"order": {
			"customer": {
				"email": "user@example.com",
				"name": "John Doe"
			},
			"total": 150.50,
			"items": [
				{"name": "Product A", "price": 50.25},
				{"name": "Product B", "price": 100.25}
			]
		}
	}`
	req, _ := http.NewRequest("POST", "/TestSvc/test", bytes.NewBufferString(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	match, err := FindBestMatch(req, rules)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if match == nil {
		t.Fatal("Expected a match, got nil")
	}
}