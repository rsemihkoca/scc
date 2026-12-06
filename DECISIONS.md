# DECISIONS

Kilitlenmiş kararlar. Tartışılan maddeler `DISCUSSION.md`'de durur, kilitlenince buraya taşınır.
Her karar şu formatta yazılır: karar, gerekçe, değerlendirilen alternatifler.

Yol gösteren ilke (mail, madde 3):
> "Yalnızca gereksinimleri karşılayan değil, beklenmeyen durumlarda da kontrollü ve öngörülebilir davranan bir sistem."

Ürün yaklaşımı (D00, aşağıda): pazarlamacıya en az kararı aldırıp funnel'ı olabildiğince otomatik kurmak.

---

## D00 · Pazarlamacı az karar verir, funnel kendiliğinden kurulur
Kullanıcının (ürün sahibi) yaklaşımı, 6 Aralık. Diğer bütün ürün kararları buna göre okunur.
- **Karar:** Pazarlamacı ne istediğini kendi cümlesiyle yazar; kitle kuralı, sayım, kanal başına funnel, mesajlar, kişiselleştirme, isim kısaltma, karakter dönüşümü, yasal ret satırı, gönderim hızı, tekrar denemeler ve izin kontrolü sistem tarafından yapılır. Pazarlamacıdan yalnızca gerçekten onun vermesi gereken kararlar istenir:
  - brief belirsizse kısa seçmeli sorular (tahmin edilmez, D22),
  - kabul edilmesi gereken uyarılar (kitle değişti, isimler kısaldı, 18 yaş altı),
  - tek bir onay (mesaj ve alıcılar dondurulur, D17).
