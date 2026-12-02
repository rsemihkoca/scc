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
