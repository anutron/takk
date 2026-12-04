package mcp

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/argus-foundry/takk/internal/board"
	"github.com/argus-foundry/takk/internal/theme"
)

type ThemeTools struct {
	Store    theme.Store
	Activate func(context.Context, string) error
}

type themeSchema struct {
	Builtins   []theme.Builtin   `json:"builtins"`
	Tokens     []theme.Token     `json:"tokens"`
	FontStacks map[string]string `json:"font_stacks"`
	Format     string            `json:"format"`
}

type themeSource struct {
	TOML string `json:"toml" jsonschema:"The complete theme TOML with name, extends, and a sparse tokens table."`
}

type themeValidation struct {
	Valid    bool                    `json:"valid"`
	Errors   []string                `json:"errors,omitempty"`
	Warnings []theme.ContrastWarning `json:"warnings,omitempty"`
}

type themeInstall struct {
	Name     string `json:"name" jsonschema:"Stable file stem, using lowercase letters, digits, and hyphens."`
	TOML     string `json:"toml" jsonschema:"The complete theme TOML to install."`
	Replace  bool   `json:"replace,omitempty" jsonschema:"Allow replacing the existing theme with this file stem."`
	Activate bool   `json:"activate,omitempty" jsonschema:"Use the new theme as this service's saved appearance."`
}

type themeInstallation struct {
	Theme           theme.Custom `json:"theme"`
	Activated       bool         `json:"activated"`
	ActivationError string       `json:"activation_error,omitempty"`
}

type themeListing struct {
	Builtins []theme.Builtin `json:"builtins"`
	Custom   []theme.Custom  `json:"custom"`
}

func addThemeTools(server toolServer, service *board.Service, tools *ThemeTools) {
	addTool(server, "theme_schema", "Read the built-in styles and the current theme token reference.", func(context.Context, board.Credential, struct{}) (themeSchema, error) {
		return themeSchema{theme.Builtins(), theme.Tokens(), theme.Fonts(),
			"TOML with a display name, extends naming a built-in style, and a [tokens] table of string overrides. Unset tokens inherit."}, nil
	})
	addTool(server, "theme_validate", "Validate theme TOML and report contrast warnings without writing a file.", func(_ context.Context, _ board.Credential, input themeSource) (themeValidation, error) {
		entry, err := theme.Parse(input.TOML)
		if err != nil {
			return themeValidation{Errors: []string{err.Error()}}, nil
		}
		return themeValidation{Valid: true, Warnings: entry.Warnings}, nil
	})
	addTool(server, "theme_list", "List built-in styles and installed custom themes for this service.", func(context.Context, board.Credential, struct{}) (themeListing, error) {
		return themeListing{theme.Builtins(), tools.Store.List()}, nil
	})
	addTool(server, "theme_install", "Install a validated theme. Replace an existing theme or activate it only when requested.", func(ctx context.Context, cred board.Credential, input themeInstall) (themeInstallation, error) {
		p, err := service.Authenticate(ctx, cred)
		if err != nil {
			return themeInstallation{}, err
		}
		if p.Role != board.Administrator && (p.Role != board.Agent || p.Grants&board.GrantUpdate == 0) {
			return themeInstallation{}, board.ErrForbidden
		}
		unrestricted, err := service.MatchesUnrestrictedCredential(ctx, cred, p)
		if err != nil {
			return themeInstallation{}, err
		}
		if !unrestricted {
			return themeInstallation{}, board.ErrForbidden
		}
		entry, err := tools.Store.Install(input.Name, input.TOML, input.Replace)
		if err != nil {
			if errors.Is(err, theme.ErrThemeExists) {
				return themeInstallation{}, fmt.Errorf("%w: %v", board.ErrConflict, err)
			}
			var pathError *os.PathError
			if errors.As(err, &pathError) {
				return themeInstallation{}, err
			}
			return themeInstallation{}, fmt.Errorf("%w: %v", board.ErrInvalid, err)
		}
		result := themeInstallation{Theme: entry}
		if input.Activate {
			if err := tools.Activate(ctx, entry.ID); err != nil {
				result.ActivationError = "Theme installed, but the service could not save it as the active preference."
			} else {
				result.Activated = true
			}
		}
		return result, nil
	})
}
