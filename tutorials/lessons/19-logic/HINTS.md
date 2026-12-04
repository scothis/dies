## Hint

`DieDefault` writes to its own die: `if d.Quantity().Get() == 0 { return d.Quantity().Set(1) }`.

## Hint

`reconciler.io/dies/v2/die/validation` makes field errors at a location: `errs = append(errs, validation.Invalid(d.Quantity(), "is more than 10"))`.

## Hint

```go
if old, ok := die.OldOf(d, op); ok && d.Quantity().Get() < old.Quantity().Get() {
	errs = append(errs, validation.Forbidden(d.Quantity(), "may not be fewer than were ordered"))
}
```

## Hint

`fake.New(schemes.Default(), fake.WithDefaulting(SchemeGroupVersion.WithKind("Order")))`: the generated `SchemeGroupVersion` is your package's.
