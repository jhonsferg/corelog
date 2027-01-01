// Command mcp runs the CoreLog Model Context Protocol server over stdio. Coding agents start it as a subprocess and
// use it to list projects, search and read issues, create issues and add comments, with the permissions of the
// owner of a personal access token.
//
// Configuration (environment only): CORELOG_URL, CORELOG_TOKEN and the optional CORELOG_TIMEOUT. See docs/mcp.md.
package main

import (
	"context"
	"log"
	"os"

	"github.com/jhonsferg/corelog/cmd/mcp/internal/config"
	"github.com/jhonsferg/corelog/cmd/mcp/internal/corelog"
	"github.com/jhonsferg/corelog/cmd/mcp/internal/mcp"
	"github.com/jhonsferg/corelog/cmd/mcp/internal/tools"
)

// version is reported to clients during initialize.
const version = "0.1.0"

const instructions = "CoreLog issue tracker. Use list_projects to find project keys, search_issues with a CoreQL " +
	"query to find issues (assignee = currentUser() is your work), get_issue to read one (UUID or key such as " +
	"CORE-12), list_boards, list_sprints and list_transitions to read the plan. Before you start an issue, " +
	"claim_issue it; if it is already claimed, pick another one. While you work use add_comment, log_work and " +
	"link_issues; create_issue adds new issues. When you stop, leave a handoff_note and run_transition if the " +
	"status changes. Actions run with the permissions of the token owner."

func main() {
	os.Exit(run())
}

func run() int {
	logger := log.New(os.Stderr, "corelog-mcp: ", 0)

	cfg, err := config.Load(os.Getenv)
	if err != nil {
		logger.Println("configuration error:", err)
		return 2
	}

	client := corelog.New(cfg.BaseURL, cfg.Token, cfg.Timeout)
	srv, err := mcp.NewServer(mcp.ServerInfo{
		Name:         "corelog",
		Version:      version,
		Instructions: instructions,
	}, tools.All(client), logger)
	if err != nil {
		logger.Println("startup error:", err)
		return 1
	}

	// Signals keep their default behaviour: a blocked read on stdin cannot be interrupted by a context, so the
	// process ends on Ctrl+C or SIGTERM, and normally when the agent closes stdin.
	if err := srv.Serve(context.Background(), os.Stdin, os.Stdout); err != nil {
		logger.Println("stopped:", err)
		return 1
	}
	return 0
}
