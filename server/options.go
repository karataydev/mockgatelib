// Package server provides HTTP server functionality for the mockgatelib library.
// It implements a mock-first, proxy-fallback HTTP server that can return mock responses
// based on rules or proxy requests to real services.
package server

import "github.com/karataydev/mockgatelib/rules"

// ServiceRule maps a service name to a target URL for proxy fallback.
// When no mock rules match a request for the specified service,
// the request will be proxied to the target URL.
//
// Example:
//   ServiceRule{Service: "UserService", Target: "https://api.users.com"}
//   ServiceRule{Service: "PaymentService", Target: "http://localhost:3001"}
type ServiceRule struct {
	// Service is the service name (first path segment of incoming requests)
	Service string

	// Target is the base URL to proxy requests to for this service.
	// Should include the scheme (http:// or https://)
	Target string
}

// Options configures the behavior of the mockgatelib server.
//
// Example:
//   opts := server.Options{
//     Rules: []rules.Rule{paymentRule, userRule},
//     ServiceRules: []ServiceRule{
//       {Service: "PaymentService", Target: "https://payments.api.com"},
//     },
//     UseHTTPS: false,
//   }
type Options struct {
	// Rules is the list of mock rules to evaluate for incoming requests.
	// Rules are processed in priority order (lower number = higher priority).
	Rules []rules.Rule

	// ServiceRules maps service names to proxy targets.
	// Used when no mock rules match a request.
	ServiceRules []ServiceRule

	// UseHTTPS determines the default scheme for proxy fallback.
	// When true, services without explicit ServiceRules are proxied to https://{service}/
	// When false, services are proxied to http://{service}/
	UseHTTPS bool
}