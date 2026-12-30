// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package host

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func serve(t *testing.T, handler http.HandlerFunc) int {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server.Listener.Addr().(*net.TCPAddr).Port
}

func TestStatus(t *testing.T) {
	for _, tc := range []struct {
		name      string
		code      int
		body      string
		wantError string
	}{
		{"status first", 200, `{"status":"UP","groups":["liveness","readiness"]}`, ""},
		{"groups first", 200, `{"groups":["liveness","readiness"],"status":"UP"}`, ""},
		{"whitespace", 200, `{ "status" : "UP" }`, ""},
		{"components first", 200, `{"components":{"disk":{"status":"DOWN"}},"status":"UP"}`, ""},
		{"missing status", 200, `{"components":{"disk":{"status":"UP"}}}`, "missing status"},
		{"malformed", 200, `{"status":"UP"}garbage`, "invalid health response JSON"},
		{"unknown", 200, `{"status":"UNKNOWN"}`, "health status is UNKNOWN"},
		{"nested up", 200, `{"status":"DOWN","components":{"disk":{"status":"UP"}}}`, "health status is DOWN"},
		{"out of service", 200, `{"status":"OUT_OF_SERVICE"}`, "health status is OUT_OF_SERVICE"},
		{"custom status", 200, `{"status":"private details"}`, "unrecognized health status"},
		{"not found", 404, "private details", "HTTP 404"},
		{"oversized", 200, strings.Repeat("x", maxHealthResponseSize+1), "health response exceeds"},
		{"redirect", 302, `{"status":"UP"}`, "HTTP 302"},
		{"failed request", 503, `{"status":"UP"}`, "HTTP 503"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var probes, checks atomic.Int32
			port := serve(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Method + " " + r.URL.Path {
				case "HEAD /":
					probes.Add(1)
					w.Header().Set("Server", "PXF Server")
					w.WriteHeader(http.StatusNotFound)
				case "GET /actuator/health":
					checks.Add(1)
					if tc.code == http.StatusFound {
						w.Header().Set("Location", "/redirect")
					}
					w.WriteHeader(tc.code)
					io.WriteString(w, tc.body)
				default:
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
					http.NotFound(w, r)
				}
			})
			err := Status(t.Context(), port, 3, nil)
			if tc.wantError == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if !errors.Is(err, ErrInaccessible) || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("Status returned %v, want ErrInaccessible with %q", err, tc.wantError)
			}
			if err != nil && strings.Contains(err.Error(), "private details") {
				t.Errorf("error exposed the health response: %v", err)
			}
			if probes.Load() != 1 || checks.Load() != 1 {
				t.Fatalf("got %d probes and %d health checks, want one of each", probes.Load(), checks.Load())
			}
		})
	}
}

func TestStatusWaitsForPXF(t *testing.T) {
	var probes atomic.Int32
	port := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			if probes.Add(1) == 1 {
				w.Header().Set("Server", "Another Server")
				return
			}
			w.Header().Set("Server", "PXF Server")
			return
		}
		io.WriteString(w, `{"status":"UP"}`)
	})
	var retries []int
	err := Status(t.Context(), port, 2, func(attempt int) {
		retries = append(retries, attempt)
	})
	if err != nil || !slices.Equal(retries, []int{1}) {
		t.Fatalf("Status returned %v, retries %v, want success after one retry", err, retries)
	}
}

func TestStatusDown(t *testing.T) {
	port := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodHead {
			t.Errorf("unexpected health check on a non-PXF server")
		}
	})
	err := Status(t.Context(), port, 1, func(int) { t.Error("unexpected retry") })
	if !errors.Is(err, ErrDown) || !strings.Contains(err.Error(), "PXF Server header") {
		t.Fatalf("Status returned %v, want ErrDown", err)
	}
}

func TestStatusCancelRetry(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	port := serve(t, func(w http.ResponseWriter, r *http.Request) {})
	err := Status(ctx, port, 300, func(int) { cancel() })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Status returned %v, want context.Canceled", err)
	}
}
