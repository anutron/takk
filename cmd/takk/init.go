package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/anutron/takk/internal/board"
	"github.com/anutron/takk/internal/brand"
	"github.com/anutron/takk/internal/config"
)

var unsafeIdentifier = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

// projectName reduces a directory to the registered project identity that
// init and the agent integrations share. An empty result means unusable.
func projectName(dir string) string {
	name := unsafeIdentifier.ReplaceAllString(filepath.Base(dir), "-")
	name = strings.Trim(name, "-_")
	if len(name) > 100 {
		name = name[:100]
	}
	return name
}

// tokenFilePath keeps agent credentials in the data directory, never in a
// project tree.
func tokenFilePath(cfg config.Config, project string) string {
	return filepath.Join(cfg.DataDir, "tokens", project+".token")
}

// resolveToken finds the agent credential in priority order: the token
// variable, the file the token-file variable names, then the project's file.
func resolveToken(cfg config.Config, getenv func(string) string, cwd string) (string, error) {
	prefix := brand.EnvPrefix()
	if v := getenv(prefix + "TOKEN"); v != "" {
		return v, nil
	}
	path := getenv(prefix + "TOKEN_FILE")
	if path == "" {
		project := projectName(cwd)
		if project == "" {
			return "", fmt.Errorf("set %sTOKEN or %sTOKEN_FILE, or run %s init in the project directory", prefix, prefix, brand.Name)
		}
		path = tokenFilePath(cfg, project)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("no credential: set %sTOKEN, or run %s init in the project directory", prefix, brand.Name)
	}
	token := strings.TrimSpace(string(raw))
	if token == "" {
		return "", fmt.Errorf("token file %q is empty", path)
	}
	return token, nil
}

func initCommand(ctx context.Context, cfg config.Config, s *board.Service, cwd string, args []string, out, errOut io.Writer) error {
	flags := flag.NewFlagSet(brand.Name+" init", flag.ContinueOnError)
	flags.SetOutput(errOut)
	project := flags.String("project", "", "project identity (default: current directory name)")
	session := flags.String("session", "default", "registered session identity")
	flags.Usage = func() {
		fmt.Fprintf(errOut, "Usage: %s init [-project name] [-session name]\n", brand.Name)
		fmt.Fprintln(errOut, "Registers an agent for the project and writes its credential to a private file in the data directory.")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("init takes no positional arguments")
	}
	name := *project
	if name == "" {
		name = projectName(cwd)
	}
	if name == "" || unsafeIdentifier.MatchString(name) || len(name) > 100 {
		return errors.New("provide a project name of letters, digits, hyphens and underscores with -project")
	}
	p := board.Principal{ID: "agent-" + name, Role: board.Agent, Project: name, Session: *session,
		Grants: board.GrantRead | board.GrantPost | board.GrantUpdate | board.GrantRespond | board.GrantInbox}
	earlier, err := s.Tokens(ctx)
	if err != nil {
		return err
	}
	issued, err := s.CreateToken(ctx, p, time.Time{}, 0)
	if err != nil {
		return err
	}
	path := tokenFilePath(cfg, name)
	if err := writePrivateFile(path, issued.Secret+"\n"); err != nil {
		_ = s.RevokeToken(ctx, issued.ID)
		return err
	}
	// A replacement retires the credentials it supersedes.
	for _, t := range earlier {
		if t.PrincipalID == p.ID && !t.Revoked {
			if err := s.RevokeToken(ctx, t.ID); err != nil {
				return err
			}
		}
	}
	_, err = fmt.Fprintf(out, "Registered project %q and wrote its credential to %s\n", name, path)
	return err
}

// writePrivateFile replaces path atomically with a user-only file.
func writePrivateFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".token-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
