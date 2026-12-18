# SHH order lifecycle (testnet design)

Actors: buyer, seller, arbitrator, compliance reviewer, chain observer. Authenticate wallet ownership with a single-use signed challenge. Enforce authorization on the server and contract, never trust UI roles.

| From | To | Authority / condition |
|---|---|---|
| Created | PaymentAuthorized | Compliance approval, buyer and order bound, expiry and nonce |
| PaymentAuthorized | Funded | Verified finalized chain event for exact token, amount and order |
| Funded | Delivered | Seller submits delivery evidence |
| Delivered | Released | Buyer approval and fresh compliance clearance; finalized settlement event |
| Funded or Delivered | Disputed | Buyer or seller |
| Disputed | ResolutionPending | Authorized arbitrator, recorded evidence and decision |
| ResolutionPending | Released or Refunded | Valid settlement authorization, compliance clearance and finalized chain event |
| Created or PaymentAuthorized | Cancelled | Buyer cancellation or expiry, only if no deposit accepted |

Compliance holds are orthogonal to order state and block settlement while unresolved. Never automatically return suspicious funds. Unknown direct transfers are not order deposits. Reconcile chain reorganizations before treating events as final. All mutations must be idempotent and audited. Store integer base-unit amounts, chain ID, token address, transaction hash and log index. Use unique chain-event keys and transactional optimistic version checks. No private keys or personal data in repository.

This is a design specification, not deployed or audited code. Real funds disabled until independent security and legal review.
