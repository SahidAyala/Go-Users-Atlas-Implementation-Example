package main

import (
	"log"

	"github.com/SahidAyala/Go-Users-Atlas-Implementation-Example/internals/server"
)


func main() {
	srv:= server.New()
	log.Println("Listening on :8080")

	err := srv.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}