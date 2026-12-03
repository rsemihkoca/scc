// scc-seed generates a tenant's CRM data as a SQL file for the CRM database's init folder:
//
//	go run . -tenant loreal/tenant.json -out ../scc-db/crm/init/02-data.sql.gz
//
// It stands in for the data platform. The output is deterministic: the same tenant.json always
// gives the same file. Run it (make crm-data) when tenant.json or the generator changes.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

// anchor is the fixed "now" of generation. Loading the file shifts every time to the real now.
var anchor = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

func main() {
	tenantPath := flag.String("tenant", "loreal/tenant.json", "tenant profile")
	outPath := flag.String("out", "../scc-db/crm/init/02-data.sql.gz", "generated SQL (gzip)")
	flag.Parse()

	if err := run(*tenantPath, *outPath); err != nil {
		fmt.Fprintln(os.Stderr, "scc-seed:", err)
		os.Exit(1)
	}
}

func run(tenantPath, outPath string) error {
	p, err := loadProfile(tenantPath)
	if err != nil {
		return err
	}
	data := generateBrand(p, anchor)

	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	if err := writeSQL(f, p, data, anchor); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Printf("%s: %d contacts -> %s\n", p.id, len(data), outPath)
	return nil
}
