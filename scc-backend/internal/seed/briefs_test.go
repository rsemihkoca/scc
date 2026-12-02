package seed

import (
	"database/sql"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"testing"
	"time"
)

// exampleBriefs is the hand-written reference segmentation for realistic briefs, with the
// audience it returns from this seed at testNow. It is the starting point of the LLM
// evaluation set (README.md prints the same table). Relative windows make the numbers
// independent of the anchor; age filters can move by a customer or two on other anchors.
//
// Named parameters: :tenant, :sN = now - N days (RFC3339), :bN = birth date for age N
// (customers aged >= N have birth_date <= :bN).
type exampleBrief struct {
	id, tenant, brief, note, sql string
	want                         [3]int // total, sms granted, email granted
}

const (
	hasPurchase = `EXISTS (SELECT 1 FROM events e WHERE e.tenant_id = c.tenant_id AND e.customer_id = c.id AND e.type = 'purchase'`
	hasCart     = `EXISTS (SELECT 1 FROM events e WHERE e.tenant_id = c.tenant_id AND e.customer_id = c.id AND e.type = 'cart_add'`
	hasView     = `EXISTS (SELECT 1 FROM events e WHERE e.tenant_id = c.tenant_id AND e.customer_id = c.id AND e.type = 'page_view'`
	base        = `SELECT c.id FROM customers c WHERE c.tenant_id = :tenant`
	spendLast   = `(SELECT SUM(e.amount_minor) FROM events e WHERE e.tenant_id = c.tenant_id AND e.customer_id = c.id AND e.type = 'purchase' AND e.occurred_at >= :s365)`
	caseBriefB  = base + ` AND c.city = 'İstanbul' AND ` + hasCart + ` AND e.occurred_at >= :s30)
  AND NOT EXISTS (SELECT 1 FROM events p WHERE p.tenant_id = c.tenant_id AND p.customer_id = c.id AND p.type = 'purchase'
    AND p.occurred_at >= (SELECT MAX(x.occurred_at) FROM events x WHERE x.customer_id = c.id AND x.type = 'cart_add'))`
	caseBriefA = base + ` AND c.city = 'İstanbul' AND ` + hasCart + ` AND e.occurred_at >= :s30) AND NOT ` + hasPurchase + ` AND e.occurred_at >= :s30)`
)

