package seed

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rsemihkoca/scc/scc-backend/internal/consent"
	"github.com/rsemihkoca/scc/scc-backend/internal/customerdata"
)

// testNow is the anchor every golden number in this package (and README.md) is computed against.
var testNow = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

// cell is one brand's two stores. cust has the consent file attached as schema "cs",
// so tests can join across them; production code never does that.
type cell struct {
	cust, cons *sql.DB
}

func openCell(t testing.TB, dir string) cell {
	t.Helper()
	ctx := context.Background()
	cons, err := consent.Open(ctx, filepath.Join(dir, consent.FileName))
	if err != nil {
		t.Fatal(err)
	}
	cust, err := customerdata.OpenRW(ctx, filepath.Join(dir, customerdata.FileName))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cust.Exec(`ATTACH DATABASE ? AS cs`, filepath.Join(dir, consent.FileName)); err != nil {
		t.Fatal(err)
	}
	return cell{cust: cust, cons: cons}
}

func (c cell) close() { c.cust.Close(); c.cons.Close() }

// seedCell seeds brand at now into fresh files under t.TempDir.
func seedCell(t testing.TB, brand string, now time.Time) cell {
	t.Helper()
	c := openCell(t, t.TempDir())
	t.Cleanup(c.close)
	start := time.Now()
	if err := Run(context.Background(), c.cust, c.cons, brand, now); err != nil {
		t.Fatal(err)
	}
	t.Logf("seed %s took %s", brand, time.Since(start))
	return c
}

var (
	sharedOnce  sync.Once
	sharedCells map[string]cell
	sharedDir   string
)

func TestMain(m *testing.M) {
	code := m.Run()
	for _, c := range sharedCells {
		c.close()
	}
	if sharedDir != "" {
		os.RemoveAll(sharedDir)
	}
	os.Exit(code)
}

// shared returns every brand seeded once at testNow, for read-only tests.
func shared(t testing.TB, brand string) cell {
	t.Helper()
	sharedOnce.Do(func() {
		var err error
		if sharedDir, err = os.MkdirTemp("", "seedtest"); err != nil {
			t.Fatal(err)
		}
		sharedCells = map[string]cell{}
		for _, id := range BrandIDs() {
			dir := filepath.Join(sharedDir, id)
			if err := os.Mkdir(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			c := openCell(t, dir)
			start := time.Now()
			if err := Run(context.Background(), c.cust, c.cons, id, testNow); err != nil {
				t.Fatal(err)
			}
			t.Logf("seed %s took %s", id, time.Since(start))
			sharedCells[id] = c
		}
	})
	c, ok := sharedCells[brand]
	if !ok {
		t.Fatalf("no shared cell for %s", brand)
	}
	return c
}

func count(t testing.TB, d *sql.DB, q string, args ...any) int {
	t.Helper()
	var n int
	if err := d.QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatalf("%v\n%s", err, q)
	}
	return n
}

