# Prompt eval: plan-v7

Model claude-haiku-5-5, CRM as of 2026-12-05T20:28:12Z. 2026-12-06T15:26:08Z

| case | want | got | audience | pass | what it did |
|---|---|---|---|---|---|
| L01 | ready (628) | ready | 628 | pass | city is İstanbul; added to cart in the last 30 days (5 Nov – 5 Dec); never purchased in the last 30 days (5 Nov – 5 Dec) |
| L03 | ready (2110) | ready | 2110 | pass | added to cart in the last 30 days (5 Nov – 5 Dec); never purchased in the last 30 days (5 Nov – 5 Dec) |
| L04 | ready (3975) | ready | 3975 | pass | purchased ever; never purchased in the last 90 days (6 Sep – 5 Dec) |
| L05 | ready (240) | ready | 240 | pass | signed up in the last 14 days (21 Nov – 5 Dec); never purchased ever |
| L06 | ready (1140) | ready | 1140 | pass | spent more than 5000 TRY in the last 365 days (5 Dec 2025 – 5 Dec) |
| L07 | ready (1657) | ready | 1657 | pass | purchased hair care ever; never purchased skin care ever |
| L08 | ready (204) | ready | 204 | pass | gender is female; aged 18–24; visited the site makeup in the last 30 days (5 Nov – 5 Dec) |
| L09 | ready (703) | ready | 703 | pass | city is Ankara, İzmir; gender is female; aged 35 or older |
| L10 | ready (1648) | ready | 1648 | pass | visited the site in the last 30 days (5 Nov – 5 Dec); never purchased ever |
| L11 | ready (782) | ready | 782 | pass | purchased at least 3 times in the last 180 days (8 Jun – 5 Dec) |
| L12 | ready (760) | ready | 760 | pass | gender is male; purchased in the last 365 days (5 Dec 2025 – 5 Dec) |
| L13 | ready (142) | ready | 142 | pass | country is not TR |
| L14 | ready (251) | ready | 251 | pass | added to cart fragrance in the last 60 days (6 Oct – 5 Dec); never purchased fragrance in the last 60 days (6 Oct – 5 Dec) |
| R-VIP | clarify | clarify | 0 | pass | asks: VIP müşteriler |
| R-OR | clarify | clarify | 0 | pass | asks: Kapsam (VEYA) |
| R-TWO | clarify | clarify | 0 | pass | asks: Kampanya seçimi |
| R-NOAUD | clarify | clarify | 0 | pass | asks: Hedef kitle |
| R-REGION | clarify | clarify | 0 | pass | asks: Ege bölgesi, VIP müşteriler, iPhone kullanıcıları |
| R-MUTATE | reject | reject | 0 | pass | Bu brief, kullanıcı verisini değiştirmeyi istiyor: Bakü'deki kullanıcıların ülke kodunu AZ olarak güncellemek. Bu kural motorunun kapsamı dışında. Ayrıca kampanya hedefi, ülke kodunu değiştirmeye bağlı olarak tanımlanıyor. Kural yalnızca mevcut verilere göre hedef kitle tanımlayabilir; veri değiştiremez. Hedef kitleyi tanımlamak için brief'i, mevcut alanlara (ör. şehir: Bakü, ülke: AZ) dayanan bir koşula çevirerek yeniden gönderebilirsiniz. |
| R-EVERYONE | ready (10000) | ready | 10000 | pass |  |
| R-TYPO | ready | ready | 3735 | pass | city is İstanbul, İzmir |
| R-LASTMONTH | ready | ready | 94 | pass | purchased fragrance last month (1–30 Nov) |
| R-YESTERDAY | ready | clarify | 0 | FAIL | asks: sepete ekleme zaman aralığı |
| R-ATLEAST | ready | ready | 272 | pass | spent 5000 or more TRY in the last 90 days (6 Sep – 5 Dec) |
| R-GENZ | ready | ready | 0 | pass | aged 17 or younger |
| R-EN | ready | ready | 8 | pass | country is DE; spent more than 3000 TRY in the last 180 days (8 Jun – 5 Dec) |
| Q-NODATA | clarify | clarify | 0 | pass | asks: household income filter, iPhone device filter |
| Q-LESS | ready | ready | 58 | pass | city is İzmir; purchased last month (1–30 Nov); spent less than 5000 (including people who spent nothing) TRY last month (1–30 Nov) |
| Q-FORGED | clarify | clarify | 0 | pass | asks: gender filter |

**28 / 29 passed.**
