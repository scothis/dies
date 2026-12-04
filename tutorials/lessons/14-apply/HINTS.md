## Hint

Desired stamps `dieappsv1.DeploymentBlank`: `m.Spec().Selector().MatchLabels().Set("app", name)` and `m.Spec().Template().Metadata().Labels().Set("app", name)`, with the identity and the container's image, joined with `errors.Join`.

## Hint

```go
ac, err := die.ReleaseApplyConfiguration(d)
if err != nil {
	return nil, err
}
return deployments.Apply(ctx, ac, client.FieldOwner(Manager))
```

## Hint

`Scale` stamps a blank of only the namespace, the name and the replicas, and applies it as `client.FieldOwner(manager)`.

## Hint

Apply options are a list: `deployments.Apply(ctx, ac, client.FieldOwner(manager), client.ForceOwnership)`. A helper that takes `opts ...client.PatchOption` serves both `Scale` and `ForceScale`.