- **Gerekçe:** Case'in amacı brief'ten gönderime giden yolu kısaltmak. Her ek ayar pazarlamacıya hata yapma fırsatı ve zaman maliyeti demek. Sistem bir şeyi kendisi doğru yapabiliyorsa sormaz, ama yaptığını her adımda açıkça gösterir (D22: ne sayıldığı kuraldan yazılır, AI'ın kendi anlatımından değil).
- **Sınır:** Otomasyon kararı gizlemez. Otomatik yapılan her şey ekranda görünür ve geri alınabilir: düzenlenebilir mesaj, Fix düğmesi, duraklat/durdur.
- **Alternatif:** Klasik segment oluşturucu (alan alan filtre, kanal seçimi, gönderim ayarları). Elendi: kontrolü artırır ama kararı ve hatayı pazarlamacıya yükler.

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
- Sonuç: her markanın müşteri verisi kendi PostgreSQL sunucusunda ve kendi volume'unda durur (D06). Hücreler birbirinin ağına erişemez. Uygulamada marka kimliği hücrenin konfigürasyonundan gelir, istekten asla.
- Bu teslimde tek hücre var (L'Oréal). İzolasyon yapı gereği (bir hücrede başka markanın verisi yok); ikinci bir hücre çalıştırılarak gösterilmedi.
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
- CRM verisi `scc-db/crm/seed` aracıyla üretilip repoya konur (`init/02-data.sql.gz`, `make crm-data`). Üretim sabit bir anchor'la yapılır (aynı girdi, aynı dosya); yükleme anında bütün tarihler o ana kaydırılır, "son 30 gün" kaymaz.
- Şimdilik tek tenant (L'Oréal). Marka başına ayrı stack (D03) ikinci tenant geldiğinde kurulur.
- Alternatifler: SQLite dosyası (kullanıcı istemedi); her açılışta veri basan seed container'ı (veri repoda görünmez, her ortamda yeniden üretilir).

## D06a · İsimlendirme: CRM dili
Kullanıcının kararı.
- Karar: Müşteri verisinin bounded context'i `crm`; tablolar `tenant` (platformu kullanan şirket), `contacts` (ulaşılabilir kişiler), `events`, `consents`. Kodda ve şemada tenant adı (L'Oréal) geçmez; sadece verisinde.
- Gerekçe: "customer" belirsizdi (bizim müşterimiz L'Oréal, onun müşterileri contact). Generic isimler her tenant için aynı.

## D07 · Kod yapısı: parçalı ve sade
- Karar: Repo kökünde sadece sistemi kaldıran şeyler (docker-compose.yml, Makefile) ve dokümanlar. Her parça kendi klasöründe, kendi Dockerfile'ı ve kendi `go.mod`'u ile: `scc-backend/<servis>` (`brief-service`, mock SMS ve email provider'ları), `scc-db` (CRM seed'i dahil: `scc-db/crm/seed`), `scc-client`, `scc-docs`.
- Go servisi içinde: `main.go` sadece config + elle bağlama (DI container yok), tüm endpoint'ler tek dosyada (`api/routes.go`), paketler özelliğe göre (`brief`, `crm`), statüler typed sabit (`brief.Status`) ve geçiş kuralları tek yerde.
- Gerekçe: Hızlı okunur, hızlı review edilir; az kod, net sorumluluk. Kaynak: go.dev "Organizing a Go module", Mat Ryer "How I write HTTP services in Go after 13 years", Ben Johnson "Standard Package Layout".
- Alternatif: `cmd/` + `internal/` katmanları, tek go.mod. Elendi: küçük bir servis için fazla katman.

## D08 · GitOps
Kullanıcının kararı.
- Karar: Her şey git'te yazılı. Manuel operasyon yok; her işlem script'li (Makefile, compose). Her şey bir agent tarafından okunabilir, denetlenebilir, çalıştırılabilir ve gözlemlenebilir olmalı. Tek secret (Anthropic anahtarı) git'te değil: gitignore'lu `.env` dosyasında; şablonu `.env.example` (6 Aralık: değerlendirenler çalıştırabilsin diye sops kaldırıldı).
- Gerekçe: Tekrarlanabilirlik ve denetlenebilirlik; ortam bilgisi kimsenin kafasında ya da elle yapılmış bir ayarda kalmaz.

## D09 · Tek ortam, tek repo
Kullanıcının kararı.
- Karar: Geliştirme ortamı yerel docker compose (hot reload); yayın için `docker-compose.prod.yml` (distroless, nginx), AI bütçesi D25'teki gibi ayrı. Tek repo `rsemihkoca/scc`. Anahtar `.env`'den okunur (case'in istediği gibi); sops/`scc-infra` 6 Aralık'ta kaldırıldı.

## D10 · Hazır, güvenilir açık kaynak bileşen > kendi yazdığımız
Kullanıcının kararı. Mimari ilke.
- Karar: Bir iş için güvenilir, bakımı süren bir açık kaynak bileşen varsa onu kullanırız; kendimiz yazmayız. Kendi kodumuz sadece bize özgü iş kuralı (domain) içindir.
- Gerekçe: Hız (yazılmış ve test edilmiş), güvenlik (başkalarının bulduğu açıklar kapanmış), sağlamlık (gerçek kullanımda sınanmış).
- Uygulama: Her bileşen seçiminde güvenilirlik (bakım, sürüm, kullanım), sorumluluğa uyum ve tek kaynak kuralımızla (şema `scc-db`'de) uyum kontrol edilir.

## D11 · Brief servisinin kütüphaneleri
Kullanıcının kararı (araştırma: 4 Aralık).
- HTTP + API sözleşmesi: Huma v2 (tipli handler'lar, istek doğrulama, OpenAPI). LLM akışı (mesaj yazımı): Huma SSE; gönderim durumu sorgulamayla (D41).
- Config: caarlos0/env (tek tipli Config struct). Log: slog. Metrics: Prometheus client_golang. Health: /healthz, /readyz.
- Rate limit: golang.org/x/time/rate.
- Test: testify/require; LLM için elle yazılmış sahte adapter.
- Client tipleri: openapi-typescript + openapi-fetch (OpenAPI'den üretilir).
- Mimari: özellik paketleri (D07: `planning`, `audience`, `campaign`, `sending`, `crm`…), dış dünya küçük arayüzlerin arkasında (ör. AI için tek `planner.Model` portu), main.go'da elle bağlama; DI container yok.
- Kapandı: DB erişimi Jet (D34), kuyruk River (D27; Restate elendi, D21).

## D12 · DSL: aşamalı doğrulama hattı, sadece SELECT
Kullanıcının kararı (araştırma: 4 Aralık).
- Karar: Kitle kuralı kendi küçük tipli dilimiz (`scc-backend/dsl`). Hazır filtre dilleri (CEL, JsonLogic, Hasura/Mongo filtreleri) olay bazlı koşulları (son N günde yaptı/yapmadı, en az N kez, toplam harcama) desteklemiyor; segmentasyon ürünleri de kendi tipli dilini kullanıyor. SQL üretimi hazır bileşende: go-jet (D10).
- Hat: decode (JSON, boyut, üst seviye) → schema (her koşul kendi türüne uyar: alanlar, tipler, enum'lar) → semantic (sınırlar, çelişkiler, tenant'ın gerçek değerleri, tekrarlar) → normalize (tek biçim, hash) → compile (jet). Her aşama kendi sorunlarının hepsini birlikte döner; sonraki aşama çalışmaz. Yeni bir hatalı örnek görüldükçe önce teste, sonra `semanticChecks` listesine eklenir.
- Sadece okuma, üç bağımsız katman: derleyici yalnızca `SelectStatement` üretir ve değerler hep parametredir; DSL kaynağında jet'in `Raw` kapıları yasak (test); sorgular yazma yetkisi olmayan `crm_reader` rolüyle, read-only transaction'da çalışır.
- Tablo tipleri CRM şemasından üretilir (`make dsl-gen`); şemanın tek kaynağı `scc-db`.

## D13 · AI ile kaliteyi korumanın iki test döngüsü
Kullanıcının kararı.
- Kural → SQL → sayım: altın brief'lerin kuralları seed'li CRM'de bilinen kitleyi vermeli (`dsl/tests/testdata/golden.json`).
- Brief → kural (prompt): her prompt sürümü önceki bütün brief örneklerini geçmeli. Prompt "When / Do / Always" satırlarından oluşur; her satır tek kural, kurallar çelişmez ve tekrar etmez.
- Örnekler ve uç durumlar arttıkça testler büyür; farklı bakış açısı için senaryolar ileride birden fazla agent'la üretilir.

## D14 · Determinizm > olasılık
Kullanıcının kararı.
- Karar: Kodla karar verilebilecek her şey kodla verilir; ihtimale bırakılmaz. LLM yalnızca doğal dili yapıya çevirir (brief → netleştirme soruları / kural); çıktısı her zaman deterministik olarak doğrulanır (DSL hattı), sayılar ve kararlar koddan gelir.

## D15 · Netleştirme aşaması (brief → netleştirme → kural)
Kullanıcının kararı.
- Brief'ten sonra bir netleştirme adımı vardır; netleştirilecek bir şey yoksa görünmez.
- En fazla 5 soru (tur başına), en fazla 2 tur; sonrasında netleşmeyen kısım "uygulanmadı" olarak gösterilip devam edilir.
- Her soru seçeneklidir; her seçenek DSL'in ifade edebildiği bir yorumdur ve yanında kitle sayısı gösterilir. "Başka" ile serbest cevap da verilebilir; verisi olmayan bir cevap tekrar sorulur, asla uydurulmaz ya da sessizce düşürülmez.
- Cevaplar AI destekli olarak brief'in yeni sürümünü oluşturur; eski sürümler saklanır. Kural her zaman son sürümden üretilir (SSOT).
- Kim karar verir: makul varsayılan varsa sistem (varsayımı gösterir); varsayılan yoksa ve kitleyi ciddi değiştiriyorsa kullanıcıya sorulur; yapılamaz/yapılmamalı olan (izin aşma, veri değiştirme, gömülü talimat) reddedilir.
- Kullanıcıya kitlenin nasıl daraldığı her kanal için bir huniyle (funnel) gösterilir: herkes → izin → her koşul; çubuklar aynı ölçekte.

## D16 · 18 yaş altı: engel değil, uyarı
Kullanıcının kararı (6 Aralık).
- Kitlede 18 yaş altı kişi varsa gönderim engellenmez; kitle ekranında uyarı ikonu, kaç kişi olduğu ve kısa bir açıklama gösterilir. Kararı pazarlamacı verir.

## D17 · Kitle onay anında dondurulur
Kullanıcının kararı (6 Aralık).
- Onay anında kuralın o anki sonucu (kişi ve kanal listesi) kampanyaya yazılır; gönderim bu listeye yapılır, kural yeniden çalıştırılmaz. Onaydan sonra kitleye giren kişi almaz.
- Gönderim anında yalnızca daralma olur: izni geri çekilen kişiye o kanaldan gönderilmez (izin her zaman en güncel haliyle uygulanır).

## D18 · AI cevapları kaybolmaz
Kullanıcının kararı (6 Aralık).
- Modelin her cevabı (istek, prompt sürümü, model, ham çıktı, hata, süre) veritabanından bağımsız, repoda duran bir kayıt dosyasına da yazılır. Veritabanı sıfırlansa da kayıtlar durur.
- Amaç: hataları bu gerçek cevaplardan teste çevirmek ve anahtar olmadan çalışan bir "kayıttan oynatan" LLM provider'ı (demo, `docker compose up`) beslemek.

## D19 · Her brief'ten tek kampanya; kitle her seferinde baştan hesaplanır
Kullanıcının kararı (6 Aralık).
- Bir brief'ten tek kampanya çıkar (`UNIQUE(brief_id)`); ikinci oluşturma mevcut kampanyayı döner.
- Kitle hiçbir zaman önceki bir hesaplamadan alınmaz: her plan ve onay anında kural CRM'e karşı yeniden sayılır (izinler, şehirler, davranışlar değişir). Onayda yeniden sayılan sonuç dondurulur (D17); ekranda planlamadaki sayıyla farkı gösterilir.

## D20 · Aynı kişiye aynı gün başka kampanya: engel yok (aynı mesaj hariç, D45)
Case'e göre değerlendirildi (6 Aralık): case'in kuralı "aynı kişiye aynı mesaj iki kez gitmez"; frekans sınırı istemiyor.
- Karar: Aynı mesajın iki kez gitmemesi kampanya içinde kampanya + kişi + kanal tekilliğiyle, kampanyalar arasında mesaj talebiyle (D45) garanti edilir. Farklı kampanyalar arasında frekans sınırı yok; çekirdek akışa ek karmaşıklık getirmemek için uyarı da şimdilik yok.
- İleride: onay ekranında "bu kişilerden N'i son 24 saatte başka bir kampanya aldı" bilgisi (Fable önerisi).

## D21 · Restate kullanılmıyor
- Restate (dayanıklı yürütme) brief planlamasında şunları kendiliğinden verirdi: brief başına tek yazıcı (virtual object, bizim kilidimiz), her AI çağrısının günlüğe yazılması (servis çökerse kaldığı adımdan devam, ödenmiş çağrı tekrar edilmez), "planlanıyor" durumunun ve yarım kalan planı yeniden başlatmanın ücretsiz gelmesi. Gönderimde de duraklat/devam/dur için uygun.
- Ayrıntılı araştırma (6 Aralık, `scc-docs/research/2026-12-06-restate.md`): Restate'te saniye başına hız sınırı yok (sadece eşzamanlılık sınırı), yan etkiler tam olarak bir kez değil (idempotency anahtarı yine şart), lisans BSL, gönderimde ikinci bir doğruluk kaynağı yaratır. Gönderim için Postgres'te bir kuyruk daha basit; planlama için uygun ama şart değil.
- Elendi (kullanıcının kararı, 6 Aralık): ciddi bir basitlik ve kod azalması getirmiyor. Planlamada verdiği şeyler (kilit, "planlanıyor" durumu, yeniden deneme) yazılmış ve test edilmiş durumda; gönderimde de sorumlulukları üstlenmiyor (bkz. D27). Ayrı bir sunucu, SDK modeli ve deterministik tekrar kuralları ekler; değerlendirenin de bunu öğrenmesi gerekir. Bir marka = bir servis örneği olduğu için süreç içi kilit + Postgres'te saklanan "planning" durumu + River (D27; işler durum değişikliğiyle aynı transaction'da) aynı garantileri bu ölçekte veriyor. Gönderim birden fazla örneğe çıkarsa yeniden değerlendirilir.

## D22 · AI'ın hesap verebilirliği: açık > örtük
Kullanıcının kararı (6 Aralık). Mimari ilke.
- Karar: Pazarlamacı hiçbir zaman "AI burayı nasıl yorumladı?" diye sormak zorunda kalmamalı. AI'ın her çıktısı insanın rahatça denetleyebileceği biçimde gösterilir: neyi anladı (brief'teki kelime → anlamı), neyi varsaydı, neyi uygulayamadı ve neden, ve sonuçta tam olarak neyin sayıldığı.
- Sayılan şeyin tarifi AI'ın kendi anlatımından değil, kuraldan kodla üretilir (huni satırları: "added to cart between …"). AI'ın açıklaması ile kural ayrışırsa geçerli olan kuraldır ve ekranda kuralın kendisi görünür.
- Kitleyi genişleten her şey (bir filtrenin uygulanamaması, "herkes") kodla işaretlenir ve pazarlamacının açık onayı olmadan kampanyaya geçemez.
- Gerekçe: AI'ın çıktısı ancak denetlenebildiği ölçüde güvenilirdir (accountability). Her AI cevabı ayrıca kaydedilir (D18).

## D23 · Rıza gönderim anında yeniden kontrol edilir (TOCTOU)
Kullanıcının kararı (6 Aralık).
- Sorun: Kontrol anı ile kullanım anı farklıdır (time-of-check to time-of-use). Kitle onayda dondurulur (D17), gönderim dakikalar ya da (duraklatılırsa) günler sonra olur; bu arada kişi iznini geri çekebilir. Onaydaki kontrole güvenmek, izni olmayan birine mesaj göndermek demektir.
- Örnek: 10:00'da kampanya onaylanır, Ayşe'nin SMS izni var ve dondurulan listeye girer. Kampanya 10:05'te duraklatılır. 14:00'te Ayşe SMS iznini geri çeker (CRM güncellenir). 16:00'da kampanya devam ettirilir. Onaydaki kontrole güvenilirse Ayşe'ye 16:00'da izinsiz SMS gider; kontrol doğru yapılmıştır ama artık doğru değildir.
- Neden onayda yetmez: onaydaki kontrol "o an"ın gerçeğidir; gönderim başka bir andır. Duraklatma, yeniden deneme (429, hata) ve kuyruk beklemesi bu iki anı istediğimiz kadar uzaklaştırır.
- Karar: Her gönderimden hemen önce kişinin o kanaldaki izni CRM'den yeniden okunur; izin yoksa ya da bilinmiyorsa gönderilmez (fail closed) ve "rıza yok" olarak işaretlenir. Kontrol ile gönderim arasında kalan milisaniyelik pencere kabul edilir ve belgelenir.
- Gerekçe: İzinsiz ticari ileti yasal bir yükümlülük ihlalidir (Türkiye'de İYS / 6563 sayılı kanun, AB'de GDPR/ePrivacy); bu yüzden kural koddadır, AI'a ya da önceki bir kontrole bırakılmaz.

## D24 · Müşterinin veritabanında değişiklik yapmayız
Kullanıcının kararı (6 Aralık).
- Karar: CRM müşterinindir. Ona yalnızca okuma yetkisiyle bağlanırız; index, tablo, view ya da başka bir şema değişikliği yapmayız ve sorgularımızın belirli index'lere güvenmesini varsaymayız. Seed'deki index'ler yalnızca bizim yerel kopyamız içindir.
- Sonuç: Performans gerektiğinde çözüm bizim tarafımızdadır (sorgu sayısını azaltmak, tek okuma anında toplamak, sonuçları kendi veritabanımızda tutmak), müşterinin şemasında değil.

## D25 · AI çağrı bütçesi
Kullanıcının kararı (6 Aralık).
- Karar: Yayındaki demo (sahibinin anahtarı, `docker-compose.prod.yml`) AI'a giden istekleri günde 5, ayda 50 ile sınırlar. Kendi anahtarıyla yerelde çalıştıran (`docker compose up`) için varsayılan günde 200, ayda 2000'dir; değerlendirici iki brief'ten sonra durmaz (değerlendirme 2'nin bulgusu). İkisi de ortam değişkeniyle değiştirilebilir (`AI_DAILY_LIMIT`, `AI_MONTHLY_LIMIT`). Sayılan, bir planlama denemesi, bir mesaj yazımı ya da bir seçenek isteğidir (her birinin içindeki model çağrıları ayrıca sayılmaz). Sayım veritabanında tutulur, servis yeniden başlasa da sıfırlanmaz. Sınır dolunca kayıtlı briefler (D18, kayıttan oynatma) çalışmaya devam eder.

## D26 · Kod ilkeleri
Kullanıcının kararı (6 Aralık). Her review bu listeye göre yapılır.
- İnsan okuması önce gelir: kod kendini açıklar ve kendinden hesap verir; iyi uygulanmış, okunurluğu artıran design pattern'ler (OOP temelli düşünce) tercih edilir.
- High cohesion, loose coupling; single responsibility (doğru ayrıştırma) ve single source of truth.
- Open/closed: yeni bir tür/kural/kanal eklemek var olan kodu değiştirmeden genişletmeyle olur.
- Sıfır kırılganlık; strictly typed (null yok, eksik alan yeni bir tiptir).
- Deterministik, stokastik değil: async, timeout ve hata durumlarında ne olacağı kodda açıkça yazılıdır.
- Basit ve okunur; aynı işi yapan güvenilir, yaygın bir üçüncü parti kütüphane/pattern/entegrasyon varsa onu kullan (D10).

## D27 · Gönderim kuyruğu: River (OSS)
Kullanıcının kararı (6 Aralık). Araştırma: `scc-docs/research/2026-12-06-river.md`.
- Karar: Gönderim işleri River ile çalışır (Go, Postgres üstünde iş kuyruğu, MPL-2.0). Kendi gönderim tablomuz (`deliveries`) iş kayıtlarının yanında durur.
- Neden River:
  - **Transactional:** işler, kampanyayı `sending`'e geçiren transaction'da kuyruğa yazılır (`InsertManyTx`; D40'tan beri pazarlamacı "Start sending" dediğinde). Transaction geri alınırsa iş de yoktur; ayrı bir outbox ve aktarıcı süreç yazmayız. Veritabanımız zaten Postgres: yeni bir altyapı (Redis, ayrı sunucu) gelmez.
  - **Hazır sorumluluklar:** yeniden deneme ve backoff, 429'da `Retry-After` kadar erteleme (deneme hakkından düşmez), kalıcı hatada iptal, kuyruk duraklatma/devam ettirme, çöken işlerin kurtarılması (kaldığı yerden devam). Bunlar bizim yazacağımız ~600-1.000 satırdı.
  - **Görünürlük:** River UI işleri durumlarına göre gösterebilir (bu teslimde yığına eklenmedi); metrik middleware'i hazır. İş ekranı (kampanya bazında gönderildi/başarısız/bekliyor) yine bizim `deliveries` tablomuzdan gelir.
  - Test yardımcıları (`rivertest`) gerçek Postgres'le çalışır; testlerimizin yaklaşımıyla aynı.
- River'ın üstlenmediği, bizde kalanlar:
  - **İdempotency (en önemlisi):** River işi en az bir kez çalıştırır; provider çağrısından sonra, kaydetmeden önce çökme olursa iş tekrar çalışır. Bu yüzden: `UNIQUE(campaign_id, contact_id, channel)` kalıcı "iki kez yok" garantisidir; gönderim kimliği provider'a idempotency anahtarı olarak gider (provider aynı anahtarı ikinci kez göndermez); "gönderildi" kaydı ile işin tamamlanması tek transaction'dadır; iş başlarken kayıt zaten "gönderildi" ise hiçbir şey yapılmaz.
  - **Kanal başına saniyede 100:** OSS'de hız sınırı yok (Pro'daki sınır eşzamanlılık, saniye değil) → kanal başına `x/time/rate`; tek süreç için doğru.
  - **Rıza gönderim anında (D23).**
- Riskler: 0.x sürüm (kırıcı değişiklikler changelog'da), sürüm sabitlenir. Alternatifler ve neden elendikleri araştırma dosyasında (Temporal, Restate, Asynq, NATS…).

## D28 · Bir SMS her zaman tek SMS, bir email tek email
Kullanıcının kararı (6 Aralık, ilk halinin yerine: "bölme yok, MUST").
- Neden: 160 karakter, standart SMS alfabesiyle (GSM-7) tek bir SMS'in boyu. Türkçe harfler (ş, ğ, ı, İ, ç) mesajı UCS-2'ye geçirir: tek SMS 70 karaktere düşer, uzun mesaj parçalara bölünür ve her parça ayrı ücretlenir. Türkçe ulusal karakter tablosu (3GPP 23.038 "Turkish single shift") Türkçe harfleri ~155 karakterle taşır ama sağlayıcı ve operatör desteğine bağlıdır; kullanıcı standart karakterlerle ilerlemeyi seçti (kullanıcının diline göre içerik case'te bonus).
- Karar:
  - SMS yalnızca standart karakterlerle yazılır. Türkçe harfler deterministik olarak aksansız yazılır (ş→s, ğ→g, ı→i, İ→I, ç→c; ö, ü, Ç GSM-7'dedir ve kalır), hem metinde hem içine konan isimde (`campaign.ToGSM`). Bunun dışında taşınamayan karakter (emoji vb.) hata olur.
  - Kişiye giden metin (isim doldurulmuş) en fazla 160 karakterdir. İsim gerekirse kısaltılır: tam ad → ilk ad → baş harf. Baş harfle bile sığmayan şablon onaylanamaz (uyarı değil, engel). Onay ekranı kaç ismin kısaltılacağını gösterir.
  - Email konusu en fazla 80 karakter, aynı kural.
  - Mock SMS provider da 160'ı aşan ya da standart dışı karakter içeren SMS'i reddeder (sözleşme iki tarafta da yazılı).

## D29 · Kod ve paket düzeni: göreli yol yok, Bun ≥ 1.4
Kullanıcının kararı (6 Aralık), H28 expo uygulamasındaki düzenden.
- Client'ta import'lar her zaman kaynak kökünden: `@/api`, `@/components/...` (tsconfig `paths` + Vite alias); `../` yok.
- Go tarafında `replace ../dsl` yerine Go workspace (`scc-backend/go.work`).
- Bun tek paket yöneticisi ve çalışma ortamı; en az 1.4 (`engines`, `packageManager`, container `oven/bun:1.4`). `bunfig.toml`: tam sürüm (exact), script'ler Bun'da.
- TypeScript `strict` üstüne: `noUncheckedIndexedAccess`, `noImplicitOverride`, `noPropertyAccessFromIndexSignature` (D26: sıfır kırılganlık).

## D30 · Gönderimin tasarımı
Gönderim parçasında (ayrı fork) alındı; D17, D23, D27, D28 üzerine.
- **İş = teslimat satırı:** onaylanan her (kişi, kanal) satırı tek bir River işi. Onay yalnızca mesajı ve alıcıları dondurur (D40); pazarlamacı gönderim sayfasında başlatınca (`POST /api/campaigns/{id}/start` → `sending.EnqueueTx`) işler kuyruğa yazılır ve kampanya aynı transaction'da `approved → sending` olur. Geri alınan bir başlatma iş bırakmaz.
- **Kampanya başına bir kuyruk** (`campaign_<id>`): duraklatma River'ın kendi kuyruk duraklatmasıdır (iş çekilmez, bekleyen kampanya CPU harcamaz); duraklatma veritabanında durduğu için servis yeniden başlasa da sürer. Kanal başına kuyruk elendi: bir kampanyayı duraklatmak için her işin tek tek ertelenmesi gerekirdi.
- **Kanal başına tek sınırlayıcı** (`x/time/rate`, burst 1, sınırın %5 altında: 95/s), bütün kampanyalar için ortak. Pay neden: tam 100/s'de gönderilen istekler provider'a ağ yüzünden birkaç milisaniye sıkışarak varıyor ve bir saniyelik pencerede 101 ölçüldü (test yakaladı); sınır provider'ın saydığıdır; tek gönderici süreç varsayımı (birden fazla süreçte paylaşılan bir sınırlayıcı gerekir). Ölçüm provider tarafında yapılır: iki kampanya aynı anda, SMS tepe değeri ≤ 100/s.
- **Asla iki kez (D27):** `UNIQUE(campaign, contact, channel)`; provider'a idempotency anahtarı olarak teslimat id'si; "gönderildi" ile işin tamamlanması tek transaction (`JobCompleteTx`); satırı zaten sonuçlanmış bir iş hiçbir şey yapmaz; River'ın tekil işleri aynı teslimat için ikinci işi kuyruğa bile almaz.
- **Her sonuç kodda yazılı (D14):** duraklatılmış → bekle (snooze, deneme sayılmaz); durdurulmuş → cancelled; o an rıza yok → skipped_no_consent (D23, CRM'den gönderimden hemen önce `crm_sender` ile okunur, bulunamayan kişi de rızasız sayılır: fail closed); adres kullanılamaz → skipped_invalid_address; kabul → sent; 429 → Retry-After kadar bekle, 20 kez sonra failed; 4xx → failed (tekrar denenmez); 5xx/zaman aşımı/bağlantı → artan bekleme ile tekrar, 8 denemeden sonra failed.
- **Durdurma:** bekleyen satırlar cancelled olur; yolda olup provider'ın kabul ettiği mesaj yine de sent yazılır (gerçekte gitti; kayıt gerçeği söyler).
- **Tamamlanma:** son bekleyen satır sonuçlanınca kampanya `completed`. Aynı anda biten iki teslimatın birbirini beklemede görmemesi için sonuçlandırma kampanya satırını kilitler (testin yakaladığı yarış).
- **Göç:** River tabloları servis açılırken veritabanı sahibi rolüyle (`BRIEF_OWNER_DATABASE_URL`) `rivermigrate` ile kurulur; uygulama rolü `brief_app` onları varsayılan yetkilerle (02-roles.sql) kullanır.
- **Mock provider'lar** (`scc-backend/mock-providers`, kullanıcının isteğiyle 6 Aralık: gerçek hayatta olduğu gibi iki ayrı servis — `mock-sms-provider`, `mock-email-provider` — kendi API şekilleriyle: SMS `{to, text}`, email `{to, subject, body}`; hata motoru ortak `provider` paketinde): her hata (500, 429, gecikme, kabul edip cevabı geciktirme, bozuk adres) idempotency anahtarının ve kaçıncı deneme olduğunun hash'iyle seçilir: aynı çalıştırma aynı sonucu verir; aynı anahtar asla ikinci kez teslim edilmez. `/stats` testlerin ölçtüğü yer; `/reset` testlerin kullandığı kontrol.

## D34 · SQL'i elle yazmayız: Jet
Kullanıcının kararı (6 Aralık).
- Karar: Bütün sorgular go-jet ile tipli kurulur: CRM'e giden DSL sorguları (D12) ve kendi veritabanımızın (brief, kampanya, bütçe) sorguları. Tablo tipleri veritabanından üretilir (`make dsl-gen`, `make brief-gen`); bir kolonun adı değişirse kod derlenmez.
- Uygulama: `briefdb` paketi Jet ifadelerini pgx ile çalıştırır (`One`, `All`, `Scan`, `Exec`, `Named`); store'larda, bütçede ve CRM okuyucularında elle SQL yoktur. İstisnalar: toplu alıcı yazımı pgx `CopyFrom` (COPY protokolü, SQL metni değil) ve testlerin fixture verisi.
- Elendi: sqlc (SQL'i elle yazıp ondan Go üretir; elle SQL istemiyoruz ve iki araç olurdu).

## D35 · Şema değişikliği: Atlas (deklaratif)
Kullanıcının kararı (6 Aralık).
- Karar: Brief veritabanının şeması tek bir dosyada, istenen hali olarak durur (`scc-db/brief/schema.sql`). Atlas her açılışta (`brief-migrate`, compose) canlı veritabanını bu dosyayla karşılaştırır, farkı planlar ve uygular; elle migration dosyası yazılmaz. `make migrate-plan` ne değişeceğini değiştirmeden gösterir.
- Roller ve yetkiler init SQL'de; Atlas'ın sonradan oluşturduğu her tablo `brief_app`'e otomatik yetkilendirilir (default privileges).
- Testler aynı dosyadan boş veritabanı kurar (tek kaynak).
- CRM şeması müşterinindir (D24): ona migration uygulamayız; seed'in init SQL'i yalnızca yerel kopyamız içindir.
- River'ın kuyruk tabloları River'ın kendisinindir (kendi migrator'ı kurar); Atlas `river_*` nesnelerini hariç tutar (`--exclude`). Bunu ilk birleştirmede Atlas'ın River tablolarını silmeye kalkışmasıyla öğrendik; Atlas işlemi transaction içinde geri aldı, veri kaybı olmadı.
- Elendi: goose / golang-migrate (sıralı, elle yazılan SQL migration'ları).

## D36 · İmajlar: geliştirme ve üretim ayrı hedefler
Kullanıcının isteği (6 Aralık: "docker boyutları").
- Her Dockerfile iki hedefli: `dev` (hot reload, kaynak bind-mount) ve `prod`.
- brief-service: `dev` air'i ayrı bir aşamada derleyip yalnızca ikili dosyasını alır (air'in modül/derleme önbelleği imaja girmez): 767 → 393 MB. `prod`: statik Go ikilisi, distroless/nonroot: 32 MB.
- client: `dev` oven/bun:1.4-alpine: 375 → 174 MB. `prod`: derlenmiş dosyalar nginx-unprivileged üzerinde, API'yi de o iletir (SSE için buffer kapalı): 94 MB.
- `make prod` = `docker-compose.prod.yml` override (kaynak mount'u yok). Deploy (elitebook + cloudflared) bunu kullanır.

## D37 · Uçtan uca izlenebilirlik
Kullanıcının isteği (6 Aralık), H28'deki gözlemlenebilirlik sözleşmesi örnek alınarak.
- Amaç: bir sorunu inceleyen kişi ya da AI bütün bağlamı tek yerden alabilsin (know-how); veri ve izler birbirini göstersin.
- **Tek arayüz (Grafana LGTM, compose'da `lgtm`, UI 127.0.0.1:3000, "SCC" dashboard'u):** trace (Tempo), log (Loki) ve metrik (Prometheus) aynı yerde, OTLP ile gelir. Log satırından trace'e, trace'ten ilgili loglara tıklanarak gidilir. Jaeger'in yerini aldı (kullanıcının isteği: "Sentry gibi bir şey").
- **Trace:** HTTP isteği → planlama denemesi → her AI çağrısı → sayım (funnel adımları ve sayılarıyla); mesaj üretimi; onay (eşleşen → kanal başına alıcı) → kuyruk. Her gönderim kendi trace'idir ve onayın trace'ine bağlıdır (link); bir kampanyanın binlerce gönderimi tek dev trace olmaz. Gönderim → provider çağrısı → provider'ın kendisi (mock servisler de trace'i sürdürür).
- **Tipli işlemler:** izlenen işlemler kapalı bir liste (`observe.Op`), her birinin zorunlu bağlamı var (brief_id, campaign_id, delivery_id, channel…); eksikse span'a `context_missing` olayı düşer (H28'deki gibi).
- **Veride trace id:** planlar, onaylar ve provider çağrıları kendi trace id'sini saklar.
- **Log:** her satır `trace_id`, `span_id` ve `user` taşır (login gelene kadar `X-User` başlığı, yoksa `anonymous`); her istek `X-Request-ID` ile tek satır.
- **Vaka dosyası:** `GET /api/briefs/{id}/dossier` bir brief'in her şeyini tek belgede verir: versiyonlar, AI'ın ham cevaplarıyla her plan denemesi, kampanya, mesaj versiyonları, onay, gönderim durumu, sorunlu gönderimler ve her provider çağrısı; her adımın trace linkiyle.
- **Metrik:** Prometheus `/metrics` (golden signals: trafik, hata, gecikme, doygunluk = bekleyen gönderimler; domain sayaçları), Grafana'ya 10 sn'de bir itilir. Dashboard: `scc-observe/dashboards/scc.json`.

## D38 · Tema: tek kaynak
- `scc-client/src/assets/theme.css` (Tailwind v4 `@theme`) boyutları ve hareketi tutar. Boşluk birimi ve yazı ölçeği akışkandır (`clamp`), telefon ile geniş ekran arasında ekranla büyür. Bütün `gap-*`, `p-*` ve `text-*` sınıfları buna göre kendiliğinden ölçeklenir; React Native'deki `s()`/`vs()` fikrinin CSS'teki karşılığıdır. `prefers-reduced-motion` açıkken animasyonlar kapanır.
- `scc-client/src/theme.ts` her durumun rengini ve etiketini tutar (brief, kampanya, gönderim → `Tone`). Bileşenler bir durum için kendi rengini seçmez. Satır içi stiller için `s(n)`/`vs(n)` yardımcıları da buradadır.
- Palet Nuxt UI'ın semantik renklerinden gelir ve tek düzendir (`vite.config.ts`): **mor** iyi giden ya da süren her şey (primary, success, info), **amber** yalnızca bakılması gereken (warning), **rose** yalnızca başarısız olan (error), geri kalanı **zinc**. Yeşil, mavi, turkuaz yok. AI küresi de mor tonlarında. (Insider One paleti denendi, kullanıcı beğenmedi.)
- **Tek ekran:** her sayfa aşağı kaydırmadan tek ekrana sığar. Kitle sayfasında kartlar bir satır, koşullar ve iki funnel yan yana üç sütun; mesaj sayfasında önizleme solda, düzenleme sağda; netleştirme soruları tek tek, yatay kayarak; gönderim listesi kendi içinde kayar. Stepper üst barda.

## D39 · Hiç kimseyi saymayan netleştirme seçeneği
- AI seçenekleri CRM'i görmeden yazar (D24); kaç kişinin eşleşeceği, seçenek yazıldıktan sonra kuralı sayılınca belli olur. 0 çıkabilir ve AI bunu önceden bilemez.
- **Karar (kullanıcı, 6 Aralık):** 0 kişilik seçenek gösterilir ama seçilemez; kartında "bugün bu okumayla kimse eşleşmiyor; aşağıya başka bir okuma yazabilirsin" yazar. Bilgi saklanmaz (D22), ek AI çağrısı yok.
- **Alternatifler:** sunucuda atmak (pazarlamacı nedenini bilmez); AI'a "0 kişi, başka okuma öner" diye geri göndermek (her 0 için ek çağrı, günlük kotada pahalı).

## D40 · Onay dondurur, gönderimi pazarlamacı başlatır
Kullanıcının kararı (6 Aralık).
- Onay mesajı ve alıcıları tek transaction'da dondurur (D17), gönderimi başlatmaz. Gönderim sayfasında "Start sending" ile başlar; o ana kadar hiçbir şey gitmez.
- Gerekçe: onaylamak ile göndermek ayrı kararlar; pazarlamacı onaydan sonra sonucu görüp zamanı kendisi seçer (zamanlanmış gönderim için de doğal başlangıç noktası).
- Elle tekrar deneme yok: tekrar denemeler sistemindir (provider hatasında artan bekleme, 429'da kanalın beklemesi, bizim tarafımız çökerse bekleme; D27, D30). Pazarlamacı boş yere tekrar denemez.

## D41 · Gönderim sayfası saniyede bir sorgular (SSE değil)
- Canlı ilerleme ve teslimat listesi saniyede bir (liste iki saniyede bir) sorgulanır; mesaj üretimi SSE ile akar.
- Gerekçe: ilerleme veritabanındaki sayımlardan gelir ve bir saniyelik gecikme pazarlamacı için fark etmez; sorgulama, bağlantı kopması ve yeniden bağlanma durumlarını ayrıca ele almayı gerektirmez. Binlerce eşzamanlı izleyicide SSE (ya da Postgres LISTEN/NOTIFY) daha verimli olur.

## D42 · Login yokken tarayıcı üzerinden saldırılar
Güvenlik incelemesinin bulgusu (6 Aralık).
- API, başka bir siteden gelen tarayıcı isteklerini reddeder (Go'nun `http.CrossOriginProtection`'ı: `Sec-Fetch-Site`, yoksa `Origin`). Gövdesi olmayan POST'lar (başlat, durdur, mesaj yazdır) da korunur; tarayıcı dışı istemciler (curl, testler) etkilenmez.
- Yayındaki nginx yalnızca kendi host adına cevap verir (`SCC_HOST`); başka bir ad 127.0.0.1'e yönlendirilse bile (DNS rebinding) hiçbir şey alamaz.
- CRM'den gelen değerler: AI'ın sözlüğüne yalnızca ada benzeyen değerler girer (harf, rakam, boşluk, `.'-`, en fazla 40 karakter, alan başına en fazla 200); mesaja doldurulan değerlerdeki kontrol karakterleri (satır sonu) boşluk olur.

## D43 · İzin, gönderimden hemen önce; bir istisnayla
- İzin her gönderimden hemen önce yeniden okunur (D23). İstisna: aynı teslimatın önceki bir denemesi provider'a ulaşmış olabilir (kabul edildi ya da cevabı yolda kayboldu). O zaman teslimat "izin yok, atlandı" diye yazılmaz: aynı idempotency anahtarıyla provider'a yeniden sorulur, provider ilk sonucu döner, yeni bir mesaj gitmez. Kayıt gerçekte olanı söyler.

## D44 · 429: mesaj bekler; kanal tıkanınca 1, 5, 10 dakika bekler; sonra gönderim kendiliğinden durur
Kullanıcının kararı (6 Aralık), değerlendirme 3'ün bulgusu üstüne.
- Tek bir 429 yalnızca kendi mesajını `Retry-After` kadar kuyruğa geri koyar. Rastgele birkaç 429 kanalı durdurmaz (her 429'da kanalı durdurmak ölçülen hızı ~20/s'ye düşürmüştü).
- 429'lar bir örüntüyse (son bir saniyede en az 3 ve yapılan çağrıların en az onda biri) kanal tıkanmıştır: yeni gönderim yapılmaz, yalnızca yolda olanlar biter; sırası gelen işler provider'a gitmeden kuyruğa döner. Bekleyişler sırayla 1, 5, 10 dakikadır (en az provider'ın `Retry-After`'ı).
- Üçüncü bekleyişten sonra kanal hâlâ tıkalıysa gönderim kendiliğinden durur: o kanalda bekleyen mesajı olan kampanyalar duraklatılır ve gönderim sayfası nedenini söyler. Pazarlamacı "Resume" diyene kadar hiçbir şey denenmez; Resume sayacı sıfırlar. Boşuna yeniden deneme yapılmaz.
- Bekleyişten sonra 2 dakika tıkanma olmazsa sayaç baştan başlar.
- Sınır: bekleyiş süreç içindedir (tek gönderici süreci, README "Known limits"); servis yeniden başlarsa sayaç sıfırlanır, duraklatılmış kampanyalar duraklatılmış kalır.

## D45 · İki pazarlamacı: aynı kişilere ayrı kampanyalar, aynı brief'te birlikte çalışma
- **Aynı mesaj iki kez gitmez, kampanyadan bağımsız (case: "Aynı kişiye aynı mesaj iki kez gitmez").** Gönderimden hemen önce teslimat (kişi, kanal, mesaj metninin özeti) için bir talep alır (`message_claims`, birincil anahtar). Aynı metni aynı kişiye gönderecek ikinci kampanya talebi dolu bulur ve o satır "skipped_duplicate" (ekranda "already got it") olur; hangi teslimatın gönderdiği satırda yazar. İki kampanya aynı anda gönderse de veritabanı yalnızca birine izin verir. Gönderim kimseye ulaşmadan başarısız olursa talep bırakılır; başka kampanya gönderebilir.
- **Farklı mesajlar aynı kişiye gidebilir.** Case bunu yasaklamıyor; bir sıklık sınırı (kişi başına kanal başına 24 saatte en fazla N mesaj) bir ürün kararıdır ve bu teslimde yok (README "Not done").
- Planlama: bir brief'i aynı anda tek deneme planlar; ikinci istek 409 alır, ekran ilerlemeyi gösterir (D15, tur 1).
- Mesaj: her kayıt beklenen sürümle gider (eski sürüme yazılan 409). Taslak 5 sn'de bir yeniden okunur: diğerinin kaydettiği sürüm, burada yazılmış ama kaydedilmemiş bir şey yoksa ekrana kendiliğinden gelir; varsa çakışma gösterilir ve pazarlamacı seçer ("Keep mine": benimki sonraki sürüm olur, onunki geçmişte kalır; "Take theirs"). Yazılan hiçbir şey sormadan silinmez.
- Onay: ekranda görülen sürüme verilir; inceleme başka bir sürümünse sayfa yenilenir. Aynı sürümün ikinci onayı "zaten onaylandı" döner; başlatma tek kez olur (ikincisi 409).
