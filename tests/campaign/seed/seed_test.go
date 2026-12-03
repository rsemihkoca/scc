package seed_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/rsemihkoca/scc/services/campaign/consents"
	"github.com/rsemihkoca/scc/services/campaign/customers"
	"github.com/rsemihkoca/scc/services/campaign/seed"
	"github.com/rsemihkoca/scc/services/campaign/sqlite"
	"github.com/rsemihkoca/scc/tests/campaign/fixture"
)

func open(t *testing.T, b fixture.Brand, file string) *sql.DB {
	t.Helper()
	db, err := sqlite.Open(filepath.Join(b.Dir, file), sqlite.ReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func count(t *testing.T, db *sql.DB, q string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatalf("%v\n%s", err, q)
	}
	return n
}

func TestLorealSize(t *testing.T) {
	b := fixture.Loreal(t)
	ctx := context.Background()
	n, _ := b.Customers.CountCustomers(ctx)
	sms, _ := b.Consents.CountGranted(ctx, consents.SMS)
	email, _ := b.Consents.CountGranted(ctx, consents.Email)
	if n != 10000 || sms != 7043 || email != 7972 {
		t.Fatalf("customers=%d sms=%d email=%d, want 10000 7043 7972", n, sms, email)
	}
}

func TestEveryCustomerHasBothConsents(t *testing.T) {
	cons := open(t, fixture.Loreal(t), consents.FileName)
	if n := count(t, cons, `SELECT COUNT(*) FROM consents`); n != 20000 {
		t.Fatalf("consent rows = %d, want 20000", n)
	}
}

func TestContactsAreUnique(t *testing.T) {
	cust := open(t, fixture.Loreal(t), customers.FileName)
	for _, col := range []string{"email", "phone"} {
		dup := count(t, cust, `SELECT COUNT(*) FROM (SELECT `+col+` FROM customers GROUP BY `+col+` HAVING COUNT(*) > 1)`)
		if dup != 0 {
			t.Errorf("%d duplicate %s values", dup, col)
		}
	}
}

func TestBrokenContactsExist(t *testing.T) {
	cust := open(t, fixture.Loreal(t), customers.FileName)
	if n := count(t, cust, `SELECT COUNT(*) FROM customers WHERE email LIKE 'broken-%'`); n != 7 {
		t.Fatalf("broken contacts = %d, want 7", n)
	}
}

// The case brief: İstanbul, cart_add in the last 30 days, no purchase in the last 30 days.
func TestCaseBriefAudience(t *testing.T) {
	b := fixture.Loreal(t)
	cust := open(t, b, customers.FileName)
	if _, err := cust.Exec(`ATTACH DATABASE ? AS cs`, "file:"+filepath.Join(b.Dir, consents.FileName)+"?mode=ro"); err != nil {
		t.Fatal(err)
	}
	since := fixture.Now.Add(-30 * 24 * time.Hour).Format(time.RFC3339)
	q := `WITH a AS (
	  SELECT c.id FROM customers c
	  WHERE c.city = 'İstanbul'
	    AND EXISTS (SELECT 1 FROM events e WHERE e.customer_id = c.id AND e.type = 'cart_add' AND e.occurred_at >= ?1)
	    AND NOT EXISTS (SELECT 1 FROM events e WHERE e.customer_id = c.id AND e.type = 'purchase' AND e.occurred_at >= ?1))
	SELECT COUNT(*),
	  COUNT(*) FILTER (WHERE EXISTS (SELECT 1 FROM cs.consents s WHERE s.customer_id = a.id AND s.channel = 'sms' AND s.status = 'granted')),
	  COUNT(*) FILTER (WHERE EXISTS (SELECT 1 FROM cs.consents s WHERE s.customer_id = a.id AND s.channel = 'email' AND s.status = 'granted'))
	FROM a`
	var total, sms, email int
	if err := cust.QueryRow(q, since).Scan(&total, &sms, &email); err != nil {
		t.Fatal(err)
	}
	if total != 628 || sms != 448 || email != 507 {
		t.Fatalf("got %d/%d/%d, want 628/448/507", total, sms, email)
	}
}

func TestRunTwiceChangesNothing(t *testing.T) {
	b, err := fixture.Seed("loreal", fixture.Now)
	if err != nil {
		t.Fatal(err)
	}
	before := digest(t, b)
	db, err := customers.OpenForSeed(context.Background(), filepath.Join(b.Dir, customers.FileName))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := seed.Run(context.Background(), db, b.Consents.DB(), "loreal", fixture.Now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if after := digest(t, b); after != before {
		t.Fatal("second run changed the data")
	}
}

func TestDeterministic(t *testing.T) {
	a := fixture.Loreal(t)
	b, err := fixture.Seed("loreal", fixture.Now)
	if err != nil {
		t.Fatal(err)
	}
	if digest(t, a) != digest(t, b) {
		t.Fatal("same brand and anchor produced different data")
	}
}

func TestUnknownBrand(t *testing.T) {
	if _, err := fixture.Seed("nobody", fixture.Now); err == nil {
		t.Fatal("unknown brand was seeded")
	}
}

// digest hashes every customer, event and consent row.
func digest(t *testing.T, b fixture.Brand) string {
	t.Helper()
	h := sha256.New()
	for file, q := range map[string]string{
		customers.FileName: `SELECT id, first_name, last_name, email, phone, city, birth_date, signup_at FROM customers ORDER BY id`,
		consents.FileName:  `SELECT customer_id, channel, status, updated_at FROM consents ORDER BY customer_id, channel`,
	} {
		rows, err := open(t, b, file).Query(q)
		if err != nil {
			t.Fatal(err)
		}
		cols, _ := rows.Columns()
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		for rows.Next() {
			rows.Scan(ptrs...)
			fmt.Fprintln(h, vals...)
		}
		rows.Close()
	}
	ev := open(t, b, customers.FileName)
	fmt.Fprintln(h, count(t, ev, `SELECT COUNT(*) FROM events`), count(t, ev, `SELECT COALESCE(SUM(amount_minor), 0) FROM events`))
	return fmt.Sprintf("%x", h.Sum(nil))
}
