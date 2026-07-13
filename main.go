package main

import (
	"log"
	"net/http"
	"research-agent-backend/rest"
)

func main() {

	router := rest.NewRouter()

	log.Println("Backend listening on http://localhost:8787")

	if err := http.ListenAndServe(":8787", router); err != nil {
		log.Fatal(err)
	}

}
