// Package runtime provides execution functionality for mockgatelib actions.
// It handles mock response generation and request proxying.
package runtime

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/karataydev/mockgatelib/rules"
)

// ExecuteMock executes a mock action for the given rule, writing the response to the provided ResponseWriter.
// It handles JSON responses, string responses, custom headers, and response delays.
//
// The function performs these steps:
//  1. Validates that the rule has a MOCK action with mock configuration
//  2. Applies any configured delay (FixedDelayMs)
//  3. Sets custom headers from the mock configuration
//  4. Adds X-Mock-Rule header with the rule ID for debugging
//  5. Sets the HTTP status code
//  6. Writes the response body (JSON or string)
//
// For JSON responses, Content-Type is automatically set to "application/json".
// Returns nil if the rule is not a mock action or has no mock configuration.
// Returns an error if JSON encoding or response writing fails.
//
// Example:
//   rule := &rules.Rule{
//     ID: "test-mock",
//     Action: rules.Action{
//       Type: rules.MOCK,
//       Mock: &rules.Mock{
//         Status: 200,
//         JSONBody: map[string]any{"message": "success"},
//         FixedDelayMs: 100,
//       },
//     },
//   }
//   err := runtime.ExecuteMock(w, rule)
func ExecuteMock(w http.ResponseWriter, rule *rules.Rule) error {
	if rule.Action.Type != rules.MOCK || rule.Action.Mock == nil {
		return nil
	}

	mock := rule.Action.Mock

	if mock.FixedDelayMs > 0 {
		time.Sleep(time.Duration(mock.FixedDelayMs) * time.Millisecond)
	}

	for key, value := range mock.Headers {
		w.Header().Set(key, value)
	}

	w.Header().Set("X-Mock-Rule", rule.ID)

	w.WriteHeader(mock.Status)

	if mock.JSONBody != nil {
		w.Header().Set("Content-Type", "application/json")
		return json.NewEncoder(w).Encode(mock.JSONBody)
	}

	if mock.Body != nil {
		_, err := w.Write([]byte(*mock.Body))
		return err
	}

	return nil
}