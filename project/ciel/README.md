# ciel

Fast, Git-remote-compatible version control CLI written in Go.

`ciel` stores repositories in a custom on-disk format (`.ciel/`) optimized for indexing and queries. Remote sync with GitHub, GitLab, and other Git hosts uses [go-git](https://github.com/go-git/go-git) with a translation layer.

## Status

| Milestone | Scope |
|-----------|-------|
| **v0.1** | Local porcelain: init, add, commit, status, log, diff, branch, checkout, merge, rebase, stash, config |
| **v0.2** | Remote: clone, fetch, pull, push, remote + `ciel import` from an existing Git repo |
| **v0.3+** | Index tuning, pack files, optional server |
| **v2** | Mascot (ASCII / GitHub / GUI) — deferred |

## Architecture

```
cmd/ciel/              CLI entrypoint
internal/porcelain/    User-facing commands (ported from [kitcat](https://github.com/LeeFred3042U/kitcat))
internal/store/        Custom `.ciel/` object store + indexes
internal/gitbridge/    go-git transport + object translation for push/pull
internal/importgit/      One-way import from `.git` directories
```

## Usage

### Git Bash (MINGW64)

Current directory is **not** on PATH. Use a forward slash:

```bash
cd ~/Projects/ciel
go build -o ciel.exe ./cmd/ciel
./ciel.exe help
./ciel.exe init
```

To run `ciel` from any folder (like `git`), add the build dir to PATH. Put this in `~/.bashrc`:

```bash
export PATH="$PATH:/c/Users/luthfi/Projects/ciel"
```

Then `source ~/.bashrc` or open a new Git Bash window. After that:

```bash
ciel help
ciel version
ciel init
```

(`ciel.exe` on PATH is found as `ciel` in Git Bash.)

### PowerShell

```powershell
cd C:\Users\luthfi\Projects\ciel
go build -o ciel.exe ./cmd/ciel
.\ciel.exe help
```

```powershell
# Create a .ciel/ repo in the current folder
.\ciel.exe init

# Or in another folder
.\ciel.exe init C:\path\to\project

.\ciel.exe version
```

`init` writes `.ciel/objects`, `.ciel/refs/heads`, `.ciel/refs/tags`, and `.ciel/index`. Other commands need a `.ciel/` in the working directory.

### Planned (not implemented — they print an error)

Local (v0.1), Git-like names:

```text
ciel add .
ciel commit -m "message"
ciel status
ciel log
ciel diff
ciel branch
ciel checkout <name>
ciel merge <branch>
ciel rebase <base>
ciel stash
```

Remote (v0.2): `clone`, `fetch`, `pull`, `push`, `remote`, `import`.

Windows installer (`Ciel-Setup.exe` + PATH) comes **after** `add` / `commit` / `status` / `log` work. Until then, use the built `ciel.exe` as above.

## Distribution (planned, after v0.1 slice)

Windows only: GitHub Release with **Inno Setup** (`Ciel-Setup-<ver>.exe`) and a portable zip. Per-user install, PATH optional. See `workflows/ciel-windows-distribution.md`.

## Build

```bash
go build -o ciel ./cmd/ciel
```

## License

MIT
