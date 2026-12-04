package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/brand"
	"github.com/argus-foundry/takk/internal/config"
	"github.com/mattn/go-isatty"
	"golang.org/x/sys/unix"
)

const localCredentialDir = "local"
const reviewerFile = "reviewer.token"

var localReviewer = board.Principal{
	ID: "local-quickstart-reviewer", Role: board.Human, Grants: board.GrantRead | board.GrantRespond,
}

func localReviewerToken(cfg config.Config) (string, error) {
	path := filepath.Join(cfg.DataDir, localCredentialDir, reviewerFile)
	file, err := openPrivate(path, unix.O_RDONLY)
	if err != nil {
		return "", err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, 256))
	if err != nil {
		return "", err
	}
	secret := strings.TrimSpace(string(raw))
	if secret == "" {
		return "", errors.New("local reviewer credential is empty")
	}
	return secret, nil
}

func quickstartCommand(ctx context.Context, args []string, in *os.File, out, errOut io.Writer) error {
	flags := flag.NewFlagSet(brand.Name+" quickstart", flag.ContinueOnError)
	flags.SetOutput(errOut)
	yes := flags.Bool("yes", false, "accept the defaults without prompting")
	noBrowser := flags.Bool("no-browser", false, "print the review link")
	noDemo := flags.Bool("no-demo", false, "open the project board without creating the demo")
	wantPlugin := flags.Bool("install-plugin", false, "install the Claude Code plugin at user scope")
	dataDir := flags.String("data-dir", "", "data directory")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("quickstart takes no positional arguments")
	}
	dir, err := config.DataDir(*dataDir)
	if err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	project := projectName(cwd)
	if project == "" {
		return errors.New("the current directory needs a project name with letters or digits")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	input := bufio.NewReader(in)
	interactive := !*yes && isatty.IsTerminal(in.Fd())
	setup, err := prepareQuickstart(ctx, dir, project, out, func() bool {
		return !*noDemo && (!interactive || confirm(input, out, "Create an example demo board? [Y/n] ", true))
	})
	if err != nil {
		return err
	}

	cfg, link := setup.cfg, setup.link
	if !*noBrowser && openReview(ctx, link) {
		fmt.Fprintln(out, "Opened Decide in your browser.")
	} else {
		fmt.Fprintf(out, "Review link: %s\n", link)
		fmt.Fprintln(out, "Open the one-use link within 90 seconds.")
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	binDir := filepath.Dir(executable)
	checkout := filepath.Dir(binDir)
	offerClaude(ctx, cfg, checkout, binDir, *wantPlugin, interactive, input, out)

	fmt.Fprintln(out, "\nNext steps")
	fmt.Fprintf(out, "  Preferences: %s\n", setup.configFile)
	fmt.Fprintln(out, "  Set board.mode (project, session or named), board.allow_override, kinds and port.")
	binary := shellQuote(executable)
	dirFlag := " --data-dir " + shellQuote(cfg.DataDir)
	fmt.Fprintf(out, "  Status: %s status%s\n", binary, dirFlag)
	fmt.Fprintf(out, "  Stop: %s stop%s\n", binary, dirFlag)
	fmt.Fprintf(out, "  Restart: %s quickstart%s\n", binary, dirFlag)
	fmt.Fprintf(out, "  Remove demo: %s demo --reset%s\n", binary, dirFlag)
	fmt.Fprintf(out, "  Logs: %s\n", filepath.Join(cfg.DataDir, serverLogFile))
	fmt.Fprintf(out, "  Codex setup: %s\n", filepath.Join(checkout, "docs", "codex.md"))
	return nil
}

type quickstartSetup struct {
	cfg        config.Config
	configFile string
	link       string
}

func prepareQuickstart(ctx context.Context, dir, project string, out io.Writer, offerDemo func() bool) (quickstartSetup, error) {
	var setup quickstartSetup
	lock, err := lockFile(ctx, filepath.Join(dir, "quickstart.lock"), true)
	if err != nil {
		return setup, err
	}
	defer lock.Close()
	cfg, err := config.LoadFor(dir)
	if err != nil {
		return setup, err
	}
	if cfg.Listen != "127.0.0.1" {
		return setup, errors.New("quickstart requires listen_address = 127.0.0.1")
	}
	configPath, err := ensureLocalConfig(cfg)
	if err != nil {
		return setup, err
	}
	fmt.Fprintf(out, "Using data in %s\n", cfg.DataDir)
	s, closeDB, err := openBoardService(ctx, cfg)
	if err != nil {
		return setup, err
	}
	defer closeDB()
	p := projectPrincipal("agent-"+project, project, "default")
	agent, agentReused, err := fileCredential(ctx, cfg, s, "tokens", project+".token", p, true)
	if err != nil {
		return setup, err
	}
	human, reviewerReused, err := fileCredential(ctx, cfg, s, localCredentialDir, reviewerFile, localReviewer, true)
	if err != nil {
		return setup, err
	}
	if agentReused && reviewerReused {
		fmt.Fprintf(out, "Reusing credentials for project %q and the local reviewer.\n", project)
	} else {
		fmt.Fprintf(out, "Project %q and local reviewer are ready.\n", project)
	}
	record, started, err := ensureServer(ctx, cfg)
	if err != nil {
		return setup, err
	}
	if started {
		fmt.Fprintf(out, "Server started at %s (PID %d).\n", record.Origin, record.PID)
	} else {
		fmt.Fprintf(out, "Server already running at %s (PID %d).\n", record.Origin, record.PID)
	}
	agentCred, humanCred := board.Bearer(agent), board.Bearer(human)
	active, err := s.PrepareLocalReview(ctx, agentCred, humanCred)
	if err != nil {
		return setup, err
	}
	if offerDemo() {
		demo, created, err := s.PrepareDemo(ctx, agentCred, humanCred)
		if err != nil {
			return setup, err
		}
		active = demo
		if created {
			fmt.Fprintln(out, "Created the demo board with four example items.")
		} else {
			fmt.Fprintln(out, "Reusing the demo board.")
		}
	}
	link, err := mintLocalReview(ctx, s, record, humanCred, []int64{active.ID})
	if err != nil {
		return setup, err
	}
	return quickstartSetup{cfg: cfg, configFile: configPath, link: link}, nil
}

func localReviewLink(ctx context.Context, cfg config.Config, ids []int64) (string, error) {
	token, err := localReviewerToken(cfg)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("run %s quickstart for local review, or set %sTOKEN to a human credential",
				brand.Name, brand.EnvPrefix())
		}
		return "", err
	}
	record, active, err := managedServer(ctx, cfg.DataDir)
	if err != nil {
		return "", err
	}
	if !active || record.Config != configDigest(cfg) {
		return "", fmt.Errorf("run %s quickstart with the current data directory and preferences", brand.Name)
	}
	s, closeDB, err := openBoardService(ctx, cfg)
	if err != nil {
		return "", err
	}
	defer closeDB()
	return mintLocalReview(ctx, s, record, board.Bearer(token), ids)
}

