# Workflow: Windows distribution (Git-style installer)

## Loop
After v0.1 **local slice** is green: tag → GitHub Actions builds **Inno Setup** installer + portable zip → GitHub Release. Humans download like Git for Windows; **winget later**.

## Trigger
**Event** — git tag `v*.*.*` pushed to `github.com/luthfi/ciel`, **and** gate below is met.

## Gate (do not start this workflow early)
- `ciel add`, `commit`, `status`, `log` implemented
- `go test ./...` green
- Then tag `v0.1.0` (merge/rebase/stash may still be later)

## What ships
| Artifact | Role |
|----------|------|
| `Ciel-Setup-<ver>.exe` | Inno Setup wizard (per-user) |
| `ciel_windows_amd64.zip` | Portable: `ciel.exe` + LICENSE |

## Installer behavior (locked)
- Engine: **Inno Setup** (same family as Git for Windows)
- Dir: `%LOCALAPPDATA%\Programs\ciel`
- No admin / no UAC
- Wizard: MIT license, install folder, checkbox **Add ciel to PATH** (user PATH)
- Uninstaller via Windows Apps
- **Unsigned** (SmartScreen warning OK until real users)
- **No** auto-update, Git Bash, GUI, file associations, website like git-scm.com

## CI (when gate met)
1. `go build -o ciel.exe ./cmd/ciel` (windows/amd64)
2. Compile `installer/ciel.iss` → `Ciel-Setup-<ver>.exe`
3. Zip `ciel.exe` + `LICENSE`
4. Upload both to GitHub Release for that tag

## Later (not this workflow)
- PR to `microsoft/winget-pkgs` (`Ciel.Ciel` or `luthfi.ciel`)
- Authenticode signing
- `winget upgrade`

## Out of scope
- Linux/macOS packages
- Sparkle / `ciel update`
- Building installer before add/commit/status/log
