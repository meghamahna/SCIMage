package main

import (
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Both listeners reject a header block over maxHeaderBytes. 128 KiB sits above
// the cap (plus the slack net/http adds) and well below the 1 MiB default, so
// this fails if either server drops the setting.
func TestListenersCapHeaderBytes(t *testing.T) {
	t.Setenv("CONSOLE_ADDR", "127.0.0.1:0")
	console, err := consoleServer(nil)
	if err != nil {
		t.Fatalf("consoleServer: %v", err)
	}
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {})

	for name, srv := range map[string]*http.Server{
		"scim":    scimServer("", ok),
		"console": console,
	} {
		t.Run(name, func(t *testing.T) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatalf("listen: %v", err)
			}
			go srv.Serve(ln)
			t.Cleanup(func() { srv.Close() })

			req, err := http.NewRequest("GET", "http://"+ln.Addr().String()+"/", nil)
			if err != nil {
				t.Fatalf("new request: %v", err)
			}
			req.Header.Set("X-Padding", strings.Repeat("a", 128<<10))
			client := &http.Client{Timeout: 5 * time.Second}
			resp, err := client.Do(req)
			if err != nil {
				t.Fatalf("request: %v", err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusRequestHeaderFieldsTooLarge {
				t.Errorf("status = %d, want 431", resp.StatusCode)
			}
		})
	}
}
