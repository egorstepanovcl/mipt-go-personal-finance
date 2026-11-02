package main

import (
	"ledger"
	"log"
)

func main() {
	if err := ledger.RunDemo(); err != nil {
		log.Fatal(err)
	}
}
