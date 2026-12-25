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
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const maxHealthResponseSize = 1 << 20 // 1 MiB

var (
	ErrDown         = errors.New("PXF is down - the application is not running")
	ErrInaccessible = errors.New("PXF is inaccessible")
)

// Status waits for the local PXF server to respond, then checks Actuator once.
func Status(ctx context.Context, port, attempts int, onRetry func(int)) error {
	url := fmt.Sprintf("http://localhost:%d", port)
	client := &http.Client{
		Timeout:       5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	for attempt := 1; attempt <= attempts; attempt++ {
		err := probe(ctx, client, url)
		if err == nil {
			return checkHealth(ctx, client, url)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if attempt == attempts {
			return fmt.Errorf("%w: %w", ErrDown, err)
		}
		if onRetry != nil {
			onRetry(attempt)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return ErrDown
}

func probe(ctx context.Context, client *http.Client, url string) error {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	// The root path can return 404 even when Spring Boot is running.
	if resp.Header.Get("Server") != "PXF Server" {
		return errors.New("expected the PXF Server header")
	}
	return nil
}

func checkHealth(ctx context.Context, client *http.Client, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url+"/actuator/health", nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("%w: %w", ErrInaccessible, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%w: health endpoint returned HTTP %d", ErrInaccessible, resp.StatusCode)
	}

	var health struct {
		Status string `json:"status"`
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxHealthResponseSize+1))
	if err != nil {
		return fmt.Errorf("%w: reading health response: %w", ErrInaccessible, err)
	}
	if len(body) > maxHealthResponseSize {
		return fmt.Errorf("%w: health response exceeds %d bytes", ErrInaccessible, maxHealthResponseSize)
	}
	if json.Unmarshal(body, &health) != nil {
		return fmt.Errorf("%w: invalid health response JSON", ErrInaccessible)
	}
	switch health.Status {
	case "UP":
		return nil
	case "":
		return fmt.Errorf("%w: health response is missing status", ErrInaccessible)
	case "DOWN", "UNKNOWN", "OUT_OF_SERVICE":
		return fmt.Errorf("%w: health status is %s", ErrInaccessible, health.Status)
	default:
		return fmt.Errorf("%w: unrecognized health status", ErrInaccessible)
	}
}
