package gitbridge

import "github.com/luthfi/ciel/internal/store"

// Bridge translates between the ciel store and Git remotes via go-git (v0.2).
type Bridge struct {
	Store store.Storer
}

// Fetch downloads objects from a Git remote into the ciel store.
func (b *Bridge) Fetch(remote string) error {
	return store.ErrNotImplemented
}

// Pull fetches and merges a remote branch.
func (b *Bridge) Pull(remote, branch string) error {
	return store.ErrNotImplemented
}

// Push uploads local objects to a Git remote.
func (b *Bridge) Push(remote, branch string) error {
	return store.ErrNotImplemented
}

// Clone creates a new ciel repo from a Git remote URL.
func (b *Bridge) Clone(url, dir string) error {
	return store.ErrNotImplemented
}
