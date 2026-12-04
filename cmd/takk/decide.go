package main

import (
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
	"strconv"
	"time"

	"github.com/argus-foundry/takk/internal/api"
	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/brand"
	"github.com/argus-foundry/takk/internal/config"
)

func init() {
	mounts = append(mounts, func(mux *http.ServeMux, service *board.Service) error {
		api.Mount(mux, service)
		return nil
	})
}

func decideCommand(ctx context.Context, cfg config.Config, args []string, out, errOut io.Writer) error {
	tokenEnv := brand.EnvPrefix() + "TOKEN"
	flags := flag.NewFlagSet(brand.Name+" decide", flag.ContinueOnError)
	flags.SetOutput(errOut)
	principal := flags.String("principal", "", "registered human for an administrator-issued ticket")
	publicOrigin := flags.String("origin", "", "HTTPS origin of a hosted service")
	flags.Usage = func() {
		fmt.Fprintf(errOut, "Usage: %s decide [-principal id] [-origin https://host] board-id [board-id ...]\n", brand.Name)
		fmt.Fprintf(errOut, "Prints a one-time review URL using the credential in %s.\n", tokenEnv)
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() < 1 || flags.NArg() > board.MaxReviewBoards {
		return fmt.Errorf("provide between 1 and %d board IDs", board.MaxReviewBoards)
	}
	var ids []int64
	for _, arg := range flags.Args() {
		id, err := strconv.ParseInt(arg, 10, 64)
		if err != nil || id <= 0 {
			return errors.New("board IDs must be positive integers")
		}
		ids = append(ids, id)
	}
	token := os.Getenv(tokenEnv)
	if token == "" && *publicOrigin == "" && cfg.Listen == "127.0.0.1" && *principal == "" {
		link, err := localReviewLink(ctx, cfg, ids, 0)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, link)
		return err
	}
	if token == "" {
		return fmt.Errorf("run %s quickstart for local review, or set %s to a human credential or an administrator credential with -principal", brand.Name, tokenEnv)
	}
	origin := url.URL{Scheme: "http", Host: cfg.Address()}
	if *publicOrigin != "" {
		hosted, err := url.Parse(*publicOrigin)
		if err != nil || hosted.Scheme != "https" || hosted.Hostname() == "" || hosted.User != nil ||
			hosted.Path != "" || hosted.RawQuery != "" || hosted.ForceQuery || hosted.Fragment != "" {
			return errors.New("provide an HTTPS origin without a path, query or credentials")
		}
		origin = *hosted
	} else if cfg.TLSCertFile != "" {
		origin.Scheme = "https"
	}
	link, err := mintReviewURL(ctx, origin, token, *principal, ids)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, link)
	return err
}

func mintReviewURL(ctx context.Context, origin url.URL, token, principal string, ids []int64) (string, error) {
	input := struct {
		Principal string  `json:"principal_id,omitempty"`
		Boards    []int64 `json:"board_ids"`
	}{Principal: principal, Boards: ids}
	body, err := json.Marshal(input)
	if err != nil {
		return "", err
	}
	endpoint := origin.JoinPath("/api/v1/human-tickets")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("could not mint review ticket (%s)", res.Status)
	}
	var ticket struct {
		Ticket string `json:"ticket"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&ticket); err != nil || len(ticket.Ticket) != 43 {
		return "", errors.New("service returned an invalid review ticket")
	}
	return reviewURL(origin, ticket.Ticket, ids), nil
}

func reviewURL(origin url.URL, ticket string, ids []int64) string {
	origin.Path = "/decide"
	if len(ids) == 1 {
		origin.RawQuery = url.Values{"board": {strconv.FormatInt(ids[0], 10)}}.Encode()
	}
	origin.Fragment = url.Values{"ticket": {ticket}}.Encode()
	return origin.String()
}
