# 19. Validation and defaulting logic

**What you'll learn**

- validation and defaults that markers can't say, as methods of your dies
- errors located for you, from the root
- validating an update against the old value
- a fake server that defaults and validates by your dies

## Concepts

### Methods of your dies

Some rules need code. A die package can add methods to its generated dies, in a file of its own beside them:

- `DieValidate(ctx, op)`, on the **immutable** die, returns a type's errors.
- `DieDefault(ctx)`, on the **mutable** die, sets its defaults.

`die.ValidateCreate` (lesson 18) and `die.Default` walk every die within the one you give them, and call each one's methods, after the markers' checks and defaults. So a rule of an order's item applies to every item of every order, with nothing in between:

```go
func (d *OrderItemDieMut) DieDefault(ctx context.Context) error {
	if d.Quantity().Get() == 0 {
		return d.Quantity().Set(1)
	}
	return nil
}
```

### Errors where they are

`reconciler.io/dies/v2/die/validation` makes apimachinery's field errors at a location, a die or a handle, rather than a path you spell out: `Invalid`, `Required`, `Forbidden`, `NotSupported` and more. A die knows where it is, so the error's path is from the root, and an element of a list map is at its index, as the API server reports it:

```go
errs = append(errs, validation.Invalid(d.Quantity(), "is more than 10"))
// spec.items[1].quantity: Invalid value: 12: is more than 10
```

### Updates

`die.ValidateUpdate(ctx, d, old)` validates a change. Each die it walks is paired with the old die at the same place: a field by name, and a list map's element by its key, wherever it moved. `die.OldOf(d, op)` returns it, as the die's own type, and false in a create, where there's none:

```go
if old, ok := die.OldOf(d, op); ok && old.Name().Get() != d.Name().Get() {
	errs = append(errs, validation.Forbidden(d.Name(), "may not change"))
}
```

`op` is a `die.Operation`, which also says whether it's a create, an update or a delete.

### A fake server that checks

The fake client of lesson 13 validates objects of kinds with dies, as `die.ValidateCreate` and `die.ValidateUpdate` do, so a test sees what a webhook would refuse. Defaulting is off unless asked, `fake.WithDefaulting(gvk)`, as a die's defaults only approximate the server's. A generated die package has a `SchemeGroupVersion`, so `SchemeGroupVersion.WithKind("Order")` is the kind of its orders.

## Your task

[`types.go`](types.go) has an order of items, already marked for dies. Fill in [`exercise.go`](exercise.go):

1. `DieDefault` defaults an item's quantity to 1.
2. `DieValidate` returns an error at the quantity of an item of more than 10.
3. In an update, `DieValidate` also forbids an item's quantity going down.
4. `Kitchen` returns a fake server that defaults orders, as well as validating them.

## Check it

```sh
tutor test
```

## Going further

- [Validation and defaulting](../../../README.md#validation-and-defaulting), [Updates](../../../README.md#updates) and [Field errors](../../../README.md#field-errors) in the README.
- [`examples/widget`](../../../examples/widget) validates and defaults a widget's ports.
