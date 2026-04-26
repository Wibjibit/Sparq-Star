// Package sparq exposes the embedded asset and template file systems.
//
// The embed directives live at the module root because Go's //go:embed
// cannot reach parent directories. Keeping them here means internal/http
// handlers and the renderer share one source of truth and no files are
// duplicated into a sub-package.
package sparq

import "embed"

// TemplatesFS holds every HTML template shipped with sparq-web.
// Parsing of these happens in internal/http/render.
//
//go:embed all:assets/templates
var TemplatesFS embed.FS

// AssetsFS holds the static browser-facing assets: compiled CSS, JS,
// woff2 fonts, and the Lucide icon sprite. Served by the assets handler
// at /assets/*.
//
//go:embed assets/css/dist assets/js assets/fonts assets/icons/lucide.svg
var AssetsFS embed.FS

// MigrationsFS holds the SQL migration files applied by internal/db on
// sparq-web startup. Filenames are NNNN_name.sql; the runner parses the
// prefix as the schema version.
//
//go:embed migrations/*.sql
var MigrationsFS embed.FS
