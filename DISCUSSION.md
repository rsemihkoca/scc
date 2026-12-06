# DISCUSSION

Tartışma notları. Kilitlenen madde `DECISIONS.md`'ye taşınır ve burada 🔒 ile işaretlenir.

✅ anlaştık, kilitlenebilir · 🟡 tartışılıyor / yorum bekliyor · ⏳ bekliyor / sonraya · ❌ elendi · 🔒 kilitlendi · ❓ cevap bekleyen soru

"(sen)" kullanıcının söylediğini, "(öneri)" benim önerimi, "(h28)" h28 yapısından gelen kuralı gösterir.

---

## Mimari prensipler (kritik)
- ✅ **GitOps, ama elle tetikleme:** git doğruluk kaynağı. Auto-deploy kapalı, canlıya çıkışı insan tetikler. (sen, h28)
- ✅ **SSOT:** her bilginin tek kaynağı var. Niyetin tek girişi brief; çıktı yerine input düzeltilir. İzinlerin kaynağı izin tablosu, secret'ların kaynağı infra reposu. "SSOT da bir mimari karar." (sen)
- ✅ **Explicit over implicit, onay bazlı ilerleme:** sistem ne önerdiğini ve ne yapacağını önceden gösterir, onaysız aksiyon yok. (sen)
- ✅ **Single responsibility:** her bileşenin tek işi var. Örneğin izinleri sadece izin servisi günceller. (sen)
- ✅ **Her şey bir task:** Taskfile tek giriş noktası. Env toggle yok, onay sorusu yok. (h28)
- ✅ **Düz metin, secret'lar hariç:** her şey okunabilir ve diff'lenebilir, sadece secret değerleri şifreli. (h28)
- ✅ **CI sadece kalite kapısı:** CI deploy yapmaz. (h28)
- ✅ **Gözlemlenebilirlik ve izlenebilirlik:** "bağlam çok önemli". (sen)
- ✅ **Kontrollü ve öngörülebilir:** "yalnızca gereksinimleri karşılayan değil, beklenmeyen durumlarda da kontrollü ve öngörülebilir davranan bir sistem". "Bu çok önemli gerçekten." (mail md.3, sen)
- ✅ **Güvenlik en kritik konu:** prompt injection ve markalar arası izolasyon. (sen)
- ✅ **Domain-driven design:** kod domain sınırlarına (bounded context) göre bölünür; her context'in verisinin tek sahibi var. SSOT ve single responsibility ile birlikte. (sen)
- ✅ Yol gösteren cümle: AI öneriyor, kod doğruluyor, insan karar veriyor. (öneri, itiraz yok)
- ✅ **Case stratejisi: SLC (simple, lovable, complete) çıkar, sonra maksimum iterasyon.** Maksimum hız, fail fast, en kısa sürede farklı case'leri dene, ürünü iterasyonla olgunlaştır. Sağlamlık şart. (sen)
- ✅ Frontend Vue (case şartı) + TypeScript + Bun. UI bileşenleri Nuxt UI (Vue + Vite'ta çalışır; login formu, kenar çubuklu panel, chat prompt hazır). (sen + öneri)
- ✅ İlk hedef L'Oréal için sistemi uçtan uca ayağa kaldırmak; diğer hücreler çalışır ama üzerlerine iş yapılmaz. (sen)
- ✅ v0 login: kullanıcı adı `ayse`, şifre `ayse.123`. (sen)
- 🟡 Bu prensiplerden hangileri şimdi kilitlenecek? Sen "kritik kararlar" dedin.

## Çalışma şekli
- ✅ Strateji: SLC çıkar, en kısa sürede farklı case'ler ve max iterasyonla olgunlaştır. Max hız, fail fast, sağlam olması şart. "Done is better than perfect." (sen)
- ✅ Ürün dili İngilizce (arayüz + API hata mesajları). (sen) ❓ Dokümanlar (README, DECISIONS) da mı?
- ✅ Önce isteri ve domaini anla, teknik sonra. (sen)
- ✅ Adım adım ilerlenir, asla büyük plan yapılmaz. (sen)
- ✅ Önce çekirdek; temel tamamlanmadan üstüne ekleme yok. Backlog orijinal isterlerden çıkar. (sen)
- ✅ Bol soru-cevap, her turda 5-10 soru. (sen)
- ✅ Konuşulan her madde not edilir; sonradan bütünsel ya da yeri gelince eritilir. (sen)
- ✅ CLAUDE.md'de söz kalabalığı yok. (sen)
- ✅ Bugünün hedefi: çekirdeği konuşmak ve önyüz dahil çalışan bir şey çıkarmak. (sen)
- ✅ Teslim tarihi: **6 Aralık 2026 dahil** (Insider teyit etti). Repo linki mail'e reply-all ile gönderilecek. (sen)
- ✅ `scc-docs/` altındaki kaynaklar salt okunur. **İstisna:** senin isteğinle mail kopyasından Lever/Insider linki kaldırıldı. Linkli orijinal repo dışında, `/workspace/.private/` altında. (sen)
- ✅ "Orijinal ister" birleşik sayfası: https://claude.ai/artifact/Wdraie6iAvP2NTSRMyoAat. Kaynak HTML'i kalıcı olmayan scratchpad'de. ❓ Repoya taşınsın mı?
- ✅ Case'i sevdin, mobilde benzerini yapmıştın. Review görüşmesi için iyi bir hikâye. (sen)

## 🚨 Kritik yapılacaklar
- ⏳ `ai-sessions/` export'u ve tüm git history için secret ve kişisel bilgi taraması, redaksiyon: API key, secret, isim, email, mail içeriği. Repo public olacak. (sen)
- ⏳ Infra reposunun CLAUDE.md'sine kural: agent `sops -d`, `sops exec-env` çalıştırmaz, secret değerini görmez. (coolify-sops README)

## Repo / altyapı
- ✅ Monorepo, secret reposu ayrı. (sen)
- ✅ Monorepo klasörleri: `scc-client` (Vue frontend), `scc-backend` (Go), `scc-build` (Taskfile), `scc-docs`. (sen)
- ✅ `scc-infra`: ayrı private repo, SOPS + age, `coolify-sops` ile Coolify'a aktarılır. (sen)
- ✅ Hafif h28 versiyonu: monorepo + `-infra` repo + Taskfile + coolify-sops. (sen)
- ✅ Taskfile yapısı h28-build'deki gibi. (sen)
- 🟡 **Compose, env, migration konumu.** İlk ifaden: "env, compose, migration bunlar infra'da". Sonra h28 örneğini verdin: servis compose'ları ana repoda servis başına, sadece paylaşılan altyapı (supabase, OTA) infra'da. Case ise public repoda `docker compose up` (seed ve mock dahil) ve `make test` istiyor.
  - Önerim: servis compose'ları ve migration'lar monorepoda; env (`config.env` / `secrets.env`) ve deploy'a özel şeyler infra'da.
  - ❓ Migration'lar nerede duracak?
- 🟡 **Repo görünürlüğü.** İfaden: "önce private açarız, olmadı collaborator isteriz; olmadı ya da 1 hafta inceleyeceklermiş, publicten private'a çekeriz, sonradan public kalsın". Benim yorumum: önce private aç, Insider'dan GitHub kullanıcısı iste; olmazsa inceleme süresince public yap. ❓ Sonunda public mi kalacak, private mı?
- ⏳ Insider'a GitHub kullanıcısı sorulacak. (sen)
- ✅ `docs/` repoda, public olabilir. Mailden Insider linkleri kaldırıldı. (sen) ❓ Mailde "Merhaba Rıza" hitabı da kalkacak mı?
- ✅ Deploy: elitebook'taki Coolify, docker compose. (sen)
- ✅ **Tek ortam.** Coolify'da `insider-scc` projesi hazır. Coolify MCP üzerinden ilerlenir. (sen) Not: h28'de dev ve prod lane'leri var, burada tek.
- ✅ Coolify-sops için senin public repon kullanılır. (sen)
- ✅ h28 akışları referans alınacak:
  - `manifest.yaml`: ortam → Coolify context, app → UUID.
  - Deploy üç adım: env yazılır (değer basılmaz), container yeniden oluşturulur, sağlık durumu okunur.
  - Secret değişimi: sops ile düzenle → commit → `task deploy:<env>:env`.
  - Migration: SSH + psql ile task olarak çalışır, sırası elle yönetilir.
  - CI senkronu Cloudflare Bot Fight Mode yüzünden kaldırıldı.
  - Gözlemlenebilirlik: Sentry, PostHog.
  (sen, h28)
- ✅ Repolar: `rsemihkoca/scc` (şu an **PUBLIC**) ve `rsemihkoca/scc-infra` (private). Yerelde `/workspace/scc` ve `/workspace/scc-infra`. `gh` token'ı ikisine de push yapabiliyor.
- ✅ scc-infra hazır:
  - `coolify-sops/production/backend/{config.env, secrets.env}`; `secrets.env` içinde `ANTHROPIC_API_KEY` var.
  - age anahtarı sadece Mac'te.
  - Kural: "No `.env` anywhere, locally or in the app repo."
- ✅ Coolify: `insider-scc` projesi, `production` ortamı, sunucu elitebook (localhost). Şu an boş (0 uygulama). Not: localhost sunucusuna ilk uygulamayı sadece admin koyabiliyor, sonrasını MCP yönetiyor.
- ✅ Bu container'da: Go 1.27 ve Task 3.55 `~/.local/bin` altına kuruldu. **docker yok** (tasarım gereği, soket yok); `docker compose up` burada çalıştırılamaz.
- ✅ **Yerel ortam yok.** Geliştirme → deploy → gözlem döngüsü işler; yerel, test ve prod aynı Coolify ortamıdır. Gerçek model sadece orada çalışır. (sen)
- ✅ Docker compose sadece Coolify'da çalışır; agent compose'u yerelde çalıştırmaz. (sen) Yerelde sadece derleme ve birim test (`go test`, `bun`) çalıştırılır.
- ✅ `scc` public kalır. (sen; önceki "önce private" fikrinin yerini aldı)
- ✅ Coolify kaynakları, Chrome'da açık olan Coolify arayüzünden claude-in-chrome ile oluşturulabilir. (sen)
- ✅ Kökteki tek `docker-compose.yml` bütün stack'i tanımlar (case'in `docker compose up` şartı). Coolify'da tek bir Docker Compose uygulaması olarak deploy edilir. scc-infra manifest'indeki `backend` uygulaması buna göre güncellenir.
  - Uygulandı (2 Aralık): Coolify'da `scc` uygulaması (`h3lz1ir6nvnstrxhpxlotogt`), Docker Compose, localhost sunucusu. scc-infra manifest'inde `backend` → `scc` oldu.
