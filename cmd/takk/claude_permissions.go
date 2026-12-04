package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/argus-foundry/takk/internal/brand"
	"github.com/mattn/go-isatty"
)

const claudeBoardRule = "mcp__plugin_" + brand.Name + "_" + brand.Name + "__*"
const claudePermissionReceipt = "." + brand.Name + "-mcp-permission"

func offerClaudePermission(ctx context.Context, in *os.File, out io.Writer, fromSkill bool, interactive bool) error {
	return manageClaudePermission(ctx, false, func() string {
		if fromSkill {
			fmt.Fprintln(out, "Board tool permission: awaiting your choice.")
			return ""
		}
		if !interactive || !isatty.IsTerminal(in.Fd()) {
			fmt.Fprintf(out, "To approve only the board MCP tools later, run %s claude-permissions allow.\n", brand.Name)
			return ""
		}
		fmt.Fprintf(out, "Allow Claude Code to use the board MCP tools without asking each time? [Y/n] ")
		answer, err := bufio.NewReader(in).ReadString('\n')
		if err != nil {
			return ""
		}
		switch strings.ToLower(strings.TrimSpace(answer)) {
		case "", "y", "yes":
			return "allow"
		case "n", "no":
			return "decline"
		default:
			return ""
		}
	})
}

func claudePermissionCommand(ctx context.Context, args []string) error {
	if len(args) != 1 || (args[0] != "allow" && args[0] != "decline") {
		return fmt.Errorf("usage: %s claude-permissions allow|decline", brand.Name)
	}
	return manageClaudePermission(ctx, false, func() string { return args[0] })
}

func claudeConfigDir() (string, error) {
	dir := os.Getenv("CLAUDE_CONFIG_DIR")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".claude")
	}
	return filepath.Abs(dir)
}

func manageClaudePermission(ctx context.Context, remove bool, choose func() string) error {
	dir, err := claudeConfigDir()
	if err != nil {
		return err
	}
	return manageClaudePermissionIn(ctx, dir, remove, choose)
}

func manageClaudePermissionIn(ctx context.Context, dir string, remove bool, choose func() string) error {
	if remove {
		if _, err := os.Lstat(filepath.Join(dir, claudePermissionReceipt)); errors.Is(err, os.ErrNotExist) {
			return nil
		} else if err != nil {
			return err
		}
	} else {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
	}
	lock, err := lockFile(ctx, filepath.Join(dir, claudePermissionReceipt+".lock"), true)
	if remove && errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer lock.Close()
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	receipt, err := root.ReadFile(claudePermissionReceipt)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if len(receipt) > 0 {
		if !remove {
			return nil
		}
		if string(receipt) == "managed\n" {
			settings, err := readClaudeSettings(dir)
			if err != nil {
				return err
			}
			if i := slices.Index(settings.allow, claudeBoardRule); i >= 0 {
				if err := settings.writeAllow(slices.Delete(settings.allow, i, i+1)); err != nil {
					return err
				}
			}
		}
		return root.Remove(claudePermissionReceipt)
	}
	if remove {
		return nil
	}
	settings, err := readClaudeSettings(dir)
	if err != nil || slices.Contains(settings.allow, claudeBoardRule) {
		return err
	}
	switch choose() {
	case "decline":
		return writePrivateFile(root, claudePermissionReceipt, ".permission-"+rand.Text(), "declined\n")
	case "allow":
		// Reload after the prompt in case settings were edited while waiting.
		settings, err = readClaudeSettings(dir)
		if err != nil || slices.Contains(settings.allow, claudeBoardRule) {
			return err
		}
		if err := writePrivateFile(root, claudePermissionReceipt, ".permission-"+rand.Text(), "managed\n"); err != nil {
			return err
		}
		if err := settings.writeAllow(append(settings.allow, claudeBoardRule)); err != nil {
			return errors.Join(err, root.Remove(claudePermissionReceipt))
		}
	}
	return nil
}

type claudeSettings struct {
	path        string
	document    map[string]json.RawMessage
	permissions map[string]json.RawMessage
	allow       []string
}

func readClaudeSettings(dir string) (claudeSettings, error) {
	settings := claudeSettings{
		path: filepath.Join(dir, "settings.json"), document: make(map[string]json.RawMessage),
		permissions: make(map[string]json.RawMessage), allow: []string{},
	}
	if _, err := os.Lstat(settings.path); errors.Is(err, os.ErrNotExist) {
		return settings, nil
	} else if err != nil {
		return settings, err
	}
	path, err := filepath.EvalSymlinks(settings.path)
	if err != nil {
		return settings, err
	}
	settings.path = path
	raw, err := os.ReadFile(path)
	if err != nil {
		return settings, err
	}
	if json.Unmarshal(raw, &settings.document) != nil || settings.document == nil {
		return settings, errors.New("Claude settings.json must contain a JSON object")
	}
	if permissions, ok := settings.document["permissions"]; ok {
		if json.Unmarshal(permissions, &settings.permissions) != nil || settings.permissions == nil {
			return settings, errors.New("Claude permissions must contain a JSON object")
		}
	}
	if allow, ok := settings.permissions["allow"]; ok {
		if json.Unmarshal(allow, &settings.allow) != nil || settings.allow == nil {
			return settings, errors.New("Claude permissions.allow must contain a JSON string array")
		}
	}
	return settings, nil
}

func (s claudeSettings) writeAllow(allow []string) error {
	s.permissions["allow"], _ = json.Marshal(allow)
	s.document["permissions"], _ = json.Marshal(s.permissions)
	contents, err := json.MarshalIndent(s.document, "", "  ")
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(filepath.Dir(s.path))
	if err != nil {
		return err
	}
	defer root.Close()
	return writePrivateFile(root, filepath.Base(s.path), ".settings-"+rand.Text(), string(contents)+"\n")
}
