package main

import (
	"context"
	_ "embed"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"

	"github.com/dundunlabs/grapher"
	"github.com/dundunlabs/grapher/explorer/graphiql"
	"github.com/dundunlabs/gun/resolver"
	"github.com/graph-gophers/graphql-go"
)

//go:embed schema.gql
var schemaGQL string

func main() {
	ctx := context.Background()

	mux := http.NewServeMux()
	mux.Handle("/graphql", &grapher.Handler{
		Schema:   graphql.MustParseSchema(schemaGQL, resolver.NewRoot()),
		Explorer: graphiql.NewExplorer(),
	})

	srv := http.Server{
		Addr:    ":8080",
		Handler: mux,
		BaseContext: func(_ net.Listener) context.Context {
			return ctx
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
