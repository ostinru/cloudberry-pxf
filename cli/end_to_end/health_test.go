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

package end_to_end_test

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPxfStatus(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("pxf refuses to run as root")
	}
	// The status command checks for a Java executable but never launches it.
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "bin", "java"), []byte("#!/bin/sh\nexit 1\n"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		code    int
		body    string
		healthy bool
	}{
		{"status first", 200, `{"status":"UP","groups":["liveness","readiness"]}`, true},
		{"groups first", 200, `{"groups":["liveness","readiness"],"status":"UP"}`, true},
		{"whitespace", 200, `{ "status" : "UP" }`, true},
		{"unknown", 200, `{"status":"UNKNOWN"}`, false},
		{"nested up", 200, `{"status":"DOWN","components":{"disk":{"status":"UP"}}}`, false},
		{"failed request", 503, `{"status":"UP"}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Server", "PXF Server")
				if r.Method == http.MethodHead && r.URL.Path == "/" {
					return
				}
				if r.URL.Path != "/actuator/health" {
					http.NotFound(w, r)
					return
				}
				w.WriteHeader(tc.code)
				io.WriteString(w, tc.body)
			}))
			defer srv.Close()

			_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", "../../server/pxf-service/src/scripts/pxf", "status")
			cmd.Env = append(os.Environ(), "JAVA_HOME="+base, "PXF_BASE="+base, "PXF_PORT="+port)
			out, err := cmd.CombinedOutput()
			if (err == nil) != tc.healthy || (!tc.healthy && !strings.Contains(string(out), "PXF is inaccessible")) {
				t.Fatalf("pxf status: %v\n%s", err, out)
			}
		})
	}
}
