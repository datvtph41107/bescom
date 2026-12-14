//go:build linux

package main

import (
	"context"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMCPTools(t *testing.T) {
	w, _ := fixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := newServer(w).Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer serverSession.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "bescom-dev-test", Version: "0.1.0"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tools.Tools) != 3 {
		t.Fatalf("expected three tools; got %d", len(tools.Tools))
	}
	for _, tool := range tools.Tools {
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Fatalf("tool not marked read-only: %s", tool.Name)
		}
	}
	for _, name := range []string{"workspace_status", "read_source", "git_diff"} {
		args := map[string]any{}
		if name != "workspace_status" {
			args["path"] = "router.go"
		}
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil || result == nil || result.IsError {
			t.Fatalf("call %s: %v %v", name, result, err)
		}
	}
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "read_source", Arguments: map[string]any{"path": ".env"}})
	if err != nil || result == nil || !result.IsError {
		t.Fatalf("expected tool-level denial, got %v %v", result, err)
	}
}