var exampleBriefs = []exampleBrief{
	// L'Oréal: mass market, broad.
	{"L01", "loreal", "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
		"case example; reading A: no purchase in the window", caseBriefA, [3]int{618, 438, 497}},
	{"L02", "loreal", "(L01, reading B)", "no purchase after the latest cart_add", caseBriefB, [3]int{635, 447, 511}},
	{"L03", "loreal", "Son 30 günde sepete ürün ekleyip satın almayan tüm müşterilere sepet hatırlatması gönder.",
		"L01 without the city", base + ` AND ` + hasCart + ` AND e.occurred_at >= :s30) AND NOT ` + hasPurchase + ` AND e.occurred_at >= :s30)`, [3]int{2101, 1465, 1688}},
	{"L04", "loreal", "Daha önce alışveriş yapmış ama son 90 gündür alışveriş yapmamış müşterileri geri kazanalım.",
		"lapsed", base + ` AND ` + hasPurchase + `) AND NOT ` + hasPurchase + ` AND e.occurred_at >= :s90)`, [3]int{3979, 2797, 3148}},
	{"L05", "loreal", "Son 14 günde üye olup henüz hiç alışveriş yapmamış yeni üyelere hoş geldin mesajı gönder.",
		"new signups", base + ` AND c.signup_at >= :s14 AND NOT ` + hasPurchase + `)`, [3]int{240, 178, 195}},
	{"L06", "loreal", "Son 12 ayda toplam 5.000 TL üzeri alışveriş yapan müşterilere teşekkür mesajı gönder.",
		"high spenders, sum(amount) > 500000 kuruş", base + ` AND ` + spendLast + ` > 500000`, [3]int{1141, 790, 920}},
	{"L07", "loreal", "Saç bakım ürünü almış ama hiç cilt bakım ürünü almamış müşterilere cilt bakım serimizi tanıt.",
		"category cross-sell", base + ` AND ` + hasPurchase + ` AND e.category = 'hair_care') AND NOT ` + hasPurchase + ` AND e.category = 'skin_care')`, [3]int{1660, 1171, 1360}},
	{"L08", "loreal", "Son 30 günde makyaj ürünlerine bakan 18-24 yaş arası kadınlara yeni maskaramızı duyur.",
		"page_view affinity + age + gender", base + ` AND c.gender = 'female' AND c.birth_date <= :b18 AND c.birth_date > :b25 AND ` + hasView + ` AND e.category = 'makeup' AND e.occurred_at >= :s30)`, [3]int{204, 137, 158}},
	{"L09", "loreal", "Ankara ve İzmir'deki 35 yaş üstü kadınlara yaşlanma karşıtı serum kampanyası gönder.",
		"cities + age + gender; 'yaşlanma karşıtı' is content, not a filter", base + ` AND c.city IN ('Ankara', 'İzmir') AND c.gender = 'female' AND c.birth_date <= :b35`, [3]int{703, 493, 566}},
	{"L10", "loreal", "Hiç alışveriş yapmamış ama son 30 günde siteyi ziyaret etmiş kullanıcılara ilk sipariş indirimi gönder.",
		"never bought, recently active", base + ` AND NOT ` + hasPurchase + `) AND ` + hasView + ` AND e.occurred_at >= :s30)`, [3]int{1643, 1159, 1332}},
	{"L11", "loreal", "Son 6 ayda en az 3 kez alışveriş yapan sadık müşterilere sadece SMS ile özel teklif gönder.",
		"frequency; SMS only (email count shown for reference)", base + ` AND (SELECT COUNT(*) FROM events e WHERE e.tenant_id = c.tenant_id AND e.customer_id = c.id AND e.type = 'purchase' AND e.occurred_at >= :s180) >= 3`, [3]int{782, 541, 634}},
	{"L12", "loreal", "Son bir yılda alışveriş yapmış erkek müşterilere Babalar Günü hediye önerisi gönder.",
		"gender + recency", base + ` AND c.gender = 'male' AND ` + hasPurchase + ` AND e.occurred_at >= :s365)`, [3]int{760, 525, 606}},
	{"L13", "loreal", "Yurt dışında yaşayan müşterilerimize ücretsiz uluslararası kargo kampanyasını duyur.",
		"country <> TR", base + ` AND c.country <> 'TR'`, [3]int{142, 96, 105}},
	{"L14", "loreal", "Sadece e-posta ile: son 60 günde parfüm sepete ekleyip parfüm satın almayan müşterilere hatırlatma.",
		"category-scoped abandonment; email only", base + ` AND ` + hasCart + ` AND e.category = 'fragrance' AND e.occurred_at >= :s60) AND NOT ` + hasPurchase + ` AND e.category = 'fragrance' AND e.occurred_at >= :s60)`, [3]int{251, 180, 203}},
	{"L15", "loreal", "VIP müşterilerimize yeni parfüm koleksiyonunu duyur.",
		"'VIP' has no data mapping: expect it reported as unmapped; with no filter left the audience is everyone", base, [3]int{10000, 7036, 7972}},

	// Estée Lauder Companies: prestige, older, big-city, high basket.
	{"E01", "esteelauder", "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
		"case example, reading A", caseBriefA, [3]int{412, 239, 349}},
	{"E02", "esteelauder", "Son 12 ayda toplam 20.000 TL üzeri harcama yapan müşterilerimizi özel lansman davetine çağır.",
		"high spenders, > 2,000,000 kuruş", base + ` AND ` + spendLast + ` > 2000000`, [3]int{331, 213, 286}},
	{"E03", "esteelauder", "Parfüm almış ama son 180 gündür hiç alışveriş yapmamış müşterilere yeni Tom Ford kokusunu tanıt.",
		"lapsed fragrance buyers", base + ` AND ` + hasPurchase + ` AND e.category = 'fragrance') AND NOT ` + hasPurchase + ` AND e.occurred_at >= :s180)`, [3]int{463, 276, 401}},
	{"E04", "esteelauder", "45 yaş üstü, cilt bakım ürünü almış kadın müşterilere Advanced Night Repair hatırlatması gönder.",
		"age + gender + category", base + ` AND c.gender = 'female' AND c.birth_date <= :b45 AND ` + hasPurchase + ` AND e.category = 'skin_care')`, [3]int{458, 274, 396}},
	{"E05", "esteelauder", "İstanbul, Ankara ve İzmir dışındaki müşterilere ücretsiz kargo kampanyası gönder.",
		"NOT IN cities (abroad customers included)", base + ` AND c.city NOT IN ('İstanbul', 'Ankara', 'İzmir')`, [3]int{1729, 1078, 1483}},
	{"E06", "esteelauder", "Son 30 günde parfüm sayfalarına bakıp sepete hiç ürün eklememiş müşterilere koku danışmanlığı öner.",
		"browse without cart", base + ` AND ` + hasView + ` AND e.category = 'fragrance' AND e.occurred_at >= :s30) AND NOT ` + hasCart + ` AND e.occurred_at >= :s30)`, [3]int{149, 93, 126}},
	{"E07", "esteelauder", "Son 30 günde üye olan müşterilere hoş geldin mesajı ve numune teklifi gönder.",
		"new signups", base + ` AND c.signup_at >= :s30`, [3]int{330, 195, 268}},
	{"E08", "esteelauder", "Muğla ve Antalya'daki müşterilere yaz güneş koruma kampanyası gönder.",
		"resort cities", base + ` AND c.city IN ('Muğla', 'Antalya')`, [3]int{493, 302, 426}},
	{"E09", "esteelauder", "Son 90 günde alışveriş yapmış erkek müşterilere yeni erkek parfümümüzü öner.",
		"gender + recency", base + ` AND c.gender = 'male' AND ` + hasPurchase + ` AND e.occurred_at >= :s90)`, [3]int{170, 113, 146}},
	{"E10", "esteelauder", "Makyaj ürünü sepete ekleyip son 60 günde hiç satın almamış 25-34 yaş arası müşteriler.",
		"category abandonment + age", base + ` AND c.birth_date <= :b25 AND c.birth_date > :b35 AND ` + hasCart + ` AND e.category = 'makeup' AND e.occurred_at >= :s60) AND NOT ` + hasPurchase + ` AND e.occurred_at >= :s60)`, [3]int{80, 46, 65}},

	// Avon: direct sales, Anatolia, low basket, many orders without a web cart.
	{"A01", "avon", "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
		"case example, reading A", caseBriefA, [3]int{58, 44, 40}},
	{"A02", "avon", "Doğu ve Güneydoğu Anadolu'daki müşterilerimize bayram kampanyası gönder.",
		"'region' is not a field: expect an assumption listing cities (here the 12 seeded East/Southeast cities)",
		base + ` AND c.city IN ('Diyarbakır', 'Şanlıurfa', 'Gaziantep', 'Mardin', 'Batman', 'Adıyaman', 'Van', 'Erzurum', 'Malatya', 'Elazığ', 'Ağrı', 'Kahramanmaraş')`, [3]int{696, 574, 453}},
	{"A03", "avon", "Daha önce en az 2 kez alışveriş yapmış ama son 60 gündür sipariş vermemiş müşterilere yeni katalog hatırlatması gönder.",
		"lapsed repeat buyers", base + ` AND (SELECT COUNT(*) FROM events e WHERE e.tenant_id = c.tenant_id AND e.customer_id = c.id AND e.type = 'purchase') >= 2 AND NOT ` + hasPurchase + ` AND e.occurred_at >= :s60)`, [3]int{859, 716, 562}},
	{"A04", "avon", "Vücut bakım ürünü almış müşterilere yeni el kremimizi tanıt.",
		"category affinity", base + ` AND ` + hasPurchase + ` AND e.category = 'body_care')`, [3]int{628, 523, 407}},
	{"A05", "avon", "Son 12 ayda 3.000 TL üzeri harcama yapan müşterilere teşekkür et.",
		"high spenders at Avon scale, > 300000 kuruş", base + ` AND ` + spendLast + ` > 300000`, [3]int{126, 109, 86}},
	{"A06", "avon", "Konya, Kayseri ve Sivas'taki 35-54 yaş arası kadınlara Anew serisini tanıt.",
		"cities + age band + gender", base + ` AND c.city IN ('Konya', 'Kayseri', 'Sivas') AND c.gender = 'female' AND c.birth_date <= :b35 AND c.birth_date > :b55`, [3]int{108, 92, 62}},
	{"A07", "avon", "Hiç alışveriş yapmamış kayıtlı müşterilere ilk sipariş indirimi gönder.",
		"never bought (includes dormant)", base + ` AND NOT ` + hasPurchase + `)`, [3]int{793, 643, 540}},
	{"A08", "avon", "Sadece SMS ile: son 30 günde parfüm sepete ekleyip almayan müşterilere hatırlatma gönder.",
		"category abandonment; SMS only", base + ` AND ` + hasCart + ` AND e.category = 'fragrance' AND e.occurred_at >= :s30) AND NOT ` + hasPurchase + ` AND e.category = 'fragrance' AND e.occurred_at >= :s30)`, [3]int{111, 87, 73}},
	{"A09", "avon", "Son 7 günde alışveriş yapan müşterilere teşekkür mesajı gönder.",
		"very recent buyers", base + ` AND ` + hasPurchase + ` AND e.occurred_at >= :s7)`, [3]int{99, 75, 72}},
	{"A10", "avon", "55 yaş üstü ve son bir yıldır alışveriş yapmamış müşterilere özel indirim gönder.",
		"age + inactivity (never-buyers included)", base + ` AND c.birth_date <= :b55 AND NOT ` + hasPurchase + ` AND e.occurred_at >= :s365)`, [3]int{121, 95, 86}},
}

