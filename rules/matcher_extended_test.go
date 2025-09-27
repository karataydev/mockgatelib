package rules

import (
	"bytes"
	"net/http"
	"testing"
)

func TestConditionOperators_StringOperations(t *testing.T) {
	tests := []struct {
		name      string
		operator  string
		actual    interface{}
		expected  interface{}
		want      bool
	}{
		// String contains
		{"contains_match", "contains", "hello world", "world", true},
		{"contains_no_match", "contains", "hello world", "xyz", false},
		{"not_contains_match", "not_contains", "hello world", "xyz", true},
		{"not_contains_no_match", "not_contains", "hello world", "world", false},

		// String prefix/suffix
		{"starts_with_match", "starts_with", "hello world", "hello", true},
		{"starts_with_no_match", "starts_with", "hello world", "world", false},
		{"ends_with_match", "ends_with", "hello world", "world", true},
		{"ends_with_no_match", "ends_with", "hello world", "hello", false},

		// Regex
		{"regex_match", "regex", "test@example.com", `\w+@\w+\.\w+`, true},
		{"regex_no_match", "regex", "invalid-email", `\w+@\w+\.\w+`, false},
		{"matches_alias", "matches", "abc123", `[a-z]+\d+`, true},

		// Empty/null checks
		{"empty_string", "empty", "", "", true},
		{"not_empty_string", "empty", "hello", "", false},
		{"not_empty_check", "not_empty", "hello", "", true},
		{"null_check", "null", nil, "", true},
		{"not_null_check", "not_null", "hello", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := evaluateCondition(tt.actual, tt.operator, tt.expected)
			if result != tt.want {
				t.Errorf("evaluateCondition(%v, %s, %v) = %v, want %v",
					tt.actual, tt.operator, tt.expected, result, tt.want)
			}
		})
	}
}

func TestConditionOperators_ArrayOperations(t *testing.T) {
	tests := []struct {
		name      string
		operator  string
		actual    interface{}
		expected  interface{}
		want      bool
	}{
		// Array contains
		{"array_contains_match", "contains", []interface{}{"a", "b", "c"}, "b", true},
		{"array_contains_no_match", "contains", []interface{}{"a", "b", "c"}, "d", false},

		// In operator (value in array)
		{"in_array_match", "in", "b", []interface{}{"a", "b", "c"}, true},
		{"in_array_no_match", "in", "d", []interface{}{"a", "b", "c"}, false},
		{"not_in_array", "not_in", "d", []interface{}{"a", "b", "c"}, true},

		// Size/length
		{"array_size_match", "size", []interface{}{"a", "b", "c"}, 3, true},
		{"array_size_no_match", "size", []interface{}{"a", "b", "c"}, 5, false},
		{"string_length", "length", "hello", 5, true},
		{"map_size", "size", map[string]interface{}{"a": 1, "b": 2}, 2, true},

		// Empty checks
		{"empty_array", "empty", []interface{}{}, "", true},
		{"not_empty_array", "empty", []interface{}{"a"}, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := evaluateCondition(tt.actual, tt.operator, tt.expected)
			if result != tt.want {
				t.Errorf("evaluateCondition(%v, %s, %v) = %v, want %v",
					tt.actual, tt.operator, tt.expected, result, tt.want)
			}
		})
	}
}

func TestConditionOperators_TypeChecks(t *testing.T) {
	tests := []struct {
		name      string
		operator  string
		actual    interface{}
		expected  interface{}
		want      bool
	}{
		{"type_string", "type", "hello", "string", true},
		{"type_number", "type", 42, "number", true},
		{"type_int", "type", 42, "int", true},
		{"type_float", "type", 3.14, "float", true},
		{"type_bool", "type", true, "boolean", true},
		{"type_array", "type", []interface{}{}, "array", true},
		{"type_map", "type", map[string]interface{}{}, "object", true},
		{"type_null", "type", nil, "null", true},
		{"type_mismatch", "type", "hello", "number", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := evaluateCondition(tt.actual, tt.operator, tt.expected)
			if result != tt.want {
				t.Errorf("evaluateCondition(%v, %s, %v) = %v, want %v",
					tt.actual, tt.operator, tt.expected, result, tt.want)
			}
		})
	}
}

