# mockgatelib

A powerful, mock-first HTTP server library for Go that provides deterministic mocking with intelligent fallback proxying. Perfect for development, testing, and integration environments where you need predictable HTTP responses with the flexibility to proxy unmocked requests to real services.

##  Table of Contents

- [Overview](#overview)
- [Installation](#installation)
- [Quick Start](#quick-start)
- [Request Format](#request-format)
- [Core Concepts](#core-concepts)
- [Rule Structure](#rule-structure)
- [Matching Criteria](#matching-criteria)
- [Body Matching](#body-matching)
- [Operators Reference](#operators-reference)
- [Actions & Responses](#actions--responses)
- [Server Configuration](#server-configuration)
- [Advanced Examples](#advanced-examples)
- [Best Practices](#best-practices)
- [Testing](#testing)
- [API Reference](#api-reference)

## Overview

mockgatelib implements a **mock-first, proxy-fallback** strategy:

1. **Mock First**: Define rules to return deterministic responses for matching requests
2. **Proxy Fallback**: Unmocked requests are automatically proxied to real services
3. **Deterministic Matching**: Sophisticated rule evaluation based on service, method, path, query parameters, headers, and JSON body content
4. **Priority-Based**: Multiple matching rules are resolved by priority for predictable behavior

### Key Features

- ✅ **Zero Configuration Proxying**: Unmocked requests automatically proxy to services
- ✅ **Rich JSON Body Matching**: Deep object inspection with 20+ comparison operators
- ✅ **Nested Field Access**: Support for dot notation and array indexing
- ✅ **Priority-Based Rules**: Deterministic conflict resolution
- ✅ **Flexible Response Types**: JSON objects, raw strings, custom headers, and delays
- ✅ **Service Mapping**: Configure custom proxy targets per service
- ✅ **Developer Friendly**: Struct-based configuration, no external dependencies

## Installation

```bash
go get github.com/karataydev/mockgatelib
```

## Quick Start

```go
package main

import (
    "log"
    "net/http"

    "github.com/karataydev/mockgatelib/rules"
    "github.com/karataydev/mockgatelib/server"
)

func main() {
    // Define a mock rule
    mockRule := rules.Rule{
        ID:       "payment-success",
        Enabled:  true,
        Priority: 1,
        Match: rules.Match{
            Service:  "PaymentService",
            Method:   rules.POST,
            Path:     "/pay",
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
                JSONBody: map[string]any{"status": "success", "id": "txn_123"},
            },
        },
    }

    // Configure server
    srv := server.New(server.Options{
        Rules:        []rules.Rule{mockRule},
        ServiceRules: []server.ServiceRule{
            {Service: "PaymentService", Target: "https://api.payments.com"},
        },
        UseHTTPS: false,
    })

    log.Println("mockgatelib server listening on :8080")
    http.ListenAndServe(":8080", srv.Handler())
}
```

## Request Format

All requests follow this URL pattern:

```
http://localhost:8080/{service}/{rest-of-path}?query=params
```

- **`{service}`**: The target service name (first path segment)
- **`{rest-of-path}`**: The actual API path that gets forwarded to the service

### Examples

```bash
# Request to PaymentService's /api/v1/payments endpoint
curl http://localhost:8080/PaymentService/api/v1/payments

# Request to UserService's /users/123 endpoint
curl http://localhost:8080/UserService/users/123

# Request with query parameters
curl http://localhost:8080/SearchService/search?q=golang&limit=10
```

## Core Concepts

### Rule Evaluation Flow

1. **Service Matching**: Extract service name from URL path
2. **Rule Filtering**: Find all enabled rules for the service
3. **Criteria Matching**: Apply method, path, query, header, and body filters
4. **Priority Resolution**: Select the lowest priority number among matches
5. **Action Execution**: Execute the matched rule's action
6. **Proxy Fallback**: If no rules match, proxy to the configured service

### Rule Priority

- **Lower numbers = Higher priority** (Priority 1 beats Priority 2)
- **Deterministic Conflict Resolution**: When multiple rules match, priority determines the winner
- **Essential for Layered Rules**: Allows general rules with specific overrides

## Rule Structure

```go
type Rule struct {
    ID       string `json:"id"`       // Unique identifier
    Enabled  bool   `json:"enabled"`  // Whether rule is active
    Priority int    `json:"priority"` // Lower number = higher priority
    Match    Match  `json:"match"`    // Matching criteria
    Action   Action `json:"action"`   // What to do when matched
}
```

## Matching Criteria

### Service Matching
- **Required**: Must match the first path segment
- **Case Sensitive**: Exact string matching

### Method Matching
```go
// Supported HTTP methods
rules.GET, rules.POST, rules.PUT, rules.PATCH, rules.DELETE, rules.ANY

// Example: Match any HTTP method
Match: rules.Match{
    Method: rules.ANY,
    // ... other criteria
}
```

### Path Matching
```go
// Currently supports exact matching
Match: rules.Match{
    Path:     "/api/v1/users",
    PathType: rules.Exact,  // Only supported type currently
}
```

### Query Parameter Matching
```go
// All specified parameters must be present with exact values
Match: rules.Match{
    Query: map[string]string{
        "status": "active",
        "limit":  "10",
    },
}
```

### Header Matching
```go
// All specified headers must be present with exact values
Match: rules.Match{
    Headers: map[string]string{
        "Content-Type":  "application/json",
        "Authorization": "Bearer token123",
    },
}
```

## Body Matching

Body matching operates on JSON content with two approaches:

### Field Matching (Exact Values)
```go
Body: &rules.BodyJSONMatch{
    Fields: map[string]any{
        "user_id": 123,
        "status":  "active",
        "metadata.department": "engineering",  // Nested field
    },
}
```

### Condition Matching (Operators)
```go
Body: &rules.BodyJSONMatch{
    Conditions: []rules.Condition{
        {Field: "amount", Operator: ">", Value: 100},
        {Field: "user.email", Operator: "contains", Value: "@company.com"},
        {Field: "tags", Operator: "size", Value: 3},
    },
}
```

### Nested Field Access

#### Dot Notation for Objects
```go
// JSON: {"user": {"profile": {"age": 25}}}
{Field: "user.profile.age", Operator: ">=", Value: 18}
```

#### Array Indexing
```go
// JSON: {"items": ["apple", "banana", "orange"]}
{Field: "items[0]", Operator: "=", Value: "apple"}
{Field: "items[1]", Operator: "=", Value: "banana"}
```

#### Complex Nested Paths
```go
// JSON: {"order": {"items": [{"product": {"name": "Laptop", "price": 999}}]}}
{Field: "order.items[0].product.name", Operator: "=", Value: "Laptop"}
{Field: "order.items[0].product.price", Operator: ">", Value: 500}
```

## Operators Reference

### Equality & Comparison
| Operator | Aliases | Description | Example |
|----------|---------|-------------|---------|
| `=` | `==`, `eq` | Equal to | `{Field: "status", Operator: "=", Value: "active"}` |
| `!=` | `ne` | Not equal to | `{Field: "status", Operator: "!=", Value: "deleted"}` |
| `>` | `gt` | Greater than | `{Field: "price", Operator: ">", Value: 100}` |
| `<` | `lt` | Less than | `{Field: "age", Operator: "<", Value: 65}` |
| `>=` | `gte` | Greater than or equal | `{Field: "score", Operator: ">=", Value: 80}` |
| `<=` | `lte` | Less than or equal | `{Field: "quantity", Operator: "<=", Value: 10}` |

### String Operations
| Operator | Description | Example |
|----------|-------------|---------|
| `contains` | String or array contains value | `{Field: "email", Operator: "contains", Value: "@"}` |
| `not_contains` | String or array does not contain | `{Field: "username", Operator: "not_contains", Value: "admin"}` |
| `starts_with` | String starts with prefix | `{Field: "code", Operator: "starts_with", Value: "US_"}` |
| `ends_with` | String ends with suffix | `{Field: "file", Operator: "ends_with", Value: ".pdf"}` |
| `regex` | Regular expression match | `{Field: "email", Operator: "regex", Value: "\\w+@\\w+\\.\\w+"}` |
| `matches` | Alias for `regex` | `{Field: "phone", Operator: "matches", Value: "\\d{3}-\\d{3}-\\d{4}"}` |

### Array & Collection Operations
| Operator | Description | Example |
|----------|-------------|---------|
| `in` | Value exists in array | `{Field: "role", Operator: "in", Value: []any{"admin", "user"}}` |
| `not_in` | Value not in array | `{Field: "status", Operator: "not_in", Value: []any{"deleted", "banned"}}` |
| `size` | Collection has specific size | `{Field: "items", Operator: "size", Value: 5}` |
| `length` | Alias for `size` | `{Field: "tags", Operator: "length", Value: 3}` |

### Existence & Type Checks
| Operator | Description | Example |
|----------|-------------|---------|
| `empty` | Value is empty (string/array/map) | `{Field: "description", Operator: "empty", Value: nil}` |
| `not_empty` | Value is not empty | `{Field: "metadata", Operator: "not_empty", Value: nil}` |
| `null` | Value is null/nil | `{Field: "deleted_at", Operator: "null", Value: nil}` |
| `not_null` | Value is not null | `{Field: "created_at", Operator: "not_null", Value: nil}` |
| `type` | Value is of specific type | `{Field: "config", Operator: "type", Value: "object"}` |

### Type Values for `type` Operator
- `"string"` - String values
- `"number"`, `"int"`, `"integer"` - Numeric values
- `"float"` - Floating point numbers
- `"bool"`, `"boolean"` - Boolean values
- `"array"`, `"slice"` - Array/slice values
- `"object"`, `"map"` - Object/map values
- `"null"` - Null values

## Actions & Responses

### Mock Action

The `MOCK` action returns a predefined response:

```go
Action: rules.Action{
    Type: rules.MOCK,
    Mock: &rules.Mock{
        Status:       201,                                    // HTTP status code
        Headers:      map[string]string{                      // Response headers
            "Content-Type": "application/json",
            "X-Request-ID": "req_123",
        },
        JSONBody:     map[string]any{                         // JSON response body
            "id":      "user_456",
            "message": "User created successfully",
        },
        FixedDelayMs: 500,                                    // Optional delay in milliseconds
    },
}
```

### Response Types

#### JSON Response
```go
Mock: &rules.Mock{
    Status:   200,
    JSONBody: map[string]any{
        "users": []map[string]any{
            {"id": 1, "name": "Alice"},
            {"id": 2, "name": "Bob"},
        },
        "total": 2,
    },
}
```

#### Raw String Response
```go
Mock: &rules.Mock{
    Status: 200,
    Headers: map[string]string{"Content-Type": "text/plain"},
    Body:   &"Hello, World!",  // Note: pointer to string
}
```

#### Response with Delay
```go
Mock: &rules.Mock{
    Status:       200,
    JSONBody:     map[string]any{"status": "processing"},
    FixedDelayMs: 2000,  // 2 second delay
}
```

### Automatic Headers

- **`X-Mock-Rule`**: Automatically added with the rule ID for debugging
- **`Content-Type`**: Automatically set to `application/json` for JSONBody responses

## Server Configuration

### Basic Configuration
```go
srv := server.New(server.Options{
    Rules:        []rules.Rule{rule1, rule2},
    ServiceRules: []server.ServiceRule{},
    UseHTTPS:     false,
})
```

### Service Rules (Proxy Configuration)
```go
srv := server.New(server.Options{
    Rules: []rules.Rule{},
    ServiceRules: []server.ServiceRule{
        {Service: "PaymentService", Target: "https://api.payments.com"},
        {Service: "UserService", Target: "http://localhost:3001"},
        {Service: "SearchService", Target: "https://search.internal.com"},
    },
    UseHTTPS: false,
})
```

### Configuration from Files

The library supports loading rules from JSON or YAML files using the struct tags:

#### JSON Configuration
```json
{
  "rules": [
    {
      "id": "payment-validation",
      "enabled": true,
      "priority": 1,
      "match": {
        "service": "PaymentService",
        "method": "POST",
        "path": "/pay",
        "pathType": "exact",
        "body": {
          "conditions": [
            {
              "field": "amount",
              "op": ">",
              "value": 0
            }
          ]
        }
      },
      "action": {
        "type": "MOCK",
        "mock": {
          "status": 200,
          "headers": {"Content-Type": "application/json"},
          "jsonBody": {"status": "success"}
        }
      }
    }
  ]
}
```

#### YAML Configuration
```yaml
rules:
  - id: payment-validation
    enabled: true
    priority: 1
    match:
      service: PaymentService
      method: POST
      path: /pay
      pathType: exact
      body:
        conditions:
          - field: amount
            op: ">"
            value: 0
    action:
      type: MOCK
      mock:
        status: 200
        headers:
          Content-Type: application/json
        jsonBody:
          status: success
```

#### Loading Configuration
```go
import (
    "encoding/json"
    "gopkg.in/yaml.v3"
    "io/ioutil"
)

// Load from JSON
func loadRulesFromJSON(filename string) ([]rules.Rule, error) {
    data, err := ioutil.ReadFile(filename)
    if err != nil {
        return nil, err
    }

    var config struct {
        Rules []rules.Rule `json:"rules"`
    }

    err = json.Unmarshal(data, &config)
    return config.Rules, err
}

// Load from YAML
func loadRulesFromYAML(filename string) ([]rules.Rule, error) {
    data, err := ioutil.ReadFile(filename)
    if err != nil {
        return nil, err
    }

    var config struct {
        Rules []rules.Rule `yaml:"rules"`
    }

    err = yaml.Unmarshal(data, &config)
    return config.Rules, err
}

// Usage
func main() {
    rules, err := loadRulesFromYAML("rules.yaml")
    if err != nil {
        log.Fatal(err)
    }

    srv := server.New(server.Options{
        Rules: rules,
        UseHTTPS: false,
    })

    http.ListenAndServe(":8080", srv.Handler())
}
```

### Fallback Proxy Behavior

When no ServiceRule is configured for a service:
- **HTTP**: Proxies to `http://{service}/`
- **HTTPS**: Proxies to `https://{service}/` (if UseHTTPS is true)

## Advanced Examples

### Multi-Condition Validation
```go
userRegistration := rules.Rule{
    ID:       "user-registration-validation",
    Enabled:  true,
    Priority: 1,
    Match: rules.Match{
        Service:  "UserService",
        Method:   rules.POST,
        Path:     "/register",
        PathType: rules.Exact,
        Headers: map[string]string{
            "Content-Type": "application/json",
        },
        Body: &rules.BodyJSONMatch{
            Conditions: []rules.Condition{
                {Field: "email", Operator: "regex", Value: `\w+@\w+\.\w+`},
                {Field: "age", Operator: ">=", Value: 18},
                {Field: "role", Operator: "in", Value: []any{"user", "admin"}},
                {Field: "preferences", Operator: "not_empty", Value: nil},
                {Field: "terms_accepted", Operator: "=", Value: true},
            },
        },
    },
    Action: rules.Action{
        Type: rules.MOCK,
        Mock: &rules.Mock{
            Status:   201,
            JSONBody: map[string]any{
                "id":      "user_789",
                "status":  "created",
                "message": "User registered successfully",
            },
        },
    },
}
```

### Error Simulation with Priority
```go
// High priority rule for error simulation
errorRule := rules.Rule{
    ID:       "payment-insufficient-funds",
    Enabled:  true,
    Priority: 1,  // Higher priority
    Match: rules.Match{
        Service:  "PaymentService",
        Method:   rules.POST,
        Path:     "/charge",
        PathType: rules.Exact,
        Body: &rules.BodyJSONMatch{
            Conditions: []rules.Condition{
                {Field: "amount", Operator: ">", Value: 1000},
            },
        },
    },
    Action: rules.Action{
        Type: rules.MOCK,
        Mock: &rules.Mock{
            Status:   402,
            JSONBody: map[string]any{
                "error": "insufficient_funds",
                "message": "Account balance too low",
            },
        },
    },
}

// Lower priority rule for successful payments
successRule := rules.Rule{
    ID:       "payment-success",
    Enabled:  true,
    Priority: 2,  // Lower priority
    Match: rules.Match{
        Service:  "PaymentService",
        Method:   rules.POST,
        Path:     "/charge",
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
            JSONBody: map[string]any{
                "transaction_id": "txn_456",
                "status": "completed",
            },
        },
    },
}
```

### Complex Nested Data Matching
```go
orderProcessing := rules.Rule{
    ID:       "order-processing",
    Enabled:  true,
    Priority: 1,
    Match: rules.Match{
        Service:  "OrderService",
        Method:   rules.POST,
        Path:     "/orders",
        PathType: rules.Exact,
        Body: &rules.BodyJSONMatch{
            Conditions: []rules.Condition{
                // Validate customer email
                {Field: "customer.email", Operator: "contains", Value: "@"},

                // Check first item price
                {Field: "items[0].price", Operator: ">", Value: 10},

                // Ensure shipping address exists
                {Field: "shipping.address", Operator: "not_empty", Value: nil},

                // Validate payment method
                {Field: "payment.method", Operator: "in", Value: []any{"card", "paypal"}},

                // Check total items count
                {Field: "items", Operator: "size", Value: 2},
            },
        },
    },
    Action: rules.Action{
        Type: rules.MOCK,
        Mock: &rules.Mock{
            Status:       201,
            FixedDelayMs: 1000,  // Simulate processing time
            JSONBody: map[string]any{
                "order_id": "ord_789",
                "status":   "processing",
                "estimated_delivery": "2024-01-15",
            },
        },
    },
}
```

### Development vs Production Rules
```go
// Development-specific override (highest priority)
devRule := rules.Rule{
    ID:       "dev-fast-response",
    Enabled:  true,
    Priority: 1,
    Match: rules.Match{
        Service: "SlowService",
        Method:  rules.GET,
        Path:    "/process",
        Headers: map[string]string{
            "X-Environment": "development",
        },
    },
    Action: rules.Action{
        Type: rules.MOCK,
        Mock: &rules.Mock{
            Status:   200,
            JSONBody: map[string]any{"result": "fast_dev_response"},
        },
    },
}

// Standard mock for testing (medium priority)
testRule := rules.Rule{
    ID:       "test-standard-response",
    Enabled:  true,
    Priority: 2,
    Match: rules.Match{
        Service: "SlowService",
        Method:  rules.GET,
        Path:    "/process",
    },
    Action: rules.Action{
        Type: rules.MOCK,
        Mock: &rules.Mock{
            Status:       200,
            FixedDelayMs: 500,
            JSONBody:     map[string]any{"result": "test_response"},
        },
    },
}

// Everything else gets proxied (lowest priority fallback)
```

## Best Practices

### Rule Organization
1. **Use Descriptive IDs**: Make rule IDs self-documenting
2. **Priority Spacing**: Use increments of 10 (10, 20, 30) to allow insertions
3. **Group Related Rules**: Keep rules for the same service together
4. **Environment Separation**: Use different rule sets for dev/test/staging

### Performance Optimization
1. **Order by Frequency**: Put most commonly matched rules first
2. **Specific Before General**: Higher priority for more specific conditions
3. **Early Exit Conditions**: Put simple conditions before complex ones
4. **Disable Unused Rules**: Set `Enabled: false` instead of removing

### Testing Strategy
1. **Test Rule Priority**: Ensure higher priority rules actually override lower ones
2. **Test Edge Cases**: Verify behavior with missing fields, null values
3. **Test Proxy Fallback**: Ensure unmocked requests work correctly
4. **Validate Responses**: Check both status codes and response bodies

### Rule Debugging
1. **Use X-Mock-Rule Header**: Check which rule matched in responses
2. **Test in Isolation**: Temporarily disable other rules to test specific ones
3. **Validate JSON Structure**: Ensure your test data matches expected structure
4. **Log Requests**: Add logging to see what data is being matched against

## Testing

### Running Tests
```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run specific package tests
go test ./rules
go test ./server
go test ./runtime
```

### Writing Tests for Your Rules
```go
func TestPaymentRules(t *testing.T) {
    rules := []rules.Rule{yourPaymentRule}

    // Test successful payment
    req := httptest.NewRequest("POST", "/PaymentService/pay",
        strings.NewReader(`{"amount": 100}`))
    req.Header.Set("Content-Type", "application/json")

    matchedRule, err := rules.FindBestMatch(req, rules)
    if err != nil {
        t.Fatalf("Error finding match: %v", err)
    }

    if matchedRule == nil {
        t.Fatal("Expected rule to match")
    }

    if matchedRule.ID != "payment-success" {
        t.Errorf("Expected rule 'payment-success', got %s", matchedRule.ID)
    }
}
```

## API Reference

### Core Types

#### Rule
```go
type Rule struct {
    ID       string  // Unique identifier for the rule
    Enabled  bool    // Whether the rule is active
    Priority int     // Lower number = higher priority
    Match    Match   // Criteria for matching requests
    Action   Action  // What to do when matched
}
```

#### Match
```go
type Match struct {
    Service  string            // Target service name (required)
    Method   Method            // HTTP method (GET, POST, etc.)
    Path     string            // Request path
    PathType PathType          // Path matching type (currently only "exact")
    Query    map[string]string // Query parameters (all must match)
    Headers  map[string]string // HTTP headers (all must match)
    Body     *BodyJSONMatch    // JSON body matching criteria
}
```

#### BodyJSONMatch
```go
type BodyJSONMatch struct {
    Fields     map[string]any // Exact field value matches
    Conditions []Condition    // Advanced condition matching
}
```

#### Condition
```go
type Condition struct {
    Field    string      // JSON field path (supports dot notation and array indexing)
    Operator string      // Comparison operator
    Value    interface{} // Expected value
}
```

#### Mock
```go
type Mock struct {
    Status       int               // HTTP status code
    Headers      map[string]string // Response headers
    Body         *string           // Raw string response body
    JSONBody     any               // JSON response body
    FixedDelayMs int               // Response delay in milliseconds
}
```

### Server Functions

#### server.New
```go
func New(options Options) *Server
```
Creates a new server instance with the provided configuration.

#### (*Server).Handler
```go
func (s *Server) Handler() http.Handler
```
Returns an HTTP handler that can be used with the standard library or any HTTP router.

### Rule Functions

#### rules.FindBestMatch
```go
func FindBestMatch(req *http.Request, rules []Rule) (*Rule, error)
```
Finds the best matching rule for a given HTTP request.

---

## License

MIT License

---

**Happy Mocking!** 🎭

For more examples and advanced usage, check the `/examples` directory in the repository.
