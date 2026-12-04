package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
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
	"strconv"
	"syscall"
	"time"

	"github.com/argus-foundry/takk/internal/brand"
	"github.com/argus-foundry/takk/internal/config"
	"golang.org/x/sys/unix"
)

const (
	serverPIDFile  = "server.pid"
	serverLogFile  = "server.log"
	controlPath    = "/_local/stop"
	instanceHeader = "X-Board-Instance"
)

type serverRecord struct {
	PID    int    `json:"pid"`
	Origin string `json:"origin"`
	Key    string `json:"key"`
	Config string `json:"config"`
}

func configDigest(cfg config.Config) string {
	cfg.DataDir = ""
	cfg.Board = config.Ownership{Namespace: cfg.Board.Namespace}
	cfg.Kinds = nil
	cfg.Setup = config.Setup{}
	raw, _ := json.Marshal(cfg)
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

func (record serverRecord) instance() string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(record.Key)))
}

func (record serverRecord) install(mux *http.ServeMux, stop context.CancelFunc) {
	mux.HandleFunc("POST "+controlPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+record.Key)) != 1 {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		stop()
	})
}

func openPrivate(path string, flags int) (*os.File, error) {
	fd, err := unix.Open(path, flags|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0600)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(fd), path)
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm() != 0600 {
		file.Close()
		return nil, fmt.Errorf("%s must be a private regular file (mode 0600)", path)
	}
	return file, nil
}

func lockFile(ctx context.Context, path string, wait bool) (*os.File, error) {
	file, err := openPrivate(path, unix.O_RDWR|unix.O_CREAT)
	if err != nil {
		return nil, err
	}
	for {
		err = unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB)
		if err == nil {
			return file, nil
		}
		if !errors.Is(err, unix.EWOULDBLOCK) {
			file.Close()
			return nil, err
		}
		if !wait {
			file.Close()
			return nil, nil
		}
		select {
		case <-ctx.Done():
			file.Close()
			return nil, ctx.Err()
		case <-time.After(25 * time.Millisecond):
		}
	}
}

func registerServer(cfg config.Config, origin string) (serverRecord, error) {
	record := serverRecord{PID: os.Getpid(), Origin: origin, Key: rand.Text(), Config: configDigest(cfg)}
	raw, err := json.Marshal(record)
	if err != nil {
		return serverRecord{}, err
	}
	root, err := os.OpenRoot(cfg.DataDir)
	if err != nil {
		return serverRecord{}, err
	}
	defer root.Close()
	if err := writePrivateFile(root, serverPIDFile, ".pid-"+strconv.Itoa(record.PID), string(raw)+"\n"); err != nil {
		return serverRecord{}, err
	}
	return record, nil
}

func readServer(dir string) (serverRecord, error) {
	file, err := openPrivate(filepath.Join(dir, serverPIDFile), unix.O_RDONLY)
	if err != nil {
		return serverRecord{}, err
	}
	defer file.Close()
	var record serverRecord
	if err := json.NewDecoder(io.LimitReader(file, 4096)).Decode(&record); err != nil {
		return serverRecord{}, errors.New("invalid server PID file")
	}
	origin, err := url.Parse(record.Origin)
	if err != nil || (origin.Scheme != "http" && origin.Scheme != "https") || origin.Hostname() != "127.0.0.1" ||
		origin.Port() == "" || origin.User != nil || origin.RequestURI() != "/" || origin.Fragment != "" ||
		record.PID <= 0 || len(record.Key) < 26 || len(record.Config) != 64 {
		return serverRecord{}, errors.New("invalid server PID file")
	}
	return record, nil
}

