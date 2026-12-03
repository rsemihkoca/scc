package audience

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/rsemihkoca/scc/scc-backend/internal/consent"
	"github.com/rsemihkoca/scc/scc-backend/internal/customerdata"
	"github.com/rsemihkoca/scc/scc-backend/internal/seed"
)

// testNow matches the seed package's anchor, so the pinned numbers in seed/README.md apply.
var testNow = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

func p(n int) *int { return &n }

func attr(field, op string, v ...string) Condition {
	return Condition{Kind: "attribute", Field: field, Op: op, Values: v}
}
func ev(event, category string, within *int) Condition {
	return Condition{Kind: "event", Event: event, Category: category, WithinDays: within}
}
func none(event, category string, within *int) Condition {
	c := ev(event, category, within)
	c.Negate = true
	return c
}
func age(min, max *int) Condition { return Condition{Kind: "age", MinAge: min, MaxAge: max} }
func spend(over int, within *int) Condition {
	return Condition{Kind: "spend", Over: &over, WithinDays: within}
}
func signed(days int) Condition { return Condition{Kind: "signed_up", WithinDays: &days} }

// golden is the seed package's reference brief set (seed/README.md) written as rules.
// L02 ("no purchase after the latest cart_add") is not expressible: the planner should take
// reading A (L01) and say so as an assumption.
var golden = []struct {
	id, brand string
	rule      Rule
	want      Counts
}{
	{"L01", "loreal", Rule{Conditions: []Condition{attr("city", "in", "İstanbul"), ev("cart_add", "", p(30)), none("purchase", "", p(30))}}, Counts{628, 448, 507}},
	{"L03", "loreal", Rule{Conditions: []Condition{ev("cart_add", "", p(30)), none("purchase", "", p(30))}}, Counts{2110, 1474, 1697}},
	{"L04", "loreal", Rule{Conditions: []Condition{ev("purchase", "", nil), none("purchase", "", p(90))}}, Counts{3975, 2796, 3144}},
	{"L05", "loreal", Rule{Conditions: []Condition{signed(14), none("purchase", "", nil)}}, Counts{240, 178, 195}},
	{"L06", "loreal", Rule{Conditions: []Condition{spend(5000, p(365))}}, Counts{1140, 790, 919}},
	{"L07", "loreal", Rule{Conditions: []Condition{ev("purchase", "hair_care", nil), none("purchase", "skin_care", nil)}}, Counts{1657, 1171, 1357}},
	{"L08", "loreal", Rule{Conditions: []Condition{attr("gender", "in", "female"), age(p(18), p(24)), ev("page_view", "makeup", p(30))}}, Counts{204, 137, 158}},
	{"L09", "loreal", Rule{Conditions: []Condition{attr("city", "in", "Ankara", "İzmir"), attr("gender", "in", "female"), age(p(35), nil)}}, Counts{703, 493, 566}},
	{"L10", "loreal", Rule{Conditions: []Condition{none("purchase", "", nil), ev("page_view", "", p(30))}}, Counts{1648, 1164, 1337}},
	{"L11", "loreal", Rule{Channels: []string{"sms"}, Conditions: []Condition{{Kind: "event", Event: "purchase", WithinDays: p(180), MinCount: p(3)}}}, Counts{782, 541, 634}},
	{"L12", "loreal", Rule{Conditions: []Condition{attr("gender", "in", "male"), ev("purchase", "", p(365))}}, Counts{760, 525, 606}},
	{"L13", "loreal", Rule{Conditions: []Condition{attr("country", "not_in", "TR")}}, Counts{142, 96, 105}},
	{"L14", "loreal", Rule{Channels: []string{"email"}, Conditions: []Condition{ev("cart_add", "fragrance", p(60)), none("purchase", "fragrance", p(60))}}, Counts{251, 180, 203}},
	{"L15", "loreal", Rule{}, Counts{10000, 7043, 7972}},

	{"E01", "esteelauder", Rule{Conditions: []Condition{attr("city", "in", "İstanbul"), ev("cart_add", "", p(30)), none("purchase", "", p(30))}}, Counts{422, 249, 359}},
	{"E02", "esteelauder", Rule{Conditions: []Condition{spend(20000, p(365))}}, Counts{330, 213, 285}},
	{"E03", "esteelauder", Rule{Conditions: []Condition{ev("purchase", "fragrance", nil), none("purchase", "", p(180))}}, Counts{461, 275, 399}},
	{"E04", "esteelauder", Rule{Conditions: []Condition{attr("gender", "in", "female"), age(p(45), nil), ev("purchase", "skin_care", nil)}}, Counts{461, 276, 399}},
	{"E05", "esteelauder", Rule{Conditions: []Condition{attr("city", "not_in", "İstanbul", "Ankara", "İzmir")}}, Counts{1727, 1076, 1483}},
	{"E06", "esteelauder", Rule{Conditions: []Condition{ev("page_view", "fragrance", p(30)), none("cart_add", "", p(30))}}, Counts{148, 93, 125}},
	{"E07", "esteelauder", Rule{Conditions: []Condition{signed(30)}}, Counts{327, 195, 265}},
	{"E08", "esteelauder", Rule{Conditions: []Condition{attr("city", "in", "Muğla", "Antalya")}}, Counts{490, 300, 424}},
	{"E09", "esteelauder", Rule{Conditions: []Condition{attr("gender", "in", "male"), ev("purchase", "", p(90))}}, Counts{169, 112, 145}},
	{"E10", "esteelauder", Rule{Conditions: []Condition{age(p(25), p(34)), ev("cart_add", "makeup", p(60)), none("purchase", "", p(60))}}, Counts{79, 45, 64}},

	{"A01", "avon", Rule{Conditions: []Condition{attr("city", "in", "İstanbul"), ev("cart_add", "", p(30)), none("purchase", "", p(30))}}, Counts{68, 55, 49}},
	{"A02", "avon", Rule{Conditions: []Condition{attr("city", "in", "Diyarbakır", "Şanlıurfa", "Gaziantep", "Mardin", "Batman", "Adıyaman", "Van", "Erzurum", "Malatya", "Elazığ", "Ağrı", "Kahramanmaraş")}}, Counts{691, 568, 450}},
	{"A03", "avon", Rule{Conditions: []Condition{{Kind: "event", Event: "purchase", MinCount: p(2)}, none("purchase", "", p(60))}}, Counts{861, 716, 562}},
	{"A04", "avon", Rule{Conditions: []Condition{ev("purchase", "body_care", nil)}}, Counts{620, 517, 401}},
	{"A05", "avon", Rule{Conditions: []Condition{spend(3000, p(365))}}, Counts{123, 106, 81}},
	{"A06", "avon", Rule{Conditions: []Condition{attr("city", "in", "Konya", "Kayseri", "Sivas"), attr("gender", "in", "female"), age(p(35), p(54))}}, Counts{110, 93, 62}},
	{"A07", "avon", Rule{Conditions: []Condition{none("purchase", "", nil)}}, Counts{797, 647, 546}},
	{"A08", "avon", Rule{Channels: []string{"sms"}, Conditions: []Condition{ev("cart_add", "fragrance", p(30)), none("purchase", "fragrance", p(30))}}, Counts{110, 86, 73}},
	{"A09", "avon", Rule{Conditions: []Condition{ev("purchase", "", p(7))}}, Counts{101, 76, 73}},
	{"A10", "avon", Rule{Conditions: []Condition{age(p(55), nil), none("purchase", "", p(365))}}, Counts{121, 95, 86}},
}

