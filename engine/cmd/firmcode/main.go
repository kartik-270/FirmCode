// Command firmcode provides the local CLI, LSP daemon, and MCP server entrypoint.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/kartik-270/FirmCode/engine/pkg/lsp"
	"github.com/kartik-270/FirmCode/engine/pkg/mcp"
)

const (
	exitClean         = 0
	exitFindingsFound = 1
	exitToolError     = 2
	exitPolicyInvalid = 3
)

var version = "0.1.0-dev"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		printUsage()
		return exitClean
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	switch args[0] {
	case "version", "--version":
		fmt.Printf("firmcode %s\n", version)
		return exitClean
	case "lsp":
		if err := lsp.NewServer().Start(ctx); err != nil && ctx.Err() == nil {
			fmt.Fprintf(os.Stderr, "lsp error: %v\n", err)
			return exitToolError
		}
		return exitClean
	case "mcp":
		if err := mcp.NewServer().Start(ctx); err != nil && ctx.Err() == nil {
			fmt.Fprintf(os.Stderr, "mcp error: %v\n", err)
			return exitToolError
		}
		return exitClean
	case "login", "init", "scan", "fix", "explain", "db", "policy", "hooks", "watch", "report", "doctor", "ci":
		fmt.Printf("firmcode %s: command scaffold initialized (implementation pending)\n", args[0])
		return exitClean
	case "help", "-h", "--help":
		printUsage()
		return exitClean
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", args[0])
		printUsage()
		return exitToolError
	}
}

func printUsage() {
	fmt.Println(`firmcode - PR-speed security audit & self-healing CLI

Commands:
  login       Authenticate via device-code flow
  init        Detect stack and generate firmcode.yml
  scan        Scan changed files (--changed, --staged, --since, --all, --remote)
  fix         Generate/apply verified fixes
  explain     Explain finding via FirmCode default llm_service or BYOK
  db          Sync local advisory databases (firmcode db sync)
  policy      Lint or preview firmcode.yml policy
  hooks       Install pre-commit / pre-push hooks
  watch       Watch workspace and rescan on save
  report      Export findings (sarif, json, md, junit)
  doctor      Diagnose local environment, Opengrep/Trivy binaries, and cache
  ci          Run in CI mode
  lsp         Start Language Server Protocol daemon
  mcp         Start Model Context Protocol server`)
}
