## Hint

Stamp `diecorev1.ConfigMapBlank`, setting `m.Metadata().Namespace()` and `Name()` from the gizmo's, and `m.Data().Set("diameter", strconv.Itoa(int(gizmo.Spec().Diameter().Get())))` and `m.Data().Set("tags", strings.Join(gizmo.Spec().Tags().Get(), ","))`. Then `ref, err := client.ControllerReferenceOf(c, gizmo, cm)`, and stamp again: `m.Metadata().OwnerReferences().Set(ref)`.

## Hint

```go
ac, err := die.ReleaseApplyConfiguration(desired)
if err != nil {
	return nil, err
}
return client.For[*diecorev1.ConfigMapDie](c).Apply(ctx, ac, client.FieldOwner(Manager), client.ForceOwnership)
```

## Hint

In `gizmo.DieStampE`, first register the observer: `m.Status().Conditions().DieObserveEach(…)`, as lesson 24's `TrackTransitions`, setting `condition.LastTransitionTime()` to `now()`. Then set `m.Status().ObservedGeneration()` to `m.Metadata().Generation().Get()`, and `Status()`, `Reason()` and `Message()` of `m.Status().Conditions().At("Ready")`.

## Hint

`gizmos := client.For[*gizmov2.GizmoDie](c)`; `gizmos.Get(ctx, key)`, returning nil when `apierrors.IsNotFound(err)`. Get the ConfigMap of `client.KeyOf(gizmo)`: if it exists and `client.ControllerOf(existing) != nil && !client.IsControlledBy(existing, gizmo)`, the error is `&client.AlreadyOwnedError{Object: client.KeyOf(existing), Owner: *client.ControllerOf(existing)}`. Otherwise `Desired`, then `Apply`. Either way, `Status(gizmo, err, now)`, then `gizmos.SubResource("status").Apply` of `die.ReleaseApplyConfiguration(gizmo, die.Subresource("status"))`, and return the ConfigMap's error.
