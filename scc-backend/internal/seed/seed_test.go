package seed

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"math"
	"regexp"
	"sync"
	"testing"
	"time"

	"github.com/rsemihkoca/scc/scc-backend/internal/db"
)

// testNow is the anchor every golden number in this package (and README.md) is computed against.
var testNow = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

var (
	sharedOnce sync.Once
	sharedDB   *sql.DB
	sharedErr  error
)

// shared returns one database seeded at testNow for read-only tests (seeding takes ~2s).
func shared(t testing.TB) *sql.DB {
	t.Helper()
	sharedOnce.Do(func() {
		sharedDB, sharedErr = open(t, testNow)
	})
	if sharedErr != nil {
		t.Fatal(sharedErr)
	}
	return sharedDB
}

func seeded(t testing.TB, now time.Time) *sql.DB {
	t.Helper()
	d, err := open(t, now)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func open(t testing.TB, now time.Time) (*sql.DB, error) {
	d, err := db.Open(":memory:")
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	if err := db.Migrate(ctx, d); err != nil {
		d.Close()
		return nil, err
	}
	start := time.Now()
	if err := Run(ctx, d, now); err != nil {
		d.Close()
		return nil, err
	}
	t.Logf("seed took %s", time.Since(start))
	return d, nil
}

func count(t testing.TB, d *sql.DB, q string, args ...any) int {
	t.Helper()
	var n int
	if err := d.QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatalf("%v\n%s", err, q)
	}
	return n
}

func TestCountsPerTenant(t *testing.T) {
	d := shared(t)
	if n := count(t, d, `SELECT COUNT(*) FROM tenants WHERE sector = 'cosmetics' AND currency = 'TRY'`); n != 3 {
		t.Fatalf("tenants = %d, want 3", n)
	}
	totalEvents := 0
	for _, p := range tenants {
		c := count(t, d, `SELECT COUNT(*) FROM customers WHERE tenant_id = ?`, p.id)
		if c != p.customers {
			t.Errorf("%s customers = %d, want %d", p.id, c, p.customers)
		}
		// Exactly one consent row per customer and channel.
		for _, ch := range []string{"sms", "email"} {
			if n := count(t, d, `SELECT COUNT(*) FROM consents WHERE tenant_id = ? AND channel = ?`, p.id, ch); n != c {
				t.Errorf("%s %s consent rows = %d, want %d", p.id, ch, n, c)
			}
		}
		sms := count(t, d, `SELECT COUNT(*) FROM consents WHERE tenant_id = ? AND channel = 'sms' AND status = 'granted'`, p.id)
		email := count(t, d, `SELECT COUNT(*) FROM consents WHERE tenant_id = ? AND channel = 'email' AND status = 'granted'`, p.id)
		for _, r := range []struct {
			ch        string
			got, want float64
		}{{"sms", float64(sms) / float64(c), p.smsRate}, {"email", float64(email) / float64(c), p.emailRate}} {
			if math.Abs(r.got-r.want) > 0.03 {
				t.Errorf("%s %s consent rate = %.3f, want %.2f ± 0.03", p.id, r.ch, r.got, r.want)
			}
		}
		ev := map[string]int{}
		rows, err := d.Query(`SELECT type, COUNT(*) FROM events WHERE tenant_id = ? GROUP BY type`, p.id)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var typ string
			var n int
			if err := rows.Scan(&typ, &n); err != nil {
				t.Fatal(err)
			}
			ev[typ] = n
			totalEvents += n
		}
		rows.Close()
		for _, typ := range []string{"page_view", "cart_add", "purchase"} {
			if ev[typ] == 0 {
				t.Errorf("%s has no %s events", p.id, typ)
			}
		}
		t.Logf("%-12s customers=%d sms=%d email=%d page_view=%d cart_add=%d purchase=%d",
			p.id, c, sms, email, ev["page_view"], ev["cart_add"], ev["purchase"])
	}
	if totalEvents > 400_000 {
		t.Errorf("total events = %d, want <= 400k", totalEvents)
	}
	t.Logf("total events = %d", totalEvents)
}

