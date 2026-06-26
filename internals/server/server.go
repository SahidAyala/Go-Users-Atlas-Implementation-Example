package server

import (
	"net/http"

	"github.com/SahidAyala/Go-Users-Atlas-Implementation-Example/internals/server"
)

func New() *http.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request){
		w.Write([]byte("OK"))
	})

	return &http.Server{
		Addr: ":8080",
		Handler: mux,
	}
}