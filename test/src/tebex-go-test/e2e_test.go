// Package tebex_go_test tests the Tebex Plugin API spec and its gen Go SDK.
//
// The static tests (spec, traceability and contract tests) need no network and
// run under `go test -short`. The live tests in this file call a real Plugin API
// with the game server secret in e2e_config.json (git-ignored) and skip when that
// file is missing. Envs (all optional):
//
//	E2E_CONFIG     path to the JSON config (default e2e_config.json)
//	E2E_BASE_URL   override the API base URL (default from the config, then the SDK)
//	E2E_RECURSIVE  "false" to disable nested-object key diffing (default true)
package tebex_go_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	TebexPlugin "github.com/tebexio/TebexPlugin"

	"tebex-plugin-test/funcs"
)

func recursive() bool { return envOr("E2E_RECURSIVE", "true") != "false" }

// snippet truncates a response body so failure messages stay readable.
func snippet(b []byte) string {
	const max = 500
	s := strings.TrimSpace(string(b))
	if len(s) > max {
		return s[:max] + "…"
	}
	return s
}

// liveConfig loads e2e_config.json, skipping the test when it is absent.
func liveConfig(t *testing.T) *Config {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping live API test in -short mode")
	}
	path := envOr("E2E_CONFIG", "e2e_config.json")
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		t.Skipf("no %s: copy e2e_config.example.json and fill in a game server secret to run the live tests", path)
	}
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.Secret == "" {
		t.Fatalf("%s has no secret", path)
	}
	return cfg
}

func liveBaseURL(cfg *Config) string {
	if v := os.Getenv("E2E_BASE_URL"); v != "" {
		return v
	}
	if cfg.BaseURL != "" {
		return cfg.BaseURL
	}
	return TebexPlugin.NewConfiguration().Servers[0].URL
}

// liveClient builds an SDK client for the live API.
func liveClient(cfg *Config, secret string) (*TebexPlugin.APIClient, *capturingTransport, context.Context) {
	client, transport, ctx := newSDK(liveBaseURL(cfg), secret)
	client.GetConfig().HTTPClient.Timeout = 30 * time.Second
	return client, transport, ctx
}

// TestEndpoints exercises every configured operation against the live API,
// checking the status, that the gen SDK decoded the body, and the raw keys.
func TestEndpoints(t *testing.T) {
	covers(t, "LIVE_001")
	cfg := liveConfig(t)
	store := funcs.NewVarStore(cfg.Variables)
	registry := funcs.BuildRegistry()
	client, transport, ctx := liveClient(cfg, cfg.Secret)
	recurse := recursive()

	for _, opID := range cfg.Order {
		op, ok := registry[opID]
		if !ok {
			t.Run(opID, func(t *testing.T) { t.Fatalf("unknown operationId %q in config order", opID) })
			continue
		}
		t.Run(op.OperationId, func(t *testing.T) {
			transport.last = nil
			invokeErr := op.Do(ctx, client, store)
			request := transport.last
			if request == nil {
				t.Fatalf("request not sent: %v", invokeErr)
			}
			if request.status != op.Spec.Status {
				t.Fatalf("%s %s: got status %d, want %d\nbody: %s", request.method, request.url, request.status, op.Spec.Status, snippet(request.respBody))
			}
			if invokeErr != nil {
				t.Fatalf("gen SDK failed to decode the %d response: %v\nbody: %s", request.status, invokeErr, snippet(request.respBody))
			}
			if op.Spec.Expected == nil {
				return
			}
			d := diffKeys(op.Spec.Expected, request.respBody, recurse)
			for _, n := range d.notes {
				t.Log(n)
			}
			if len(d.missing) > 0 {
				t.Errorf("documented keys missing from API response: %s", strings.Join(d.missing, ", "))
			}
			if len(d.extra) > 0 {
				t.Errorf("undocumented keys returned by API: %s", strings.Join(d.extra, ", "))
			}
		})
	}
}

