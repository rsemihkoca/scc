# Smart Campaign Composer (Insider One case)

## Kaynak dokümanlar (READ-ONLY)
- `scc-docs/AI Native - Software Engineer — Smart Campaign Composer Case.html`: case mail'i (teslim çıktıları, değerlendirme kriterleri)
- `scc-docs/Smart Campaign Composer Case.html`: case dokümanı (gereksinimler, teknoloji tercihleri)

Bu dosyalar orijinal çıkış noktasıdır. Asla değiştirme, taşıma veya yeniden adlandırma. Yorum ve not başka dosyaya yazılır.
Tek istisna: kullanıcının isteğiyle mail kopyasından Insider/Lever linki kaldırıldı. Linkli orijinal repo dışında, `../.private/` altında.

Teslim: 6 Aralık 2026 dahil.

## Secret'lar
Agent secret değerini görmez: `.env` içeriğini okumaz, yazdırmaz.

## Yapı
- `scc-backend/dsl/` kitle kural dili (tipler, doğrulama hattı, SQL derleyici; saf kütüphane, kendi testleri)
- `scc-backend/brief-service/` Go servisi: `planner` (Claude çağrıları, prompt'lar, kayıt/oynatma), `planning` (brief → okuma → kural → kitle), `campaign` (mesaj, metin kuralları, onay), `sending` (River kuyruğu, provider, 429 ve tekillik), `crm`, `api`, `observe`; testler `tests/` altında (kara kutu)
- `scc-backend/mock-providers/` SMS ve e-posta provider'ları · `scc-db/` Postgres (crm: veri + roller; brief: `schema.sql`, Atlas) · `scc-db/crm/seed/` CRM verisini üreten araç
- `scc-client/` Vue 3 + Nuxt UI · `scc-observe/` Grafana · `scc-docs/` case, journal, reviews ve `ai-recordings/` · `scc-docs/archive/` eski kod (derlenmez)

## Komutlar
Repo kökünden, Docker Compose v2 ile; test için host'ta Go veya Bun gerekmez.
- `make dev` (anahtar `.env`'den; anahtarsız kayıtlar oynatılır) · `make test` (DSL, provider'lar, servis gerçek Postgres'le, sonra istemcinin tipli build'i; anahtar gerekmez, CI de çalıştırır)
- `make eval` (önce `.env`'ye anahtar; ücretli model çağrıları; sonuç `scc-docs/journal/` altında) · `make api-types` (önce `make dev`, sonra çalışan servisin OpenAPI'sinden istemci tipleri) · `make brief-gen` ve `make dsl-gen` (Jet tabloları) · `make migrate-plan` (Atlas dry run)

## Değişiklik kuralları
- Prompt veya çıktı şeması değişince `planner.PromptVersion` artırılır. Ücretli çağrılar için kullanıcıdan onay al; anahtarla `make eval`, sonra `AI_FILL_RECORDINGS=1 make dev` çalıştır. Beş örneği yeni brief olarak aç; soru çıkan örnekte her hazır cevap için ayrı brief aç. İlk soruyu kaydettikten sonra diğer dalları kaydetmeden önce `docker compose restart brief-service` çalıştır (kayıt dizini açılışta okunur).
- Her dalda mesajları üret; ilk taslağı değiştirmeden Suggest, Shorter, More urgent ve Friendlier seçeneklerini al. `make test` kayıtları anahtarsız denetler (`scc-backend/brief-service/tests/examples_test.go`).
- Üretilen kod elle değiştirilmez: `scc-client/src/api-types.ts`, `scc-backend/brief-service/briefdb/table/`, `scc-backend/dsl/crm/table/`. Brief şeması `scc-db/brief/schema.sql`'de (bildirimsel).
- Her davranış değişikliği bir test getirir; kod ilkeleri D26'da.

## Kararlar
- `DECISIONS.md`: kilitlenmiş kararlar. Bunlarla çelişen bir şey yapılmaz.
- `DISCUSSION.md`: tartışılan maddeler ve durumları (✅ 🟡 ⏳ ❌ 🔒). Sadece kullanıcı kilitlediğinde bir madde DECISIONS'a taşınır.

## Çalışma kuralları
- Backlog bu iki dokümandaki maddelerden çıkarılır. Her backlog maddesi kaynak dokümandaki maddeye referans verir.
- Temel (core) aşama tamamlanmadan bonus veya ek özelliğe geçilmez.
- Dokümanda olmayan bir şey gerekiyorsa önce kullanıcıya sor, varsayımla ekleme.
