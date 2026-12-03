// Package fixture seeds a brand into a temp directory once per test binary.
package fixture

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/rsemihkoca/scc/services/campaign/consents"
	"github.com/rsemihkoca/scc/services/campaign/customers"
	"github.com/rsemihkoca/scc/services/campaign/seed"
)

// Now is the anchor every pinned number in the tests is computed against.
var Now = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

// Brand is a seeded brand: its data directory and open stores.
type Brand struct {
	Dir       string
	Customers *customers.Store
	Consents  *consents.Store
}

var (
	once   sync.Once
	loreal Brand
	err    error
)

// Loreal returns L'Oréal seeded at Now. Shared by all tests in one package; do not write to it.
func Loreal(t testing.TB) Brand {
	t.Helper()
	once.Do(func() { loreal, err = Seed("loreal", Now) })
	if err != nil {
		t.Fatal(err)
	}
	return loreal
}

// Seed seeds brand into a new temp directory.
func Seed(brand string, now time.Time) (Brand, error) {
	ctx := context.Background()
	dir, err := os.MkdirTemp("", "scc-test-")
	if err != nil {
		return Brand{}, err
	}
	cons, err := consents.Open(ctx, filepath.Join(dir, consents.FileName))
	if err != nil {
		return Brand{}, err
	}
	custPath := filepath.Join(dir, customers.FileName)
	db, err := customers.OpenForSeed(ctx, custPath)
	if err != nil {
		return Brand{}, err
	}
	if err := seed.Run(ctx, db, cons.DB(), brand, now); err != nil {
		return Brand{}, err
	}
	db.Close()
	cust, err := customers.Open(custPath)
	if err != nil {
		return Brand{}, err
	}
	return Brand{Dir: dir, Customers: cust, Consents: cons}, nil
}
