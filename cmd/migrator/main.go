package main

import (
	"errors"
	"flag"
	"fmt"
	"github.com/NikitaVi/authorization-service/internal/config"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	var migrationsPath, migrationsTable string

	fmt.Println("starting reading config")

	cfg := config.MustLoad()

	flag.StringVar(&migrationsPath, "migrations-path", "", "path to store the migrations")
	flag.StringVar(&migrationsTable, "migrations-table", "schema_migrations", "name of migrations table")
	flag.Parse()

	if cfg.DB.DSN == "" {
		panic("dsn is required")
	}

	if migrationsPath == "" {
		panic("migrationsPath is required")
	}

	fmt.Printf("starting migrations with DSN:%s\n", cfg.DB.DSN)

	m, err := migrate.New("file://"+migrationsPath, cfg.DB.DSN+"&x-migrations-table="+migrationsTable)
	if err != nil {
		panic(err)
	}

	v, dirty, err := m.Version()
	if err != nil && !errors.Is(err, migrate.ErrNilVersion) {
		panic(err)
	}
	if dirty {
		fmt.Println("Database is dirty. Forcing version...")
		if err := m.Force(int(v)); err != nil {
			panic(err)
		}
	}

	if err = m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			fmt.Println("no migrations found")
			return
		}

		panic(err)
	}

	fmt.Println("migrations applied successfully")
}
