## Hint

`DieStampE` takes a function that returns an error. Return `errors.Join(write1, write2, write3)`: each write runs, and `errors.Join` returns nil when all of them succeed.

## Hint

Feeding is a write: `return m.DieFeed(deployment)` inside `dieappsv1.DeploymentBlank.DieStampE(…)`.

## Hint

```go
var de *die.Error
return errors.As(err, &de)
```

Import `errors` and `reconciler.io/dies/v2/die`.

## Hint

`return errors.Is(err, die.ErrImmutable)`
