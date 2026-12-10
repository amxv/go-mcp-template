package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMCPRequiresKeymasterConfiguration(t *testing.T) {
	t.Setenv("KEYMASTER_ISSUER", "")
	t.Setenv("MCP_RESOURCE_URL", testResource)
	t.Setenv("KEYMASTER_OWNER_SUBJECT", "owner")
	recorder := httptest.NewRecorder()
	Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/mcp", nil))
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 without keymaster configuration, got %d", recorder.Code)
	}
}

func TestMCPRejectsMissingAndInvalidTokens(t *testing.T) {
	issuer := testIssuer(t)
	for path, token := range map[string]string{"/mcp": "", "/mcp?key=my-private-key": "", "/mcp?x=1": "wrong", "/mcp?y=1": issuer.Token(map[string]any{"aud": "https://other.example.com/mcp"})} {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		recorder := httptest.NewRecorder()
		Handler().ServeHTTP(recorder, req)
		if recorder.Code != http.StatusUnauthorized || !strings.Contains(recorder.Header().Get("WWW-Authenticate"), `resource_metadata="https://mcp.example.com/.well-known/oauth-protected-resource/mcp"`) {
			t.Fatalf("expected a 401 challenge for %q, got %d %v", path, recorder.Code, recorder.Header())
		}
		if recorder.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("missing no-store response for %q", path)
		}
	}
	for _, path := range []string{"/.well-known/oauth-protected-resource/mcp", "/api/mcp?keymaster=metadata"} {
		recorder := httptest.NewRecorder()
		Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"resource":"https://mcp.example.com/mcp"`) {
			t.Fatalf("metadata %s: %d %s", path, recorder.Code, recorder.Body.String())
		}
	}
}

func TestMCPStatelessHandshakeAndSampleTools(t *testing.T) {
	testIssuer(t)
	for _, test := range []struct {
		name     string
		body     string
		contains string
	}{
		{"initialize", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`, `"name":"go-mcp-template"`},
		{"tools/list", `{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`, `"name":"echo_text"`},
		{"echo", `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"echo_text","arguments":{"text":"hello"}}}`, `"text":"hello"`},
		{"add", `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"add_numbers","arguments":{"a":2.5,"b":3}}}`, `"sum":5.5`},
	} {
		t.Run(test.name, func(t *testing.T) {
			req := authorized(httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(test.body)))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json, text/event-stream")
			req.Header.Set("Mcp-Protocol-Version", "2025-11-25")
			recorder := httptest.NewRecorder()
			Handler().ServeHTTP(recorder, req)
			if recorder.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
			}
			if !strings.Contains(recorder.Body.String(), test.contains) {
				t.Fatalf("unexpected response: %s", recorder.Body.String())
			}
		})
	}
}

func TestMCPStaticCatalogCompletesSubscription(t *testing.T) {
	testIssuer(t)
	server := httptest.NewServer(Handler())
	t.Cleanup(server.Close)
	client := server.Client()
	client.Timeout = 2 * time.Second
	const meta = `"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientInfo":{"name":"test","version":"1"},"io.modelcontextprotocol/clientCapabilities":{}`
	post := func(method, params string) (string, string) {
		t.Helper()
		req, err := http.NewRequest(http.MethodPost, server.URL+"/mcp",
			strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"`+method+`","params":`+params+`}`))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set("Mcp-Protocol-Version", "2026-07-28")
		req.Header.Set("Mcp-Method", method)
		authorized(req)
		response, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatalf("%s did not complete cleanly: %v", method, err)
		}
		if response.StatusCode != http.StatusOK {
			t.Fatalf("%s failed: %d %s", method, response.StatusCode, body)
		}
		return response.Header.Get("Content-Type"), string(body)
	}

	kind, discovery := post("server/discover", `{"_meta":{`+meta+`}}`)
	var discovered struct {
		Result struct {
			Capabilities struct {
				Tools   *struct{ ListChanged bool }
				Logging *struct{}
			}
		}
	}
	if err := json.Unmarshal([]byte(discovery), &discovered); err != nil {
		t.Fatal(err)
	}
	caps := discovered.Result.Capabilities
	if kind != "application/json" || caps.Tools == nil || caps.Tools.ListChanged || caps.Logging == nil {
		t.Fatalf("expected static tools and logging, got %s %s", kind, discovery)
	}
	kind, body := post("subscriptions/listen", `{"_meta":{`+meta+`},"notifications":{"toolsListChanged":true}}`)
	if kind != "text/event-stream" ||
		!strings.Contains(body, `"method":"notifications/subscriptions/acknowledged"`) ||
		!strings.Contains(body, `"notifications":{}`) ||
		!strings.Contains(body, `"resultType":"complete"`) {
		t.Fatalf("expected empty acknowledgement and completed SSE response, got %s %s", kind, body)
	}
}
