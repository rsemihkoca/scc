package main

import (
	"fmt"
	"math/rand/v2"
)

// Turkish postal addresses: "<Mahalle> Mah. <Sokak> Sok. No:<n> D:<d>, <PK> <İlçe>/<İl>".
// The postal code starts with the province plate code, as in real Turkish codes.

var plateCodes = map[string]int{
	"Adana": 1, "Adıyaman": 2, "Afyonkarahisar": 3, "Ağrı": 4, "Ankara": 6, "Antalya": 7, "Aydın": 9,
	"Balıkesir": 10, "Bursa": 16, "Çanakkale": 17, "Çorum": 19, "Denizli": 20, "Diyarbakır": 21,
	"Elazığ": 23, "Erzurum": 25, "Eskişehir": 26, "Gaziantep": 27, "Hatay": 31, "Mersin": 33,
	"İstanbul": 34, "İzmir": 35, "Kayseri": 38, "Kocaeli": 41, "Konya": 42, "Kütahya": 43,
	"Malatya": 44, "Manisa": 45, "Kahramanmaraş": 46, "Mardin": 47, "Muğla": 48, "Ordu": 52,
	"Sakarya": 54, "Samsun": 55, "Sivas": 58, "Tekirdağ": 59, "Tokat": 60, "Trabzon": 61,
	"Şanlıurfa": 63, "Van": 65, "Yozgat": 66, "Aksaray": 68, "Batman": 72,
}

var districts = map[string][]string{
	"İstanbul": {"Kadıköy", "Üsküdar", "Beşiktaş", "Şişli", "Ataşehir", "Bakırköy", "Bahçelievler", "Esenyurt",
		"Pendik", "Kartal", "Maltepe", "Ümraniye", "Beylikdüzü", "Başakşehir", "Sarıyer", "Fatih", "Beyoğlu", "Küçükçekmece"},
	"Ankara":        {"Çankaya", "Keçiören", "Yenimahalle", "Mamak", "Etimesgut", "Sincan", "Altındağ", "Gölbaşı"},
	"İzmir":         {"Karşıyaka", "Bornova", "Konak", "Buca", "Karabağlar", "Bayraklı", "Çiğli", "Urla"},
	"Bursa":         {"Nilüfer", "Osmangazi", "Yıldırım", "Mudanya", "İnegöl"},
	"Antalya":       {"Muratpaşa", "Konyaaltı", "Kepez", "Alanya", "Manavgat"},
	"Muğla":         {"Bodrum", "Fethiye", "Marmaris", "Menteşe", "Milas"},
	"Kocaeli":       {"İzmit", "Gebze", "Darıca", "Gölcük", "Başiskele"},
	"Adana":         {"Seyhan", "Çukurova", "Yüreğir", "Sarıçam"},
	"Konya":         {"Selçuklu", "Meram", "Karatay", "Ereğli"},
	"Gaziantep":     {"Şahinbey", "Şehitkamil", "Nizip"},
	"Mersin":        {"Yenişehir", "Mezitli", "Toroslar", "Akdeniz", "Tarsus"},
	"Eskişehir":     {"Tepebaşı", "Odunpazarı"},
	"Kayseri":       {"Melikgazi", "Kocasinan", "Talas"},
	"Samsun":        {"Atakum", "İlkadım", "Canik"},
	"Trabzon":       {"Ortahisar", "Akçaabat", "Yomra"},
	"Diyarbakır":    {"Kayapınar", "Bağlar", "Yenişehir", "Sur"},
	"Şanlıurfa":     {"Haliliye", "Eyyübiye", "Karaköprü", "Siverek"},
	"Tekirdağ":      {"Süleymanpaşa", "Çorlu", "Çerkezköy"},
	"Denizli":       {"Pamukkale", "Merkezefendi"},
	"Hatay":         {"Antakya", "İskenderun", "Defne"},
	"Manisa":        {"Yunusemre", "Şehzadeler", "Akhisar"},
	"Balıkesir":     {"Altıeylül", "Karesi", "Edremit", "Bandırma"},
	"Aydın":         {"Efeler", "Kuşadası", "Nazilli", "Didim"},
	"Sakarya":       {"Adapazarı", "Serdivan", "Erenler"},
	"Malatya":       {"Battalgazi", "Yeşilyurt"},
	"Erzurum":       {"Yakutiye", "Palandöken", "Aziziye"},
	"Van":           {"İpekyolu", "Tuşba", "Edremit"},
	"Kahramanmaraş": {"Onikişubat", "Dulkadiroğlu", "Elbistan"},
}

