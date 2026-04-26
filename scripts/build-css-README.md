# build-css.sh — CSS build pipeline

## What this does

Regenerates `assets/css/dist/sparq.css` from `assets/css/input.css` using
the **Tailwind v4 CLI** (`@tailwindcss/cli`). The Sparq Go binary embeds
`assets/` via `go:embed`, so the built CSS must be committed — the binary
is self-contained and does not run `npx` at install or boot time.

## Prerequisites

- **Node.js >= 20** (any LTS). `npm` ships with Node.
- **curl** on the build machine, used to fetch fonts on a clean checkout.
- `package.json` + `package-lock.json` live at the repo root. They pin
  `tailwindcss@^4`, `@tailwindcss/cli@^4`, and `daisyui@^5`.
  `scripts/build-css.sh` runs `npm ci` on the first invocation and
  populates `node_modules/` at the repo root. The `node_modules/`
  tree is NOT committed — `.gitignore` excludes it.

### Why node_modules must be at the repo root

Tailwind v4 resolves `@import "tailwindcss"` from `assets/css/input.css`
by walking **up** the directory tree looking for `node_modules/`.
Putting `node_modules/` anywhere below the repo root (e.g. `.build/`)
makes the resolver fail with `Can't resolve 'tailwindcss' in
.../assets/css`. Keep `package.json` and `package-lock.json` at the
repo root.

## Usage

From the repo root, on any OS with bash (macOS, Linux, WSL, Git Bash):

```bash
scripts/build-css.sh           # full minified production build
scripts/build-css.sh --dev     # fast, unminified, for local iteration
scripts/build-css.sh --watch   # continuous rebuild on file change
```

Outputs:

- `assets/css/dist/sparq.css` — committed, embedded by the Go binary.
- `assets/fonts/*.woff2` — fetched on first run if missing (OFL 1.1).

At the end of a production build the script prints the raw and gzipped
sizes. Gzipped budget is **~50 KB** (CSS+JS combined budget is 80 KB).

## CI integration

A GitHub Actions step should:

1. Check out the repo.
2. Set up Node 20 (`actions/setup-node@v4`).
3. Run `scripts/build-css.sh`.
4. Fail the build if `git diff --exit-code assets/css/dist/sparq.css`
   shows drift — that means a contributor edited `input.css` without
   committing the rebuilt output.

## What this build was populated with on the Sparq dev box

**Path taken: (a) — real Tailwind v4 CLI build via `npx`.**

The Windows dev box used to seed the repo had Node 24 and `npx 11.x`
available, so the committed `assets/css/dist/sparq.css` was generated
with:

```bash
scripts/build-css.sh
```

No hand-written placeholder is committed. Every `@font-face`, custom
property, utility class, and daisyUI theme in `input.css` is present
in the built output.

## Fonts

Self-hosted under `assets/fonts/`:

- `InterVariable.woff2` / `InterVariable-Italic.woff2`
  — from <https://rsms.me/inter/>, SIL OFL 1.1.
- `JetBrainsMono-VariableFont.woff2` /
  `JetBrainsMono-Italic-VariableFont.woff2`
  — from <https://github.com/JetBrains/JetBrainsMono>, SIL OFL 1.1.

Attributions live in `assets/fonts/LICENSES.md`. Redistribution of the
woff2 files inside this repository is explicitly permitted by OFL §2/§5.

If `assets/fonts/*.woff2` is missing at build time, `build-css.sh` will
re-fetch from the upstream URLs via `curl`. Offline / air-gapped builds
need the files already on disk.

## Editing input.css

- **Theme tokens** go inside the `@theme { ... }` block, matching
  `Plans/design-system.md` 1:1. Utilities such as `bg-surface`,
  `text-text-muted`, `mode-bar-dmr` are generated from those tokens.
- **daisyUI theme palettes** live in `@plugin "daisyui/theme"` blocks.
  The theme names — **`sparq-dark`** (default) and **`sparq-light`** —
  are used by the Shell template's `data-theme="…"` toggle.
- **New scan paths**: add under `@source` when new directories begin to
  hold Tailwind classes (e.g. `assets/templates/admin/**/*.html` once
  admin pages land).

JSON reference copies of both daisyUI themes sit at
`assets/css/theme-sparq-dark.json` and `assets/css/theme-sparq-light.json`
for quick greps — they are not loaded at build time; `input.css` is the
single source of truth.

## File inventory owned by the tokens layer

| File | Purpose |
|---|---|
| `assets/css/input.css` | Source stylesheet (tokens, themes, base, utilities) |
| `assets/css/tailwind.config.js` | v4 shim for IntelliSense only |
| `assets/css/dist/sparq.css` | Built output — committed, go:embed'd |
| `assets/css/theme-sparq-dark.json` | Reference palette copy |
| `assets/css/theme-sparq-light.json` | Reference palette copy |
| `assets/fonts/*.woff2` | Self-hosted Inter + JetBrains Mono |
| `assets/fonts/LICENSES.md` | SIL OFL 1.1 attributions |
| `scripts/build-css.sh` | This pipeline |
| `scripts/build-css-README.md` | This file |
