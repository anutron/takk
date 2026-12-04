package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/brand"
)

var pumaSuffix = regexp.MustCompile(`(?i)^[a-z0-9][a-z0-9.-]*$`)

func (env setupEnvironment) configurePuma(port int) error {
	home, err := env.home()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, ".puma-dev")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	// Replace the entry atomically without following a mapping-file symlink.
	return writePrivateFile(root, brand.Name, ".setup-"+strconv.Itoa(os.Getpid()), strconv.Itoa(port)+"\n")
}

func (env setupEnvironment) pumaCommands() (board.SetupDomainCommands, error) {
	var commands board.SetupDomainCommands
	home, err := env.home()
	if err != nil {
		return commands, err
	}
	_, suffix, _ := strings.Cut(brand.DomainHost, ".")
	plist := filepath.Join(home, "Library", "LaunchAgents", "io.puma.dev.plist")
	endings, err := pumaEndings(plist)
	if err != nil {
		return commands, err
	}
	handlesDomain := slices.Contains(endings, suffix)
	_, resolveErr := os.Stat(filepath.Join(env.resolverDir, suffix))
	if resolveErr != nil && !errors.Is(resolveErr, os.ErrNotExist) {
		return commands, resolveErr
	}
	findPuma := env.findPuma
	if findPuma == nil {
		findPuma = findPumaOnPath
	}
	if findPuma() != nil {
		commands.Install = "brew install puma-dev"
	}
	if !handlesDomain {
		endings = append(endings, suffix)
	}
	list := strings.Join(endings, ":")
	if resolveErr != nil {
		commands.Resolver = "sudo puma-dev -setup -d " + list
	}
	if !handlesDomain {
		commands.Launch = "puma-dev -install -d " + list
	}
	return commands, nil
}

func findPumaOnPath() error {
	_, err := exec.LookPath("puma-dev")
	if err == nil {
		return nil
	}
	// A login service need not inherit the terminal's Homebrew PATH.
	for _, path := range []string{"/opt/homebrew/bin/puma-dev", "/usr/local/bin/puma-dev"} {
		if _, lookupErr := exec.LookPath(path); lookupErr == nil {
			return nil
		}
	}
	return err
}

func pumaEndings(path string) ([]string, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return []string{"test"}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	args, err := plistArguments(xml.NewDecoder(io.LimitReader(f, 1<<20)))
	if err != nil {
		return nil, fmt.Errorf("read puma-dev launch arguments: %w", err)
	}
	var endings []string
	for i, arg := range args {
		value, flag := strings.CutPrefix(arg, "-d=")
		if arg == "-d" && i+1 < len(args) {
			value, flag = args[i+1], true
		}
		if flag {
			for _, suffix := range strings.Split(value, ":") {
				if !pumaSuffix.MatchString(suffix) {
					return nil, errors.New("invalid suffix in the puma-dev launch arguments")
				}
				suffix = strings.ToLower(suffix)
				if !slices.Contains(endings, suffix) {
					endings = append(endings, suffix)
				}
			}
		}
	}
	if len(endings) == 0 {
		endings = []string{"test"}
	}
	return endings, nil
}

func plistArguments(d *xml.Decoder) ([]string, error) {
	for {
		token, err := d.Token()
		if err != nil {
			return nil, err
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "key" {
			continue
		}
		var key string
		if err := d.DecodeElement(&key, &start); err != nil {
			return nil, err
		}
		if key == "ProgramArguments" {
			var list struct {
				Args []string `xml:"string"`
			}
			err := d.Decode(&list)
			return list.Args, err
		}
	}
}
