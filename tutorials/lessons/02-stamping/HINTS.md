## Hint

`dieappsv1.DeploymentBlank.DieStampE(func(m *dieappsv1.DeploymentDieMut) error { … })` gives your function a mutable copy of the blank. Return what `Set` returns.

## Hint

`Scaled` is the same as `Named`, but stamps `d` rather than the blank, so the copy starts as `d` is.

## Hint

`m` is already mutable: `ScaleInPlace` needs no stamp. `return m.Spec().Replicas().Set(replicas)`.

## Hint

A mutable die has a method that returns an immutable copy of it: `m.DieImmutable()`.
