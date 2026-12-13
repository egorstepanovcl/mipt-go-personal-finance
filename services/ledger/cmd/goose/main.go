package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/pressly/goose/v3"

	"ledger"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := ledger.OpenDatabase(ctx)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	return goose.RunContext(ctx, command, db, "migrations")
}