// TestLiveAuth checks the live API rejects a missing and an unknown secret.
func TestLiveAuth(t *testing.T) {
	covers(t, "LIVE_002")
	cfg := liveConfig(t)
	for _, secret := range []string{"", "not-a-real-secret-key"} {
		client, transport, ctx := liveClient(cfg, secret)
		_, _, err := client.InformationAPI.GetWebstoreInfo(ctx).Execute()
		if transport.last == nil {
			t.Fatalf("request not sent: %v", err)
		}
		if transport.last.status != 403 {
			t.Errorf("secret %q: status %d, want 403", secret, transport.last.status)
			continue
		}
		if m, ok := errorModel(err); !ok || m.ErrorCode != 403 {
			t.Errorf("secret %q: 403 body is not an Error with error_code 403: %v (%s)", secret, err, snippet(transport.last.respBody))
		}
	}
}

// rawCall sends a request the gen SDK cannot express (invalid input), with the
// configured secret, and returns the status and Error body.
func rawCall(t *testing.T, cfg *Config, method, path string, body any) (int, TebexPlugin.Error) {
	t.Helper()
	var rdr *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	} else {
		rdr = bytes.NewReader(nil)
	}
	req, err := http.NewRequest(method, liveBaseURL(cfg)+path, rdr)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Tebex-Secret", cfg.Secret)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var e TebexPlugin.Error
	_ = json.NewDecoder(resp.Body).Decode(&e)
	return resp.StatusCode, e
}

// TestLiveBoundaries checks the documented input limits against the live API.
// None of the calls change store data: every invalid call is rejected before
// anything is written, and the valid calls are reads.
func TestLiveBoundaries(t *testing.T) {
	covers(t, "LIVE_003")
	cfg := liveConfig(t)
	client, transport, ctx := liveClient(cfg, cfg.Secret)

	for _, c := range []struct {
		limit int32
		want  int
	}{{1, 200}, {100, 200}, {0, 400}, {101, 400}} {
		_, _, _ = client.PaymentsAPI.GetPayments(ctx).Limit(c.limit).Execute()
		if transport.last == nil || transport.last.status != c.want {
			t.Errorf("getPayments limit=%d: status %v, want %d", c.limit, statusOf(transport.last), c.want)
		}
	}

	_, _, err := client.PackagesAPI.GetPackage(ctx, 1).Execute()
	if m, ok := errorModel(err); !ok || m.ErrorCode != 400 {
		t.Errorf("getPackage unknown ID: want 400 Error, got %v", err)
	}

	long := strings.Repeat("7", 65)
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	many := make([]map[string]string, 1001)
	for i := range many {
		many[i] = map[string]string{"username_id": "1", "event_type": "server.join", "event_date": now}
	}
	for _, c := range []struct {
		name         string
		method, path string
		body         any
	}{
		{"deleteCommands without ids", "DELETE", "/queue", map[string]any{}},
		{"deleteCommands non-numeric id", "DELETE", "/queue", map[string]any{"ids": []any{"abc"}}},
		{"sendEvents no events", "POST", "/events", []any{}},
		{"sendEvents 1001 events", "POST", "/events", many},
		{"sendEvents 65-char username_id", "POST", "/events", []any{map[string]string{"username_id": long, "event_type": "server.join", "event_date": now}}},
		{"sendEvents missing event_date", "POST", "/events", []any{map[string]string{"username_id": "1", "event_type": "server.join"}}},
	} {
		status, e := rawCall(t, cfg, c.method, c.path, c.body)
		if status != 400 || e.ErrorCode != 400 || e.ErrorMessage == "" {
			t.Errorf("%s: status %d, body %+v; want 400 with an Error body", c.name, status, e)
		}
	}
}

func statusOf(c *capture) any {
	if c == nil {
		return "no request"
	}
	return fmt.Sprint(c.status)
}
