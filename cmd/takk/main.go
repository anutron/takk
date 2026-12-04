package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/anutron/takk/internal/board"
	"github.com/anutron/takk/internal/brand"
	"github.com/anutron/takk/internal/config"
	"github.com/anutron/takk/internal/store"
)

const version = "dev"

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		printHelp()
		return
	}

	if len(args) == 1 {
		switch args[0] {
		case "help", "-h", "--help":
			printHelp()
			return
		case "version", "--version":
			fmt.Printf("%s %s\n", brand.Name, version)
			return
		}
	}

	switch args[0] {
	case "serve", "token", "decide", "mcp", "init":
		if err := run(args); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	fmt.Fprintf(os.Stderr, "usage: %s [serve | init | token | decide | mcp | --help | --version]\n", brand.Name)
	os.Exit(2)
}

func run(args []string) error {
	if (args[0] == "serve" || args[0] == "mcp") && len(args) != 1 {
		return fmt.Errorf("%s takes no arguments", args[0])
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	switch args[0] {
	case "decide":
		return decideCommand(ctx, cfg, args[1:], os.Stdout, os.Stderr)
	case "mcp":
		return runMCP(ctx, cfg)
	}
	if err := os.MkdirAll(cfg.DataDir, 0700); err != nil {
		return err
	}
	db, err := store.Open(ctx, cfg.DatabasePath())
	if err != nil {
		return err
	}
	defer db.Close()
	service, err := board.New(db, cfg.Settings())
	if err != nil {
		return err
	}
	if args[0] == "serve" {
		return runServer(ctx, cfg, service)
	}
	if args[0] == "init" {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		return initCommand(ctx, cfg, service, cwd, args[1:], os.Stdout, os.Stderr)
	}
	return tokenCommand(ctx, service, args[1:], os.Stdout, os.Stderr)
}

func printHelp() {
	fmt.Printf("Usage: %s [serve | init | token | decide | mcp | --help | --version]\n\n", brand.Name)
	fmt.Println("  serve     Run the board service")
	fmt.Println("  init      Register an agent for this project and write its credential file")
	fmt.Println("  token     Manage local credentials with create, list or revoke")
	fmt.Println("  decide    Print a one-time URL for reviewing one or more boards")
	fmt.Println("  mcp       Proxy MCP over stdio to the running board service")
	fmt.Println("  --help     Show usage")
	fmt.Println("  --version  Print the version")
}
