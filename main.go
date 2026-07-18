package main

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"

	firebase "firebase.google.com/go"
	"github.com/dundunlabs/grapher"
	"github.com/dundunlabs/grapher/explorer/graphiql"
	"github.com/dundunlabs/gun/contexts"
	"github.com/dundunlabs/gun/resolver"
	"github.com/graph-gophers/graphql-go"
	_ "github.com/joho/godotenv/autoload"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
	"github.com/uptrace/bun/extra/bundebug"
	"google.golang.org/api/option"
)

//go:embed schema.gql
var schemaGQL string

func main() {
	ctx := context.Background()

	sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(os.Getenv("DATABASE_URL"))))
	db := bun.NewDB(sqldb, pgdialect.New()).WithQueryHook(bundebug.NewQueryHook(bundebug.FromEnv()))
	defer db.Close()

	fbopt := option.WithAuthCredentialsFile(option.ServiceAccount, os.Getenv("FIREBASE_CREDENTIALS_FILE"))
	fbapp, err := firebase.NewApp(ctx, nil, fbopt)
	if err != nil {
		panic(err)
	}
	fbauth, err := fbapp.Auth(ctx)
	if err != nil {
		panic(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/graphql", &grapher.Handler{
		Schema:   graphql.MustParseSchema(schemaGQL, resolver.NewRoot()),
		Explorer: graphiql.NewExplorer(),
	})

	srv := http.Server{
		Addr:    ":8080",
		Handler: mux,
		BaseContext: func(_ net.Listener) context.Context {
			srvCtx := contexts.ContextWithDB(ctx, db)
			srvCtx = contexts.ContextWithFirebaseAuth(srvCtx, fbauth)
			return srvCtx
		},
	}

	go srv.ListenAndServe()
	fmt.Println("Server started on port 8080")

	sigint := make(chan os.Signal, 1)
	signal.Notify(sigint, os.Interrupt)
	<-sigint

	fmt.Println("Shutting down server...")
	srv.Shutdown(ctx)
	fmt.Println("Server stopped.")
}
