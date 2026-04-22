package main

import (
	"log"

	"github.com/kevjiang64/gopher-social/internal/db"
	"github.com/kevjiang64/gopher-social/internal/env"
	"github.com/kevjiang64/gopher-social/internal/store"
)

func main() {

	addr := env.GetString("DB_ADDR", "postgres://postgres:postgres@localhost:5432/socialnetwork?sslmode=disable")

	conn, err := db.New(addr, 30, 30, "15m")

	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	store := store.NewStorage(conn)

	db.Seed(store)

}
