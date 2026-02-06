package main

import (
	"embed"
	"flag"
	"fmt"
	"log"
	"net/http"

	"amp/internal/server"
	"amp/internal/store"
)

//go:embed static/*
var staticFiles embed.FS

//go:embed templates/*
var templateFiles embed.FS

func main() {
	port := flag.Int("port", 8080, "HTTP server port")
	dbPath := flag.String("db", "./amp.db", "SQLite database path")
	flag.Parse()

	db, err := store.Open(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	r := server.NewRouter(db, staticFiles, templateFiles)
	addr := fmt.Sprintf(":%d", *port)
	log.Printf("AMP listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