var localClient = &http.Client{
	Timeout:       time.Second,
	Transport:     &http.Transport{},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func (record serverRecord) request(ctx context.Context, method, path string) error {
	req, err := http.NewRequestWithContext(ctx, method, record.Origin+path, nil)
	if err != nil {
		return err
	}
	if method == http.MethodPost {
		req.Header.Set("Authorization", "Bearer "+record.Key)
	}
	res, err := localClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNoContent || (path == "/healthz" && res.Header.Get(instanceHeader) != record.instance()) {
		return errors.New("local server did not confirm its identity")
	}
	return nil
}

func managedServer(ctx context.Context, dir string) (serverRecord, bool, error) {
	lock, err := lockFile(ctx, filepath.Join(dir, "serve.lock"), false)
	if errors.Is(err, os.ErrNotExist) {
		return serverRecord{}, false, nil
	}
	if err != nil {
		return serverRecord{}, false, err
	}
	if lock != nil {
		lock.Close()
		return serverRecord{}, false, nil
	}
	record, err := readServer(dir)
	return record, true, err
}

func ensureServer(ctx context.Context, cfg config.Config) (serverRecord, bool, error) {
	_, running, err := managedServer(ctx, cfg.DataDir)
	if err != nil && !running {
		return serverRecord{}, false, err
	}
	var exited <-chan error
	logPath := filepath.Join(cfg.DataDir, serverLogFile)
	if !running {
		binary, err := os.Executable()
		if err != nil {
			return serverRecord{}, false, err
		}
		log, err := openPrivate(logPath, unix.O_WRONLY|unix.O_CREAT|unix.O_APPEND)
		if err != nil {
			return serverRecord{}, false, err
		}
		defer log.Close()
		cmd := exec.Command(binary, "serve")
		cmd.Env = append(os.Environ(), brand.EnvPrefix()+"DATA_DIR="+cfg.DataDir)
		cmd.Stdout, cmd.Stderr = log, log
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		if err := cmd.Start(); err != nil {
			return serverRecord{}, false, err
		}
		wait := make(chan error, 1)
		go func() { wait <- cmd.Wait() }()
		exited = wait
	}
	ready, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	for {
		record, err := readServer(cfg.DataDir)
		if err == nil && record.request(ready, http.MethodGet, "/healthz") == nil {
			if record.Config != configDigest(cfg) {
				return serverRecord{}, false, fmt.Errorf("server is using earlier settings. Run %s stop, then rerun quickstart", brand.Name)
			}
			return record, !running, nil
		}
		select {
		case <-ready.Done():
			return serverRecord{}, false, fmt.Errorf("server did not become healthy. Check %s", logPath)
		case <-exited:
			// A foreground serve can win the listener race. Check for its
			// runtime record before reporting a startup failure.
			record, active, err := managedServer(ready, cfg.DataDir)
			if err == nil && active && record.Config == configDigest(cfg) && record.request(ready, http.MethodGet, "/healthz") == nil {
				return record, false, nil
			}
			return serverRecord{}, false, fmt.Errorf("server exited during startup. Check %s", logPath)
		case <-time.After(30 * time.Millisecond):
		}
	}
}

func lifecycleCommand(ctx context.Context, name string, args []string, out, errOut io.Writer) error {
	flags := flag.NewFlagSet(brand.Name+" "+name, flag.ContinueOnError)
	flags.SetOutput(errOut)
	dataDir := flags.String("data-dir", "", "data directory")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("%s takes no positional arguments", name)
	}
	dir, err := config.DataDir(*dataDir)
	if err != nil {
		return err
	}
	lock, err := lockFile(ctx, filepath.Join(dir, "quickstart.lock"), true)
	if errors.Is(err, os.ErrNotExist) {
		_, err = fmt.Fprintln(out, "Server is stopped.")
		return err
	}
	if err != nil {
		return err
	}
	defer lock.Close()
	record, active, err := managedServer(ctx, dir)
	if err != nil {
		return fmt.Errorf("could not identify the local server: %w", err)
	}
	if !active {
		_, err := fmt.Fprintln(out, "Server is stopped.")
		return err
	}
	if err := record.request(ctx, http.MethodGet, "/healthz"); err != nil {
		return fmt.Errorf("server is active but not healthy: %w", err)
	}
	if name == "status" {
		_, err := fmt.Fprintf(out, "Server is running at %s (PID %d).\n", record.Origin, record.PID)
		return err
	}
	if err := record.request(ctx, http.MethodPost, controlPath); err != nil {
		return fmt.Errorf("could not stop the local server: %w", err)
	}
	wait, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	stopped, err := lockFile(wait, filepath.Join(dir, "serve.lock"), true)
	if err != nil {
		return fmt.Errorf("waiting for server shutdown: %w", err)
	}
	stopped.Close()
	_, err = fmt.Fprintln(out, "Server stopped.")
	return err
}
