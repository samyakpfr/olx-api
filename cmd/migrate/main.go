package main

import (
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"github.com/samyakpfr/olx/internal/config"
)

func main() {

	cfg := config.MustLoad()

	if len(os.Args) < 2 {
		log.Fatal("usage: make migrate <up | down>")
	}

	m, err := migrate.New(
		"file://migrations",
		cfg.DatabaseUrl,
	)

	if err != nil {
		log.Fatalf("migration.new: %v ", err)
	}

	switch os.Args[1] {
	case "up":
		if err := m.Up(); err != nil {
			log.Fatal(err)
		}else{
			fmt.Println("migration(up) - done")
		}
	case "down":
		if err := m.Steps(-1); err != nil {
			log.Fatal(err)
		}else{
			fmt.Println("migration(down) - done")
		}
	default:
		log.Fatalf(" unknown command :%s", os.Args[1])
	}

}
