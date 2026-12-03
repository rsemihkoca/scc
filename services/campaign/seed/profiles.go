package seed

// Brand profiles. Every number here is a modelling choice, documented in README.md.

// Canonical event categories, shared by all brands (the segment compiler maps
// "cilt bakımı" -> skin_care etc.).
const (
	catSkin      = "skin_care"
	catMakeup    = "makeup"
	catHair      = "hair_care"
	catFragrance = "fragrance"
	catBody      = "body_care"
)

// Customer behaviour archetypes. They only drive generation; nothing about them is stored.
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

type wv[T any] struct {
	v T
	w float64
}

type place struct {
	city, country string
	langs         []wv[string] // preferred languages; diaspora customers often keep Turkish
}

type product struct {
	name  string
	price int64 // kuruş
}

type profile struct {
	id, name  string
	customers int
	seed      uint64

	genders    []wv[string]
	ages       []wv[[2]int] // inclusive age bands
	cities     []wv[string] // Turkey
	abroad     float64      // share living outside TR
	abroadAt   []wv[place]
	trEnglish  float64 // share of TR residents preferring English (expats)
	household  float64 // chance a customer joins an existing household address in their city
	archetypes []wv[archetype]
	categories []wv[string]
	catalog    map[string][]product
	qty        []wv[int]
	domains    []wv[string]

	smsRate, emailRate float64

	gapMult  float64 // >1: sessions further apart (luxury, considered purchase)
	convMult float64 // multiplies cart -> purchase conversion
	directP  float64 // share of purchases with no cart_add before them
	discount float64 // share of purchases paid with a campaign discount
}

// Only L'Oréal runs today. Another brand is one more profile here (see the archive for Estée Lauder and Avon).
var brands = []profile{loreal}

// deLangs: Turkish diaspora in Germany is large; many keep Turkish as preferred language.
var deLangs = []wv[string]{{"de", 50}, {"tr", 50}}

func profileByID(id string) *profile {
	for i := range brands {
		if brands[i].id == id {
			return &brands[i]
		}
	}
	return nil
}

var loreal = profile{
	id: "loreal", name: "L'Oréal", customers: 10000, seed: 1,
	genders: []wv[string]{{"female", 82}, {"male", 15}, {"unspecified", 3}},
	ages:    []wv[[2]int]{{[2]int{18, 24}, 20}, {[2]int{25, 34}, 34}, {[2]int{35, 44}, 25}, {[2]int{45, 54}, 13}, {[2]int{55, 70}, 8}},
	cities: []wv[string]{
		{"İstanbul", 30}, {"Ankara", 11}, {"İzmir", 8}, {"Bursa", 5}, {"Antalya", 5}, {"Kocaeli", 3.5},
		{"Adana", 3}, {"Konya", 3}, {"Gaziantep", 2.5}, {"Mersin", 2.5}, {"Eskişehir", 2}, {"Kayseri", 2},
		{"Samsun", 2}, {"Tekirdağ", 1.5}, {"Muğla", 1.5}, {"Denizli", 1.5}, {"Sakarya", 1.5}, {"Trabzon", 1.5},
		{"Diyarbakır", 1.5}, {"Aydın", 1.5}, {"Manisa", 1.5}, {"Balıkesir", 1.5}, {"Şanlıurfa", 1}, {"Malatya", 1},
		{"Erzurum", 1}, {"Çanakkale", 1}, {"Hatay", 1}, {"Kahramanmaraş", 0.8}, {"Van", 0.7}, {"Kütahya", 0.5},
	},
	abroad: 0.015, trEnglish: 0.02, household: 0.06,
	abroadAt: []wv[place]{{place{"Berlin", "DE", deLangs}, 4}, {place{"Köln", "DE", deLangs}, 2}, {place{"Amsterdam", "NL", []wv[string]{{"nl", 40}, {"tr", 50}, {"en", 10}}}, 2}, {place{"Bakü", "AZ", []wv[string]{{"az", 70}, {"tr", 20}, {"en", 10}}}, 2}},
	archetypes: []wv[archetype]{
		{arDormant, 5}, {arBrowser, 12}, {arLoyal, 11}, {arOccasional, 30}, {arLapsed, 20}, {arAbandoner, 15}, {arNew, 7},
	},
	categories: []wv[string]{{catSkin, 30}, {catMakeup, 28}, {catHair, 28}, {catFragrance, 8}, {catBody, 6}},
	catalog: map[string][]product{
		catSkin: {
			{"L'Oréal Paris Revitalift %1,5 Saf Hyaluronik Asit Serum 30 ml", 89990},
			{"Garnier Micellar Kusursuz Makyaj Temizleme Suyu 400 ml", 24990},
			{"Garnier C Vitamini Parlaklık Serumu 30 ml", 42990},
			{"La Roche-Posay Effaclar Duo+ 40 ml", 99990},
			{"La Roche-Posay Cicaplast Baume B5+ 40 ml", 74990},
			{"CeraVe Nemlendirici Yüz Temizleyici 236 ml", 64990},
			{"CeraVe Nemlendirici Krem 340 g", 89990},
			{"Vichy Minéral 89 Serum 50 ml", 129990},
			{"Lancôme Advanced Génifique Serum 50 ml", 649990},
		},
		catMakeup: {
			{"Maybelline New York Lash Sensational Sky High Maskara", 44990},
			{"Maybelline Fit Me Matte + Poreless Fondöten", 39990},
			{"Maybelline SuperStay Matte Ink Likit Ruj", 37990},
			{"L'Oréal Paris Infaillible 32H Fresh Wear Fondöten", 59990},
			{"NYX Professional Makeup Butter Gloss", 29990},
			{"NYX Professional Makeup Epic Ink Eyeliner", 34990},
			{"Lancôme Teint Idole Ultra Wear Fondöten", 379990},
			{"YSL Rouge Pur Couture Ruj", 299990},
		},
		catHair: {
			{"Elseve Dream Long Şampuan 450 ml", 17990},
			{"Elseve Hyaluron Plump Saç Kremi 360 ml", 18990},
			{"Garnier Fructis Saç Maskesi 320 ml", 21990},
			{"L'Oréal Paris Excellence Creme Saç Boyası", 27990},
			{"Garnier Olia Saç Boyası", 24990},
			{"L'Oréal Professionnel Absolut Repair Maske 250 ml", 129990},
			{"Kérastase Elixir Ultime Saç Yağı 100 ml", 289990},
		},
		catFragrance: {
			{"YSL Libre EDP 50 ml", 749990},
			{"Giorgio Armani Sì EDP 50 ml", 689990},
			{"Lancôme La Vie Est Belle EDP 50 ml", 699990},
			{"Valentino Born in Roma Donna EDP 50 ml", 729990},
			{"Ralph Lauren Polo Red EDT 75 ml", 459990},
		},
		catBody: {
			{"Garnier Ambre Solaire SPF50 Güneş Spreyi 200 ml", 49990},
			{"La Roche-Posay Lipikar Baume AP+M 400 ml", 119990},
			{"CeraVe Vücut Losyonu 473 ml", 89990},
			{"L'Oréal Men Expert Hydra Energetic Duş Jeli 300 ml", 14990},
		},
	},
	qty:       []wv[int]{{1, 82}, {2, 14}, {3, 4}},
	domains:   []wv[string]{{"example.com", 50}, {"example.net", 25}, {"example.org", 25}},
	smsRate:   0.70,
	emailRate: 0.80,
	gapMult:   1.0, convMult: 1.0, directP: 0.05, discount: 0.25,
}
