package main

import (
	"log"
	"net/http"
	"os"

	"pr11/services/graphql/graph"
	"pr11/services/graphql/internal/repository"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
)

const defaultPort = "8080"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	taskRepo := repository.NewTaskRepository()

	resolver := &graph.Resolver{
		TaskRepo: taskRepo,
	}

	srv := handler.NewDefaultServer(
		graph.NewExecutableSchema(
			graph.Config{
				Resolvers: resolver,
			},
		),
	)

	http.Handle("/", playground.Handler("GraphQL Playground", "/query"))
	http.Handle("/query", srv)

	log.Printf("GraphQL server started on http://localhost:%s/", port)
	log.Printf("GraphQL endpoint: http://localhost:%s/query", port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
