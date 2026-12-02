package seed

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"sort"
	"time"
)

const day = 24 * time.Hour

// historyWindow bounds how far back behaviour is generated.
const historyWindow = 540 * day

type event struct {
	typ      string
	at       time.Time
	category string // "" -> NULL
	product  string // "" -> NULL
	amount   int64  // 0 -> NULL (never 0 for cart_add / purchase)
}

type permission struct {
	granted bool
	at      time.Time
}

type customer struct {
	first, last, email, phone string
	language                  string
	city, country, address    string
	birthDate, gender         string
	signupAt                  time.Time
	sms, mail                 permission
	events                    []event
}

// generateBrand builds one brand's data in memory. It is a pure function of (brand, now):
// the brand has its own fixed PCG streams and never looks at other brands, and every time
// is now minus a duration, so audience counts for relative windows ("last 30 days") do
// not depend on when it runs.
func generateBrand(p *profile, now time.Time) []customer {
	g := &gen{
		r:          rand.New(rand.NewPCG(0x5CC5EED, p.seed)),
		ra:         rand.New(rand.NewPCG(0xADD7E55, p.seed)),
		p:          p,
		now:        now,
		emails:     map[string]bool{},
		phones:     map[string]bool{},
		households: map[string][]*household{},
	}
	fixed := g.fixedCustomers()
	cs := make([]customer, 0, p.customers)
	for len(cs) < p.customers-len(fixed) {
		cs = append(cs, g.randomCustomer())
	}
	return append(cs, fixed...)
}

type household struct {
	address, last string
	size          int
}

type gen struct {
	r          *rand.Rand // behaviour and profile stream
	ra         *rand.Rand // language, address and household stream (kept apart so adding them did not reshuffle behaviour)
	p          *profile
	now        time.Time
	emails     map[string]bool
	phones     map[string]bool
	households map[string][]*household // by city

	c       *customer
	primary string // the customer's favourite category
}

func pick[T any](r *rand.Rand, xs []wv[T]) T {
	var total float64
	for _, x := range xs {
		total += x.w
	}
	f := r.Float64() * total
	for _, x := range xs {
		if f < x.w {
			return x.v
		}
		f -= x.w
	}
	return xs[len(xs)-1].v
}

// ago returns now minus a uniformly random duration in [lo, hi), whole seconds.
func (g *gen) ago(lo, hi time.Duration) time.Time {
	s := int64(lo/time.Second) + g.r.Int64N(int64((hi-lo)/time.Second))
	return g.now.Add(-time.Duration(s) * time.Second)
}

func (g *gen) between(from, to time.Time) time.Time {
	if !to.After(from) {
		return from
	}
	return from.Add(time.Duration(g.r.Int64N(int64(to.Sub(from)/time.Second))) * time.Second)
}

var phonePrefixes = []string{
	"501", "505", "506", "507", "530", "531", "532", "533", "534", "535", "536", "537", "538", "539",
	"541", "542", "543", "544", "545", "546", "547", "548", "549", "551", "552", "553", "554", "555", "559",
}

func (g *gen) phone() string {
	for {
		p := fmt.Sprintf("+90%s%07d", phonePrefixes[g.r.IntN(len(phonePrefixes))], g.r.IntN(10_000_000))
		if !g.phones[p] {
			g.phones[p] = true
			return p
		}
	}
}

func (g *gen) email(first, last string, birthYear int) string {
	base := emailLocal(first)
	switch g.r.IntN(4) {
	case 0:
		base += emailLocal(last)
	case 1:
		base += "." + emailLocal(last)
	case 2:
		base += "_" + emailLocal(last) + fmt.Sprint(birthYear%100)
	default:
		base += "." + emailLocal(last) + fmt.Sprint(g.r.IntN(1000))
	}
	domain := pick(g.r, g.p.domains)
	e := base + "@" + domain
	for n := 2; g.emails[e]; n++ {
		e = fmt.Sprintf("%s%d@%s", base, n, domain)
	}
	g.emails[e] = true
	return e
}

func (g *gen) birthDate(age int) string {
	return g.now.AddDate(-age, 0, -g.r.IntN(365)).Format("2006-01-02")
}

func (g *gen) consent(rate float64, signup time.Time) permission {
	return permission{granted: g.r.Float64() < rate, at: g.between(signup, g.now)}
}

func (g *gen) randomCustomer() customer {
	r, p := g.r, g.p
	c := customer{country: "TR"}
	c.gender = pick(r, p.genders)
	switch c.gender {
	case "female":
		c.first = femaleNames[r.IntN(len(femaleNames))]
		if r.Float64() < 0.12 {
			c.first += " " + femaleNames[r.IntN(len(femaleNames))]
		}
	case "male":
		c.first = maleNames[r.IntN(len(maleNames))]
	default:
		c.first = unisexNames[r.IntN(len(unisexNames))]
	}
	c.last = lastNames[r.IntN(len(lastNames))]
	band := pick(r, p.ages)
	age := band[0] + r.IntN(band[1]-band[0]+1)
	c.birthDate = g.birthDate(age)
	if r.Float64() < p.abroad {
		pl := pick(r, p.abroadAt)
		c.city, c.country = pl.city, pl.country
		c.language = pick(g.ra, pl.langs)
		c.address = abroadAddress(g.ra, c.city)
	} else {
		c.city = pick(r, p.cities)
		c.language = "tr"
		if g.ra.Float64() < p.trEnglish {
			c.language = "en"
		}
		g.homeAddress(&c)
	}
	c.email = g.email(c.first, c.last, g.now.Year()-age)
	c.phone = g.phone()

	ar := pick(r, p.archetypes)
	switch ar {
	case arNew:
		c.signupAt = g.ago(0, 30*day)
	case arLapsed:
		c.signupAt = g.ago(200*day, 4*365*day)
	default:
		c.signupAt = g.ago(45*day, 4*365*day)
	}
	c.sms = g.consent(p.smsRate, c.signupAt)
	c.mail = g.consent(p.emailRate, c.signupAt)

	g.c, g.primary = &c, pick(r, p.categories)
	g.behave(ar)
	g.c = nil
	return c
}

