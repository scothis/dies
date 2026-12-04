## Hint

The releases are functions of the `die` package: `die.ReleaseMergePatch(d)` and `die.ReleaseApplyPatch(d)`.

## Hint

A release takes scopes after the die: `die.ReleaseApplyPatch(d, die.Subresource("status"))`, or `die.MainResource()`.

## Hint

A location is a die or a handle: `die.Only(d.Spec().Replicas())`.