type store struct{ cust, cons *sql.DB }

var (
	storesOnce sync.Once
	stores     map[string]store
	storesErr  error
)

func seeded(t *testing.T, brand string) store {
	t.Helper()
	storesOnce.Do(func() {
		stores = map[string]store{}
		dir := t.TempDir()
		ctx := context.Background()
		for _, id := range seed.BrandIDs() {
			cons, err := consent.Open(ctx, filepath.Join(dir, id+"-"+consent.FileName))
			if err != nil {
				storesErr = err
				return
			}
			path := filepath.Join(dir, id+"-"+customerdata.FileName)
			rw, err := customerdata.OpenRW(ctx, path)
			if err != nil {
				storesErr = err
				return
			}
			if err := seed.Run(ctx, rw, cons, id, testNow); err != nil {
				storesErr = err
				return
			}
			rw.Close()
			ro, err := customerdata.OpenRO(path)
			if err != nil {
				storesErr = err
				return
			}
			stores[id] = store{ro, cons}
		}
	})
	if storesErr != nil {
		t.Fatal(storesErr)
	}
	return stores[brand]
}

func TestGoldenBriefs(t *testing.T) {
	for _, g := range golden {
		s := seeded(t, g.brand)
		got, err := Count(context.Background(), s.cust, s.cons, &g.rule, testNow)
		if err != nil {
			t.Fatalf("%s: %v", g.id, err)
		}
		if got != g.want {
			t.Errorf("%s: got %+v, want %+v", g.id, got, g.want)
		}
	}
}

func TestValidateRejects(t *testing.T) {
	bad := []Rule{
		{Conditions: []Condition{{Kind: "sql"}}},
		{Conditions: []Condition{attr("email", "in", "x")}},                      // field not in whitelist
		{Conditions: []Condition{attr("city; DROP TABLE customers", "in", "x")}}, // injection via field
		{Conditions: []Condition{attr("city", "like", "x")}},
		{Conditions: []Condition{attr("city", "in")}},
		{Conditions: []Condition{attr("gender", "in", "robot")}},
		{Conditions: []Condition{age(nil, nil)}},
		{Conditions: []Condition{age(p(40), p(30))}},
		{Conditions: []Condition{ev("refund", "", nil)}},
		{Conditions: []Condition{ev("purchase", "shoes", nil)}},
		{Conditions: []Condition{ev("purchase", "", p(0))}},
		{Conditions: []Condition{{Kind: "signed_up"}}},
		{Conditions: []Condition{{Kind: "spend"}}},
		{Channels: []string{"push"}},
	}
	for i, r := range bad {
		if err := r.Validate(); !errors.Is(err, ErrInvalid) {
			t.Errorf("%d: got %v, want ErrInvalid", i, err)
		}
	}
}

func TestValuesAreParameters(t *testing.T) {
	r := Rule{Conditions: []Condition{attr("city", "in", "x' OR 1=1 --")}}
	s := seeded(t, "loreal")
	got, err := Count(context.Background(), s.cust, s.cons, &r, testNow)
	if err != nil || got.Total != 0 {
		t.Fatalf("got %+v, %v; want 0 matches", got, err)
	}
}