func TestConditionOperators_ExtendedEquality(t *testing.T) {
	tests := []struct {
		name      string
		operator  string
		actual    interface{}
		expected  interface{}
		want      bool
	}{
		// Alternative equality operators
		{"eq_alias", "eq", "hello", "hello", true},
		{"ne_alias", "ne", "hello", "world", true},
		{"gt_alias", "gt", 10, 5, true},
		{"lt_alias", "lt", 5, 10, true},
		{"gte_alias", "gte", 10, 10, true},
		{"lte_alias", "lte", 5, 5, true},

		// Deep object comparison
		{"object_equals", "=", map[string]interface{}{"a": 1, "b": 2}, map[string]interface{}{"a": 1, "b": 2}, true},
		{"object_not_equals", "!=", map[string]interface{}{"a": 1, "b": 2}, map[string]interface{}{"a": 1, "b": 3}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := evaluateCondition(tt.actual, tt.operator, tt.expected)
			if result != tt.want {
				t.Errorf("evaluateCondition(%v, %s, %v) = %v, want %v",
					tt.actual, tt.operator, tt.expected, result, tt.want)
			}
		})
	}
}

func TestFindBestMatch_ComplexConditions(t *testing.T) {
	rules := []Rule{
		{
			ID:       "user-email-validation",
			Enabled:  true,
			Priority: 1,
			Match: Match{
				Service:  "UserSvc",
				Method:   POST,
				Path:     "/register",
				PathType: Exact,
				Body: &BodyJSONMatch{
					Conditions: []Condition{
						{Field: "email", Operator: "regex", Value: `\w+@\w+\.\w+`},
						{Field: "age", Operator: ">=", Value: 18},
						{Field: "tags", Operator: "contains", Value: "premium"},
					},
				},
			},
		},
		{
			ID:       "user-type-check",
			Enabled:  true,
			Priority: 2,
			Match: Match{
				Service:  "UserSvc",
				Method:   POST,
				Path:     "/register",
				PathType: Exact,
				Body: &BodyJSONMatch{
					Conditions: []Condition{
						{Field: "role", Operator: "in", Value: []interface{}{"admin", "user", "guest"}},
						{Field: "metadata", Operator: "not_empty", Value: nil},
					},
				},
			},
		},
	}

	// Test regex and contains conditions
	req1, _ := http.NewRequest("POST", "/UserSvc/register",
		bytes.NewBufferString(`{"email": "user@example.com", "age": 25, "tags": ["premium", "verified"]}`))
	req1.Header.Set("Content-Type", "application/json")

	match1, err := FindBestMatch(req1, rules)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if match1 == nil {
		t.Fatal("Expected a match, got nil")
	}
	if match1.ID != "user-email-validation" {
		t.Errorf("Expected rule 'user-email-validation', got %s", match1.ID)
	}

	// Test in and not_empty conditions
	req2, _ := http.NewRequest("POST", "/UserSvc/register",
		bytes.NewBufferString(`{"role": "admin", "metadata": {"department": "IT"}}`))
	req2.Header.Set("Content-Type", "application/json")

	match2, err := FindBestMatch(req2, rules)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if match2 == nil {
		t.Fatal("Expected a match, got nil")
	}
	if match2.ID != "user-type-check" {
		t.Errorf("Expected rule 'user-type-check', got %s", match2.ID)
	}

	// Test no match when conditions fail
	req3, _ := http.NewRequest("POST", "/UserSvc/register",
		bytes.NewBufferString(`{"email": "invalid-email", "age": 16}`))
	req3.Header.Set("Content-Type", "application/json")

	match3, err := FindBestMatch(req3, rules)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if match3 != nil {
		t.Errorf("Expected no match, got %s", match3.ID)
	}
}