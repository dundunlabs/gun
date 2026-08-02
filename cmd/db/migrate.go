package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	"github.com/dundunlabs/gun/prisma"
	"github.com/dundunlabs/pbm"
	_ "github.com/joho/godotenv/autoload"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
	"github.com/uptrace/bun/extra/bundebug"
)

func main() {
	sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(os.Getenv("DATABASE_URL"))))
	db := bun.NewDB(sqldb, pgdialect.New()).WithQueryHook(bundebug.NewQueryHook(bundebug.FromEnv()))
	defer db.Close()

	m := pbm.NewMigrator(db, prisma.Migrations)
	if err := m.Migrate(context.Background()); err != nil {
		log.Fatalln("Migration failed:", err)
	}
}
