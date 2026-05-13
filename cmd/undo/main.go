package main

import (
	"log"
	"net/http"
	"os"

	"undo/internal/web"
)

func main() {
	addr := os.Getenv("UNDO_ADDR")
	if addr == "" {
		if port := os.Getenv("PORT"); port != "" {
			addr = "0.0.0.0:" + port
		} else {
			addr = ":8080"
		}
	}

	log.Printf("undo listening on %s", addr)
	if err := http.ListenAndServe(addr, web.NewServer()); err != nil {
		log.Fatal(err)
	}
}