func mintLocalReview(ctx context.Context, s *board.Service, record serverRecord, human board.Credential, ids []int64) (string, error) {
	if err := record.request(ctx, http.MethodGet, "/healthz"); err != nil {
		return "", err
	}
	ticket, err := s.MintHumanTicket(ctx, human, "", ids)
	if err != nil {
		return "", err
	}
	origin, err := url.Parse(record.Origin)
	if err != nil {
		return "", err
	}
	return reviewURL(*origin, ticket, ids), nil
}

func ensureLocalConfig(cfg config.Config) (string, error) {
	if path := os.Getenv(brand.EnvPrefix() + "CONFIG"); path != "" {
		return filepath.Abs(path)
	}
	path := cfg.ConfigPath()
	if _, err := os.Stat(path); err == nil {
		return path, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	var encoded bytes.Buffer
	if err := toml.NewEncoder(&encoded).Encode(cfg); err != nil {
		return "", err
	}
	root, err := os.OpenRoot(cfg.DataDir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	err = writePrivateFile(root, filepath.Base(path), ".config-"+strconv.Itoa(os.Getpid()), encoded.String())
	return path, err
}

func confirm(in *bufio.Reader, out io.Writer, prompt string, fallback bool) bool {
	for {
		fmt.Fprint(out, prompt)
		line, err := in.ReadString('\n')
		switch strings.ToLower(strings.TrimSpace(line)) {
		case "y", "yes":
			return true
		case "n", "no":
			return false
		case "":
			return fallback
		}
		if err != nil {
			return fallback
		}
		fmt.Fprintln(out, "Enter yes or no.")
	}
}

func openReview(ctx context.Context, link string) bool {
	var program string
	switch runtime.GOOS {
	case "darwin":
		if os.Getenv("SSH_CONNECTION") != "" {
			return false
		}
		program = "open"
	case "linux":
		if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
			return false
		}
		program = "xdg-open"
	default:
		return false
	}
	return exec.CommandContext(ctx, program, link).Run() == nil
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}

func offerClaude(ctx context.Context, cfg config.Config, checkout, binDir string, requested, interactive bool, input *bufio.Reader, out io.Writer) {
	claude, err := exec.LookPath("claude")
	if err != nil {
		fmt.Fprintln(out, "Claude Code CLI unavailable. Skipping the plugin offer.")
		return
	}
	prefix := brand.EnvPrefix()
	launch := fmt.Sprintf("PATH=%s:\"$PATH\" %sDATA_DIR=%s %sPORT=%d claude",
		shellQuote(binDir), prefix, shellQuote(cfg.DataDir), prefix, cfg.Port)
	fmt.Fprintf(out, "Try the Claude Code plugin for one session:\n  %s --plugin-dir %s\n",
		launch, shellQuote(filepath.Join(checkout, "plugin")))
	if !requested && !interactive {
		fmt.Fprintln(out, "For persistent Claude Code installation, rerun quickstart with --install-plugin.")
		return
	}
	pluginID := brand.Name + "@" + brand.Name
	installed, err := claudePluginInstalled(ctx, claude, pluginID)
	if err != nil {
		fmt.Fprintf(out, "Could not check Claude Code plugins: %v. Skipping installation.\n", err)
		return
	}
	uninstall := "claude plugin uninstall " + pluginID + " --scope user"
	if installed {
		fmt.Fprintln(out, "The Claude Code plugin is already installed.")
	} else {
		install := []string{"plugin", "install", brand.Name, "--marketplace", "argus-foundry/" + brand.Name, "--scope", "user"}
		fmt.Fprintln(out, "Optional persistent Claude Code plugin (user scope):")
		fmt.Fprintf(out, "  claude %s\n", strings.Join(install, " "))
		fmt.Fprintf(out, "  Uninstall: %s\n", uninstall)
		if !requested && !confirm(input, out, "Install the Claude Code plugin? [y/N] ", false) {
			return
		}
		cmd := exec.CommandContext(ctx, claude, install...)
		cmd.Stdout, cmd.Stderr = out, out
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(out, "Claude Code plugin installation failed: %v\n", err)
			return
		}
		fmt.Fprintln(out, "Claude Code plugin installed.")
	}
	fmt.Fprintf(out, "Launch Claude Code from this project:\n  %s\n", launch)
	if installed {
		fmt.Fprintf(out, "  Uninstall (user scope): %s\n", uninstall)
	}
}

