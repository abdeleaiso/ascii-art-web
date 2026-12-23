package main

import (
	"fmt"

	"ascii-art-web/server" // responsible for configuring the server.
	"log"                  // Handles logging and fatal errors.
)

func main() {
	srv, err := server.Setup()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("server listening on port :8080")
	err = srv.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
