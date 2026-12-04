package api

import (
	"errors"
	"fmt"
	"os"

	"github.com/argus-foundry/takk/internal/board"
)

func themeError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, os.ErrNotExist):
		return board.ErrNotFound
	default:
		return fmt.Errorf("%w: %v", board.ErrInvalid, err)
	}
}
