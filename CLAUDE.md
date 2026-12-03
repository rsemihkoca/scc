# Smart Campaign Composer (Insider One case)

## Kaynak dokümanlar (READ-ONLY)
- `scc-docs/AI Native - Software Engineer — Smart Campaign Composer Case.html`: case mail'i (teslim çıktıları, değerlendirme kriterleri)
- `scc-docs/Smart Campaign Composer Case.html`: case dokümanı (gereksinimler, teknoloji tercihleri)

Bu dosyalar orijinal çıkış noktasıdır. Asla değiştirme, taşıma veya yeniden adlandırma. Yorum ve not başka dosyaya yazılır.
Tek istisna: kullanıcının isteğiyle mail kopyasından Insider/Lever linki kaldırıldı. Linkli orijinal repo dışında, `../.private/` altında.

Teslim: 6 Aralık 2026 dahil.

## Secret'lar
Agent secret değerini görmez: `sops -d`, `sops exec-env` çalıştırmaz, `.env` içeriğini okumaz.

## Yapı
- `scc-backend/brief-service/` Go servisi · `scc-db/` Postgres server'ları (crm, brief; init SQL) · `scc-seed/` CRM verisini üreten araç · `scc-client/` Vue · `scc-infra/` sops secrets · `scc-docs/` case + `archive/` (eski kod, derlenmez).
- Çalıştırma: `make dev` (anahtarla) / `make dev-nokey`, test: `make test`. Sadece http://localhost:5173 açık.

## Kararlar
- `DECISIONS.md`: kilitlenmiş kararlar. Bunlarla çelişen bir şey yapılmaz.
- `DISCUSSION.md`: tartışılan maddeler ve durumları (✅ 🟡 ⏳ ❌ 🔒). Sadece kullanıcı kilitlediğinde bir madde DECISIONS'a taşınır.

## Çalışma kuralları
- Backlog bu iki dokümandaki maddelerden çıkarılır. Her backlog maddesi kaynak dokümandaki maddeye referans verir.
- Temel (core) aşama tamamlanmadan bonus veya ek özelliğe geçilmez.
- Dokümanda olmayan bir şey gerekiyorsa önce kullanıcıya sor, varsayımla ekleme.
