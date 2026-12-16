// Package migrations, SQL migration dosyalarını binary'nin içine gömer.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
