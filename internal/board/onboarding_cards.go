package board

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
)

const ExamplePostPrompt = "Use the board_post tool to post a sample decision titled “Trying out my board” with two options, a recommendation, and a reason. If decisions are disabled, use board_list to find an enabled kind and post a sample item of that kind."

const (
	routingQuestion = "Which board should agents post to?"
	kindsQuestion   = "Which item kinds should agents use?"
)

func (s *Service) postSetupCard(ctx context.Context, tx *sql.Tx, b boardRecord, step string, p SetupPreferences) (Item, error) {
	return s.postOnBoard(ctx, tx, setupActor, b, setupCard(step, p))
}

func setupCard(step string, p SetupPreferences) PostInput {
	switch step {
	case setupStart:
		return setupDecision("Set up your preferences now?",
			"Choose how your board works. The defaults work out of the box, so you can defer this and come back anytime.",
			"yes", "Start here to see the available settings.",
			Option{ID: "yes", Label: "Yes"}, Option{ID: "hell-yes", Label: "Hell yes"})
	case setupAddress:
		current := "Lazy localhost"
		if p.Address == "domain" {
			current = "Sexy domain"
		}
		return setupDecision("Where should your board open?",
			"Choose the address you’ll use to open the board. Current default: **"+current+"**. If .board appears in the IANA root zone, the local resolver will take precedence on this Mac.",
			"localhost", "It works immediately with no extra setup.",
			Option{ID: "localhost", Label: "Lazy localhost", Summary: p.LocalURL},
			Option{ID: "domain", Label: "Sexy domain", Summary: p.DomainURL + " through puma-dev"})
	case setupRouting:
		names := map[OwnershipMode]string{ProjectMode: "Per project", SessionMode: "Per session", NamedMode: "Named boards only"}
		return setupDecision(routingQuestion,
			"Choose how agents find the board for new items. Current default: **"+names[p.Mode]+"**.",
			"project", "Keep work from the same checkout together.",
			Option{ID: "project", Label: names[ProjectMode], Summary: "Share one board across sessions in a checkout."},
			Option{ID: "session", Label: names[SessionMode], Summary: "Give each registered session its own board."},
			Option{ID: "named", Label: names[NamedMode], Summary: "Share one explicitly named board. Enter its name in the note."})
	case setupOverride:
		current := "Let agents switch boards"
		if !p.AllowOverride {
			current = "Keep agents on their default board"
		}
		return setupDecision("Can agents switch boards?",
			"Choose whether agents can pick another accessible board or create a named board. Current default: **"+current+"**.",
			"allow", "Agents can separate unrelated work when needed.",
			Option{ID: "allow", Label: "Let agents switch boards"}, Option{ID: "fixed", Label: "Keep agents on their default board"})
	case setupKinds:
		return setupDecision(kindsQuestion,
			"Kinds determine which cards agents can post. Current default: **"+strings.Join(p.Kinds, ", ")+"**.",
			"keep", "Keep the current list so existing workflows stay available.",
			Option{ID: "keep", Label: "Keep current kinds"},
			Option{ID: "choose", Label: "Choose kinds", Summary: "Enter a comma-separated list such as decision, fyi, action, todo. To add one custom kind, include its namespace/name, such as local/check."})
	case setupWake:
		current := "Wake Claude"
		if !p.Wake {
			current = "Wait for the next turn"
		}
		return setupDecision("Should an answer wake Claude?",
			"The plugin can wake an idle Claude session when your answer arrives. Current default: **"+current+"**.",
			"wake", "Claude can continue when you answer, even if you leave the terminal idle.",
			Option{ID: "wake", Label: "Wake Claude"}, Option{ID: "wait", Label: "Wait for the next turn"})
	case setupService:
		return setupDecision("Keep the board running after login?",
			"Install a macOS login service so the board is available when you sign in. Choose No to start it yourself when you need it.",
			"yes", "Keep the board available after you log in.",
			Option{ID: "yes", Label: "Yes, keep it running"}, Option{ID: "no", Label: "No, I’ll start it myself"})
	case setupTrial:
		return setupAction("Open Claude and ask it to add something to your board.",
			"Use the project you ran quickstart from. This card closes when an agent posts its first item.",
			ExamplePostPrompt)
	case setupComplete:
		return PostInput{Kind: "fyi", Subject: "You're set up", Body: "Claude can post to your board. Open Decide whenever you’re ready to respond."}
	default:
		panic("unknown setup step: " + step)
	}
}

func setupDecision(subject, body, recommended, reason string, options ...Option) PostInput {
	raw, _ := json.Marshal(Options{Options: options, Recommended: recommended, Reason: reason})
	return PostInput{Kind: "decision", Subject: subject, Body: body, Fields: map[string]json.RawMessage{"options": raw}}
}

func setupAction(subject, body, command string) PostInput {
	fields := map[string]json.RawMessage{"blocking": json.RawMessage("false")}
	if command != "" {
		fields["command"], _ = json.Marshal(command)
	}
	return PostInput{Kind: "action", Subject: subject, Body: body, Fields: fields}
}
