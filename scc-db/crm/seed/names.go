package main

import "strings"

var femaleNames = []string{
	"Ayşe", "Fatma", "Zeynep", "Elif", "Emine", "Hatice", "Merve", "Büşra", "Esra", "Özlem",
	"Gizem", "Selin", "Ebru", "Derya", "Sevgi", "Gül", "Gülşen", "Hülya", "Şule", "Tuğba",
	"Yasemin", "Nur", "Damla", "İrem", "Ceren", "Melis", "Ecem", "Buse", "Sena", "Eylül",
	"Defne", "Ezgi", "Pınar", "Sibel", "Aslı", "Burcu", "Çiğdem", "Dilek", "Filiz", "Gönül",
	"Hande", "Işıl", "İpek", "Kübra", "Lale", "Meltem", "Nazlı", "Nilüfer", "Öykü", "Reyhan",
	"Seda", "Songül", "Şeyma", "Tülay", "Ümran", "Yeliz", "Zehra", "Aylin", "Berna", "Canan",
	"Duygu", "Esin", "Feride", "Gamze", "Hilal", "Nermin", "Rabia", "Sevim", "Ülkü", "Beyza",
}

var maleNames = []string{
	"Mehmet", "Mustafa", "Ahmet", "Ali", "Hüseyin", "Hasan", "İbrahim", "İsmail", "Murat", "Ömer",
	"Emre", "Burak", "Can", "Cem", "Kerem", "Mert", "Oğuz", "Serkan", "Tolga", "Uğur",
	"Yusuf", "Barış", "Çağlar", "Doğan", "Erkan", "Furkan", "Gökhan", "Halil", "Kaan", "Levent",
	"Onur", "Özgür", "Selçuk", "Şahin", "Tarık", "Ümit", "Volkan", "Yiğit", "Arda", "Emir",
	"Eren", "Berk", "Batuhan", "Şükrü", "Ferhat", "Recep",
}

var unisexNames = []string{"Deniz", "Ege", "Umut", "Evren", "Yağmur", "Bilge", "Ilgaz", "Özgür", "Derya", "Barış"}

var lastNames = []string{
	"Yılmaz", "Kaya", "Demir", "Şahin", "Çelik", "Yıldız", "Yıldırım", "Öztürk", "Aydın", "Özdemir",
	"Arslan", "Doğan", "Kılıç", "Aslan", "Çetin", "Kara", "Koç", "Kurt", "Özkan", "Şimşek",
	"Polat", "Özcan", "Korkmaz", "Çakır", "Erdoğan", "Yavuz", "Can", "Acar", "Şen", "Aktaş",
	"Güler", "Yalçın", "Güneş", "Bozkurt", "Bulut", "Keskin", "Ünal", "Turan", "Gül", "Özer",
	"Işık", "Kaplan", "Avcı", "Sarı", "Tekin", "Taş", "Köse", "Yüksel", "Ateş", "Aksoy",
	"Ekinci", "Karataş", "Uçar", "Tuncer", "Erdem", "Çiftçi", "Uysal", "Akın", "Altun", "Duman",
	"Güngör", "Kocabaş", "Sönmez", "Ağca", "Bayram", "Çolak", "Dinç", "Eren", "Gündoğdu", "Karakaya",
	"Oral", "Öz", "Savaş", "Toprak", "Ulusoy", "Yücel", "Zengin", "Akgül", "Bilgin", "Coşkun",
	"Durmaz", "Erol", "Gök", "Özbek", "Karaoğlu", "Şeker", "Büyükçelik", "Gençer",
}

var asciiFold = strings.NewReplacer(
	"İ", "i", "I", "i", "ı", "i", "Ş", "s", "ş", "s", "Ğ", "g", "ğ", "g",
	"Ü", "u", "ü", "u", "Ö", "o", "ö", "o", "Ç", "c", "ç", "c",
)

// emailLocal turns "Ayşe Nur" into "aysenur": Turkish letters folded to ASCII, [a-z0-9] only.
func emailLocal(s string) string {
	s = strings.ToLower(asciiFold.Replace(s))
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}
