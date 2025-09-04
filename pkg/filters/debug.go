/*
Copyright 2024 the kube-rbac-proxy maintainers. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package filters

import (
	"fmt"
	"net/http"
	"sort"
	"strings"

	"k8s.io/klog/v2"
)

// LogRequestDebug logs comprehensive request information including all headers
func LogRequestDebug(req *http.Request, context string) {
	if !klog.V(1).Enabled() {
		return
	}

	// Extract basic request info
	method := req.Method
	path := req.URL.Path
	query := req.URL.RawQuery
	remoteAddr := req.RemoteAddr
	userAgent := req.UserAgent()

	// Build complete headers map (no sanitization for debug)
	headers := make(map[string]string)
	for name, values := range req.Header {
		headers[name] = strings.Join(values, ",")
	}

	// Create sorted header string for consistent output
	var headerPairs []string
	for name, value := range headers {
		headerPairs = append(headerPairs, fmt.Sprintf("%s=%q", name, value))
	}
	sort.Strings(headerPairs)
	headersStr := "{" + strings.Join(headerPairs, " ") + "}"

	// Build query string info
	queryStr := ""
	if query != "" {
		queryStr = "?" + query
	}

	// Log the comprehensive request information
	klog.V(1).Infof("kube-rbac-proxy debug request [%s]: method=%s path=%s%s remote=%s user-agent=%q headers=%s",
		context, method, path, queryStr, remoteAddr, userAgent, headersStr)
}

// WithDebugRequestLogging wraps a handler with debug request logging when enabled
func WithDebugRequestLogging(enabled bool, context string, handler http.HandlerFunc) http.HandlerFunc {
	if !enabled {
		return handler
	}

	return func(w http.ResponseWriter, req *http.Request) {
		LogRequestDebug(req, context)
		handler.ServeHTTP(w, req)
	}
}