- ✅ Dış erişim: `scc.rsemihkoca.com`. `elitebook` cloudflared tunnel'ına ingress kuralı + proxied CNAME eklendi. (sen)
- ✅ Tunnel çalışıyor (2 Aralık). Host'ta 443'ü Tailscale Funnel / crawl4ai köprüsü kullanıyordu; Traefik `8880:80` ve `8443:443` portlarına taşındı, tunnel `https://127.0.0.1:8443`'e gidiyor. Funnel'a dokunulmadı. (sen)

## Domain
- ✅ Kullanıcı (Ayşe): Insider müşterisi bir markanın CRM pazarlamacısı. Müşteri verisi (profil + davranış) Insider'da; segmentleme ve hedefleme Insider aracında yapılır. (sen + öneri)
- ✅ Segment: müşterilerin ortak özellik veya davranışa göre gruplanması.
- ✅ Amaç retention ve conversion, yani mevcut müşteri. Acquisition değil. AI entegre müşteri etkileşimi.
- ✅ AI iki çeviri yapar: niyet → segment kuralı, niyet → mesaj. Saymak, izin kontrolü ve gönderim deterministik kodun işi.
- ✅ Sahte kullanıcı ve davranış verisini biz üretiriz, "Insider'da var" gibi davranırız. Kitle sayısını kendi DB'miz hesaplar.
- 🔒 **Marka bazında mutlak izolasyon, hücre (cell) mimarisi → DECISIONS D03.** Her marka için aynı servisler ayrı ayağa kalkar; veri, volume, ağ t0 anında ayrılır. Faydaları: başka markanın verisi yapı gereği erişilemez; bir markadaki hata diğerlerini etkilemez. "Benim için çok önemli bir problem." (sen)
  - ✅ Müşteri verisi bizim değil, "Insider veri platformu"nun; kampanya aracı ona port üzerinden, salt okunur erişir. (öneri, sen onayladın)
  - ✅ Context'ler: Müşteri verisi (salt okunur), İzin (izin servisi sahibi), Kampanya (brief, kural, onay; bizim), Gönderim (kuyruk, provider, durumlar).
  - ✅ Hücre = bir markanın kendi backend kopyası ve kendi verisi. Hücreler aynı image'ı çalıştırır; volume ve ağ hücreye özel.
  - ✅ Her markanın kendi kullanıcıları var; Ayşe sadece L'Oréal pazarlamacısı. Marka başına ayrı adres yok: tek giriş noktası (gateway), kullanıcıyı kendi markasının hücresine yönlendirir. (sen) v0'da tek kullanıcı Ayşe → `cell-loreal`.
  - ✅ Coolify'da aynı proje (`insider-scc/production`) içinde ayrı resource'lar: `scc-loreal`, `scc-esteelauder`, `scc-avon` (aynı `docker-compose.cell.yml`, sadece `CELL_BRAND` farklı) ve `scc-gateway` (`docker-compose.gateway.yml`). Her hücrenin kendi ağı (`<uuid>_cell`), volume'u ve deploy'u var; gateway hücre ağlarına katılır, hücreler birbirine katılmaz. Eski tek `scc` resource'u silindi. (sen)
  - ✅ Kökteki `docker-compose.yml` yerel kurulum içindir (case şartı), hepsini tek komutla kaldırır.
  - ✅ **Gateway** küçük bir Go servisi: arayüzü sunar, oturumdan kullanıcıyı ve markasını bulur (Kimlik context'i, `internal/identity`), `/api`'yi o markanın hücresine iletir. Tek arayüz, tek login; marka adreste değil oturumda. `/avon` gibi adresler elendi (SSOT, güvenlik). (sen)
  - ✅ Login (3 Aralık): `ayse` / `ayse.123`. Şifre bcrypt hash olarak kodda; oturum HMAC imzalı, HttpOnly cookie. `SESSION_KEY` yoksa gateway her açılışta rastgele anahtar üretir (restart'ta oturum düşer). Gateway hücreye sadece kullanıcı id'sini iletir (`X-SCC-User`), cookie'yi iletmez.
  - ✅ Ekran: solda geçmiş kampanyalar, ortada brief girişi (Nuxt UI dashboard + chat prompt). Brief hücrenin `campaigns.db`'sine kaydedilir; kampanya sayfasında brief görünür, kitle bir sonraki adımda.
  - ✅ Hücre içinde ayrı dosyalar: `customers.db` (veri platformu; kampanya kodu salt okunur açar), `consents.db` (sadece izin servisi yazar). Kampanya verisi ileride `campaigns.db`.
  - ✅ Provider hesabı marka başına ayrı, rate limit de: her marka kanal başına kendi 100/sn'si. (sen)
  - ✅ Tek Anthropic key. Not: gerçek hayatta marka başına ayrı key olurdu (ayrı iptal, ayrı maliyet takibi). (sen)
  - ⏳ Mock provider tasarımı: şimdilik düşünülmüyor. (sen)
  - ✅ Hücreli yapı canlıda (2 Aralık, `1329b67`): gateway → `cell-loreal`, seed'li veri volume'da.
  - ✅ Coolify'daki ağ riski hücreleri ayrı resource yaparak kapandı. ⏳ Ek savunma (gateway ↔ hücre arası anahtar) ileride.
- ✅ Bir kampanya iki kanal içerir: SMS (düz metin, ≤160) ve email (konu ≤80 + gövde). Ton aynı, format farklı.
- ✅ Hız sınırı kanal başına saniyede 100: SMS 100 + email 100, toplam 200.
- ✅ Gönderim hatalarını sistem yönetir: geçici hata → retry, kalıcı hata → hata olarak işaretle. Ayşe özeti görür. (soru sendendi)
- ✅ Yanlış kişiye gitmenin maliyeti yüksek: SMS ücreti, yasal ceza, itibar. Bu yüzden insan gözüyle doğrulama ve onay. (sen)

## Markalar (tenant) ve seed
- ✅ Birden çok marka. Insider'ın gerçek müşteri listesinden, sektör başına ~2, TR ve global karışık. (sen)
- ❌ Sektörlere yayılan liste önerisi (yerine aşağıdaki üç kozmetik markası geldi):
  - Perakende: LC Waikiki, Adidas
  - Kozmetik: Sephora, L'Oréal
  - Finans: Garanti BBVA, ING
  - Seyahat: Singapore Airlines
  - Telekom/Otomotiv: Vodafone, Toyota
- ✅ Bütün markalar t0 anında hazır (seed). (sen)
- ✅ **v0 markaları: L'Oréal ve iki rakibi, Estée Lauder ve Avon.** Üçü de Insider müşterisi. Sektör kozmetik, para birimi TRY. (sen)
- 🟡 Boyutlar pazar büyüklüğüne göre: L'Oréal 10.000, Estée Lauder 5.000, Avon 2.500. ("sırayla 2.5k 5k 10k, büyüklüklerine göre" → büyüklük sırası olarak yorumladım; ters ise söyle.)
- ✅ Müşteri alanları case'in listelediklerinin hepsini kapsar, case'in altına düşülmez: ad, email, telefon, şehir, alışveriş geçmişi (event), kanal izinleri; ek olarak doğum tarihi, cinsiyet, kayıt tarihi, ülke. (sen)
- ✅ Veri dağılımı ve test senaryoları ayrı bir agent'a tasarlatılır: her markanın kitlesi gerçekçi, farklı segmentler kurulabilir, uç durumlar ve düşmanca isimler var. Tasarım `scc-backend/internal/seed/README.md`'de. (sen)
- ✅ Veri bir kez üretilir ve hep o kullanılır: ilk açılışta DB boşsa seed (init container) çalışır, veri Postgres volume'unda kalır; sonraki açılışlarda aynı veri. Üretim sabit tohumla deterministik. (sen)
- ✅ Event zamanları seed anındaki "şimdi"ye göre. (sen)
- ✅ İzin oranları ~SMS %70, email ~%80; izinler ayrı `consents` tablosunda. (sen)
- ✅ Seed backend açılışında çalışır: migration + seed, idempotent. `docker compose up` tek başına kurar. (sen)
- ✅ v0'da tek kullanıcı: Ayşe, **L'Oréal** pazarlamacısı. Diğer kullanıcılar sonra eklenir. (sen; önce Garanti BBVA idi)
- ✅ Event'ler her markaya özel olabilir (banka ≠ kozmetik). Tasarım bana bırakıldı. (sen)
- ✅ Başlangıçta basit tutulur. Event tipleri: `page_view`, `cart_add`, `purchase` + profil alanları (şehir, yaş, cinsiyet, kayıt tarihi, kanal izinleri). (sen: "basit yapalım")
- ❓ Seed'e "veriler kurgusaldır" notu eklensin mi? (gerçek marka adı, sahte müşteri verisi)
- ✅ Giriş ekranı var: kullanıcı adı + şifre, her kullanıcı tek markaya bağlı. (sen)

## Kitle / segment
- ✅ LLM çıktısı asla ham sorgu olarak çalışmaz; şemaya bağlı ve doğrulanan bir kural olur.
- 🟡/❌ MCP: "MCP'den uzaklaştım gibi". Kontrolü protokol değil şema ve doğrulama sağlar. (sen + öneri)
- 🔒 Kural formatı: JSON DSL. → DECISIONS D04. (sen)
- ✅ SSOT: segment sadece brief düzeltilerek değişir. Brief düzeltmeleri ürün sinyali, ileride ticket. (sen)
- ✅ Brief'in karşılığı olmayan kısmı (ör. "VIP") Ayşe'ye geri bildirim olarak gösterilir: karşılığı olan, olmayan, varsayım. Senin "confidence / confounder" fikrin bu şekilde. LLM'in sayısal güven skoru kullanılmaz. "Tool'un çalışıp çalışmadığını gösteren en önemli yer." (sen + öneri)
- ✅ v0'da Ayşe'ye netleştirme sorusu sorulmaz, sadece inputu hakkında geri bildirim verilir. (sen)
- ✅ Çıktıda tarih aralığı açıkça (mutlak tarih olarak) yazar. (sen)
- ✅ "Son 30 gün"ün referans anı: kuralın oluştuğu an. (sen)
- ✅ Saat dilimi kullanıcının seçtiği dilimdir; Ayşe için GMT+3 (Europe/Istanbul). (sen)
- ✅ Kitle sayısı toplam ve kanal bazında gösterilir. (sen)
- 🟡 Tüm kullanıcılar çıkarsa: "emin olamadım, inputa sadık kalalım". ✅ Kitle 0 çıkarsa 0 gösterilir, sorun değil. (sen)
- ⏳ Öneri: Claude'a `count_audience` aracı verip kuralı test ettirmek, sonuca göre kendini düzeltmesi. Teknik turda.

## İçerik
- ✅ Kişiselleştirme (`{{first_name}}`) LLM'den sonra şablon motoruyla doldurulur.
- ✅ Karakter limiti en kötü durumla (en uzun gerçek değer) hesaplanır. (sen: "güzel bir bakış") ❓ Limit aşılırsa onay engellensin mi, yoksa kısa alternatif mi üretilsin?
- ❓ **SMS karakter sayımı:** Türkçe karakter (ş, ğ, ı) SMS'i GSM-7'den UCS-2'ye düşürür, limit 70'e iner. Sayım değişken doldurulmadan önce mi yapılır, sonra mı? (sen: "güzel soru", cevap yok)
- ✅ Kupon hesabı yok; mesajın siteye yönlendirmesi yeterli "gibi". (sen) AI kupon kodu uydurmaz. (öneri)
- ✅ İçerik dilini brief belirler; kullanıcı bazlı dil yok. (sen) Seed'e yine de `language` alanı eklenir, dil bonusunun kapısı açık kalır. (sen)
- 🟡 Yasal ek: SMS'te ret talimatı, email'de abonelikten çık linki. Sistem ekler, limite dahildir. Sen: "süper nokta, İstanbul dediği için kesinlikle kullanalım". ❓ Yorumum (TR kitlede İYS kuralları, global markada ülkeye göre) doğru mu?
- ✅ Mesaj metni düzenlenebilir (case "gerekirse düzenler" diyor). Her düzenleme yeni sürüm olarak saklanır, önceki korunur, limit kontrolü yeniden yapılır. "Sürüm kaydı güzel kalsın." (sen)
- ❓ Email gövdesi düz metin mi, basit HTML mi?

## Onay / gönderim / takip
- ✅ Tam bilgili onay sayfası. İçeriği: insan okunur kural, toplam ve kanal bazlı sayı, örnek alıcıyla render edilmiş mesajlar, en kötü durum karakter sayısı, tahmini gönderim süresi. Ekran görüntüsü alınıp mailde paylaşılabilir. (sen + öneri)
- ✅ Varsayılan: izni olan herkese iki kanaldan. Brief "sadece SMS" derse tek kanal. (sen: "aynen")
- ✅ İzni olmayan kanaldan (SMS veya email) asla gönderim yok. Must. (sen)
- ✅ Kanal izinleri yerel tabloda tutulur, güncellemeyi izin servisi yapar. Her sorguda dışarı gidilmez. (sen)
- ✅ İzin gönderim anında tekrar kontrol edilir.
- 🟡 TOCTOU: kontrol ile gönderim arasında izin geri çekilirse? "Muhtemelen yakalanmaz ama bilmiyorum, konuşmak lazım." (sen)
- ✅ İzinsiz SMS hem yasal olarak yasak, hem pratikte lisanslı SMS sağlayıcısı İYS kontrolüyle reddeder. Bilgilendirme mesajları (sipariş vb.) hariç. (soru sendendi)
- ⏳ Öneri: mock SMS provider da izinsiz numarayı reddetsin (ikinci savunma katmanı).
- ❓ İdempotency: "aynı mesaj" ne demek (kampanya + alıcı + kanal)? Onaydan sonra kampanya kilitlenir mi?
- ✅ Gönderim durdurulabilir. (sen)
- ✅ Durumlar: sırada / gönderildi / teslim edildi / hata. (sen)
- ✅ Kampanya geçmişi olacak. (sen)
- 🟡 Kampanya yaşam döngüsü taslağı: brief → kural + sayım + geri bildirim → mesaj (stream) → düzenleme → onay sayfası → onay → gönderim (durdurulabilir) → tamamlandı. "Genel akışı netleştirmemiz gerek." (sen)
- ⏳ Teknik turda: durability, kaldığı yerden devam, retry, fallback, idempotency, kuyruk, eşzamanlılık. (sen)

## AI / LLM
- ✅ Model Anthropic Claude (case şartı). Model ve effort seçimi değerlendirmeyle yapılır.
- ✅ **Model: Claude Haiku 5.5** (`claude-haiku-5-5`). API key scc-infra'da (SOPS). (sen)
- ✅ Geliştirmede gerçek model kullanılır, maliyet minimumda tutulur (prompt cache vb.). (sen)
- ✅ Case şartı olarak `make test` mock LLM ile çalışır. Gerçek modelle değerlendirme ayrı bir komut olur.
- ✅ Mock SMS/email provider şart: hata, gecikme, 429 ve teslim raporu döner. (case)
- 🟡 Sen deterministiklik için seed ve temperature 0 istedin. Güncel modellerde `temperature` 400 hatası veriyor, `seed` yok. Önerim: structured output + doğrulama + çıktının saklanması + testte mock LLM. Onayın bekleniyor.
- ✅ Structured output, JSON şemasını üretim anında garanti eder. GraphQL metnine böyle bir garanti yok, sonradan parse edilip doğrulanır. (senin teyidin)
- ✅ Prompt optimizasyonu işin parçası. Yaklaşık 20 örnek brief ve beklenen çıktıyla değerlendirme seti kurulur, prompt bu sete göre iyileştirilir. Çekirdeğin kanıtı bu set. (sen) ❓ "User'a ait 20 örnek": marka başına mı, toplamda mı?
- ✅ Prompt injection için test vakaları. (sen)
- ✅ Tenant izolasyon testi: A markası B'yi göremez. (öneri)
- ✅ Saldırı yolları ve savunma:
  - Saldırı yolları: brief'e talimat yazmak, başka markanın verisine ulaşmaya çalışmak, seed'deki bir müşteri adının içine talimat koymak.
  - Savunma: marka kapsamını oturum belirler; LLM'e müşteri kaydı gitmez, sadece şema gider; brief güvenilmeyen girdi sayılır. (sen + öneri)
- ✅ İzlenebilirlik: brief, prompt sürümü, model, ham çıktı, doğrulama, kural, sayım, düzenlemeler, onay (kim, ne zaman), gönderim denemeleri saklanır ve arayüzde görülür. (sen)
- ⏳ Benchmark: sen AI arena'ya bakacağını ve effort ayarını söyledin, MMMU-Pro örneğini verdin. Ön eleme için BFCL, τ-bench, IFEval; asıl karar kendi değerlendirme setimizle.

## Teknik (sonraya)
- 🔒 Backend Go.
- 🔒 Frontend Vue (case şartı) + TypeScript + Bun.
- 🔒 ~~Veritabanı SQLite~~ → **PostgreSQL server**, ayrı container (D06). (sen, 3 Aralık)
- ❌ PocketBase: SQLite kararıyla gerek kalmadı.
- ⏳ Kafka gerekli mi? Ön görüş: bu ölçek için fazla. (sen)
- ⏳ Restate / durable execution. (sen)
- ⏳ Third-party araştırması: prod'da kullanılmış, topluluğu olan all-in-one araçlar. (sen)

## İlk dilim (öneri, açıkça onaylanmadı)
- ✅ L'Oréal + seed. Brief ekranı (Vue) → Go → Claude → doğrulanmış kural + kitle sayısı + karşılığı var/yok geri bildirimi. (3 Aralık, b1994db) DSL 34 referans brief'in sayılarını birebir veriyor. ⏳ LLM'in bu brief'lerdeki isabeti (eval) anahtar gelince ölçülecek.
- ✅ Lokal dev (Mac): `make dev` (anahtar scc-infra'dan sops exec-env ile, dosyaya yazılmadan) / `make dev-nokey`. Hücre + gateway Go/air hot reload, UI Vite HMR; dışarı sadece UI açık (localhost:5173). (sen)
- ✅ Şimdilik sadece L'Oréal hücresi çalışır (lokal + prod); Estée Lauder ve Avon kodda/seed'de duruyor, kaynakları yok. Başka marka = bir hücre servisi daha. (sen)

## v0 dışı (fikir havuzu)
- ⏳ Başlangıç ekranında AI'ın ürettiği örnek brief önerileri (ChatGPT'deki gibi). DSL ve şema elde olduğu için markanın verisine uygun öneri üretilebilir. (sen)
- Toplu gönderim öncesi kendi telefonuna test ya da önizleme gönderimi. (sen)
- SMS/email şablonları, AI ile içerik veya şablon önerisi. (sen)
- Ayşe'ye ton ve niyet netleştirme soruları; ne istediğini bilen ve bilmeyen kullanıcıyı farklı yönlendirmek. (sen)
- Excel veya liste ile gelen kullanıcı. (sen)
- Kampanyayı tekrarlama / kopyalama. (sen: "tekrarlamak ister belki")
- Ürün sinyali olarak ticket ve düzenleme analitiği. (sen)
- Çok rollü onay akışı. (öneri)
- Frequency cap ("günde en fazla 1 SMS"). (öneri) ❓ Kapsam dışı mı?
- Case bonusları: zamanlanmış gönderim, A/B, CI. Kullanıcının diline göre içerik bonusu yerine dili brief belirliyor.

## Adım 2: veri katmanı + seed (2 Aralık)
Hedef: seed DB'de olsun; arayüzde "L'Oréal: N müşteri, SMS izinli X, email izinli Y" görünsün. LLM ve segment bu adımda yok.
- ✅ Şema: `tenants`, `customers`, `consents`, `events`, `seed_runs`; her satırda `tenant_id`. Migration'lar monorepoda, `scc-backend/internal/db/migrations/`, açılışta uygulanır.
- ✅ `GET /api/overview`: sadece oturumun markası. v0'da giriş yok; marka config'ten gelir (`SESSION_TENANT=loreal`), istekten asla. Tenant izolasyon testi var.
- ✅ Seed üreticisi: `scc-backend/internal/seed/` (tasarım README'de). Deterministik; L'Oréal 10.000 / Estée Lauder 5.000 / Avon 2.500 müşteri, toplam ~295k event. İzin oranları markaya göre değişir (Estée Lauder SMS %61, Avon SMS %82). Diskte ~2.7 sn.
- ✅ Örnek brief (L'Oréal): **628 kişi / 448 SMS / 507 email** (hücre yapısı ve yeni sabit müşterilerle). İkinci okuma ("son sepetten sonra alışveriş yok") biraz daha fazla kişi veriyor; bu belirsizlik Ayşe'ye geri bildirim olarak gösterilmeli.
- ✅ Değerlendirme setinin tohumu: 35 örnek brief ve gerçek sayıları README'de, testle sabitlenmiş.
- ✅ Yurt dışı müşteri (%0.5–3) kalıyor. (sen)
- ✅ Seed eklemeleri: `language`, posta adresi (bazı haneler aynı adresi paylaşır), birkaç bozuk telefon/email (provider kalıcı hata döner). (sen)
  - Uygulandı: marka başına 7 bozuk iletişim bilgisi (`email LIKE 'broken-%'`), hepsi örnek brief kitlesinde. Hane: L'Oréal'de 1.142 müşteri ortak adreste (Avon oransal olarak en yüksek). Dil: çoğunluk `tr`, yurt dışında ve azınlıkta `en/de/az/nl/ar/fr`.
  - Seed her marka için bağımsız üretilir; L'Oréal verisi diğer markalar olsa da olmasa da aynı. Yarım kalan seed bir sonraki açılışta temizlenip baştan yapılır.
- ❌ Aynı telefon/email'i paylaşan kayıtlar: gerçek hayatta email ve telefon tekil. Tekrar gönderim idempotency, kuyruk, retry ve fallback tarafında kontrol edilir; seed konusu değil. (sen) 🟡 Agent'ın diğer kararları: şehirler Türkçe yazımla; kategori kodları İngilizce (`skin_care`, `makeup`, `hair_care`, `fragrance`, `body_care`); her markada 13 uç durum müşterisi ve 2–6 düşmanca isim.
- ⏳ Agent'ın şema notları:
  - Event ve izin satırındaki `tenant_id` müşterininkiyle tutarlılık için zorlanmıyor (marka başına ayrı DB kararıyla çözülebilir).
  - Zaman karşılaştırması metin formatına bağlı.
  - SQLite `lower()` Türkçe `İ`'yi bilmiyor: validator şehir listesini LLM'e verip birebir eşleştirmeli.
  - Sipariş id yok.
  - İsim uzunluğu sınırsız (76 karakterlik düşmanca isim SMS limitini etkiler).
  - Seed v2 mevcut DB'de çalışmaz.


## Bonus fikirleri (çekirdek bitmeden yapılmaz)
- ⏳ **Müşteri simülatörü (sen, 6 Aralık):** L'Oréal'in 10k kişisi için "canlı" bir önizleme ekranı. Her kişinin gelen kutusunda ona giden SMS ve email'ler görünür (gerçekten geldi mi?). Kişi oradan iznini değiştirebilir; değişiklik CRM'e ve gönderime yansır mı görülür. Liste sayfalı/sanal yüklenir, 10k aynı anda yüklenmez. Mock provider'ın kayıtlarından beslenir.
- ⏳ AI ile üretilen örnek brief önerileri (başlangıç ekranı; şimdilik sabit örnekler var).


## Teslim: son yapılacaklar (sen, 6 Aralık) — hedef 120 puan (case tamamen + üstüne bonuslar)
- ⏳ Loom videosu (sen kaydedeceksin; akış ve kararlar).
- ⏳ `ai-sessions/` export'u: Claude Code session'ları, API key, kişisel bilgi, yollar ve diğer projelere ait notlar temizlenmiş.
- ⏳ Export'un ve GitHub geçmişinin secret/PII taraması (gitleaks + elle okuma); AI kayıtlarından sadece gözden geçirilmiş örnekler kalır.
- ⏳ Bonuslar: zamanlanmış gönderim, A/B varyantları, kullanıcının diline göre içerik, CI; müşteri simülatörü.
- ⏳ Deploy: elitebook'ta, cloudflared tunnel ile dışarı açık; kullanıcılar (login) hazır.
- ⏳ AI bütçesi: günde 5, ayda 40-50 istek (D25).
- ⏳ Teslim maili: reply-all, repo linki, deploy linki, giriş bilgileri, video.
- ⏳ README: her önemli milestone'da güncellenir.

## Sıradaki aşamalar (sen, 6 Aralık)
1. Mesaj üretimi: stream, SMS/email önizleme, düzenleyici (· ¶), 160/80, `{{first_name}}`, onay.
2. Ayrı parça: kuyruk + gönderim + mock provider. 3. Ayrı parça: canlı dashboard + metrics. Sonra ikisi birleştirilir.
- Restate gönderim (ve belki planlama) için ayrıntılı değerlendiriliyor; artısı belirgin fark atıyorsa geçilir.

- ⏳ **Timeout'lar görünür olsun (sen, 6 Aralık; ilk öncelik değil):** her dış çağrının (AI, CRM, provider, HTTP sunucusu) zaman aşımı tek bir yerde listelensin; bağlantıların açık kalmasını önler.
