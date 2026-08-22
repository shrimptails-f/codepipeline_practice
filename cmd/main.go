package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"message":"deployed Hello, World!"}`))
	})

	const port string = ":80"
	server := &http.Server{
		Addr:    port,
		Handler: mux,
	}

	log.Printf("listening on %s", port)
	log.Fatal(server.ListenAndServe())
}
