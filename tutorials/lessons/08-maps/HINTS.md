## Hint

`m.Metadata().Labels()` is the labels' map: `Set(key, value)` sets an entry, and `Remove(key)` removes one.

## Hint

Reads are on the immutable die: `labels := d.Metadata().Labels()`, then `labels.At("tier")` and `labels.Has("tier")`.

## Hint

`d.Metadata().Labels().Keys()`

## Hint

Range over the annotations, collecting each `Set`'s error, and return `errors.Join(errs...)`.

## Hint

The pod template has metadata of its own: `m.Spec().Template().Metadata().Labels().Empty()`.
