# DECISIONS

Kilitlenmiş kararlar. Tartışılan maddeler `DISCUSSION.md`'de durur, kilitlenince buraya taşınır.
Her karar şu formatta yazılır: karar, gerekçe, değerlendirilen alternatifler.

Yol gösteren ilke (mail, madde 3):
> "Yalnızca gereksinimleri karşılayan değil, beklenmeyen durumlarda da kontrollü ve öngörülebilir davranan bir sistem."

---

## D01 · Backend Go
- Gerekçe: Case Go veya PHP'ye izin veriyor; ekip tercihi Go.
- Alternatif: PHP. Elendi.

## D02 · Frontend Vue + TypeScript + Bun
- Gerekçe: Vue case'te zorunlu. TypeScript tip güvenliği sağlıyor, Bun tooling ve runtime olarak kullanılıyor.

## D03 · Müşteri (marka) bazında mutlak izolasyon
Kullanıcının kararı.
- Karar: her marka kendi hücresinde (cell) çalışır. Kod ve mantık her hücrede aynıdır; veri, volume, ağ ve secret gibi kaynaklar t0 anında, yani hücre ayağa kalkarken ayrılır. Bir hücre başka bir markanın verisine erişemez, çünkü o veri o hücrede yoktur. İzolasyon bir `WHERE tenant_id = ?` satırının doğru yazılmasına bırakılmaz.
- Gerekçe:
  - Güvenlik: projenin en kritik problemi markalar arası izolasyon. Başka markanın verisini gönderme riski yapı gereği ortadan kalkar.
  - Hata izolasyonu: bir markada çıkan hata, yük ya da çökme diğer markaları etkilemez.
- Sonuç: her markanın müşteri verisi kendi SQLite dosyasında ve kendi volume'unda durur. Hücreler birbirinin ağına erişemez. Uygulamada marka kimliği hücrenin konfigürasyonundan gelir, istekten asla.
- Alternatif: tek veritabanı ve her tabloda `tenant_id` sütunu. Elendi; izolasyon her sorgunun doğruluğuna bağlı kalıyordu ve hata izolasyonu yoktu.

## D04 · Kitle kuralı formatı: JSON DSL
Kullanıcının kararı.
- Karar: LLM kitle kuralını JSON DSL olarak üretir (structured output). Kural doğrulanır, sonra parametreli SQL'e derlenir. LLM ham sorgu yazmaz, müşteri verisi görmez; sadece şemayı görür.
- Gerekçe: structured output JSON şemasını üretim anında garanti eder. GraphQL metnine böyle bir garanti yok, standart bir filtre dili de yok; onu yine biz tasarlardık.
- Alternatif: GraphQL. Elendi.
