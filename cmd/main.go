package main

import (
	"os"

	"github.com/brown-cs1680-s26/final-womeninstem/internal/resolver"
	"github.com/brown-cs1680-s26/final-womeninstem/internal/server"
)

func main() {
	website := os.Args[1]
	res := resolver.NewResolver()
	srv := server.NewServer(res)
	srv.Start(website)
}
