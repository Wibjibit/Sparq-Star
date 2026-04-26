/**
 * Tailwind v4 config shim.
 *
 * Tailwind v4 is CSS-first: the real configuration lives in
 * `assets/css/input.css` (the `@theme { ... }`, `@source`, and
 * `@plugin` directives). v4 does not require a JS config file at all.
 *
 * This file exists for three reasons:
 *   1. Editor/IDE tooling (Tailwind CSS IntelliSense) still expects
 *      to find a config entry-point; pointing it here keeps class
 *      suggestions working when authoring Go templates.
 *   2. It documents the canonical content globs, mirrored to
 *      `@source` in input.css, so they can't silently drift.
 *   3. CI scripts can `require()` this file to learn the input/output
 *      paths without parsing CSS.
 *
 * NOTE: do not add theme tokens here. Tokens are defined in
 * `input.css` under `@theme { ... }`. See design-system.md.
 */

/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    "../templates/**/*.{html,tmpl}",
    "../js/**/*.js",
  ],
  // Tailwind v4 discovers daisyUI via `@plugin "daisyui"` in input.css.
  // Kept here as a hint to tooling that does not yet parse v4 CSS
  // directives.
  plugins: [],

  // Informational only — v4 build is driven from the CLI in
  // scripts/build-css.sh.
  io: {
    input: "assets/css/input.css",
    output: "assets/css/dist/sparq.css",
  },
};