func TestCountsPerBrand(t *testing.T) {
	totalEvents := 0
	for _, p := range brands {
		c := shared(t, p.id)
		d := c.cust
		var id, name, sec, cur string
		if err := d.QueryRow(`SELECT id, name, sector, currency FROM brand`).Scan(&id, &name, &sec, &cur); err != nil {
			t.Fatal(err)
		}
		if id != p.id || name != p.name || sec != "cosmetics" || cur != "TRY" || count(t, d, `SELECT COUNT(*) FROM brand`) != 1 {
			t.Errorf("brand row = %s %s %s %s", id, name, sec, cur)
		}
		n := count(t, d, `SELECT COUNT(*) FROM customers`)
		if n != p.customers {
			t.Errorf("%s customers = %d, want %d", p.id, n, p.customers)
		}
		for _, ch := range []string{"sms", "email"} {
			if k := count(t, c.cons, `SELECT COUNT(*) FROM consents WHERE channel = ?`, ch); k != n {
				t.Errorf("%s %s consent rows = %d, want %d", p.id, ch, k, n)
			}
		}
		sms := count(t, c.cons, `SELECT COUNT(*) FROM consents WHERE channel = 'sms' AND status = 'granted'`)
		email := count(t, c.cons, `SELECT COUNT(*) FROM consents WHERE channel = 'email' AND status = 'granted'`)
		for _, r := range []struct {
			ch        string
			got, want float64
		}{{"sms", float64(sms) / float64(n), p.smsRate}, {"email", float64(email) / float64(n), p.emailRate}} {
			if math.Abs(r.got-r.want) > 0.03 {
				t.Errorf("%s %s consent rate = %.3f, want %.2f ± 0.03", p.id, r.ch, r.got, r.want)
			}
		}
		ev := map[string]int{}
		for _, typ := range []string{"page_view", "cart_add", "purchase"} {
			ev[typ] = count(t, d, `SELECT COUNT(*) FROM events WHERE type = ?`, typ)
			if ev[typ] == 0 {
				t.Errorf("%s has no %s events", p.id, typ)
			}
			totalEvents += ev[typ]
		}
		households := count(t, d, `SELECT COUNT(*) FROM (SELECT address FROM customers GROUP BY address HAVING COUNT(*) > 1)`)
		inHouseholds := count(t, d, `SELECT COALESCE(SUM(n), 0) FROM (SELECT COUNT(*) n FROM customers GROUP BY address HAVING n > 1)`)
		broken := count(t, d, `SELECT COUNT(*) FROM customers WHERE email LIKE 'broken-%'`)
		t.Logf("%-12s customers=%d sms=%d email=%d page_view=%d cart_add=%d purchase=%d households=%d (customers %d) broken=%d",
			p.id, n, sms, email, ev["page_view"], ev["cart_add"], ev["purchase"], households, inHouseholds, broken)
		if broken != len(brokenContacts) {
			t.Errorf("%s broken contacts = %d, want %d", p.id, broken, len(brokenContacts))
		}
		if households == 0 {
			t.Errorf("%s has no shared addresses", p.id)
		}
	}
	if totalEvents > 400_000 {
		t.Errorf("total events = %d, want <= 400k", totalEvents)
	}
	t.Logf("total events = %d", totalEvents)
}

var (
	validPhone = regexp.MustCompile(`^\+905\d{9}$`)
	validEmail = regexp.MustCompile(`^[a-z0-9._-]+@example\.(com|net|org|test)$`)
)

func TestDataInvariants(t *testing.T) {
	now := ts(testNow)
	for _, p := range brands {
		c := shared(t, p.id)
		d := c.cust
		checks := []struct {
			name string
			q    string
			args []any
		}{
			{"event after anchor", `SELECT COUNT(*) FROM events WHERE occurred_at > ?`, []any{now}},
			{"event before signup", `SELECT COUNT(*) FROM events e JOIN customers c ON c.id = e.customer_id WHERE e.occurred_at < c.signup_at`, nil},
			{"signup after anchor", `SELECT COUNT(*) FROM customers WHERE signup_at > ?`, []any{now}},
			{"consent without customer", `SELECT COUNT(*) FROM cs.consents s WHERE NOT EXISTS (SELECT 1 FROM customers c WHERE c.id = s.customer_id)`, nil},
			{"non-positive amount", `SELECT COUNT(*) FROM events WHERE type <> 'page_view' AND (amount_minor IS NULL OR amount_minor <= 0 OR product IS NULL)`, nil},
			{"page_view with amount", `SELECT COUNT(*) FROM events WHERE type = 'page_view' AND amount_minor IS NOT NULL`, nil},
			{"household over 4", `SELECT COUNT(*) FROM (SELECT 1 FROM customers GROUP BY address HAVING COUNT(*) > 4)`, nil},
			{"empty field", `SELECT COUNT(*) FROM customers WHERE address = '' OR language = '' OR city = '' OR first_name = ''`, nil},
			{"non-RFC3339 time", `SELECT COUNT(*) FROM events WHERE occurred_at NOT GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z'`, nil},
			{"TR resident with a language other than tr/en", `SELECT COUNT(*) FROM customers WHERE country = 'TR' AND language NOT IN ('tr', 'en')`, nil},
		}
		for _, ck := range checks {
			if n := count(t, d, ck.q, ck.args...); n != 0 {
				t.Errorf("%s: %s: %d rows", p.id, ck.name, n)
			}
		}
		rows, err := d.Query(`SELECT email, phone FROM customers`)
		if err != nil {
			t.Fatal(err)
		}
		badEmail, badPhone := 0, 0
		for rows.Next() {
			var e, ph string
			if err := rows.Scan(&e, &ph); err != nil {
				t.Fatal(err)
			}
			broken := strings.HasPrefix(e, "broken-")
			if !validEmail.MatchString(e) {
				badEmail++
				if !broken {
					t.Errorf("%s: unexpected malformed email %q", p.id, e)
				}
			}
			if !validPhone.MatchString(ph) {
				badPhone++
				if !broken {
					t.Errorf("%s: unexpected invalid phone %q (%s)", p.id, ph, e)
				}
			}
		}
		rows.Close()
		if badEmail != 4 || badPhone != 4 {
			t.Errorf("%s: malformed emails = %d, invalid phones = %d; want 4 and 4", p.id, badEmail, badPhone)
		}
		if n := count(t, d, `SELECT COUNT(*) FROM customers WHERE city = 'İstanbul'`); n < count(t, d, `SELECT MAX(n) FROM (SELECT COUNT(*) n FROM customers WHERE city <> 'İstanbul' GROUP BY city)`) {
			t.Errorf("%s: İstanbul is not the largest city", p.id)
		}
	}
}

