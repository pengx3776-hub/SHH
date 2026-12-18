# SHH Internationalization and Globalization Standard

Status: normative project baseline
Scope: browser DApp, backend APIs, merchant and arbitration consoles, notifications, and operational documentation.

## 1. Goals

SHH is designed for a global audience. Localization must not change authorization, order state, token amounts, wallet addresses, chain identifiers, or contract behavior. Native mobile applications are out of scope; the product is a browser-based DApp.

## 2. Standards

- Text encoding: UTF-8 throughout source files, HTTP, and PostgreSQL.
- Locale identifiers: BCP 47 language tags (for example `en-US`, `zh-CN`, `zh-TW`, `ja-JP`). Store the selected locale as a tag; do not infer a user's country from language.
- Locale data and formatting: Unicode CLDR/ICU-compatible behavior for dates, numbers, currencies, plural rules, and calendars.
- Country/region identifiers: ISO 3166-1 alpha-2 where a country code is required.
- Fiat currency display identifiers: ISO 4217. Crypto assets are separate asset records, not fiat currencies.
- Date/time interchange: RFC 3339 / ISO 8601; persist instants in UTC and render in the user's selected IANA time zone.
- Phone numbers: E.164 for normalized international phone numbers; retain display formatting separately.
- Wallet authentication: EIP-4361 SIWE and the applicable Ethereum message-signing standard; checksummed address presentation may use EIP-55.

## 3. Initial locale rollout

Use `en-US` as the source locale and `zh-CN` as the first fully reviewed translation. Prepare the architecture for these initial locale tags: `en-US`, `zh-CN`, `zh-TW`, `ja-JP`, `ko-KR`, `es-ES`, `fr-FR`, `de-DE`, `pt-BR`, `ru-RU`, `ar`, and `th-TH`. Do not claim a locale is supported until its critical flows have complete, reviewed translations.

Language, region, time zone, and display currency are independent user preferences. For example, an English interface may use Singapore time and display an estimated USD equivalent while the actual settlement asset remains USDT.

## 4. Translation resource rules

- Use stable semantic keys such as `wallet.connect`, `order.status.pending`, and `escrow.status.released`; never use translated text as a key.
- Keep user-facing strings out of components and API business logic. Components reference translation keys.
- Use ICU MessageFormat-compatible placeholders and plural/select rules; never concatenate translated sentence fragments.
- Keep interpolation variables typed and escaped. Untrusted user content must never be interpreted as markup or translation syntax.
- Provide source-locale fallback when a key is missing, and emit telemetry for missing keys in non-production development/test environments.
- Translation changes require review by a fluent reviewer for each released locale. Machine translation alone is not release approval.
- Maintain a glossary for legally or financially significant terms such as escrow, release, refund, dispute, arbitrator, merchant, and network fee.

## 5. Money, crypto, and chain invariants

- Store token amounts as integer base units (or an exact decimal representation); never use binary floating point for balances, order amounts, fees, or contract arguments.
- A token is identified by chain ID plus contract address (and validated decimals/symbol metadata); a ticker such as `USDT` alone is not a unique asset identifier.
- Distinguish crypto token amounts from fiat reference estimates. Fiat estimates are informational and must never silently become settlement amounts.
- Locale formatting is presentation only. Parsing user-entered amounts must use an explicit locale-aware parser, reject ambiguous input, and convert to exact base units before business logic.
- Wallet addresses, transaction hashes, chain IDs, contract addresses, order IDs, and signed SIWE messages are opaque protocol data. Never translate, localize, case-fold, or rewrite them for storage or signature verification.
- Display formatting must not mutate the canonical value submitted to a wallet or smart contract.

## 6. Time, dates, and numbers

- Persist timestamps as UTC instants; retain the IANA time-zone identifier selected by the user when scheduling or showing local deadlines.
- Render dates, times, decimal separators, grouping separators, and plural forms using CLDR-compatible locale data.
- Never infer a legal deadline or escrow timeout from a localized display string. Calculate from canonical UTC timestamps and explicit duration rules.
- Use locale-aware formatting for UI only; API contracts should return machine-readable values and stable error codes.

## 7. RTL and accessibility

- Support logical CSS properties (`margin-inline`, `padding-inline`, `inset-inline`, `text-align: start`) rather than hard-coded left/right layout assumptions.
- Set document direction from the selected locale (`rtl` for Arabic where appropriate); isolate wallet addresses, hashes, and other LTR protocol strings with bidi isolation.
- Test mixed Arabic/Latin text, numbers, addresses, dialogs, tables, navigation, and form validation.
- All language selectors, dialogs, and navigation must remain keyboard accessible and expose accessible names.

## 8. API and persistence

- APIs return stable machine-readable error codes; localized messages are optional presentation fields and must not be used by clients for program logic.
- Store the user's locale, time zone, and display preferences independently from identity, wallet, and compliance attributes.
- Store canonical product/catalog content separately from localized title/description records, keyed by locale.
- Do not use locale or IP-derived region as authorization. Any region-specific availability or compliance decision must use an explicit, auditable policy and a verified basis.
- Database encoding must be UTF-8. Sorting/search behavior may be locale-aware at the presentation/search layer but must not affect IDs or authorization.

## 9. Security, privacy, and compliance

- Never include private evidence, secrets, AML thresholds, watchlists, or operational credentials in public translation files or on-chain data.
- Translation providers and telemetry must not receive wallet secrets, signatures, private dispute evidence, or unnecessary personal data.
- Legal notices, privacy notices, sanctions-related messages, and financial disclosures require jurisdiction-specific legal review and human translation review.
- Locale selection must not weaken KYC/AML controls, transaction limits, sanctions screening, dispute rights, or access controls.

## 10. Release acceptance checklist

Before declaring a locale or feature internationalized:

1. All user-visible strings use translation keys; no hard-coded UI strings remain in the feature.
2. Source and translated resources have matching keys and valid placeholders.
3. Missing-key and fallback behavior is tested.
4. Dates, time zones, number formats, plural rules, and crypto amounts have automated tests.
5. Amount parsing rejects ambiguous or lossy values and uses exact base units.
6. Wallet addresses, chain IDs, hashes, and signed messages remain byte-for-byte canonical.
7. RTL and bidirectional text are tested for RTL locales.
8. Critical wallet, checkout, escrow, refund, and dispute flows have human-reviewed translations.
9. Accessibility and responsive layout are checked for long strings and text expansion.
10. Legal/compliance text is reviewed for each market where SHH is actually offered.

## 11. Delivery sequence

1. Keep this standard and the source glossary version-controlled.
2. Select the DApp frontend stack, then add a maintained i18n library with ICU/CLDR support.
3. Implement locale preference, browser-language negotiation, explicit language switcher, and deterministic fallback.
4. Internationalize wallet connection, authentication, product discovery, checkout, escrow, and disputes before secondary screens.
5. Add reviewed `zh-CN` and subsequent locale packs in stages; publish only locales meeting the checklist.
6. Add automated resource parity, placeholder validation, formatting, RTL, and screenshot/layout checks to CI.

## 12. Current implementation status

The repository currently has no browser DApp frontend. This document defines the required standard; it does not mean the UI, translation packs, or RTL implementation are already shipped.
