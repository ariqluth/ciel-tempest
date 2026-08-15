package store

import (
	"os"
	"path/filepath"
)

const DirName = ".ciel"

// FSStore is the default on-disk `.ciel/` implementation (v0.1 scaffold).
type FSStore struct {
	root       string
	worktree   string
}

// OpenFSStore opens or creates the `.ciel/` directory under worktreeRoot.
func OpenFSStore(worktreeRoot string) (*FSStore, error) {
	abs, err := filepath.Abs(worktreeRoot)
	if err != nil {
		return nil, err
	}
	root := filepath.Join(abs, DirName)
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	return &FSStore{root: root, worktree: abs}, nil
}

func (s *FSStore) Init() error {
	dirs := []string{
		"objects",
		"refs/heads",
		"refs/tags",
		"index",
	}
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(s.root, d), 0o755); err != nil {
			return err
		}
	}
	return nil
}

func (s *FSStore) Open(path string) error {
	s.root = path
	return nil
}

func (s *FSStore) PutObject(typ ObjectType, data []byte) (ObjectID, error) {
	return "", ErrNotImplemented
}

func (s *FSStore) GetObject(id ObjectID) (ObjectType, []byte, error) {
	return "", nil, ErrNotImplemented
}

func (s *FSStore) SetRef(name Ref, id ObjectID) error {
	return ErrNotImplemented
}

func (s *FSStore) GetRef(name Ref) (ObjectID, error) {
	return "", ErrNotImplemented
}

func (s *FSStore) DeleteRef(name Ref) error {
	return ErrNotImplemented
}

func (s *FSStore) ListRefs(prefix string) (map[Ref]ObjectID, error) {
	return nil, ErrNotImplemented
}

func (s *FSStore) ReadIndex() ([]IndexEntry, error) {
	return nil, ErrNotImplemented
}

func (s *FSStore) WriteIndex(entries []IndexEntry) error {
	return ErrNotImplemented
}

func (s *FSStore) WorktreeRoot() string {
	return s.worktree
}

// Root returns the `.ciel/` directory path.
func (s *FSStore) Root() string {
	return s.root
}
