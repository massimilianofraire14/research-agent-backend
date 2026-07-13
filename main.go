package main

import (
	"log"
	"net/http"
	"research-agent-backend/rest"
	"research-agent-backend/sources"
)

func main() {

	store := sources.NewStore()

	router := rest.NewRouter(store)

	log.Println("Backend listening on http://localhost:8787")

	if err := http.ListenAndServe(":8787", router); err != nil {
		log.Fatal(err)
	}

}
