# ShopPlatform

A small commerce system used as the Phase 0 parser fixture.

## Types

```openarch
data  User    { id, email, createdAt }
data  Session { token, userId, expiresAt }
event UserRegistered { userId, email }
error AuthError
error PaymentDeclined
error InventoryShortage
```

## UserService

Owns identity and sessions.

```openarch
component UserService {
  owns: User, Session
  exposes: GET /users/:id -> UserDTO
  calls: AuthService.verify(token) -> Claims | AuthError
  emits: UserRegistered
  stores: Postgres "users"
  tags: core, pii
}
```

## AuthService

```openarch
component AuthService {
  exposes: RPC Verify(token) -> Claims | AuthError
  tags: core
}
```

## Flow: CheckoutOrder

```openarch
flow CheckoutOrder {
  consumes: Cart, PaymentToken
  produces: OrderConfirmation
  errors: PaymentDeclined, InventoryShortage
  steps:
    Cart -> InventoryService.reserve -> Reservation | InventoryShortage
    PaymentToken -> PaymentService.charge -> Receipt | PaymentDeclined
    (Reservation, Receipt) -> OrderService.create -> OrderConfirmation
}
```

## Deploy: UserService

```openarch
deploy UserService {
  runtime: container (go1.22)
  scales: 2..10 replicas
  needs: postgres-primary, redis-cache
  env: DATABASE_URL, JWT_SECRET (secret)
  sla: p99 < 150ms
}
```

## UI: CheckoutPage

```openarch
ui CheckoutPage {
  renders: OrderSummary, PaymentForm
  drives: CheckoutOrder
  spec: openui "ui/checkout-page.ui.json"
}
```

## Milestone v1 — Auth hardening  {target: 2026-Q3, owner: platform-team}
- [x] Capture current auth boundary
- [ ] Add token rotation  {risk: high}
- [ ] Delete legacy store  {blast: auto}
