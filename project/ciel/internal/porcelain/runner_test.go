package porcelain_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/luthfi/ciel/internal/porcelain"
	"github.com/luthfi/ciel/internal/store"
)

func TestInitCreatesCielDir(t *testing.T) {
	dir := t.TempDir()
	if err := porcelain.Execute(dir, []string{"init"}); err != nil {
		t.Fatal(err)
	}
	cielPath := filepath.Join(dir, store.DirName)
	if _, err := os.Stat(cielPath); err != nil {
		t.Fatalf("expected %s: %v", cielPath, err)
	}
	objects := filepath.Join(cielPath, "objects")
	if _, err := os.Stat(objects); err != nil {
		t.Fatalf("expected objects dir: %v", err)
	}
}

func TestHelpPrintsUsage(t *testing.T) {
	dir := t.TempDir()
	if err := porcelain.Execute(dir, []string{"help"}); err != nil {
		t.Fatal(err)
	}
}

func TestMissingRepoErrors(t *testing.T) {
	dir := t.TempDir()
	err := porcelain.Execute(dir, []string{"status"})
	if err == nil {
		t.Fatal("expected error for missing repo")
	}
}
