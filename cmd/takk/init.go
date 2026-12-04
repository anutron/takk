package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/brand"
	"github.com/argus-foundry/takk/internal/config"
	"golang.org/x/sys/unix"
)

var unsafeIdentifier = regexp.MustCompile(`[^A-Za-z0-9_-]+`)
var errProjectCredentialMissing = errors.New("project credential missing")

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

func mcpProjectName(dir string) string {
	if name := projectName(dir); name != "" {
		return name
	}
	return fmt.Sprintf("directory-%x", sha256.Sum256([]byte(dir)))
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
	explicit := path != ""
	if path == "" {
		path = tokenFilePath(cfg, mcpProjectName(cwd))
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if !explicit && errors.Is(err, os.ErrNotExist) {
			return "", errProjectCredentialMissing
		}
		return "", fmt.Errorf("could not read credential file %q: %w", path, err)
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
	if *session == "" || unsafeIdentifier.MatchString(*session) || len(*session) > 100 {
		return errors.New("provide a session name of letters, digits, hyphens and underscores with -session")
	}
	id, sessionKey, file := "agent-"+name, *session, name
	if *session != "default" {
		file += "." + *session
		sessionKey = name + "/" + *session
		id = fmt.Sprintf("session-agent-%x", sha256.Sum256([]byte(sessionKey)))
	}
	p := projectPrincipal(id, name, sessionKey)
	path := tokenFilePath(cfg, file)
	if _, _, err := fileCredential(ctx, cfg, s, "tokens", filepath.Base(path), p, false); err != nil {
		return err
	}
	_, err := fmt.Fprintf(out, "Registered project %q and wrote its credential to %s\n", name, path)
	return err
}

func projectPrincipal(id, project, session string) board.Principal {
	return board.Principal{ID: id, Role: board.Agent, Project: project, Session: session,
		Grants: board.GrantRead | board.GrantPost | board.GrantUpdate | board.GrantRespond | board.GrantInbox | board.GrantCreateBoard}
}

func fileCredential(ctx context.Context, cfg config.Config, s *board.Service, directory, filename string, p board.Principal, reuse bool) (string, bool, error) {
	secret, reused, err := registerFileCredential(ctx, cfg, s, directory, filename, p, reuse, nil)
	if err != nil {
		return "", false, fmt.Errorf("credential for %s: %w", p.ID, err)
	}
	return secret, reused, nil
}

func registerFileCredential(ctx context.Context, cfg config.Config, s *board.Service, directory, filename string, p board.Principal, reuse bool, prepare func(string) error) (string, bool, error) {
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return "", false, err
	}
	root, err := os.OpenRoot(cfg.DataDir)
	if err != nil {
		return "", false, err
	}
	defer root.Close()
	if err := root.MkdirAll(directory, 0o700); err != nil {
		return "", false, err
	}
	tokenDir, err := root.OpenRoot(directory)
	if err != nil {
		return "", false, err
	}
	defer tokenDir.Close()
	info, err := tokenDir.Stat(".")
	if err != nil {
		return "", false, err
	}
	if info.Mode().Perm()&0o077 != 0 {
		return "", false, errors.New("token directory must be private to the current user")
	}
	// Serialize the database and file changes across concurrent CLI invocations.
	lock, err := tokenDir.Open(".")
	if err != nil {
		return "", false, err
	}
	defer lock.Close()
	for {
		err = unix.Flock(int(lock.Fd()), unix.LOCK_EX)
		if !errors.Is(err, unix.EINTR) {
			break
		}
	}
	if err != nil {
		return "", false, err
	}
	if reuse {
		info, err := tokenDir.Lstat(filename)
		if err == nil && info.Mode().IsRegular() && info.Mode().Perm() == 0600 {
			raw, err := tokenDir.ReadFile(filename)
			if err != nil {
				return "", false, err
			}
			secret := strings.TrimSpace(string(raw))
			valid, err := s.MatchesUnrestrictedCredential(ctx, board.Bearer(secret), p)
			if err != nil && !errors.Is(err, board.ErrUnauthenticated) {
				return "", false, err
			}
			if valid {
				return secret, true, nil
			}
		} else if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", false, err
		}
	}
	earlier, err := s.Tokens(ctx)
	if err != nil {
		return "", false, err
	}
	issued, err := s.CreateToken(ctx, p, time.Time{}, 0)
	if err != nil {
		return "", false, err
	}
	if prepare != nil {
		if err := prepare(issued.Secret); err != nil {
			_ = s.RevokeToken(ctx, issued.ID)
			return "", false, err
		}
	}
	if err := writePrivateFile(tokenDir, filename, ".token-"+issued.ID, issued.Secret+"\n"); err != nil {
		_ = s.RevokeToken(ctx, issued.ID)
		return "", false, err
	}
	// A replacement retires the credentials it supersedes.
	for _, t := range earlier {
		if t.PrincipalID == p.ID && !t.Revoked {
			if err := s.RevokeToken(ctx, t.ID); err != nil {
				return "", false, err
			}
		}
	}
	return issued.Secret, false, nil
}

// writePrivateFile replaces path atomically with a user-only file.
func writePrivateFile(dir *os.Root, path, temp, content string) error {
	tmp, err := dir.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer dir.Remove(temp)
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
	return dir.Rename(temp, path)
}
