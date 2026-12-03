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

## D05 · Testler ayrı klasörde, senaryo odaklı
Kullanıcının kararı.
- Karar: Her bileşenin testleri kendi `tests/` klasöründe (ör. `scc-backend-brief/tests/`). Testler sadece dışa açık davranışı, gerçek senaryolarla test eder. Amaç coverage değil: ilgili senaryoda yanlış çıktıyı ve bozulmayı yakalamak.
- Gerekçe: SSOT ve single responsibility. Kod klasöründe sadece kod durur; test, bileşenin dış sözleşmesini doğrular. Dışarıdan tetiklenemeyen iç kodun ayrıca test edilmesi gerekmez.
- Ödünleşim: Go'da paket klasördür; ayrı klasördeki test unexported koda erişemez. Go geleneği testi kodun yanına koymaktır; bilerek ayrıldık.

## D06 · Veri: veri sahibine göre ayrı PostgreSQL server'ları, init SQL ile
Kullanıcının kararı.
- Karar: Veritabanları dosya değil, ayrı server (PostgreSQL container'ları), `scc-db/` altında veri sahibine göre:
  - `scc-db/crm/`: CRM (tenant, contacts, events, consents). Veri platformunun verisi. Brief servisi buna salt okunur rolle (`crm_reader`) bağlanır; yazamaz, DB yetkisiyle zorlanır.
  - `scc-db/brief/`: brief servisinin kendi verisi.
- Her DB'nin şeması ve verisi kendi `init/` klasöründe; Postgres boş volume'da bir kez çalıştırır. Şema tek yerde: testler de aynı dosyaları yükler.
- CRM verisi `scc-seed` aracıyla üretilip repoya konur (`init/02-data.sql.gz`, `make crm-data`). Üretim sabit bir anchor'la yapılır (aynı girdi, aynı dosya); yükleme anında bütün tarihler o ana kaydırılır, "son 30 gün" kaymaz.
- Şimdilik tek tenant (L'Oréal). Marka başına ayrı stack (D03) ikinci tenant geldiğinde kurulur.
- Alternatifler: SQLite dosyası (kullanıcı istemedi); her açılışta veri basan seed container'ı (veri repoda görünmez, her ortamda yeniden üretilir).

## D06a · İsimlendirme: CRM dili
Kullanıcının kararı.
- Karar: Müşteri verisinin bounded context'i `crm`; tablolar `tenant` (platformu kullanan şirket), `contacts` (ulaşılabilir kişiler), `events`, `consents`. Kodda ve şemada tenant adı (L'Oréal) geçmez; sadece verisinde.
- Gerekçe: "customer" belirsizdi (bizim müşterimiz L'Oréal, onun müşterileri contact). Generic isimler her tenant için aynı.

## D07 · Kod yapısı: parçalı ve sade
- Karar: Repo kökünde sadece sistemi kaldıran şeyler (docker-compose.yml, Makefile) ve dokümanlar. Her parça kendi klasöründe, kendi Dockerfile'ı ve kendi `go.mod`'u ile: `scc-backend/<servis>` (şimdilik `brief-service`), `scc-db`, `scc-seed`, `scc-client`, `scc-infra`, `scc-docs`.
- Go servisi içinde: `main.go` sadece config + elle bağlama (DI container yok), tüm endpoint'ler tek dosyada (`api/routes.go`), paketler özelliğe göre (`brief`, `crm`), statüler typed sabit (`brief.Status`) ve geçiş kuralları tek yerde.
- Gerekçe: Hızlı okunur, hızlı review edilir; az kod, net sorumluluk. Kaynak: go.dev "Organizing a Go module", Mat Ryer "How I write HTTP services in Go after 13 years", Ben Johnson "Standard Package Layout".
- Alternatif: `cmd/` + `internal/` katmanları, tek go.mod. Elendi: küçük bir servis için fazla katman.

## D08 · GitOps
Kullanıcının kararı.
- Karar: Her şey git'te yazılı. Manuel operasyon yok; her işlem script'li (Makefile, compose). Her şey bir agent tarafından okunabilir, denetlenebilir, çalıştırılabilir ve gözlemlenebilir olmalı. Secret'lar da git'te, sops (age) ile şifreli (`scc-infra/`); değerleri sadece sahibinin Mac'i çözer.
- Gerekçe: Tekrarlanabilirlik ve denetlenebilirlik; ortam bilgisi kimsenin kafasında ya da elle yapılmış bir ayarda kalmaz.

## D09 · Tek ortam, tek repo
Kullanıcının kararı.
- Karar: Tek ortam bu Mac (docker compose, hot reload). Coolify ve uzak ortamlar kullanılmıyor. Tek repo `rsemihkoca/scc`; altyapı (`scc-infra`) da bu repoda.
