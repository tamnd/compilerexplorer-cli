package cli

import (
	"errors"

	"github.com/tamnd/compilerexplorer-cli/compilerexplorer"
)

func isNotFound(err error) bool {
	return errors.Is(err, compilerexplorer.ErrNotFound)
}
