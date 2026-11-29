package activity

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.temporal.io/sdk/log"
)

func TestExecuteAllowedToolsUsesActualMCPResult(t *testing.T) {
	toolCalls := 0
	mcp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Method string `json:"method"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		if request.Method == "initialize" {
			w.Header().Set("mcp-session-id", "test-session")
			fmt.Fprint(w, `{"jsonrpc":"2.0","id":1,"result":{}}`)
			return
		}
		if request.Method != "tools/call" || r.Header.Get("mcp-session-id") != "test-session" {
			t.Errorf("unexpected MCP request: %s", request.Method)
		}
		toolCalls++
		fmt.Fprint(w, `{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"{\"path\":\"/verified/preview.png\"}"}]}}`)
	}))
	defer mcp.Close()
	modelCalls := 0
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		modelCalls++
		content := `{"tool":"create_avatar_preview","arguments":{"gig":"johnkjohansen"}}`
		if modelCalls == 2 {
			content = `{"done":true}`
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"choices": []interface{}{map[string]interface{}{"message": map[string]string{"content": content}}}})
	}))
	defer model.Close()
	bindings, _ := json.Marshal(map[string]string{"create_avatar_preview": mcp.URL})
	output, err := executeAllowedTools(context.Background(), WorkItemInput{ModelEndpointURL: model.URL, Metadata: map[string]string{"mcpToolBindings": string(bindings)}}, `{"gig":"johnkjohansen"}`, string(bindings), log.NewStructuredLogger(slog.New(slog.NewTextHandler(io.Discard, nil))))
	if err != nil {
		t.Fatal(err)
	}
	if toolCalls != 1 || modelCalls != 2 || !strings.Contains(output, "/verified/preview.png") {
		t.Fatalf("calls: model=%d mcp=%d, output=%s", modelCalls, toolCalls, output)
	}
}

func TestExecuteAllowedToolsRejectsFabricatedOrUnallowedCall(t *testing.T) {
	for _, proposal := range []string{`{"done":true}`, `{"tool":"render_approved_video","arguments":{"gig":"johnkjohansen"}}`, `{"function_calls":[{"name":"create_avatar_preview"}]}`} {
		t.Run(proposal, func(t *testing.T) {
			model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				json.NewEncoder(w).Encode(map[string]interface{}{"choices": []interface{}{map[string]interface{}{"message": map[string]string{"content": proposal}}}})
			}))
			defer model.Close()
			_, err := executeAllowedTools(context.Background(), WorkItemInput{ModelEndpointURL: model.URL}, "preview", `{"create_avatar_preview":"http://127.0.0.1:1/mcp"}`, log.NewStructuredLogger(slog.New(slog.NewTextHandler(io.Discard, nil))))
			if err == nil {
				t.Fatal("accepted a fabricated or unallowed tool call")
			}
		})
	}
}
