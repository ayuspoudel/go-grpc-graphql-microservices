package main

import (
	"log"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/vektah/gqlparser/v2/ast"

	"github.com/ayuspoudel/go-grpc-graphql-microservices/graphql/internal/generate"
	"github.com/ayuspoudel/go-grpc-graphql-microservices/graphql/internal/resolvers"
)

func main() {
	schema := generate.NewExecutableSchema(generate.Config{Schema: &ast.Schema{}, Resolvers: &resolvers.Resolver{}})
	srv := handler.NewDefaultServer(schema)

	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", srv)

	log.Println("connect to http://localhost:7990/ for GraphQL playground")
	log.Fatal(http.ListenAndServe(":7990", nil))
}
