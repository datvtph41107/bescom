//go:build linux

package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type projectArgs struct {
	Project string `json:"project" jsonschema:"Project directory name"`
}

type pathArgs struct {
	Project string `json:"project" jsonschema:"Project directory name"`
	Path    string `json:"path" jsonschema:"Project-relative file path"`
}

type directoryArgs struct {
	Project   string `json:"project" jsonschema:"Project directory name"`
	Directory string `json:"directory,omitempty" jsonschema:"Relative directory; empty means project root"`
}

func textResult(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: s},
		},
	}
}

func newServer(w *workspace) *mcp.Server {
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "bescom-dev-local",
			Version: "0.2.0",
		},
		nil,
	)

	readOnly := func(name, description string) *mcp.Tool {
		return &mcp.Tool{
			Name:        name,
			Description: description,
			Annotations: &mcp.ToolAnnotations{
				ReadOnlyHint: true,
			},
		}
	}

	mcp.AddTool(
		server,
		readOnly(
			"list_projects",
			"List available project directories.",
		),
		func(
			_ context.Context,
			_ *mcp.CallToolRequest,
			_ struct{},
		) (*mcp.CallToolResult, struct {
			Projects []string `json:"projects"`
		}, error) {
			projects, err := w.listProjects()

			return nil, struct {
				Projects []string `json:"projects"`
			}{
				Projects: projects,
			}, err
		},
	)

	mcp.AddTool(
		server,
		readOnly(
			"list_files",
			"List files and directories within a project.",
		),
		func(
			_ context.Context,
			_ *mcp.CallToolRequest,
			args directoryArgs,
		) (*mcp.CallToolResult, struct {
			Files []fileEntry `json:"files"`
		}, error) {
			files, err := w.listFiles(
				args.Project,
				args.Directory,
			)

			return nil, struct {
				Files []fileEntry `json:"files"`
			}{
				Files: files,
			}, err
		},
	)

	mcp.AddTool(
		server,
		readOnly(
			"read_file",
			"Read current text source within a project.",
		),
		func(
			_ context.Context,
			_ *mcp.CallToolRequest,
			args pathArgs,
		) (*mcp.CallToolResult, any, error) {
			result, err := w.readSource(
				args.Project,
				args.Path,
			)
			if err != nil {
				return nil, nil, err
			}

			return textResult(result), nil, nil
		},
	)

	mcp.AddTool(
		server,
		readOnly(
			"git_status",
			"Read project HEAD and working-tree status excluding restricted paths.",
		),
		func(
			ctx context.Context,
			_ *mcp.CallToolRequest,
			args projectArgs,
		) (*mcp.CallToolResult, statusResult, error) {
			result, err := w.status(
				ctx,
				args.Project,
			)

			return nil, result, err
		},
	)

	mcp.AddTool(
		server,
		readOnly(
			"git_diff",
			"Read staged and unstaged changes against HEAD for one file.",
		),
		func(
			ctx context.Context,
			_ *mcp.CallToolRequest,
			args pathArgs,
		) (*mcp.CallToolResult, any, error) {
			result, err := w.diff(
				ctx,
				args.Project,
				args.Path,
			)
			if err != nil {
				return nil, nil, err
			}

			return textResult(result), nil, nil
		},
	)

	mcp.AddTool(
		server,
		readOnly(
			"git_log",
			"Read the latest 20 project commits.",
		),
		func(
			ctx context.Context,
			_ *mcp.CallToolRequest,
			args projectArgs,
		) (*mcp.CallToolResult, any, error) {
			result, err := w.log(
				ctx,
				args.Project,
			)
			if err != nil {
				return nil, nil, err
			}

			return textResult(result), nil, nil
		},
	)

	return server
}

func main() {
	root := flag.String(
		"root",
		"",
		"Root directory containing local projects",
	)

	flag.Parse()

	if *root == "" || flag.NArg() != 0 {
		log.Fatal("use -root to specify the projects directory")
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	w, err := openWorkspace(*root)
	if err != nil {
		log.Fatal(err)
	}
	defer w.Close()

	server := newServer(w)

	if err := server.Run(
		ctx,
		&mcp.StdioTransport{},
	); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}