// homeAddress gives c a new address, or with p.household chance moves c into a recent
// household of the same city (2-4 people; most share the family name). Email and phone
// stay personal.
func (g *gen) homeAddress(c *customer) {
	hs := g.households[c.city]
	if g.ra.Float64() < g.p.household {
		var open []*household
		for i := len(hs) - 1; i >= 0 && len(open) < 20; i-- {
			if hs[i].size < 4 {
				open = append(open, hs[i])
			}
		}
		if len(open) > 0 {
			h := open[g.ra.IntN(len(open))]
			h.size++
			c.address = h.address
			if g.ra.Float64() < 0.75 {
				c.last = h.last
			}
			return
		}
	}
	c.address = turkishAddress(g.ra, c.city)
	g.households[c.city] = append(hs, &household{address: c.address, last: c.last, size: 1})
}

// behave appends the archetype's events to g.c, in time order.
func (g *gen) behave(ar archetype) {
	c, p, r := g.c, g.p, g.r
	from := c.signupAt
	if w := g.now.Add(-historyWindow); from.Before(w) {
		from = w
	}
	conv := func(x float64) float64 { return math.Min(0.95, x*p.convMult) }
	switch ar {
	case arDormant:
	case arBrowser:
		g.run(from, g.now, 60, 0.12, 0, false)
	case arLoyal:
		g.run(from, g.now, 24, 0.55, conv(0.75), true)
	case arOccasional:
		g.run(from, g.now, 70, 0.45, conv(0.6), true)
	case arLapsed:
		to := g.ago(45*day, 400*day)
		if to.Sub(from) < 60*day {
			from = to.Add(-60 * day)
		}
		g.run(from, to, 40, 0.5, conv(0.65), true)
	case arAbandoner:
		boundary := g.now.Add(-31 * day)
		if r.Float64() < 0.65 { // returning customer who has bought before
			g.run(from, boundary, 60, 0.45, conv(0.6), true)
		} else {
			g.run(from, boundary, 60, 0.15, 0, false)
		}
		for _, t := range g.times(1+r.IntN(3), g.now.Add(-30*day+time.Hour), g.now.Add(-time.Hour)) {
			g.session(t, 1, 0, false)
		}
	case arNew:
		for _, t := range g.times(r.IntN(4), c.signupAt, g.now) {
			g.session(t, 0.5, conv(0.4), true)
		}
	}
	slices.SortStableFunc(c.events, func(a, b event) int { return a.at.Compare(b.at) })
}

func (g *gen) times(n int, from, to time.Time) []time.Time {
	ts := make([]time.Time, n)
	for i := range ts {
		ts[i] = g.between(from, to)
	}
	sort.Slice(ts, func(i, j int) bool { return ts[i].Before(ts[j]) })
	return ts
}

// run emits sessions between from and to with exponential gaps (mean in days, scaled by brand).
func (g *gen) run(from, to time.Time, meanGapDays, cartP, convP float64, canBuy bool) {
	mean := meanGapDays * g.p.gapMult * float64(day/time.Second)
	gap := func(scale float64) time.Duration {
		return time.Duration(math.Max(3600, g.r.ExpFloat64()*mean*scale)) * time.Second
	}
	for t := from.Add(gap(0.5)); t.Before(to); t = t.Add(gap(1)) {
		g.session(t, cartP, convP, canBuy)
	}
}

func (g *gen) seconds(lo, hi int) time.Duration {
	return time.Duration(lo+g.r.IntN(hi-lo)) * time.Second
}

// session: 1-2 page views, maybe a cart_add, maybe a purchase of the same product.
func (g *gen) session(t time.Time, cartP, convP float64, canBuy bool) {
	r, p := g.r, g.p
	cat := g.primary
	if r.Float64() >= 0.65 {
		cat = pick(r, p.categories)
	}
	items := p.catalog[cat]
	ws := make([]wv[product], len(items))
	for i, it := range items { // cheaper products are more popular
		ws[i] = wv[product]{it, 1 / math.Sqrt(float64(it.price))}
	}
	prod := pick(r, ws)

	for i, n := 0, 1+r.IntN(2); i < n; i++ {
		switch x := r.Float64(); {
		case i == 0 && x < 0.2: // home page
			g.emit(event{typ: "page_view", at: t})
		case x < 0.5: // category listing
			g.emit(event{typ: "page_view", at: t, category: cat})
		default: // product page
			g.emit(event{typ: "page_view", at: t, category: cat, product: prod.name})
		}
		t = t.Add(g.seconds(20, 240))
	}
	if r.Float64() >= cartP {
		return
	}
	amount := prod.price * int64(pick(r, p.qty))
	buy := canBuy && r.Float64() < convP
	direct := buy && r.Float64() < p.directP
	if !direct {
		g.emit(event{typ: "cart_add", at: t, category: cat, product: prod.name, amount: amount})
	}
	if buy {
		if r.Float64() < p.discount {
			amount = amount * int64(100-[]int{10, 15, 20, 30}[r.IntN(4)]) / 100
		}
		g.emit(event{typ: "purchase", at: t.Add(g.seconds(120, 1200)), category: cat, product: prod.name, amount: amount})
	}
}

func (g *gen) emit(e event) {
	if e.at.After(g.now) || e.at.Before(g.c.signupAt) {
		return
	}
	g.c.events = append(g.c.events, e)
}