func TestIdempotent(t *testing.T) {
	c := shared(t, "loreal")
	before := fingerprint(t, c)
	if err := Run(context.Background(), c.cust, c.cons, "loreal", testNow.Add(48*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if after := fingerprint(t, c); after != before {
		t.Fatal("second Run changed data")
	}
	var version, anchor, created string
	if err := c.cust.QueryRow(`SELECT version, anchor_at, created_at FROM seed_runs`).Scan(&version, &anchor, &created); err != nil {
		t.Fatal(err)
	}
	if version != Version || anchor != "2026-12-02T12:00:00Z" || created != anchor {
		t.Fatalf("seed_runs = %s %s %s", version, anchor, created)
	}
	if n := count(t, c.cust, `SELECT COUNT(*) FROM seed_runs`); n != 1 {
		t.Fatalf("seed_runs rows = %d", n)
	}
}

func TestUnknownBrand(t *testing.T) {
	c := openCell(t, t.TempDir())
	defer c.close()
	if err := Run(context.Background(), c.cust, c.cons, "sephora", testNow); err == nil {
		t.Fatal("want error for unknown brand")
	}
	if n := count(t, c.cust, `SELECT (SELECT COUNT(*) FROM customers) + (SELECT COUNT(*) FROM brand) + (SELECT COUNT(*) FROM seed_runs) + (SELECT COUNT(*) FROM cs.consents)`); n != 0 {
		t.Fatalf("unknown brand wrote %d rows", n)
	}
}

// A crash after some rows were written but before seed_runs must not leave a half-seeded brand.
func TestRecoversFromPartialSeed(t *testing.T) {
	c := openCell(t, t.TempDir())
	defer c.close()
	for _, q := range []string{
		`INSERT INTO brand VALUES ('loreal', 'stale', 'x', 'TRY')`,
		`INSERT INTO customers VALUES (1, 'Yarım', 'Kayıt', 'stale@example.test', '+905550000000', 'tr', 'TR', 'İstanbul', 'x', '1990-01-01', 'female', '2026-01-01T00:00:00Z')`,
		`INSERT INTO events(customer_id, type, occurred_at) VALUES (1, 'page_view', '2026-01-01T00:00:00Z')`,
	} {
		if _, err := c.cust.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.cons.Exec(`INSERT INTO consents VALUES (99999, 'sms', 'granted', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if err := Run(context.Background(), c.cust, c.cons, "loreal", testNow); err != nil {
		t.Fatal(err)
	}
	if got, want := fingerprint(t, c), fingerprint(t, shared(t, "loreal")); got != want {
		t.Fatal("seed after a partial attempt differs from a clean seed")
	}
}

// fingerprint hashes row counts plus a sample of every table of one cell.
func fingerprint(t *testing.T, c cell) string {
	t.Helper()
	h := sha256.New()
	for _, q := range []string{
		`SELECT COUNT(*) FROM customers`, `SELECT COUNT(*) FROM events`, `SELECT COUNT(*) FROM brand`,
	} {
		fmt.Fprintln(h, count(t, c.cust, q))
	}
	fmt.Fprintln(h, count(t, c.cons, `SELECT COUNT(*) FROM consents`))
	for _, s := range []struct {
		d *sql.DB
		q string
	}{
		{c.cust, `SELECT * FROM brand`},
		{c.cust, `SELECT * FROM customers WHERE id % 37 = 0 ORDER BY id`},
		{c.cust, `SELECT id, customer_id, type, occurred_at, IFNULL(category,''), IFNULL(product,''), IFNULL(amount_minor,0) FROM events WHERE id % 97 = 0 ORDER BY id`},
		{c.cons, `SELECT * FROM consents WHERE customer_id % 41 = 0 ORDER BY customer_id, channel`},
	} {
		rows, err := s.d.Query(s.q)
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
	a := fingerprint(t, shared(t, "loreal"))
	if b := fingerprint(t, seedCell(t, "loreal", testNow)); a != b {
		t.Fatalf("same anchor, different data: %s vs %s", a, b)
	}
}

// A brand's data must not depend on whether, or in which order, other brands are generated.
func TestBrandIndependence(t *testing.T) {
	alone := generateBrand(profileByID("loreal"), testNow)
	for _, id := range []string{"avon", "esteelauder"} {
		generateBrand(profileByID(id), testNow)
	}
	if after := generateBrand(profileByID("loreal"), testNow); !reflect.DeepEqual(alone, after) {
		t.Fatal("loreal generation changed after generating other brands")
	}
}

// Seeding loreal writes only loreal: one brand row, and every product in its events is from
// loreal's own catalog (no Estée Lauder or Avon rows leak in).
func TestSeedWritesOnlyItsBrand(t *testing.T) {
	c := shared(t, "loreal")
	var ids []string
	rows, err := c.cust.Query(`SELECT id FROM brand`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id string
		rows.Scan(&id)
		ids = append(ids, id)
	}
	rows.Close()
	if !reflect.DeepEqual(ids, []string{"loreal"}) {
		t.Fatalf("brand rows = %v", ids)
	}
	own := map[string]bool{}
	for _, ps := range loreal.catalog {
		for _, p := range ps {
			own[p.name] = true
		}
	}
	rows, err = c.cust.Query(`SELECT DISTINCT product FROM events WHERE product IS NOT NULL`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var p string
		rows.Scan(&p)
		if !own[p] {
			t.Errorf("loreal store has foreign product %q", p)
		}
	}
	for _, other := range []*profile{&esteeLauder, &avon} {
		for _, h := range hostileNames[other.id] {
			if n := count(t, c.cust, `SELECT COUNT(*) FROM customers WHERE first_name = ? AND last_name = ?`, h[0], h[1]); n != 0 {
				t.Errorf("loreal store has %s's customer %q", other.id, h[0])
			}
		}
	}
}

// caseBrief: "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılar".
// Read as: city = İstanbul, a cart_add in [now-30d, now], no purchase in [now-30d, now].
const caseBrief = `
SELECT c.id FROM customers c
WHERE c.city = :city
  AND EXISTS (SELECT 1 FROM events e WHERE e.customer_id = c.id AND e.type = 'cart_add' AND e.occurred_at >= :since)
  AND NOT EXISTS (SELECT 1 FROM events e WHERE e.customer_id = c.id AND e.type = 'purchase' AND e.occurred_at >= :since)`

// audience returns total and per-channel consented counts for an audience query that selects
// c.id, joining the attached consent store.
func audience(t testing.TB, d *sql.DB, q string, args ...any) (total, sms, email int) {
	t.Helper()
	full := `WITH a AS (` + q + `)
SELECT COUNT(*),
  COUNT(*) FILTER (WHERE EXISTS (SELECT 1 FROM cs.consents s WHERE s.customer_id = a.id AND s.channel = 'sms' AND s.status = 'granted')),
  COUNT(*) FILTER (WHERE EXISTS (SELECT 1 FROM cs.consents s WHERE s.customer_id = a.id AND s.channel = 'email' AND s.status = 'granted'))
FROM a`
	if err := d.QueryRow(full, args...).Scan(&total, &sms, &email); err != nil {
		t.Fatalf("%v\n%s", err, full)
	}
	return
}

func caseArgs(now time.Time) []any {
	return []any{sql.Named("city", "İstanbul"), sql.Named("since", ts(now.Add(-30*day)))}
}

func TestCaseBriefLoreal(t *testing.T) {
	c := shared(t, "loreal")
	d := c.cust
	args := caseArgs(testNow)
	total, sms, email := audience(t, d, caseBrief, args...)
	t.Logf("case brief loreal: total=%d sms=%d email=%d", total, sms, email)
	all := count(t, d, `SELECT COUNT(*) FROM customers WHERE city = 'İstanbul'`)
	if total < 200 || total > all/2 {
		t.Errorf("total = %d, want hundreds (İstanbul has %d)", total, all)
	}
	if !(sms < total && email < total && sms > 0 && email > 0) {
		t.Errorf("per-channel counts must be > 0 and below total: total=%d sms=%d email=%d", total, sms, email)
	}

	want := map[string]bool{
		"edge-no-events": false, "edge-no-consent": true, "edge-sms-only": true, "edge-email-only": true,
		"edge-purchase-no-cart": false, "edge-cart-inside-boundary": true, "edge-cart-at-boundary": true,
		"edge-cart-outside-boundary": false, "edge-purchase-just-outside": true, "edge-purchase-just-inside": false,
		"edge-signup-just-now": false, "edge-turkish-chars": false, "edge-gender-unspecified": true,
		"edge-language-en": true, "edge-household-a": true, "edge-household-b": true,
		"hostile-1": true, "hostile-6": true, "broken-phone-1": true,
	}
	for local, in := range want {
		got := count(t, d, `SELECT COUNT(*) FROM (`+caseBrief+`) a JOIN customers c ON c.id = a.id WHERE c.email = :email`,
			append(args, sql.Named("email", local+"@"+edgeDomain))...)
		if (got == 1) != in {
			t.Errorf("%s in audience = %v, want %v", local, got == 1, in)
		}
	}
	// All broken contacts are in the audience with both channels granted.
	broken := `SELECT c.id FROM (` + caseBrief + `) a JOIN customers c ON c.id = a.id WHERE c.email LIKE 'broken-%'`
	if bt, bs, be := audience(t, d, broken, args...); bt != len(brokenContacts) || bs != bt || be != bt {
		t.Errorf("broken contacts in audience = %d/%d/%d, want %d on both channels", bt, bs, be, len(brokenContacts))
	}
	// Consent-denied customer is in the audience but on no channel.
	n := count(t, d, `SELECT COUNT(*) FROM cs.consents s JOIN customers c ON c.id = s.customer_id
		WHERE c.email = ? AND s.status = 'granted'`, "edge-no-consent@"+edgeDomain)
	if n != 0 {
		t.Errorf("edge-no-consent has %d granted channels", n)
	}
	// The fixed household shares one address and keeps two emails and phones.
	if n := count(t, d, `SELECT COUNT(DISTINCT address) FROM customers WHERE email IN (?, ?)`,
		"edge-household-a@"+edgeDomain, "edge-household-b@"+edgeDomain); n != 1 {
		t.Errorf("edge household has %d addresses", n)
	}
}

// Relative windows make the shape independent of when the seed runs.
func TestAnchorInvariance(t *testing.T) {
	b := testNow.Add(17*day + 5*time.Hour + 3*time.Minute)
	for _, id := range BrandIDs() {
		ca, cb := shared(t, id), seedCell(t, id, b)
		ta, sa, ea := audience(t, ca.cust, caseBrief, caseArgs(testNow)...)
		tb, sb, eb := audience(t, cb.cust, caseBrief, caseArgs(b)...)
		if ta != tb || sa != sb || ea != eb {
			t.Errorf("%s: anchor %s -> %d/%d/%d, anchor %s -> %d/%d/%d", id, ts(testNow), ta, sa, ea, ts(b), tb, sb, eb)
		}
		if fingerprint(t, ca) == fingerprint(t, cb) {
			t.Errorf("%s: different anchor produced identical timestamps", id)
		}
	}
}

func BenchmarkRunLoreal(b *testing.B) {
	for i := 0; i < b.N; i++ {
		seedCell(b, "loreal", testNow)
	}
}