var mahalleler = []string{
	"Cumhuriyet", "Atatürk", "Yeni", "Fatih", "Bahçelievler", "Yıldız", "Gazi", "Mimar Sinan", "Hürriyet",
	"İstiklal", "Barbaros", "Zafer", "Kazım Karabekir", "Yunus Emre", "Mevlana", "Esentepe", "Güzelyalı",
	"Çamlık", "Şirinevler", "Merkez", "Kültür", "Sahil", "Adalet", "Selimiye", "Osmanağa", "Feneryolu",
}

var sokaklar = []string{
	"Gül", "Lale", "Menekşe", "Papatya", "Okul", "Cami", "Çınar", "Ihlamur", "Söğüt", "Akasya",
	"Begonya", "Karanfil", "Manolya", "Nergis", "Sümbül", "Zambak", "Şehit Er Ali Demir", "Bağ", "Pınar", "Değirmen",
}

func turkishAddress(r *rand.Rand, city string) string {
	district := "Merkez"
	if ds := districts[city]; len(ds) > 0 {
		district = ds[r.IntN(len(ds))]
	}
	street := sokaklar[r.IntN(len(sokaklar))] + " Sok."
	switch r.IntN(4) {
	case 0:
		street = fmt.Sprintf("%d. Sok.", 1000+r.IntN(4000)) // numbered streets are common
	case 1:
		street = sokaklar[r.IntN(len(sokaklar))] + " Cad."
	}
	apt := ""
	if r.Float64() < 0.8 { // most people live in apartment buildings
		apt = fmt.Sprintf(" D:%d", 1+r.IntN(24))
	}
	return fmt.Sprintf("%s Mah. %s No:%d%s, %02d%03d %s/%s",
		mahalleler[r.IntN(len(mahalleler))], street, 1+r.IntN(120), apt,
		plateCodes[city], r.IntN(1000), district, city)
}

// Addresses of customers living abroad, in the local format.
var abroadStreets = map[string][]string{
	"Berlin":    {"Sonnenallee", "Kottbusser Damm", "Karl-Marx-Straße", "Hermannstraße"},
	"Köln":      {"Keupstraße", "Venloer Straße", "Aachener Straße"},
	"Amsterdam": {"Javastraat", "Kinkerstraat", "Overtoom"},
	"Bakü":      {"Nizami küç.", "Füzuli küç.", "Bülbül pr."},
	"Londra":    {"Green Lanes", "Kingsland Road", "Stoke Newington High Street"},
	"Dubai":     {"Al Wasl Road", "Sheikh Zayed Road", "Jumeirah Beach Road"},
	"Paris":     {"Rue du Faubourg Saint-Denis", "Rue de Strasbourg", "Boulevard de Strasbourg"},
}

var abroadPostal = map[string]string{
	"Berlin": "%05d Berlin", "Köln": "%05d Köln", "Amsterdam": "10%02d AB Amsterdam", "Bakü": "AZ%04d Bakü",
	"Londra": "N%d 4AB, Londra", "Dubai": "PO Box %d, Dubai", "Paris": "750%02d Paris",
}

var abroadPostalRange = map[string][2]int{
	"Berlin": {10115, 14199}, "Köln": {50667, 51149}, "Amsterdam": {11, 99}, "Bakü": {1000, 1150},
	"Londra": {1, 22}, "Dubai": {10000, 99999}, "Paris": {1, 20},
}

func abroadAddress(r *rand.Rand, city string) string {
	ss := abroadStreets[city]
	pr := abroadPostalRange[city]
	return fmt.Sprintf("%s %d, "+abroadPostal[city], ss[r.IntN(len(ss))], 1+r.IntN(200), pr[0]+r.IntN(pr[1]-pr[0]+1))
}