func claudePluginInstalled(ctx context.Context, claude, pluginID string) (bool, error) {
	raw, err := exec.CommandContext(ctx, claude, "plugin", "list", "--json").Output()
	if err != nil {
		return false, err
	}
	var plugins []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &plugins); err != nil {
		return false, err
	}
	for _, plugin := range plugins {
		if plugin.ID == pluginID {
			return true, nil
		}
	}
	return false, nil
}

func demoCommand(ctx context.Context, args []string, out, errOut io.Writer) error {
	flags := flag.NewFlagSet(brand.Name+" demo", flag.ContinueOnError)
	flags.SetOutput(errOut)
	reset := flags.Bool("reset", false, "remove the demo and its items")
	dataDir := flags.String("data-dir", "", "data directory")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if !*reset || flags.NArg() != 0 {
		return errors.New("use demo --reset to remove the example board")
	}
	cfg, err := config.LoadFor(*dataDir)
	if err != nil {
		return err
	}
	token, err := localReviewerToken(cfg)
	if errors.Is(err, os.ErrNotExist) {
		_, err := fmt.Fprintln(out, "No demo board to remove.")
		return err
	}
	if err != nil {
		return err
	}
	s, closeDB, err := openBoardService(ctx, cfg)
	if err != nil {
		return err
	}
	defer closeDB()
	removed, err := s.ResetDemo(ctx, board.Bearer(token))
	if err != nil {
		return err
	}
	if removed {
		fmt.Fprintln(out, "Removed the demo board and its items.")
	} else {
		fmt.Fprintln(out, "No demo board to remove.")
	}
	return nil
}
