# Sparq — Claude Code Working Memory

This file is a thin intro, loaded automatically when Claude Code opens in this directory. It orients a fresh session: what Sparq is, where things live, pointers to the plans that hold the actual state logic. It is **not** a state machine. Do not add phase-execution rules, orchestrator steps, or resumption logic here — those belong in the plans (`Plans/phase-plan.md` and `Plans/handoffs/README.md`) so they can evolve without mutating this file.

---

## What Sparq is

Sparq is a greenfield **Go + Rust** rewrite of the WPSD amateur-radio hotspot dashboard (a Pi-Star fork for MMDVM digital-voice hotspots: DMR, D-Star, YSF, P25, NXDN, M17, POCSAG). Target: **Raspberry Pi 4 / 5 / 500** on **Raspberry Pi OS Lite Bookworm 64-bit**. Public GitHub showcase project — NOT a WPSD fork and not coordinated with W0CHP.

### Stack (locked)
- **sparq-web** (Go, unprivileged): HTTP server, HTMX+Alpine+Tailwind v4+daisyUI, SSE live data, `html/template`, `modernc.org/sqlite` (pure-Go, no CGO).
- **sparq-helper** (Rust, root): Unix-socket JSON-RPC daemon. Closed command enum, exhaustive match = privilege firewall. Tokio single-thread.
- **sparq-bootprep** (Rust subcommand of helper, oneshot systemd): firstboot FS expand, GPIO modem reset, NetworkManager WiFi seed.
- **UI:** HTMX + Alpine.js + Tailwind v4 + daisyUI + Lucide + Inter/JetBrains Mono. Dark-first. Schema-driven admin forms.
- **G4KLX daemons** (MMDVMHost, DMRGateway, YSFGateway, etc.): **reused unmodified** — we never patch upstream binaries.

### Non-negotiables
- Trusted-LAN posture. Single optional shared admin password (bcrypt). No multi-user, no RBAC, no JWTs.
- No CAST, no non-Pi SBCs (NanoPi/OrangePi), no Buster/Bullseye.
- No outbound HTTP fetches at install or first-boot. All themes and user.csv defaults embedded in the binary.
- Helper exposes a closed enum of ~25 typed commands — no freeform `bash -c`.
- Config writes are atomic (`tempfile::persist` same-filesystem) and audited.

---

## Where things live

### This repo (`D:\ClaudeProjects\WPSD-Uplift\Sparq\`)
All Sparq code goes here. Repo layout per `Plans/repo-layout.md` in the vault. Currently empty; Phase 1 scaffolds it.

### Obsidian vault (source of truth for planning)
**`D:\obsidian-vaults\wibjibit-vault\Projects\Coding\sparq\`**

| Folder | What's in it |
|---|---|
| `sparq.md` | Hub note — wikilinks to everything |
| `Specs/` | 10 files: scope, FR, NFR, constraints, visual-design-brief, security-posture, release-criteria, browser-support, accessibility-requirements, data-retention |
| `Plans/` | Core: tech-stack, architecture, design-system, api-contracts, privilege-boundary, **phase-plan**, open-questions |
| `Plans/` | Supporting: repo-layout, data-model, threat-model, deployment-and-install, testing-strategy, observability, update-and-rollback, ci-cd, wifi-research |
| `Plans/` | Consolidated reference tables: route-map, daemon-matrix, privilege-traceability, sse-channel-registry, boot-prep-contract |
| `Plans/research-notes/` | 7 notes capturing the legacy WPSD analysis |
| `Plans/handoffs/` | Phase-exit handoff notes land here (empty at start; one per phase) |

**Vault conventions:** `D:\obsidian-vaults\wibjibit-vault\Meta\vault-conventions.md` — kebab-case, no file deletion ever, descriptive wikilinks, frontmatter required. Edit vault files directly with Read/Write/Edit (no CLI).

### Legacy reference (read-only)
**`D:\ClaudeProjects\WPSD-Uplift\`** contains 10 cloned WPSD repos for reference during migration (WPSD-WebCode, WPSD-Configs, WPSD-Scripts, WPSD-Helpers, wpsd-rc_local, etc.). **Never edit these** — they're reference only.

---

## Phase work

All phase-execution state logic (start, resume, status, show, kickoff sequence, resumption, agent decomposition, validation, exit handoff) is defined in `Plans/phase-plan.md` under the **Orchestrator protocol** section. Session-continuation conventions are in `Plans/handoffs/README.md`. Follow those; do not replicate them here.

---

## Project coding conventions (apply once Phase 1 scaffolds the repo)

- **Go:** idiomatic, `gofmt`, `golangci-lint` clean. `internal/` for non-exported packages. Pure-Go only (no CGO) so cross-compile stays trivial.
- **Rust:** `cargo fmt`, `cargo clippy -- -D warnings`. Helper command enum is the privilege boundary — exhaustive `match`, newtype validation at the boundary, no `unwrap()` in socket handlers.
- **Templates:** HTMX-first. Server returns HTML fragments for swap targets. Alpine only for local UI state (toggles, disclosure, client-side sort).
- **No JS bundler.** Tailwind v4 CLI for CSS; Alpine + HTMX loaded from `/assets/` as plain files.
- **Tests:** unit tests live next to code. Integration tests in `test/`. Fixtures (captured MMDVM logs, sample INIs) in `test/fixtures/`.
- **Commits:** Conventional Commits (`feat:`, `fix:`, `refactor:`, `docs:`). Semver on tags.
- **No comments that explain _what_** — code + names do that. Only write a comment for non-obvious _why_.

---

## Quick lookups

- **API surface:** `Plans/api-contracts.md`
- **Which legacy page becomes which Sparq route:** `Plans/route-map.md`
- **Which daemon exposes what:** `Plans/daemon-matrix.md`
- **Which Rust command replaces which sudo:** `Plans/privilege-traceability.md`
- **Which SSE channel feeds which UI:** `Plans/sse-channel-registry.md`
- **What the bootprep unit must do:** `Plans/boot-prep-contract.md`
- **Unresolved questions:** `Plans/open-questions.md`

---

## If something is unclear

1. Check the vault first — hub note at `D:\obsidian-vaults\wibjibit-vault\Projects\Coding\sparq\sparq.md` wikilinks everything.
2. Check the relevant research note in `Plans/research-notes/` — those are the authoritative record of what WPSD actually does today.
3. If still unclear, add it to `Plans/open-questions.md` rather than guessing.
