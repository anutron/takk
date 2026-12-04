package reviewlaunch

import (
	"context"
	_ "embed"
	"log"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed reuse.applescript
var reuseScript string

var deniedOnce sync.Once

// Open opens a review link from a local interactive session.
func Open(ctx context.Context, link string) bool {
	var program string
	switch runtime.GOOS {
	case "darwin":
		if os.Getenv("SSH_CONNECTION") != "" {
			return false
		}
		if reuse(ctx, link, runScript) {
			return true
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

func reuse(ctx context.Context, link string, run func(context.Context, string, string) (string, error)) bool {
	target, err := url.Parse(link)
	if err != nil || target.Hostname() == "" || target.User != nil || target.EscapedPath() != "/decide" ||
		(target.Scheme != "http" && target.Scheme != "https") {
		return false
	}
	fragment, err := url.ParseQuery(target.Fragment)
	if err != nil || fragment.Get("ticket") == "" {
		return false
	}
	// The existing document keeps its query. Pass the new query in the
	// fragment so the page can replace the selection without reloading.
	fragment.Set("launch", target.RawQuery)
	page := target.Scheme + "://" + target.Host + target.EscapedPath()
	ctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	result, err := run(ctx, page, "#"+fragment.Encode())
	if err != nil || ctx.Err() != nil {
		return false
	}
	switch strings.TrimSpace(result) {
	case "reused":
		return true
	case "denied":
		deniedOnce.Do(func() { log.Print("Browser automation denied. Using the normal opener.") })
	}
	return false
}

func runScript(ctx context.Context, page, fragment string) (string, error) {
	cmd := exec.CommandContext(ctx, "/usr/bin/osascript", "-", page, fragment)
	cmd.Stdin = strings.NewReader(reuseScript)
	out, err := cmd.Output()
	return string(out), err
}
