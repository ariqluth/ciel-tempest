package importgit

import "github.com/luthfi/ciel/internal/store"

// Import copies history from an existing `.git` directory into a ciel store (one-way).
func Import(gitDir string, dest store.Storer) error {
	return store.ErrNotImplemented
}
