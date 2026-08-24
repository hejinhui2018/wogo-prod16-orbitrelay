package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"orbitrelay/service"
	"orbitrelay/store"
	"orbitrelay/transport/cli"
	h "orbitrelay/transport/http"
)

func main() {
	dir := flag.String("data", "./data", "event data directory")
	flag.Parse()
	st, rs, err := store.Open(*dir)
	if err != nil {
		log.Fatal(err)
	}
	svc := service.New(st, rs)
	fmt.Printf("orbitrelay ready: %d events\n", len(rs))
	if flag.NArg() > 0 && flag.Arg(0) == "serve" {
		log.Fatal(http.ListenAndServe(":8080", (&h.Server{Svc: svc, Store: st}).Handler()))
	}
	if flag.NArg() > 0 {
		if err := cli.Run(flag.Args(), *dir); err != nil {
			log.Fatal(err)
		}
	}
}
