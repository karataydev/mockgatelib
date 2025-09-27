// Package mockgatelib provides a mock-first, proxy-fallback HTTP server library for Go.
//
// The library enables developers to create deterministic mock responses for HTTP requests
// while automatically proxying unmocked requests to real services. This is particularly
// useful for development, testing, and integration environments.
//
// # Core Components
//
// The library consists of three main packages:
//
//   - rules: Defines rule structures and matching logic for HTTP requests
//   - server: Provides the HTTP server implementation with mock-first behavior
//   - runtime: Handles mock execution and request proxying
//
// # Basic Usage
//
// Create a server with mock rules:
//
//	import (
//	    "github.com/karataydev/mockgatelib/rules"
//	    "github.com/karataydev/mockgatelib/server"
//	)
//
//	rule := rules.Rule{
//	    ID: "payment-mock",
//	    Enabled: true,
//	    Priority: 1,
//	    Match: rules.Match{
//	        Service: "PaymentService",
//	        Method: rules.POST,
//	        Path: "/pay",
//	        PathType: rules.Exact,
//	    },
//	    Action: rules.Action{
//	        Type: rules.MOCK,
//	        Mock: &rules.Mock{
//	            Status: 200,
//	            JSONBody: map[string]any{"status": "success"},
//	        },
//	    },
//	}
//
//	srv := server.New(server.Options{
//	    Rules: []rules.Rule{rule},
//	    UseHTTPS: false,
//	})
//
//	http.ListenAndServe(":8080", srv.Handler())
//
// # Request Flow
//
// The server processes requests with this flow:
//
//  1. Extract service name from URL path (first segment)
//  2. Find matching rules using priority-based evaluation
//  3. If a rule matches, return the mock response
//  4. If no rules match, proxy to the configured service
//
// # Advanced Features
//
//   - JSON body matching with 20+ operators (comparison, regex, collections)
//   - Nested field access using dot notation and array indexing
//   - Priority-based rule resolution for complex scenarios
//   - Service mapping for custom proxy targets
//   - Response delays for latency simulation
//   - JSON/YAML configuration support
//
// For complete documentation and examples, see the project README.
package mockgatelib