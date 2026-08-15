# Workflow: ciel project review (post-agent session)

## Loop
After each **Cursor agent session** that touches `ciel`: autonomous review (progress + quality + correctness) → **brief** → human checkpoint → **fix-first gate** before more feature work.

## Trigger
**Event** — agent session ends with **file changes** in `C:\Users\luthfi\Projects\ciel`.

**Invocation (locked Q6=B):** agent **proactively** runs this workflow before end turn when `git status --short` is non-empty in the ciel repo. User may also say **"review ciel"** / **`/loop-me review`**.

## Phases (autonomous — push right)

### 1. Snapshot (locked Q8=A)
1. `git status --short` — uncommitted + untracked only.
2. `git diff` — unstaged/staged diff (no three-dot history compare).
3. Do **not** review whole repo or since-last-brief unless user overrides.

### 2. Build & test gate
1. If `go` on PATH: `go test ./...` then `go build -o ciel.exe ./cmd/ciel`.
2. If `go` missing → **P0 blocker**: `Go not installed`.
3. Any test or build failure → **P0 blocker** per failure.

### 3. Progress review (milestone)
Check v0.1 checklist vs code:
- [ ] Object store (`PutObject` / `GetObject`) beyond scaffold
- [ ] Index read/write
- [ ] `add`, `commit`, `status`
- [ ] `log`, `diff`, `branch`, `checkout`
- [ ] `merge`, `rebase`, `stash` (ported from Kitcat)
- [ ] `config`

Mark: **on track** | **behind** | **ahead** + next single task.

### 4. Ponytail pass (over-engineering)
Run ponytail-review lens on **session uncommitted diff** only.
- Output: one line per finding + `net: -N lines` or `Lean already. Ship.`
- **Not a P0 blocker** unless egregious new dependency for trivial work → **P1**.

### 5. Correctness pass (lightweight)
On session diff only:
- Obvious bugs, error handling at trust boundaries
- `Storer` interface misuse
- Tests match behavior
- README/NOTES milestone claims vs code (**milestone lie → P0**)

Severity (locked Q7=B):
| Tag | Meaning | Blocks? |
|-----|---------|---------|
| **P0** | Go missing, test/build fail, milestone lie | **YES — fix first** |
| **P1** | Should fix before next milestone slice | No |
| **P2** | Nice to have | No |

### 6. Write brief (checkpoint input)
Exactly **5 bullets**:

1. **Milestone** — v0.1 status + checklist + on track/behind
2. **Blockers** — P0 list (empty = green)
3. **Diff summary** — 2–3 sentences on uncommitted changes
4. **Next task** — one concrete implementer task
5. **Risk** — top risk this session

Overwrite: `workflows/.last-brief.md`.

## Checkpoint (human-in-the-loop)

**User reads:** 5-bullet brief only (not raw diff).

**Decision (locked Q4=B):**
| Brief shows | Action |
|-------------|--------|
| Any **P0** | **STOP** feature work. Fix. Re-run workflow. |
| No P0, P1 only | May continue; address P1 before next slice. |
| Green | Continue bullet 4 next task. |

Agent does **not** start new v0.1 port work while P0 open.

## Decisions (all locked)
| Question | Answer |
|----------|--------|
| Review scope | Milestone + ponytail + correctness |
| Trigger | Event — post-agent session with diff |
| Invocation | **Agent proactive** before end turn |
| Who reviews | Agent autonomous; human reads brief |
| Gate | Fix first on **P0** |
| Brief | 5 bullets |
| Diff scope | **Uncommitted only** |
| P0 blockers | Go missing, test/build fail, **milestone lie** |

## Out of scope
- GitHub PR / Bugbot
- Full `code-review` skill (no `CODING_STANDARDS.md`)
- Kitcat upstream review

## Implementer checklist
- [x] Workflow spec complete
- [ ] Agent runs proactively on non-empty `git status`
- [ ] Brief written to `workflows/.last-brief.md`
- [ ] P0 gate enforced on feature prompts
