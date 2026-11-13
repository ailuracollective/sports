// Command seed fills the configured database with random test data.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/config"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/seed"
)

func main() {
	n := flag.Int("n", 20, "number of neighborhoods to seed")
	teams := flag.Int("teams", 0, "number of teams to seed (each with its own institution/neighborhood)")
	minPlayers := flag.Int("players-min", 18, "minimum players per team when -teams is set")
	maxPlayers := flag.Int("players-max", 25, "maximum players per team when -teams is set")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	db, err := sqlite.Open(cfg.DatabaseURL, cfg.DBMaxOpenConns)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	if *teams > 0 {
		if err := seed.PopulateTeams(ctx, db, *teams, *minPlayers, *maxPlayers); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("seeded %d teams (%d-%d jugadores por equipo)\n", *teams, *minPlayers, *maxPlayers)
		return
	}
	if err := seed.Populate(ctx, db, *n); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("seeded %d neighborhoods\n", *n)
}
