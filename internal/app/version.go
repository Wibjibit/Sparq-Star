// Package app exposes a single Sparq version string. The value is compiled
// in rather than read at runtime so the helper client, the renderer, and
// release tooling all agree on one number.
package app

// Version is the current Sparq build tag. Phase 2 uses a fixed placeholder;
// phase 7 will wire it to git-describe via -ldflags.
const Version = "0.1.0-phase2"
