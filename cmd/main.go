package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"patricia-merkle-go/network"
	"patricia-merkle-go/patricia"
	"patricia-merkle-go/state"
)

func main() {
	port := "8000"
	if len(os.Args) >= 2 {
		port = os.Args[1]
	}

	tr := patricia.New()

	// initialize state manager
	st := state.New(tr)
	srv := network.NewServer(st)

	addr := ":" + port
	fmt.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, srv.Routes()))
}
