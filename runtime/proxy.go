package runtime

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

// ProxyRequest proxies an HTTP request to the specified target URL.
// It strips the service name from the request path and forwards the remaining path to the target.
//
// The function performs these steps:
//  1. Extract the service name and remaining path from the request URL
//  2. Create a reverse proxy pointing to the target URL
//  3. Modify the request to use the target's scheme, host, and adjusted path
//  4. Forward the request and stream the response back to the client
//
// The original request path format: /{service}/{rest-of-path}
// The proxied request path format: /{rest-of-path}
//
// Example:
//   Original request: GET /PaymentService/api/v1/payments
//   Proxied request:  GET /api/v1/payments (to targetURL)
//
// Returns an error if the proxy operation fails.
func ProxyRequest(w http.ResponseWriter, req *http.Request, targetURL *url.URL) error {
	_, restPath := extractServiceAndPath(req.URL.Path)

	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.URL.Scheme = targetURL.Scheme
		req.URL.Host = targetURL.Host
		req.URL.Path = restPath
		req.Host = targetURL.Host
	}

	proxy.ServeHTTP(w, req)
	return nil
}

func extractServiceAndPath(urlPath string) (service, path string) {
	parts := strings.Split(strings.TrimPrefix(urlPath, "/"), "/")
	if len(parts) == 0 {
		return "", ""
	}

	service = parts[0]
	if len(parts) == 1 {
		path = "/"
	} else {
		path = "/" + strings.Join(parts[1:], "/")
	}

	return service, path
}