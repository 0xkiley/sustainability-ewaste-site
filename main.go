package main

import (
	"log"
	"net/http"
)

func main() {
	// Serves all static files from your current directory
	fs := http.FileServer(http.Dir("./"))
	http.Handle("/", fs)

	log.Println("Dev server running at http://localhost:8080 ...")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
