## Hint

Feeds are functions of the `die` package, which take a mutable die: `die.FeedYAML(m, data)`, inside `dieappsv1.DeploymentBlank.DieStampE(…)`.

## Hint

`die.FeedYAMLFile` needs no stamp: `return die.FeedYAMLFile(dieappsv1.DeploymentBlank, name)`.

## Hint

`d.DieRelease()` and `die.ReleaseJSON(d)`.

## Hint

Feed and set in one stamp, with `errors.Join(die.FeedJSON(m, data), m.Spec().Replicas().Set(replicas))`, then return `die.ReleaseJSON` of the die it returns. Check the stamp's error first.
