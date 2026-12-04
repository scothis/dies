## Hint

A handle's `Replace` takes another handle of the same type, from any die: `m.Metadata().Labels().Replace(desired.Metadata().Labels())`, in a stamp of `current`.

## Hint

A die's replace is a function: `die.Replace(m.Spec(), desired.Spec())`.

## Hint

Join both replaces in one stamp of `current`, check its error, and return `die.ReleaseMergePatch` of the die it returns.

## Hint

```go
return d.DieStampE(func(m *dieappsv1.DeploymentDieMut) error {
	return die.StampValue(m, func(d *appsv1.Deployment) {
		AddFinalizer(d, finalizer)
	})
})
```
