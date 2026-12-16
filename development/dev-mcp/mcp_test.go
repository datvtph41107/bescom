//go:build linux

package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMCPTools(t *testing.T) {
	w, _ := fixture(t)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	serverTransport, clientTransport :=
		mcp.NewInMemoryTransports()

	serverSession, err := newServer(w).Connect(
		ctx, serverTransport, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer serverSession.Close()

	client := mcp.NewClient(
		&mcp.Implementation{
			Name:    "bescom-dev-test",
			Version: "0.2.0",
		},
		nil,
	)

	session, err := client.Connect(
		ctx, clientTransport, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}

	expected := map[string]bool{
		"list_projects": true,
		"list_files":    true,
		"read_file":     true,
		"git_status":    true,
		"git_diff":      true,
		"git_log":       true,
	}

	if len(tools.Tools) != len(expected) {
		t.Fatalf(
			"expected %d tools; got %d",
			len(expected),
			len(tools.Tools),
		)
	}

	for _, tool := range tools.Tools {
		if !expected[tool.Name] {
			t.Fatal("unexpected tool:", tool.Name)
		}

		if tool.Annotations == nil ||
			!tool.Annotations.ReadOnlyHint {
			t.Fatal("tool not read-only:", tool.Name)
		}
	}

	cases := []struct {
		name string
		args map[string]any
		want string
	}{
		{
			name: "list_projects",
			args: map[string]any{},
			want: "bescom",
		},
		{
			name: "list_files",
			args: map[string]any{
				"project": "bescom",
			},
			want: "router.go",
		},
		{
			name: "read_file",
			args: map[string]any{
				"project": "bescom",
				"path":    "router.go",
			},
			want: "package web",
		},
		{
			name: "git_status",
			args: map[string]any{
				"project": "bescom",
			},
			want: "bescom",
		},
		{
			name: "git_diff",
			args: map[string]any{
				"project": "bescom",
				"path":    "router.go",
			},
		},
		{
			name: "git_log",
			args: map[string]any{
				"project": "bescom",
			},
			want: "fixture",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := session.CallTool(
				ctx,
				&mcp.CallToolParams{
					Name:      tc.name,
					Arguments: tc.args,
				},
			)

			if err != nil ||
				result == nil ||
				result.IsError {
				t.Fatalf(
					"tool failed: %v %v",
					result, err,
				)
			}

			var output strings.Builder

			for _, content := range result.Content {
				if text, ok := content.(*mcp.TextContent); ok {
					output.WriteString(text.Text)
				}
			}

			if tc.want != "" &&
				!strings.Contains(output.String(), tc.want) {
				t.Fatalf(
					"expected %q in output: %s",
					tc.want,
					output.String(),
				)
			}
		})
	}

	t.Run("restricted_paths", func(t *testing.T) {
		for _, name := range []string{
			".env",
			"../router.go",
			"/etc/passwd",
		} {
			result, err := session.CallTool(
				ctx,
				&mcp.CallToolParams{
					Name: "read_file",
					Arguments: map[string]any{
						"project": "bescom",
						"path":    name,
					},
				},
			)

			if err != nil ||
				result == nil ||
				!result.IsError {
				t.Fatalf(
					"expected denial for %s",
					name,
				)
			}
		}
	})
}
