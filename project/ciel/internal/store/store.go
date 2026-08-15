package store

import (
	"errors"
	"io"
)

// ErrNotImplemented is returned by scaffold methods until v0.1 lands.
var ErrNotImplemented = errors.New("not implemented")

// ObjectType mirrors Git object kinds for wire translation.
type ObjectType string

const (
	TypeBlob   ObjectType = "blob"
	TypeTree   ObjectType = "tree"
	TypeCommit ObjectType = "commit"
	TypeTag    ObjectType = "tag"
)

// ObjectID is a content-addressed identifier in the ciel store.
type ObjectID string

// Ref names a branch, tag, or symbolic ref (e.g. HEAD).
type Ref string

// CommitMeta is the metadata stored for a commit object.
type CommitMeta struct {
	Tree      ObjectID
	Parents   []ObjectID
	Author    string
	Committer string
	Message   string
}

// TreeEntry is one path inside a tree object.
type TreeEntry struct {
	Name string
	Mode string
	Type ObjectType
	ID   ObjectID
}

// Storer is the custom `.ciel/` backend. Porcelain and gitbridge depend on this
// interface instead of Git's on-disk layout.
type Storer interface {
	Init() error
	Open(path string) error

	PutObject(typ ObjectType, data []byte) (ObjectID, error)
	GetObject(id ObjectID) (ObjectType, []byte, error)

	SetRef(name Ref, id ObjectID) error
	GetRef(name Ref) (ObjectID, error)
	DeleteRef(name Ref) error
	ListRefs(prefix string) (map[Ref]ObjectID, error)

	// Index is the staging area (porcelain add/status/commit).
	ReadIndex() ([]IndexEntry, error)
	WriteIndex(entries []IndexEntry) error

	// Working tree paths relative to repo root.
	WorktreeRoot() string
}

// IndexEntry is one staged path in the index.
type IndexEntry struct {
	Path string
	Mode string
	ID   ObjectID
}

// ObjectReader streams large object payloads.
type ObjectReader interface {
	Type() ObjectType
	Size() int64
	io.Reader
}
