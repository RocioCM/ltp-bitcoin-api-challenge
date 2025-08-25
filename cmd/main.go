package main

import (
	"log"

	"go-project/internal/server"
	"go-project/pkg/constants"
)

func main() {
	port := constants.PORT
	serv, err := server.New(port)
	if err != nil {
		log.Fatal(err)
	}

	serv.Start()
}
