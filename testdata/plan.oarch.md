# AuthPlatform

A fixture with a real dependency graph so `oarch plan` produces numbers.

## Gateway

```openarch
component Gateway {
  exposes: GET /health -> OK
  calls: AuthService
}
```

## UserService

```openarch
component UserService {
  owns: User
  calls: AuthService
}
```

## BillingService

```openarch
component BillingService {
  owns: Invoice
  calls: AuthService
}
```

## AuthService

```openarch
component AuthService {
  owns: Session
  calls: TokenStore
}
```

## TokenStore

```openarch
component TokenStore {
  owns: Token
}
```

## Milestone v1 — Token rotation  {target: 2026-Q3, owner: platform-team}
- [ ] Add rotation to `AuthService.rotate`  {blast: auto, risk: auto}
- [ ] Replace [TokenStore](#tokenstore)  {blast: auto}
- [x] Audit `Gateway`  {blast: auto}
- [ ] Write the migration runbook  {owner: alice}
