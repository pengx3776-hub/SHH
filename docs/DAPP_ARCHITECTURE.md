# SHH DApp Architecture

## Product scope

SHH is a browser-based Web3 DApp for crypto escrow commerce. It is not a native iOS or Android application.

The DApp serves buyers, sellers, merchants, and arbitrators. It supports electronic goods, virtual goods, and software development services. Fiat payments are out of scope.

## System boundaries

- **Web DApp:** wallet connection, product discovery, order views, escrow status, dispute submissions, merchant workspace, and role-aware administration.
- **Backend API:** account profiles, catalog metadata, order orchestration, evidence references, dispute workflow, audit events, AML case management, and chain indexing.
- **Wallet authentication:** SIWE challenge and signature verification. A wallet address is not an internal account ID; verified wallet-to-account linkage is required for privileged operations.
- **Escrow contracts:** hold supported stablecoins and enforce deterministic funding, release, refund, and dispute-resolution transitions.
- **Chain indexer:** consumes confirmed contract events, handles reorgs idempotently, and reconciles indexed balances and order states.
- **Evidence storage:** stores controlled evidence objects and metadata; public chain data should contain hashes/references only, never private evidence.
- **Operations console:** merchant review, dispute assignment, AML case review, audit, and emergency pause visibility.

## Security invariants

1. Never accept client-supplied account IDs as authorization.
2. Never release or refund escrow from an unauthenticated or unauthorized request.
3. Contract state and backend order state must be reconciled from confirmed chain events.
4. All contract state transitions must be explicit, role-restricted, and covered by tests.
5. Disputes must be single-active per order and all moderator actions must be audited.
6. AML rules, thresholds, watchlists, credentials, and operational secrets must not be committed to a public repository.
7. No production deployment or real-fund integration occurs without explicit approval and independent security review.

## Development sequence

1. Stabilize Go backend CI and database migrations.
2. Complete SIWE signature verification and verified wallet-account binding.
3. Add a minimal browser DApp shell and wallet connection on a local/test environment.
4. Specify and test the escrow state machine before implementing contracts.
5. Implement test-token escrow contracts and event indexing.
6. Complete catalog, merchant, dispute, and admin workflows.
7. Add AML case-management integration and private rule deployment.
8. Perform threat modeling, contract audit, and operational readiness review.

## Current repository baseline

The repository currently contains a Go backend, SQL migrations, and GitHub Actions workflow. A browser DApp frontend and escrow contracts are not yet present. Treat them as planned work, not completed functionality.
