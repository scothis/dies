## Hint

Stamp a blank with the namespace, the name and the status field, then:

```go
ac, err := die.ReleaseApplyConfiguration(d, die.Subresource("status"))
// …
return deployments.SubResource("status").Apply(ctx, ac, client.FieldOwner(Manager))
```

## Hint

`m.Status().Conditions().At(dieappsv1.DeploymentAvailable)` is the condition's die: set its `Status()` to `diecorev1.ConditionTrue`, and its `Reason()`.

## Hint

`list, err := deployments.List(ctx, client.InNamespace(namespace))`, then range over `list.Items`, each a `*dieappsv1.DeploymentDie`.

## Hint

List options are a list: `deployments.List(ctx, client.InNamespace(namespace), client.MatchingLabels{"tier": tier})`.
