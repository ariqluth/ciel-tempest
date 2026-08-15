# NOTES — ciel project world

## Tools
- **Cursor** — agent chats, grilling, loop-me, ponytail-review, code-review skill
- **Go** — 1.26.5 installed via winget (`GoLang.Go`); on PATH after shell refresh
- **Kitcat** — MIT Go Git porcelain clone; port source for merge/rebase/stash/index
- **go-git** — planned v0.2 for remote transport (not in go.mod yet)
- **GitHub** — repo target `github.com/luthfi/ciel`; Releases for installer
- **GitHub/GitLab** — v0.2 push/pull remotes for *user* repos
- **Inno Setup** — planned Windows installer (after v0.1 slice)

## Project
- **Path:** `C:\Users\luthfi\Projects\ciel`
- **Module / remote:** `github.com/luthfi/ciel`
- **Binary:** `ciel` (AOSC `ciel` collision is Linux-only)
- **Storage:** custom `.ciel/` (not `.git/` on disk)
- Name inspired by **Ciel Tempest**; mascot ASCII/GUI like Amadeus Kurisu = **v2 only** (no art in repo until then)

## Milestones (locked from grilling)
| Version | Scope |
|---------|--------|
| v0.1 | Local porcelain: init, add, commit, status, log, diff, branch, checkout, merge, rebase, stash, config |
| v0.2 | clone, fetch, pull, push, remote, `ciel import` from `.git` |
| v0.3+ | index perf, pack files, optional server |
| **v2 (later)** | Mascot display: ASCII/README + GUI inspired by Ciel Tempest (Amadeus-Kurisu style). **Not now.** |

## Current state (scaffold)
- `ciel init` + `ciel version` implemented
- All other commands return `not implemented`
- `store.Storer` interface + `FSStore` skeleton (dirs only)
- Tests: `TestInitCreatesCielDir`, `TestMissingRepoErrors`
- No commits yet; no CI

## Canonical terms
| Term | Meaning |
|------|---------|
| **Porcelain** | User-facing commands (`ciel add`, `ciel merge`, …) |
| **gitbridge** | go-git layer + object translation for Git remotes |
| **importgit** | One-way import from existing `.git` directory |
| **Brief** | Checkpoint summary — decision-ready, not raw diffs |

## Pain / blockers
- ~~Go not on PATH~~ — resolved (go1.26.5)
- Large port ahead from Kitcat — biggest v0.1 risk

## Windows distribution (locked)
- Installer **+** portable zip; **winget later**
- After `add`/`commit`/`status`/`log` + tests → tag `v0.1.0` → Actions
- Per-user `%LOCALAPPDATA%\Programs\ciel`, user PATH, no UAC
- Inno wizard: license, folder, PATH checkbox
- Unsigned; no auto-update; no git-scm.com clone site
- Spec: `workflows/ciel-windows-distribution.md`

## Review workflow (locked)
- **Trigger:** agent session with uncommitted changes in `ciel`
- **Invocation:** agent proactive before end turn (Q6=B)
- **Scope:** uncommitted diff only (Q8=A)
- **P0 blockers:** Go missing, test/build fail, milestone lie (Q7=B)
- **Brief:** `workflows/.last-brief.md` (5 bullets)
- **Gate:** fix-first on P0 — no v0.1 port until green
