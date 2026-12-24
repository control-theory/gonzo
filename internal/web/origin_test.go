package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/control-theory/gonzo/internal/engine"
)

func newOriginTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := NewServer(engine.NewEngine(100, nil, nil, false), nil, "test", nil)
	ts := httptest.NewServer(srv.handler())
	t.Cleanup(ts.Close)
	return ts
}

func TestAPI_OtherOrigins(t *testing.T) {
	ts := newOriginTestServer(t)

	tests := []struct {
		name          string
		method        string
		path          string
		origin        string
		wantForbidden bool
	}{
		{"read from another site", http.MethodGet, "/api/logs", "https://example.com", false},
		{"read from another local port", http.MethodGet, "/api/logs", "http://127.0.0.1:1", false},
		{"summary from another site", http.MethodPost, "/api/summary", "https://example.com", true},
		{"summary from the dashboard", http.MethodPost, "/api/summary", ts.URL, false},
		{"summary without an origin", http.MethodPost, "/api/summary", "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest(tc.method, ts.URL+tc.path, nil)
			if err != nil {
				t.Fatal(err)
			}
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()

			if got := resp.StatusCode == http.StatusForbidden; got != tc.wantForbidden {
				t.Errorf("status = %d, want forbidden = %v", resp.StatusCode, tc.wantForbidden)
			}
			if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "" {
				t.Errorf("Access-Control-Allow-Origin = %q, want none", got)
			}
		})
	}
}

func TestWebSocket_OtherOrigins(t *testing.T) {
	ts := newOriginTestServer(t)

	tests := []struct {
		name   string
		origin string
		wantOK bool
	}{
		{"another site", "https://example.com", false},
		{"another local port", "http://127.0.0.1:1", false},
		{"the dashboard", ts.URL, true},
		{"no origin", "", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			opts := &websocket.DialOptions{HTTPHeader: http.Header{}}
			if tc.origin != "" {
				opts.HTTPHeader.Set("Origin", tc.origin)
			}
			conn, resp, err := websocket.Dial(ctx, ts.URL+"/ws", opts)
			if conn != nil {
				defer func() { _ = conn.CloseNow() }()
			}
			if tc.wantOK && err != nil {
				t.Fatalf("connection rejected: %v", err)
			}
			if !tc.wantOK {
				if err == nil {
					t.Fatal("connection accepted, want it rejected")
				}
				if resp == nil || resp.StatusCode != http.StatusForbidden {
					t.Errorf("response = %v, want status 403", resp)
				}
			}
		})
	}
}
