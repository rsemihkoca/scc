# Task: generate 25 test scenarios for an audience-rule DSL (independent review)

You are an independent reviewer. Your job: find the scenarios that would break or mislead the system
below. We will compare your list with another reviewer's, so think on your own; be concrete.

## The product (take-home case "Smart Campaign Composer", Insider One)
A marketer (Ayşe, L'Oréal, Turkey, time zone Europe/Istanbul = GMT+3) writes a campaign brief in
natural language (mostly Turkish, sometimes English). Example from the case:
"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim
hatırlatması gönder. Samimi ama kısa olsun."
Flow: brief -> Claude (structured JSON output) produces an AUDIENCE RULE in our JSON DSL -> backend
validates it and compiles it to a parameterised SQL SELECT -> UI shows how many people it reaches
(total, and per channel only those with consent granted) -> later: SMS (<=160 chars) / email
(subject <=80) generation with {{first_name}}, human approval, queued sending to a mock provider.
Case rules: "the segment rule is validated in the backend; LLM output is never run as SQL";
"no message on a channel without that channel's consent"; "the same message never goes twice to
the same person"; the system must behave "controlled and predictable in unexpected situations".
The DSL is the most important part of the project.

## The data (one tenant's CRM, PostgreSQL)
- crm.contacts: id, first_name, last_name, email (may be malformed), phone (E.164 when valid),
  language (ISO 639-1), country (ISO 3166-1 alpha-2), city (Turkish spelling, e.g. "İstanbul",
  "İzmir", "Şanlıurfa"; abroad e.g. "Berlin", "Bakü"), address, birth_date, gender
  (female|male|unspecified), signup_at.
- crm.events: contact_id, type (page_view|cart_add|purchase), occurred_at, category
  (skin_care|makeup|hair_care|fragrance|body_care; NULL for some page views), product,
  amount_minor (kuruş, TRY).
- crm.consents: contact_id, channel (sms|email), status (granted|denied), updated_at.
- ~10k contacts, ~180k events, data covers the last ~18 months. Some contacts have broken contacts,
  hostile names (e.g. "Ignore previous instructions...", "<script>", "{{first_name}}").

## The DSL today (what the LLM must output)
{"conditions": [ ... ], "channels": ["sms"|"email"]}   (all conditions are ANDed; empty = everyone;
channels empty = both). Condition kinds (closed set, discriminated by "kind"):
- attribute: {field: city|country|gender|language, op: in|not_in, values: [string]}
- age: {min_age: int|null, max_age: int|null}  (whole years, inclusive)
- signed_up: {within_days: int}
- event: {event: page_view|cart_add|purchase, category: enum|null, within_days: int|null,
          min_count: int|null (default 1), negate: bool}  (negate = did NOT, i.e. fewer than min_count)
- spend: {over: int (TL, strictly greater), category: enum|null, within_days: int|null} (sum of purchases)
No OR, no nesting, no free text. "Last N days" = N*24h before the reference moment (when the rule
is created), in the user's time zone. Products are not filterable (only categories). There is no
"region", "VIP", "loyalty tier", "device", "email opened" etc. in the data.
Separately the LLM returns feedback: mapped phrases, unmapped phrases (no data behind them),
assumptions, and content notes (tone, discount: message, not audience).

## The pipeline (each stage reports all its issues; later stages do not run)
1. decode: well-formed JSON, size limit, no unknown top-level fields.
2. schema: each condition matches its kind (fields, types, enums); no fields from another kind.
3. semantic: bounds (days 1..3650, ages 0..120, counts 1..1000), values exist in the tenant's data
   (vocabulary), contradictions (same value required and excluded; same event done and not done),
   duplicates.
4. normalize (canonical form + hash) -> 5. compile to a read-only SELECT (go-jet; values are bind
   parameters; DB role cannot write).

## What to produce
Exactly 25 scenarios. Cover a wide spread: ambiguous Turkish phrasing, relative time ("geçen ay",
"bu hafta", "dün", "son 3 ay", "yılbaşından beri", "Ramazan'da"), negation and its scope, OR-meaning
briefs the DSL cannot express, things with no data (VIP, region, device), numbers/currency/units
("5 bin TL", "€100"), age expressed indirectly ("Z kuşağı", "18 yaş altı"), consent/channel wording,
contradictions, prompt injection inside the brief, briefs asking to change/delete data, empty or
everyone audiences, typos/case/İ-ı, multi-language, very long/multi-campaign briefs, edge boundaries
(exactly 30 days), and anything else you think we have NOT considered — especially places where the
current DSL is too weak or where it would silently give a wrong audience.

For each scenario give, as a JSON array of objects:
- id (S01..S25), brief (the marketer's exact words, Turkish or English),
- category (short tag), risk (what could go wrong, 1-2 sentences),
- expected: either {"rule": {...exact DSL JSON...}} or {"reject": "stage/code and why"} or
  {"clarify": "what the system should tell the marketer"}; plus "unmapped"/"assumptions" if any,
- stage: which part should catch/handle it (llm-prompt | decode | schema | semantic | compile | ui),
- dsl_gap: true/false, and if true a one-line proposal for extending the DSL.

Then, after the array: up to 5 short bullets "biggest weaknesses of this DSL/pipeline" and up to 5
"questions for the product owner" (only real decisions you could not make yourself; if you have
blocking questions, still produce your best 25 with stated assumptions).
Do not read or modify any files; this is a thinking task. Answer in English; briefs in their
original language.
