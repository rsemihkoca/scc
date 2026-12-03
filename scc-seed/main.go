// seed stands in for the brand's data platform. It runs once, as an init container, after the
// database is up: it creates the customer and consent tables and fills them from
// <brand>/brand.json. If the data is already there it does nothing.
//
// The data is relative to the moment it runs ("last 30 days" audiences do not drift) and
// deterministic for a given (brand, moment).
package main

import (
	"context"
	_ "embed"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

//go:embed schema.sql
var schema string

type config struct {
	BrandFile   string // path of brand.json
	DatabaseURL string // the database, as the data platform's role (scc)
	Anchor      string // optional RFC3339 "now", to reproduce a data set exactly
}

func loadConfig() (config, error) {
	c := config{
		BrandFile:   envOr("BRAND_FILE", "/brand/brand.json"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Anchor:      os.Getenv("SEED_ANCHOR"),
	}
	if c.DatabaseURL == "" {
		return c, fmt.Errorf("DATABASE_URL is required")
	}
	return c, nil
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(context.Background(), log); err != nil {
		log.Error("seed failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, log *slog.Logger) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	p, err := loadProfile(cfg.BrandFile)
	if err != nil {
		return err
	}
	now := time.Now()
	if cfg.Anchor != "" {
		if now, err = time.Parse(time.RFC3339, cfg.Anchor); err != nil {
			return fmt.Errorf("SEED_ANCHOR: %w", err)
		}
	}

	db, err := pgx.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close(ctx)

	if _, err := db.Exec(ctx, schema); err != nil {
		return fmt.Errorf("schema: %w", err)
	}

	start := time.Now()
	created, err := seedBrand(ctx, db, p, now)
	if err != nil {
		return fmt.Errorf("seed %s: %w", p.id, err)
	}
	log.Info("data ready", "brand", p.id, "created", created, "ms", time.Since(start).Milliseconds())
	return nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
