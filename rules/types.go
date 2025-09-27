// Package rules provides types and functionality for defining and matching HTTP request rules
// in the mockgatelib library. Rules are used to determine when to return mock responses
// versus proxying requests to real services.
package rules

// Method represents HTTP methods that can be matched in rules.
type Method string

const (
	// ANY matches any HTTP method
	ANY Method = "ANY"
	// GET matches HTTP GET requests
	GET Method = "GET"
	// POST matches HTTP POST requests
	POST Method = "POST"
	// PUT matches HTTP PUT requests
	PUT Method = "PUT"
	// PATCH matches HTTP PATCH requests
	PATCH Method = "PATCH"
	// DELETE matches HTTP DELETE requests
	DELETE Method = "DELETE"
)

// PathType represents the type of path matching to perform.
type PathType string

const (
	// Exact requires the request path to exactly match the rule path
	Exact PathType = "exact"
)

// Condition represents a single condition for matching JSON body fields.
// It supports complex operators like comparison, regex, and collection operations.
//
// Example:
//   Condition{Field: "user.age", Operator: ">=", Value: 18}
//   Condition{Field: "email", Operator: "regex", Value: `\w+@\w+\.\w+`}
type Condition struct {
	// Field is the JSON field path using dot notation and array indexing.
	// Examples: "name", "user.profile.age", "items[0].price"
	Field string `json:"field" yaml:"field"`

	// Operator is the comparison operator to use.
	// Supported operators: =, !=, >, <, >=, <=, contains, regex, in, size, empty, etc.
	Operator string `json:"op" yaml:"op"`

	// Value is the expected value to compare against
	Value interface{} `json:"value" yaml:"value"`
}

// BodyJSONMatch defines criteria for matching JSON request bodies.
// It supports both exact field matching and complex condition-based matching.
type BodyJSONMatch struct {
	// Fields maps field paths to exact values that must match.
	// Uses dot notation for nested fields: "user.email" -> "test@example.com"
	Fields map[string]any `json:"fields,omitempty" yaml:"fields,omitempty"`

	// Conditions is a list of advanced matching conditions.
	// All conditions must evaluate to true for the body to match.
	Conditions []Condition `json:"conditions,omitempty" yaml:"conditions,omitempty"`
}

// Match defines all the criteria that an HTTP request must satisfy for a rule to apply.
// All specified criteria must match for the rule to be considered.
type Match struct {
	// Service is the target service name (required).
	// This is extracted from the first path segment of the request URL.
	Service string `json:"service" yaml:"service"`

	// Method is the HTTP method to match (GET, POST, etc.)
	Method Method `json:"method" yaml:"method"`

	// Path is the request path to match
	Path string `json:"path" yaml:"path"`

	// PathType specifies how to match the path (currently only "exact" is supported)
	PathType PathType `json:"pathType" yaml:"pathType"`

	// Query contains query parameters that must be present with exact values.
	// Only the specified parameters are checked; extra parameters are ignored.
	Query map[string]string `json:"query,omitempty" yaml:"query,omitempty"`

	// Headers contains HTTP headers that must be present with exact values.
	// Only the specified headers are checked; extra headers are ignored.
	Headers map[string]string `json:"headers,omitempty" yaml:"headers,omitempty"`

	// Body defines JSON body matching criteria.
	// If nil, no body matching is performed.
	Body *BodyJSONMatch `json:"body,omitempty" yaml:"body,omitempty"`
}

// Mock defines the response to return when a rule matches.
// It supports JSON responses, raw string responses, custom headers, and delays.
type Mock struct {
	// Status is the HTTP status code to return
	Status int `json:"status" yaml:"status"`

	// Headers are custom HTTP headers to include in the response.
	// Note: "X-Mock-Rule" header is automatically added with the rule ID.
	Headers map[string]string `json:"headers,omitempty" yaml:"headers,omitempty"`

	// Body is a raw string response body.
	// Use either Body or JSONBody, not both.
	Body *string `json:"body,omitempty" yaml:"body,omitempty"`

	// JSONBody is a JSON response body that will be automatically serialized.
	// Content-Type is automatically set to "application/json".
	// Use either Body or JSONBody, not both.
	JSONBody any `json:"jsonBody,omitempty" yaml:"jsonBody,omitempty"`

	// FixedDelayMs adds an artificial delay before responding (in milliseconds).
	// Useful for simulating slow services or network latency.
	FixedDelayMs int `json:"fixedDelayMs,omitempty" yaml:"fixedDelayMs,omitempty"`
}

// ActionType represents the type of action to perform when a rule matches.
type ActionType string

const (
	// MOCK returns a predefined mock response
	MOCK ActionType = "MOCK"
)

// Action defines what to do when a rule matches a request.
// Currently only mock responses are supported.
type Action struct {
	// Type specifies the action type (currently only "MOCK" is supported)
	Type ActionType `json:"type" yaml:"type"`

	// Mock contains the mock response configuration.
	// Required when Type is MOCK.
	Mock *Mock `json:"mock,omitempty" yaml:"mock,omitempty"`
}

// Rule represents a complete matching rule with its criteria and action.
// Rules are evaluated in priority order (lower number = higher priority).
//
// Example:
//   Rule{
//     ID: "payment-validation",
//     Enabled: true,
//     Priority: 1,
//     Match: Match{
//       Service: "PaymentService",
//       Method: POST,
//       Path: "/pay",
//       Body: &BodyJSONMatch{
//         Conditions: []Condition{
//           {Field: "amount", Operator: ">", Value: 0},
//         },
//       },
//     },
//     Action: Action{
//       Type: MOCK,
//       Mock: &Mock{
//         Status: 200,
//         JSONBody: map[string]any{"status": "success"},
//       },
//     },
//   }
type Rule struct {
	// ID is a unique identifier for the rule (used in X-Mock-Rule header)
	ID string `json:"id" yaml:"id"`

	// Enabled determines if the rule is active.
	// Disabled rules are ignored during matching.
	Enabled bool `json:"enabled" yaml:"enabled"`

	// Priority determines rule evaluation order.
	// Lower numbers have higher priority (1 beats 2).
	// When multiple rules match, the lowest priority number wins.
	Priority int `json:"priority" yaml:"priority"`

	// Match defines the criteria for when this rule should apply
	Match Match `json:"match" yaml:"match"`

	// Action defines what to do when the rule matches
	Action Action `json:"action" yaml:"action"`
}