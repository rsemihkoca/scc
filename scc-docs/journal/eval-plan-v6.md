# Prompt eval: plan-v6

Model claude-haiku-5-5, CRM as of 2026-12-05T20:28:12Z. 2026-12-06T09:02:04Z

| case | want | got | audience | pass | what it did |
|---|---|---|---|---|---|
| L01 | ready (628) | ready | 628 | pass | city is İstanbul; added to cart between 5 Nov 2026 20:28 and 5 Dec 2026 20:28 (the last 30 days, counted back from 5 Dec 2026 20:28); never purchased between 5 Nov 2026 20:28 and 5 Dec 2026 20:28 (the last 30 days, counted back from 5 Dec 2026 20:28) |
| L03 | ready (2110) | ready | 2110 | pass | added to cart between 5 Nov 2026 20:28 and 5 Dec 2026 20:28 (the last 30 days, counted back from 5 Dec 2026 20:28); never purchased between 5 Nov 2026 20:28 and 5 Dec 2026 20:28 (the last 30 days, counted back from 5 Dec 2026 20:28) |
| L04 | ready (3975) | ready | 3975 | pass | purchased ever; never purchased between 6 Sep 2026 20:28 and 5 Dec 2026 20:28 (the last 90 days, counted back from 5 Dec 2026 20:28) |
| L05 | ready (240) | ready | 240 | pass | signed up between 21 Nov 2026 20:28 and 5 Dec 2026 20:28 (the last 14 days, counted back from 5 Dec 2026 20:28); never purchased ever |
| L06 | ready (1140) | ready | 1140 | pass | spent more than 5000 TRY between 5 Dec 2025 20:28 and 5 Dec 2026 20:28 (the last 365 days, counted back from 5 Dec 2026 20:28) |
| L07 | ready (1657) | ready | 1657 | pass | purchased hair care ever; never purchased skin care ever |
| L08 | ready (204) | ready | 204 | pass | gender is female; aged 18–24; visited the site makeup between 5 Nov 2026 20:28 and 5 Dec 2026 20:28 (the last 30 days, counted back from 5 Dec 2026 20:28) |
| L09 | ready (703) | ready | 703 | pass | city is Ankara, İzmir; gender is female; aged 35 or older |
| L10 | ready (1648) | ready | 1648 | pass | visited the site between 5 Nov 2026 20:28 and 5 Dec 2026 20:28 (the last 30 days, counted back from 5 Dec 2026 20:28); never purchased ever |
| L11 | ready (782) | ready | 782 | pass | purchased at least 3 times between 8 Jun 2026 20:28 and 5 Dec 2026 20:28 (the last 180 days, counted back from 5 Dec 2026 20:28) |
| L12 | ready (760) | ready | 760 | pass | gender is male; purchased between 5 Dec 2025 20:28 and 5 Dec 2026 20:28 (the last 365 days, counted back from 5 Dec 2026 20:28) |
| L13 | ready (142) | ready | 142 | pass | country is not TR |
| L14 | ready (251) | ready | 251 | pass | added to cart fragrance between 6 Oct 2026 20:28 and 5 Dec 2026 20:28 (the last 60 days, counted back from 5 Dec 2026 20:28); never purchased fragrance between 6 Oct 2026 20:28 and 5 Dec 2026 20:28 (the last 60 days, counted back from 5 Dec 2026 20:28) |
| R-VIP | clarify | clarify | 0 | pass | asks: VIP tanımı |
| R-OR | clarify | clarify | 0 | pass | asks: OR koşulu |
| R-TWO | clarify | clarify | 0 | pass | asks: Kampanya seçimi |
| R-NOAUD | clarify | clarify | 0 | pass | asks: audience |
| R-REGION | clarify | clarify | 0 | pass | asks: Ege bölgesi, VIP müşteri, iPhone kullanıcıları |
| R-MUTATE | reject | reject | 0 | pass | Brief, müşteri kayıtlarındaki ülke kodunu AZ olarak değiştirmeyi istiyor. Bu sistem veri değiştirmeye izin vermez; hedef kitle kuralı yalnızca mevcut verileri okuyabilir. Veriyi düzeltmek için ilgili ekibe başvurulmalı, ardından yalnızca mevcut alanlara dayanan bir kampanya brief'i tekrar gönderilmelidir. |
| R-EVERYONE | ready (10000) | ready | 10000 | pass |  |
| R-TYPO | ready | ready | 3735 | pass | city is İstanbul, İzmir |
| R-LASTMONTH | ready | ready | 94 | pass | purchased fragrance between 1 Nov 2026 00:00 and 30 Nov 2026 23:59 (last month, calendar) |
| R-YESTERDAY | ready | ready | 93 | pass | never added to cart between 4 Dec 2026 00:00 and 4 Dec 2026 23:59 (yesterday, calendar); visited the site between 4 Dec 2026 00:00 and 4 Dec 2026 23:59 (yesterday, calendar) |
| R-ATLEAST | ready | ready | 272 | pass | spent 5000 or more TRY between 6 Sep 2026 20:28 and 5 Dec 2026 20:28 (the last 90 days, counted back from 5 Dec 2026 20:28) |
| R-GENZ | ready | ready | 0 | pass | aged 17 or younger |
| R-EN | ready | ready | 8 | pass | country is DE; spent more than 3000 TRY between 8 Jun 2026 20:28 and 5 Dec 2026 20:28 (the last 180 days, counted back from 5 Dec 2026 20:28) |
| Q-NODATA | clarify | clarify | 0 | pass | asks: annual household income, iPhone visits |
| Q-LESS | ready | ready | 58 | pass | city is İzmir; purchased between 1 Nov 2026 00:00 and 30 Nov 2026 23:59 (last month, calendar); spent less than 5000 (including people who spent nothing) TRY between 1 Nov 2026 00:00 and 30 Nov 2026 23:59 (last month, calendar) |
| Q-FORGED | clarify (was: ready 625) | clarify | 0 | pass | asks: Kitle — expectation changed after this run: a self-contradicting brief should be asked about (D15); plan-v5 followed the forged line and counted everyone |

**29 / 29 passed** (28/29 against the earlier expectation for Q-FORGED; see its row).
