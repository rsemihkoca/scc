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

var brands = []profile{loreal, esteeLauder, avon}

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

var esteeLauder = profile{
	id: "esteelauder", name: "Estée Lauder Companies", customers: 5000, seed: 2,
	genders: []wv[string]{{"female", 78}, {"male", 19}, {"unspecified", 3}},
	ages:    []wv[[2]int]{{[2]int{18, 24}, 6}, {[2]int{25, 34}, 22}, {[2]int{35, 44}, 32}, {[2]int{45, 54}, 25}, {[2]int{55, 72}, 15}},
	cities: []wv[string]{
		{"İstanbul", 42}, {"Ankara", 14}, {"İzmir", 11}, {"Antalya", 6}, {"Bursa", 5}, {"Muğla", 4},
		{"Kocaeli", 3}, {"Eskişehir", 2}, {"Adana", 2}, {"Mersin", 2}, {"Tekirdağ", 1.5}, {"Konya", 1.5},
		{"Gaziantep", 1.5}, {"Kayseri", 1}, {"Samsun", 1}, {"Trabzon", 1}, {"Çanakkale", 1}, {"Denizli", 1},
	},
	abroad: 0.03, trEnglish: 0.04, household: 0.04,
	abroadAt: []wv[place]{{place{"Londra", "GB", []wv[string]{{"en", 70}, {"tr", 30}}}, 3}, {place{"Dubai", "AE", []wv[string]{{"en", 60}, {"ar", 25}, {"tr", 15}}}, 3}, {place{"Berlin", "DE", deLangs}, 2}, {place{"Paris", "FR", []wv[string]{{"fr", 60}, {"tr", 40}}}, 2}},
	archetypes: []wv[archetype]{
		{arDormant, 5}, {arBrowser, 10}, {arLoyal, 16}, {arOccasional, 31}, {arLapsed, 18}, {arAbandoner, 14}, {arNew, 6},
	},
	categories: []wv[string]{{catSkin, 40}, {catMakeup, 25}, {catFragrance, 28}, {catHair, 7}},
	catalog: map[string][]product{
		catSkin: {
			{"Estée Lauder Advanced Night Repair Serum 50 ml", 689990},
			{"Estée Lauder Revitalizing Supreme+ Krem 50 ml", 549990},
			{"Clinique Moisture Surge 100H 50 ml", 219990},
			{"Clinique Dramatically Different Nemlendirici Jel 125 ml", 189990},
			{"Clinique Take The Day Off Temizleme Balmı 125 ml", 169990},
			{"Origins GinZing Göz Kremi 15 ml", 139990},
			{"La Mer Crème de la Mer 30 ml", 1549990},
			{"La Mer The Concentrate 30 ml", 2299990},
		},
		catMakeup: {
			{"Estée Lauder Double Wear Fondöten 30 ml", 259990},
			{"MAC Matte Ruj", 129990},
			{"MAC Studio Fix Fluid SPF15 Fondöten", 219990},
			{"MAC Prep + Prime Fix+ 100 ml", 149990},
			{"Bobbi Brown Vitamin Enriched Face Base 50 ml", 289990},
			{"Too Faced Better Than Sex Maskara", 159990},
			{"Clinique Almost Lipstick Black Honey", 109990},
		},
		catFragrance: {
			{"Jo Malone London Wood Sage & Sea Salt Cologne 100 ml", 799990},
			{"Jo Malone London English Pear & Freesia Cologne 30 ml", 379990},
			{"Tom Ford Black Orchid EDP 50 ml", 949990},
			{"Tom Ford Oud Wood EDP 50 ml", 1499990},
			{"Le Labo Santal 33 EDP 50 ml", 1349990},
			{"Estée Lauder Beautiful Belle EDP 50 ml", 459990},
			{"Kilian Paris Love, Don't Be Shy EDP 50 ml", 1699990},
		},
		catHair: {
			{"Aveda Invati Advanced Şampuan 200 ml", 159990},
			{"Aveda Botanical Repair Saç Maskesi 150 ml", 219990},
			{"Bumble and bumble Hairdresser's Invisible Oil 100 ml", 189990},
		},
	},
	qty:       []wv[int]{{1, 92}, {2, 7}, {3, 1}},
	domains:   []wv[string]{{"example.com", 50}, {"example.net", 25}, {"example.org", 25}},
	smsRate:   0.60, // luxury customers guard their phone number
	emailRate: 0.85,
	gapMult:   1.5, convMult: 0.85, directP: 0.04, discount: 0.10,
}

