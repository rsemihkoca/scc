# Smart Campaign Composer (Insider One case)

## Kaynak dokümanlar (READ-ONLY)
- `scc-docs/AI Native - Software Engineer — Smart Campaign Composer Case.html`: case mail'i (teslim çıktıları, değerlendirme kriterleri)
- `scc-docs/Smart Campaign Composer Case.html`: case dokümanı (gereksinimler, teknoloji tercihleri)

Bu dosyalar orijinal çıkış noktasıdır. Asla değiştirme, taşıma veya yeniden adlandırma. Yorum ve not başka dosyaya yazılır.
Tek istisna: kullanıcının isteğiyle mail kopyasından Insider/Lever linki kaldırıldı. Linkli orijinal repo dışında, `/workspace/.private/` altında.

Teslim: 6 Aralık 2026 dahil.

## Secret'lar
Agent secret değerini görmez: `sops -d`, `sops exec-env` çalıştırmaz, `.env` içeriğini okumaz.

## Kararlar
- `DECISIONS.md`: kilitlenmiş kararlar. Bunlarla çelişen bir şey yapılmaz.
- `DISCUSSION.md`: tartışılan maddeler ve durumları (✅ 🟡 ⏳ ❌ 🔒). Sadece kullanıcı kilitlediğinde bir madde DECISIONS'a taşınır.

## Çalışma kuralları
- Backlog bu iki dokümandaki maddelerden çıkarılır. Her backlog maddesi kaynak dokümandaki maddeye referans verir.
- Temel (core) aşama tamamlanmadan bonus veya ek özelliğe geçilmez.
- Dokümanda olmayan bir şey gerekiyorsa önce kullanıcıya sor, varsayımla ekleme.
