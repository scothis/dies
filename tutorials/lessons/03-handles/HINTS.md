## Hint

Each of the first three tasks is a stamp of `d`, as in lesson 2, with one write: `Set(true)`, `Set(0)` or `Clear()` on the right handle.

## Hint

`m.Spec().Paused()` and `m.Spec().Replicas()` are the handles of `.spec.paused` and `.spec.replicas`.

## Hint

For `ReplicasOr`, keep the handle in a variable: `if r := d.Spec().Replicas(); r.Has() { return r.Get() }`, and otherwise return the default.

## Hint

`die.Has` takes a die: `die.Has(d.Spec().Template().Spec().SecurityContext())`. Import `reconciler.io/dies/v2/die`.
