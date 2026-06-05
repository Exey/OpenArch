# BrokenSystem

A fixture that deliberately violates the static checks.

## Flow: BadCheckout

```openarch
flow BadCheckout {
  consumes: Cart
  produces: Receipt, GiftWrap
  errors: PaymentDeclined
  steps:
    Cart -> Pay.charge -> Receipt | CardExpired
    Token -> Verify.run -> Claims
}
```

## Aye

```openarch
component Aye {
  owns: Thing
  calls: Bee
}
```

## Bee

```openarch
component Bee {
  owns: Other
  calls: Aye
  calls: Ghost
}
```