func TestDataInvariants(t *testing.T) {
	d := shared(t)
	now := ts(testNow)
	checks := []struct {
		name string
		q    string
		args []any
	}{
		{"event after anchor", `SELECT COUNT(*) FROM events WHERE occurred_at > ?`, []any{now}},
		{"event before signup", `SELECT COUNT(*) FROM events e JOIN customers c ON c.id = e.customer_id WHERE e.occurred_at < c.signup_at`, nil},
		{"signup after anchor", `SELECT COUNT(*) FROM customers WHERE signup_at > ?`, []any{now}},
		{"event tenant mismatch", `SELECT COUNT(*) FROM events e JOIN customers c ON c.id = e.customer_id WHERE e.tenant_id <> c.tenant_id`, nil},
		{"consent tenant mismatch", `SELECT COUNT(*) FROM consents s JOIN customers c ON c.id = s.customer_id WHERE s.tenant_id <> c.tenant_id`, nil},
		{"non-positive amount", `SELECT COUNT(*) FROM events WHERE type <> 'page_view' AND (amount_minor IS NULL OR amount_minor <= 0 OR product IS NULL)`, nil},
		{"page_view with amount", `SELECT COUNT(*) FROM events WHERE type = 'page_view' AND amount_minor IS NOT NULL`, nil},
		{"non-reserved email", `SELECT COUNT(*) FROM customers WHERE email NOT LIKE '%@example.com' AND email NOT LIKE '%@example.net' AND email NOT LIKE '%@example.org' AND email NOT LIKE '%@example.test'`, nil},
		{"duplicate phone in tenant", `SELECT COUNT(*) FROM (SELECT 1 FROM customers GROUP BY tenant_id, phone HAVING COUNT(*) > 1)`, nil},
		{"non-RFC3339 time", `SELECT COUNT(*) FROM events WHERE occurred_at NOT GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z'`, nil},
	}
	for _, c := range checks {
		if n := count(t, d, c.q, c.args...); n != 0 {
			t.Errorf("%s: %d rows", c.name, n)
		}
	}
	phone := regexp.MustCompile(`^\+905\d{9}$`)
	rows, err := d.Query(`SELECT phone FROM customers`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var p string
		rows.Scan(&p)
		if !phone.MatchString(p) {
			t.Fatalf("bad phone %q", p)
		}
	}
	if n := count(t, d, `SELECT COUNT(*) FROM customers WHERE city = 'İstanbul'`); n < count(t, d, `SELECT MAX(n) FROM (SELECT COUNT(*) n FROM customers WHERE city <> 'İstanbul' GROUP BY city)`) {
		t.Errorf("İstanbul is not the largest city")
	}
}