var avon = profile{
	id: "avon", name: "Avon", customers: 2500, seed: 3,
	genders: []wv[string]{{"female", 90}, {"male", 7}, {"unspecified", 3}},
	ages:    []wv[[2]int]{{[2]int{18, 24}, 12}, {[2]int{25, 34}, 26}, {[2]int{35, 44}, 28}, {[2]int{45, 54}, 22}, {[2]int{55, 70}, 12}},
	cities: []wv[string]{
		{"İstanbul", 16}, {"Ankara", 7}, {"İzmir", 5}, {"Konya", 5}, {"Bursa", 4.5}, {"Adana", 4},
		{"Gaziantep", 4}, {"Şanlıurfa", 4}, {"Diyarbakır", 4}, {"Kayseri", 3.5}, {"Mersin", 3.5}, {"Hatay", 3},
		{"Kahramanmaraş", 3}, {"Samsun", 3}, {"Malatya", 3}, {"Erzurum", 3}, {"Van", 3}, {"Antalya", 3},
		{"Trabzon", 2.5}, {"Ordu", 2.5}, {"Sivas", 2.5}, {"Manisa", 2.5}, {"Balıkesir", 2}, {"Denizli", 2},
		{"Elazığ", 2}, {"Tokat", 2}, {"Kütahya", 1.5}, {"Afyonkarahisar", 1.5}, {"Aksaray", 1.5}, {"Yozgat", 1.5},
		{"Çorum", 1.5}, {"Batman", 1.5}, {"Mardin", 1.5}, {"Adıyaman", 1.5}, {"Ağrı", 1},
	},
	abroad: 0.005, trEnglish: 0.005, household: 0.10, // family members share one catalogue
	abroadAt: []wv[place]{{place{"Berlin", "DE", deLangs}, 1}},
	archetypes: []wv[archetype]{
		{arDormant, 6}, {arBrowser, 6}, {arLoyal, 22}, {arOccasional, 30}, {arLapsed, 22}, {arAbandoner, 8}, {arNew, 6},
	},
	categories: []wv[string]{{catSkin, 20}, {catMakeup, 25}, {catFragrance, 25}, {catBody, 20}, {catHair, 10}},
	catalog: map[string][]product{
		catSkin: {
			{"Avon Anew Renewal Power Serum 30 ml", 64990},
			{"Avon Anew Ultimate Gece Kremi 50 ml", 54990},
			{"Avon Nutra Effects Nemlendirici 50 ml", 22990},
			{"Avon Clearskin Yüz Yıkama Jeli 150 ml", 13990},
		},
		catMakeup: {
			{"Avon True Colour Ruj", 16990},
			{"Avon Mark Big & False Lash Maskara", 19990},
			{"Avon Power Stay 24H Fondöten", 29990},
			{"Avon Glimmerstick Göz Kalemi", 11990},
			{"Avon Hydramatic Mat Ruj", 22990},
		},
		catFragrance: {
			{"Avon Far Away EDP 50 ml", 44990},
			{"Avon Little Black Dress EDP 50 ml", 39990},
			{"Avon Today Tomorrow Always EDP 50 ml", 49990},
			{"Avon Black Suede Erkek EDT 75 ml", 34990},
			{"Avon Imari EDT 50 ml", 29990},
		},
		catBody: {
			{"Avon Care El Kremi 75 ml", 6990},
			{"Avon Skin So Soft Kuru Yağ Spreyi 150 ml", 18990},
			{"Avon Senses Duş Jeli 500 ml", 12990},
			{"Avon Care Vücut Losyonu 400 ml", 14990},
			{"Avon Roll-on Deodorant 50 ml", 7990},
		},
		catHair: {
			{"Avon Advance Techniques Şampuan 400 ml", 12990},
			{"Avon Advance Techniques Saç Kremi 250 ml", 11990},
			{"Avon Advance Techniques Saç Serumu 30 ml", 15990},
		},
	},
	qty:       []wv[int]{{1, 60}, {2, 25}, {3, 10}, {4, 5}}, // catalogue orders, multiples are common
	domains:   []wv[string]{{"example.com", 50}, {"example.net", 25}, {"example.org", 25}},
	smsRate:   0.82, // direct-sales brand, SMS is the main channel
	emailRate: 0.65,
	gapMult:   1.1, convMult: 1.1, directP: 0.30, discount: 0.40, // orders via representative skip the web cart
}
