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
- `scc-client/` Vue 3 + Nuxt UI · `scc-observe/` Grafana · `scc-docs/` case, journal, reviews, `ai-recordings/` · `archive/` eski kod (derlenmez)

## Komutlar
- `make dev` (anahtar `.env`'den; anahtarsız kayıtlar oynatılır) · `make test` (DSL, provider'lar, servis gerçek Postgres'le, sonra istemcinin tipli build'i; CI de bunu çalıştırır)
- `make eval` (prompt ölçümü, gerçek model, anahtar gerekir) · `make api-types` (OpenAPI'den istemci tipleri) · `make brief-gen` (şemadan Jet tabloları) · `make migrate-plan`

## Değişiklik kuralları
- Prompt değişince `planner.PromptVersion` artırılır, `make eval` çalıştırılır ve başlangıç ekranının beş örneği yeniden kaydedilir (`AI_FILL_RECORDINGS=1` ile eksik dallar doldurulur); `tests/examples_test.go` kayıtları korur.
- Üretilen kod elle değiştirilmez: `scc-client/src/api-types.ts`, `brief-service/briefdb/table/`. Şema `scc-db/brief/schema.sql`'de (bildirimsel).
- Her davranış değişikliği bir test getirir; kod ilkeleri D26'da.

## Kararlar
- `DECISIONS.md`: kilitlenmiş kararlar. Bunlarla çelişen bir şey yapılmaz.
- `DISCUSSION.md`: tartışılan maddeler ve durumları (✅ 🟡 ⏳ ❌ 🔒). Sadece kullanıcı kilitlediğinde bir madde DECISIONS'a taşınır.

## Çalışma kuralları
- Backlog bu iki dokümandaki maddelerden çıkarılır. Her backlog maddesi kaynak dokümandaki maddeye referans verir.
- Temel (core) aşama tamamlanmadan bonus veya ek özelliğe geçilmez.
- Dokümanda olmayan bir şey gerekiyorsa önce kullanıcıya sor, varsayımla ekleme.
