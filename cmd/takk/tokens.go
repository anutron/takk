package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/brand"
)

var grantNames = map[string]board.Grant{
	"read": board.GrantRead, "post": board.GrantPost, "update": board.GrantUpdate,
	"respond": board.GrantRespond, "create-board": board.GrantCreateBoard, "author-kind": board.GrantAuthorKind,
	"manage-board": board.GrantManageBoard, "inbox": board.GrantInbox, "delegate": board.GrantDelegate,
}

func tokenCommand(ctx context.Context, s *board.Service, args []string, out, errOut io.Writer) error {
	if len(args) == 0 {
		return errors.New("token requires create, list or revoke")
	}
	switch args[0] {
	case "create":
		flags := flag.NewFlagSet(brand.Name+" token create", flag.ContinueOnError)
		flags.SetOutput(errOut)
		role := flags.String("role", "agent", "administrator, integration, agent or human")
		project := flags.String("project", "", "registered project identity")
		session := flags.String("session", "", "registered session identity (required for agents)")
		grants := flags.String("grants", "", "comma-separated grants (read, post, update, respond, create-board, author-kind, manage-board, inbox, delegate)")
		ttl := flags.Duration("ttl", 0, "credential lifetime (zero means no expiry)")
		boardID := flags.Int64("board", 0, "restrict the token to an accessible board")
		if err := flags.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil
			}
			return err
		}
		if flags.NArg() != 1 || *ttl < 0 {
			return errors.New("token create requires a single principal ID after the flags and a nonnegative TTL")
		}
		p := board.Principal{ID: flags.Arg(0), Role: board.Role(*role), Project: *project, Session: *session}
		if *grants == "" {
			switch p.Role {
			case board.Agent:
				p.Grants = board.GrantRead | board.GrantPost | board.GrantUpdate | board.GrantRespond | board.GrantInbox
			case board.Human:
				p.Grants = board.GrantRead | board.GrantRespond
			}
		} else {
			for _, name := range strings.Split(*grants, ",") {
				grant, ok := grantNames[strings.TrimSpace(name)]
				if !ok {
					return errors.New("unknown principal grant")
				}
				p.Grants |= grant
			}
		}
		var expiry time.Time
		if *ttl > 0 {
			expiry = time.Now().Add(*ttl)
		}
		issued, err := s.CreateToken(ctx, p, expiry, *boardID)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, issued.Secret)
		return err
	case "list":
		if len(args) != 1 {
			return errors.New("token list takes no arguments")
		}
		tokens, err := s.Tokens(ctx)
		if err != nil {
			return err
		}
		fmt.Fprintln(out, "TOKEN ID\tPRINCIPAL\tBOARD\tEXPIRES\tSTATUS")
		for _, token := range tokens {
			expiry, status := "-", "active"
			if !token.ExpiresAt.IsZero() {
				expiry = token.ExpiresAt.Format(time.RFC3339)
				if !token.ExpiresAt.After(time.Now()) {
					status = "expired"
				}
			}
			if token.Revoked {
				status = "revoked"
			}
			if _, err := fmt.Fprintf(out, "%s\t%s\t%d\t%s\t%s\n", token.ID, token.PrincipalID, token.BoardID, expiry, status); err != nil {
				return err
			}
		}
		return nil
	case "revoke":
		if len(args) != 2 {
			return errors.New("token revoke requires a token ID")
		}
		return s.RevokeToken(ctx, args[1])
	default:
		return errors.New("token requires create, list or revoke")
	}
}
