package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// The tenant's profile comes from <tenant>/tenant.json: data only, no code.
// Every number there is a modelling choice (who the tenant's contacts are, how they behave).

// Event categories, shared by all tenants.
const (
	catSkin      = "skin_care"
	catMakeup    = "makeup"
	catHair      = "hair_care"
	catFragrance = "fragrance"
	catBody      = "body_care"
)

// archetype is a hidden customer behaviour. It only drives generation; nothing about it is stored.
type archetype int

const (
	arDormant    archetype = iota // signed up, never active
	arBrowser                     // views, rare cart_add, never buys
	arLoyal                       // frequent, recent buyer
	arOccasional                  // buys a few times a year
	arLapsed                      // used to buy, stopped 45-400 days ago
	arAbandoner                   // cart_add in the last 30 days, no purchase in the last 30 days
	arNew                         // signed up in the last 30 days
)

var archetypeNames = map[string]archetype{
	"dormant": arDormant, "browser": arBrowser, "loyal": arLoyal, "occasional": arOccasional,
	"lapsed": arLapsed, "abandoner": arAbandoner, "new": arNew,
}

// wv is a value with a weight: pick() chooses values in proportion to their weights.
type wv[T any] struct {
	v T
	w float64
}

// weighted is wv as it appears in brand.json: {"v": ..., "w": ...}.
type weighted[T any] struct {
	V T       `json:"v"`
	W float64 `json:"w"`
}

func toWV[T any](xs []weighted[T]) []wv[T] {
	out := make([]wv[T], len(xs))
	for i, x := range xs {
		out[i] = wv[T]{x.V, x.W}
	}
	return out
}

type place struct {
	city, country string
	langs         []wv[string] // preferred languages; diaspora customers often keep Turkish
}

type product struct {
	name  string
	price int64 // minor units (kuruş)
}

// profile is a tenant, ready for the generator.
type profile struct {
	id, name, sector, currency string
	customers                  int
	seed                       uint64

	genders    []wv[string]
	ages       []wv[[2]int] // inclusive age bands
	cities     []wv[string] // Turkey
	abroad     float64      // share living outside TR
	abroadAt   []wv[place]
	trEnglish  float64 // share of TR residents preferring English
	household  float64 // chance a customer joins an existing household address in their city
	archetypes []wv[archetype]
	categories []wv[string]
	catalog    map[string][]product
	qty        []wv[int]
	domains    []wv[string]

	smsRate, emailRate float64
	gapMult            float64 // >1: sessions further apart
	convMult           float64 // multiplies cart -> purchase conversion
	directP            float64 // share of purchases with no cart_add before them
	discount           float64 // share of purchases paid with a campaign discount

	hostileNames [][2]string // names that test escaping and prompt-injection defences downstream
}

// tenantFile is tenant.json.
type tenantFile struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Sector    string `json:"sector"`
	Currency  string `json:"currency"`
	Customers int    `json:"customers"`
	Seed      uint64 `json:"seed"`

	Genders    []weighted[string] `json:"genders"`
	Ages       []weighted[[2]int] `json:"ages"`
	Cities     []weighted[string] `json:"cities"`
	Abroad     float64            `json:"abroad"`
	TREnglish  float64            `json:"tr_english"`
	Household  float64            `json:"household"`
	AbroadAt   []weighted[struct {
		City    string             `json:"city"`
		Country string             `json:"country"`
		Langs   []weighted[string] `json:"langs"`
	}] `json:"abroad_at"`
	Archetypes []weighted[string] `json:"archetypes"`
	Categories []weighted[string] `json:"categories"`
	Catalog    map[string][]struct {
		Name  string `json:"name"`
		Price int64  `json:"price"`
	} `json:"catalog"`
	Quantities   []weighted[int]    `json:"quantities"`
	EmailDomains []weighted[string] `json:"email_domains"`

	SMSRate        float64 `json:"sms_rate"`
	EmailRate      float64 `json:"email_rate"`
	GapMult        float64 `json:"gap_mult"`
	ConvMult       float64 `json:"conv_mult"`
	DirectPurchase float64 `json:"direct_purchase"`
	Discount       float64 `json:"discount"`

	HostileNames [][2]string `json:"hostile_names"`
}

// loadProfile reads tenant.json. Unknown fields are an error, so a typo cannot silently become a default.
func loadProfile(path string) (*profile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	var b tenantFile
	if err := dec.Decode(&b); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	p := &profile{
		id: b.ID, name: b.Name, sector: b.Sector, currency: b.Currency, customers: b.Customers, seed: b.Seed,
		genders: toWV(b.Genders), ages: toWV(b.Ages), cities: toWV(b.Cities),
		abroad: b.Abroad, trEnglish: b.TREnglish, household: b.Household,
		categories: toWV(b.Categories), qty: toWV(b.Quantities), domains: toWV(b.EmailDomains),
		smsRate: b.SMSRate, emailRate: b.EmailRate,
		gapMult: b.GapMult, convMult: b.ConvMult, directP: b.DirectPurchase, discount: b.Discount,
		hostileNames: b.HostileNames,
		catalog:      map[string][]product{},
	}
	for _, a := range b.AbroadAt {
		p.abroadAt = append(p.abroadAt, wv[place]{place{a.V.City, a.V.Country, toWV(a.V.Langs)}, a.W})
	}
	for _, a := range b.Archetypes {
		ar, ok := archetypeNames[a.V]
		if !ok {
			return nil, fmt.Errorf("%s: unknown archetype %q", path, a.V)
		}
		p.archetypes = append(p.archetypes, wv[archetype]{ar, a.W})
	}
	for cat, items := range b.Catalog {
		for _, it := range items {
			p.catalog[cat] = append(p.catalog[cat], product{it.Name, it.Price})
		}
	}
	if p.id == "" || p.customers <= 0 || len(p.catalog[catSkin]) == 0 {
		return nil, fmt.Errorf("%s: id, customers and a skin_care catalog are required", path)
	}
	return p, nil
}