func TestIdempotent(t *testing.T) {
	d := seeded(t, testNow)
	before := count(t, d, `SELECT COUNT(*) FROM events`)
	if err := Run(context.Background(), d, testNow.Add(48*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if after := count(t, d, `SELECT COUNT(*) FROM events`); after != before {
		t.Fatalf("second Run changed events: %d -> %d", before, after)
	}
	var version, anchor, created string
	if err := d.QueryRow(`SELECT version, anchor_at, created_at FROM seed_runs`).Scan(&version, &anchor, &created); err != nil {
		t.Fatal(err)
	}
	if version != Version || anchor != "2026-12-02T12:00:00Z" || created != anchor {
		t.Fatalf("seed_runs = %s %s %s", version, anchor, created)
	}
	if n := count(t, d, `SELECT COUNT(*) FROM seed_runs`); n != 1 {
		t.Fatalf("seed_runs rows = %d", n)
	}
}

// fingerprint hashes row counts plus a sample of every table.
func fingerprint(t *testing.T, d *sql.DB) string {
	h := sha256.New()
	for _, q := range []string{
		`SELECT COUNT(*) FROM customers`, `SELECT COUNT(*) FROM consents`, `SELECT COUNT(*) FROM events`,
	} {
		fmt.Fprintln(h, count(t, d, q))
	}
	for _, q := range []string{
		`SELECT id, tenant_id, first_name, last_name, email, phone, city, country, birth_date, gender, signup_at FROM customers WHERE id % 37 = 0 ORDER BY id`,
		`SELECT customer_id, channel, status, updated_at FROM consents WHERE customer_id % 41 = 0 ORDER BY customer_id, channel`,
		`SELECT id, customer_id, type, occurred_at, IFNULL(category,''), IFNULL(product,''), IFNULL(amount_minor,0) FROM events WHERE id % 97 = 0 ORDER BY id`,
	} {
		rows, err := d.Query(q)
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
			if err := rows.Scan(ptrs...); err != nil {
				t.Fatal(err)
			}
			fmt.Fprintln(h, vals...)
		}
		rows.Close()
	}
	return hex.EncodeToString(h.Sum(nil))
}

func TestDeterministic(t *testing.T) {
	a := fingerprint(t, shared(t))
	b := fingerprint(t, seeded(t, testNow))
	if a != b {
		t.Fatalf("same anchor, different data: %s vs %s", a, b)
	}
	if c := fingerprint(t, seeded(t, testNow.Add(time.Hour))); c == a {
		t.Fatalf("different anchor produced identical timestamps")
	}
}

// caseBrief: "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılar".
// Read as: city = İstanbul, a cart_add in [now-30d, now], no purchase in [now-30d, now].
const caseBrief = `
SELECT c.id FROM customers c
WHERE c.tenant_id = :tenant AND c.city = :city
  AND EXISTS (SELECT 1 FROM events e WHERE e.tenant_id = c.tenant_id AND e.customer_id = c.id
              AND e.type = 'cart_add' AND e.occurred_at >= :since)
  AND NOT EXISTS (SELECT 1 FROM events e WHERE e.tenant_id = c.tenant_id AND e.customer_id = c.id
              AND e.type = 'purchase' AND e.occurred_at >= :since)`

// audience returns total and per-channel consented counts for an audience query that selects c.id.
func audience(t testing.TB, d *sql.DB, q string, args ...any) (total, sms, email int) {
	t.Helper()
	full := `WITH a AS (` + q + `)
SELECT COUNT(*),
  COUNT(*) FILTER (WHERE EXISTS (SELECT 1 FROM consents s WHERE s.customer_id = a.id AND s.channel = 'sms' AND s.status = 'granted')),
  COUNT(*) FILTER (WHERE EXISTS (SELECT 1 FROM consents s WHERE s.customer_id = a.id AND s.channel = 'email' AND s.status = 'granted'))
FROM a`
	if err := d.QueryRow(full, args...).Scan(&total, &sms, &email); err != nil {
		t.Fatalf("%v\n%s", err, full)
	}
	return
}

func TestCaseBriefLoreal(t *testing.T) {
	d := shared(t)
	args := []any{sql.Named("tenant", "loreal"), sql.Named("city", "İstanbul"), sql.Named("since", ts(testNow.Add(-30*day)))}
	total, sms, email := audience(t, d, caseBrief, args...)
	t.Logf("case brief loreal: total=%d sms=%d email=%d", total, sms, email)
	all := count(t, d, `SELECT COUNT(*) FROM customers WHERE tenant_id = 'loreal' AND city = 'İstanbul'`)
	if total < 200 || total > all/2 {
		t.Errorf("total = %d, want hundreds (İstanbul has %d)", total, all)
	}
	if !(sms < total && email < total && sms > 0 && email > 0) {
		t.Errorf("per-channel counts must be > 0 and below total: total=%d sms=%d email=%d", total, sms, email)
	}

	// Fixed edge customers: who is in, who is out.
	want := map[string]bool{
		"edge-no-events": false, "edge-no-consent": true, "edge-sms-only": true, "edge-email-only": true,
		"edge-purchase-no-cart": false, "edge-cart-inside-boundary": true, "edge-cart-at-boundary": true,
		"edge-cart-outside-boundary": false, "edge-purchase-just-outside": true, "edge-purchase-just-inside": false,
		"edge-signup-just-now": false, "edge-turkish-chars": false, "edge-gender-unspecified": true,
		"hostile-1": true, "hostile-6": true,
	}
	for local, in := range want {
		got := count(t, d, `SELECT COUNT(*) FROM (`+caseBrief+`) a JOIN customers c ON c.id = a.id WHERE c.email = :email`,
			append(args, sql.Named("email", local+"@"+edgeDomain))...)
		if (got == 1) != in {
			t.Errorf("%s in audience = %v, want %v", local, got == 1, in)
		}
	}

	// Consent-denied customer is in the audience but on no channel.
	n := count(t, d, `SELECT COUNT(*) FROM consents s JOIN customers c ON c.id = s.customer_id
		WHERE c.tenant_id = 'loreal' AND c.email = ? AND s.status = 'granted'`, "edge-no-consent@"+edgeDomain)
	if n != 0 {
		t.Errorf("edge-no-consent has %d granted channels", n)
	}

	// Tenant isolation: the same query for another tenant sees none of loreal's customers.
	other := count(t, d, `SELECT COUNT(*) FROM (`+caseBrief+`) a JOIN customers c ON c.id = a.id WHERE c.tenant_id <> 'loreal'`, args...)
	if other != 0 {
		t.Errorf("loreal audience contains %d customers of other tenants", other)
	}
}

// Relative windows make the shape independent of when the seed runs.
func TestAnchorInvariance(t *testing.T) {
	a, b := testNow, testNow.Add(17*day+5*time.Hour+3*time.Minute)
	da, db := shared(t), seeded(t, b)
	for _, tenant := range []string{"loreal", "esteelauder", "avon"} {
		ta, sa, ea := audience(t, da, caseBrief, sql.Named("tenant", tenant), sql.Named("city", "İstanbul"), sql.Named("since", ts(a.Add(-30*day))))
		tb, sb, eb := audience(t, db, caseBrief, sql.Named("tenant", tenant), sql.Named("city", "İstanbul"), sql.Named("since", ts(b.Add(-30*day))))
		if ta != tb || sa != sb || ea != eb {
			t.Errorf("%s: anchor %s -> %d/%d/%d, anchor %s -> %d/%d/%d", tenant, ts(a), ta, sa, ea, ts(b), tb, sb, eb)
		}
	}
}

func BenchmarkRun(b *testing.B) {
	for i := 0; i < b.N; i++ {
		seeded(b, testNow)
	}
}
