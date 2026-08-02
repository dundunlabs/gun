package prisma

import "embed"

//go:embed migrations
var Migrations embed.FS
