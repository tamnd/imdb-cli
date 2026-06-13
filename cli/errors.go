package cli

import (
	"errors"

	"github.com/tamnd/imdb-cli/imdb"
)

func isNotFound(err error) bool {
	return errors.Is(err, imdb.ErrNotFound)
}
