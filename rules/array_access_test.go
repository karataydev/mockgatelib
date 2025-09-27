package rules

import (
	"bytes"
	"net/http"
	"testing"
)

func TestArrayIndexAccess(t *testing.T) {
	rules := []Rule{
		{
			ID:       "array-index-test",
			Enabled:  true,
			Priority: 1,
			Match: Match{
				Service:  "TestSvc",
				Method:   POST,
				Path:     "/test",
				PathType: Exact,
				Body: &BodyJSONMatch{
					Conditions: []Condition{
						{Field: "items[0]", Operator: "=", Value: "apple"},
						{Field: "items[1]", Operator: "=", Value: "banana"},
						{Field: "items[2]", Operator: "=", Value: "cherry"},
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
	if match.ID != "array-index-test" {
		t.Errorf("Expected rule 'array-index-test', got %s", match.ID)
	}
}

func TestNestedArrayAccess(t *testing.T) {
	rules := []Rule{
		{
			ID:       "nested-array-test",
			Enabled:  true,
			Priority: 1,
			Match: Match{
				Service:  "TestSvc",
				Method:   POST,
				Path:     "/test",
				PathType: Exact,
				Body: &BodyJSONMatch{
					Conditions: []Condition{
						{Field: "users[0].name", Operator: "=", Value: "John"},
						{Field: "users[0].age", Operator: ">", Value: 20},
						{Field: "users[1].email", Operator: "contains", Value: "@"},
					},
				},
			},
		},
	}

	jsonBody := `{
		"users": [
			{"name": "John", "age": 25, "email": "john@example.com"},
			{"name": "Jane", "age": 30, "email": "jane@example.com"}
		]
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
	if match.ID != "nested-array-test" {
		t.Errorf("Expected rule 'nested-array-test', got %s", match.ID)
	}
}

func TestComplexNestedArrayAndObject(t *testing.T) {
	rules := []Rule{
		{
			ID:       "complex-nested-test",
			Enabled:  true,
			Priority: 1,
			Match: Match{
				Service:  "TestSvc",
				Method:   POST,
				Path:     "/test",
				PathType: Exact,
				Body: &BodyJSONMatch{
					Conditions: []Condition{
						{Field: "order.items[0].product.name", Operator: "=", Value: "Laptop"},
						{Field: "order.items[0].quantity", Operator: ">=", Value: 1},
						{Field: "order.items[1].price", Operator: ">", Value: 50},
						{Field: "order.customer.preferences[0]", Operator: "=", Value: "fast-shipping"},
					},
				},
			},
		},
	}

	jsonBody := `{
		"order": {
			"customer": {
				"name": "John Doe",
				"preferences": ["fast-shipping", "email-notifications"]
			},
			"items": [
				{
					"product": {"name": "Laptop", "category": "Electronics"},
					"quantity": 1,
					"price": 999.99
				},
				{
					"product": {"name": "Mouse", "category": "Electronics"},
					"quantity": 2,
					"price": 59.99
				}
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
	if match.ID != "complex-nested-test" {
		t.Errorf("Expected rule 'complex-nested-test', got %s", match.ID)
	}
}

func TestArrayIndexOutOfBounds(t *testing.T) {
	rules := []Rule{
		{
			ID:       "out-of-bounds-test",
			Enabled:  true,
			Priority: 1,
			Match: Match{
				Service:  "TestSvc",
				Method:   POST,
				Path:     "/test",
				PathType: Exact,
				Body: &BodyJSONMatch{
					Conditions: []Condition{
						{Field: "items[5]", Operator: "=", Value: "nonexistent"},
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
	if match != nil {
		t.Errorf("Expected no match for out of bounds access, got %s", match.ID)
	}
}