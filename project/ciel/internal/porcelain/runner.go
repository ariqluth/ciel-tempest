package porcelain

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/luthfi/ciel/internal/store"
)

const usage = `ciel — Git-remote-compatible version control

Usage:
  ciel <command> [args]

Works now:
  init [dir]     Create a .ciel/ repository (cwd if dir omitted)
  version        Print version
  help           Show this text

Not implemented yet (v0.1 local):
  add, commit, status, log, diff, show
  branch, checkout, merge, rebase, stash, reset, tag, config

Not implemented yet (v0.2 remote):
  clone, fetch, pull, push, remote, import

Typical v0.1 flow (once implemented):
  ciel init
  ciel add .
  ciel commit -m "message"
  ciel status
  ciel log
`

// Execute runs a porcelain command. Handles `init` before opening an existing repo.
func Execute(workDir string, args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Print(usage)
		return nil
	}
	if args[0] == "init" {
		return initRepo(workDir, args[1:])
	}
	if args[0] == "version" || args[0] == "--version" || args[0] == "-V" {
		fmt.Println("ciel dev (v0.1 scaffold)")
		return nil
	}

	runner, err := openRepo(workDir)
	if err != nil {
		return err
	}
	return runner.run(args)
}

func openRepo(workDir string) (*Runner, error) {
	if workDir == "" {
		workDir, _ = os.Getwd()
	}
	cielPath := filepath.Join(workDir, store.DirName)
	if _, err := os.Stat(cielPath); err != nil {
		return nil, fmt.Errorf("not a ciel repository (or any parent up to mount point)")
	}
	st, err := store.OpenFSStore(workDir)
	if err != nil {
		return nil, err
	}
	return &Runner{WorkDir: st.WorktreeRoot(), Store: st}, nil
}

func initRepo(workDir string, args []string) error {
	if workDir == "" {
		workDir, _ = os.Getwd()
	}
	if len(args) > 0 {
		workDir = args[0]
	}
	st, err := store.OpenFSStore(workDir)
	if err != nil {
		return err
	}
	if err := st.Init(); err != nil {
		return err
	}
	fmt.Printf("Initialized empty ciel repository in %s/%s\n", workDir, store.DirName)
	return nil
}

// Runner executes porcelain subcommands against an open repository.
type Runner struct {
	WorkDir string
	Store   store.Storer
}

func (r *Runner) run(args []string) error {
	cmd := args[0]
	rest := args[1:]

	switch cmd {
	case "add", "commit", "status", "log", "diff", "show",
		"branch", "checkout", "merge", "rebase", "stash", "reset", "tag",
		"remote", "fetch", "pull", "push", "clone", "config", "import":
		_ = rest
		return fmt.Errorf("ciel %s: %w (see README milestones)", cmd, store.ErrNotImplemented)
	default:
		return fmt.Errorf("unknown command: %s", cmd)
	}
}