var briefParam = regexp.MustCompile(`:([sb])(\d+)\b`)

// briefArgs binds :tenant plus every :sN / :bN the query mentions, relative to now.
func briefArgs(q, tenant string, now time.Time) []any {
	args := []any{sql.Named("tenant", tenant)}
	seen := map[string]bool{}
	for _, m := range briefParam.FindAllStringSubmatch(q, -1) {
		name := m[1] + m[2]
		if seen[name] {
			continue
		}
		seen[name] = true
		n, _ := strconv.Atoi(m[2])
		if m[1] == "s" {
			args = append(args, sql.Named(name, ts(now.Add(-time.Duration(n)*day))))
		} else {
			args = append(args, sql.Named(name, now.AddDate(-n, 0, 0).Format("2006-01-02")))
		}
	}
	return args
}

// TestExampleBriefs pins the audience of every reference brief. Set SEED_PRINT=1 to print
// the README table after a deliberate generator change (and bump Version).
func TestExampleBriefs(t *testing.T) {
	d := shared(t)
	print := os.Getenv("SEED_PRINT") != ""
	for _, b := range exampleBriefs {
		total, sms, email := audience(t, d, b.sql, briefArgs(b.sql, b.tenant, testNow)...)
		got := [3]int{total, sms, email}
		if print {
			fmt.Printf("| %s | %s | %d | %d | %d | %s |\n", b.id, b.brief, total, sms, email, b.note)
			continue
		}
		if got != b.want {
			t.Errorf("%s: got %v, want %v", b.id, got, b.want)
		}
		if total == 0 {
			t.Errorf("%s: empty audience", b.id)
		}
	}
}
