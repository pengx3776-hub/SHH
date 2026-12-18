# SHH

SHH is a browser-based Web3 DApp for crypto escrow commerce. Native iOS and Android applications are out of scope.

## Product scope

- Wallet-based access for buyers, sellers, merchants, and arbitrators.
- Crypto escrow marketplace for electronic goods, virtual goods, and software services.
- Smart-contract escrow, dispute handling, merchant operations, and risk controls.
- No fiat settlement in the product scope.

## Engineering standards

- [DApp architecture and security boundaries](docs/DAPP_ARCHITECTURE.md)
- [Internationalization and globalization standard](docs/I18N_G11N_STANDARD.md)

## Backend wallet authentication

The Go API mounts these wallet authentication endpoints:

- `POST /api/auth/challenge` — issues a short-lived, server-bound SIWE challenge.
- `POST /api/auth/login` — verifies EIP-4361 message claims and the EIP-191 personal-sign signature, atomically consumes the challenge, provisions the wallet account on first login, and issues an opaque bearer session.
- `POST /api/auth/logout` — revokes the authenticated session.

Configure the challenge origin and chain on the server; clients cannot choose these trusted values:

- `AUTH_DOMAIN` — expected SIWE domain, for example `app.example.com`.
- `AUTH_URI` — expected HTTPS URI on that domain, for example `https://app.example.com/login`.
- `AUTH_CHAIN_ID` — numeric chain ID.

The session token is returned once; only its SHA-256 digest is stored in PostgreSQL. The default session lifetime is 15 minutes. Authentication code and tests are not a substitute for an independent security audit or a production readiness review.

## Current implementation status

The repository is under active development. Wallet challenge issuance, SIWE/EIP-191 verification code, PostgreSQL challenge/session persistence, and HTTP route wiring are being tested. A committed implementation or passing unit test does not by itself establish production readiness. The escrow contract, real chain settlement, production AML service, and complete marketplace frontend remain separate deliverables.

## Security

No production deployment or real-fund integration without explicit approval and independent security review. Never commit secrets, private AML rules, private evidence, or production credentials.
