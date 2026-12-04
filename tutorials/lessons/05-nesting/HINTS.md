## Hint

Inside a stamp of `d`, chain the accessors down to the field: `m.Spec().Template().Spec().ServiceAccountName().Set(name)`.

## Hint

`spec.DieRoot()` returns a `die.Die`. A type assertion gets the Deployment: `d, _ := spec.DieRoot().(*dieappsv1.DeploymentDie)`.

## Hint

A child die stamps too: `m.Spec().Template().Spec().SecurityContext().DieStampE(func(sc *diecorev1.PodSecurityContextDieMut) error { … })`. On a mutable die, the function writes to the die itself. It returns the die and an error: return just the error, `_, err := …`.

## Hint

On an immutable die, `DieStampE` copies the child into a new root: `d.Spec().Template().Spec().DieStampE(func(m *diecorev1.PodSpecDieMut) error { … })`.

## Hint

Stamp the probe you're given, and set only `m.HTTPGet().Path()`: the die clears `exec` for you.
