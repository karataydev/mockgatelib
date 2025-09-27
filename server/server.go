package server

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/karataydev/mockgatelib/rules"
	"github.com/karataydev/mockgatelib/runtime"
)

// Server represents a mockgatelib HTTP server instance.
// It processes incoming requests by first checking for matching mock rules,
// and falls back to proxying requests to real services when no rules match.
type Server struct {
	options Options
}

// New creates a new Server instance with the specified configuration.
// The server implements a mock-first, proxy-fallback strategy where:
//  1. Incoming requests are matched against the provided rules
//  2. If a rule matches, the mock response is returned
//  3. If no rules match, the request is proxied to the appropriate service
//
// Example:
//   srv := server.New(server.Options{
//     Rules: []rules.Rule{mockRule},
//     ServiceRules: []ServiceRule{
//       {Service: "UserService", Target: "https://api.users.com"},
//     },
//     UseHTTPS: false,
//   })
//   http.ListenAndServe(":8080", srv.Handler())
func New(options Options) *Server {
	return &Server{
		options: options,
	}
}

// Handler returns an http.Handler that can be used with the standard library HTTP server
// or any HTTP router/framework that accepts http.Handler.
//
// The handler processes requests with this flow:
//  1. Extract service name from URL path
//  2. Find matching mock rules using rules.FindBestMatch
//  3. If a rule matches, execute the mock response
//  4. If no rules match, proxy to the configured service target
//  5. Add X-Mock-Rule header for debugging when mocking
//
// Example:
//   mux := http.NewServeMux()
//   mux.Handle("/", srv.Handler())
//   http.ListenAndServe(":8080", mux)
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(s.handleRequest)
}

func (s *Server) handleRequest(w http.ResponseWriter, req *http.Request) {
	matchedRule, err := rules.FindBestMatch(req, s.options.Rules)
	if err != nil {
		log.Printf("Error matching rules: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if matchedRule != nil {
		if err := runtime.ExecuteMock(w, matchedRule); err != nil {
			log.Printf("Error executing mock: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	targetURL, err := s.resolveTarget(req.URL.Path)
	if err != nil {
		log.Printf("Error resolving target: %v", err)
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
		return
	}

	if err := runtime.ProxyRequest(w, req, targetURL); err != nil {
		log.Printf("Error proxying request: %v", err)
	}
}

func (s *Server) resolveTarget(urlPath string) (*url.URL, error) {
	service := extractService(urlPath)
	if service == "" {
		return nil, fmt.Errorf("no service found in path")
	}

	for _, rule := range s.options.ServiceRules {
		if rule.Service == service {
			return url.Parse(rule.Target)
		}
	}

	scheme := "http"
	if s.options.UseHTTPS {
		scheme = "https"
	}

	fallbackURL := fmt.Sprintf("%s://%s", scheme, service)
	return url.Parse(fallbackURL)
}

func extractService(urlPath string) string {
	parts := strings.Split(strings.TrimPrefix(urlPath, "/"), "/")
	if len(parts) == 0 {
		return ""
	}
	return parts[0]
}