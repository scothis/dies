## Hint

A binding takes a location of the spoke, then of the hub, from their blanks: `jigs.Bind(gizmov1.GizmoBlank.Spec().Size(), gizmov2.GizmoBlank.Spec().Diameter())`.

## Hint

`To` is `strings.Join(tags, ",")`. `From` is `strings.Split(tags, ",")`, except for `""`, which is `nil`: `strings.Split("", ",")` is `[""]`, one empty tag, which wouldn't round trip.

## Hint

`jigs.BindVia(gizmov1.GizmoBlank.Spec().Tags(), gizmov2.GizmoBlank.Spec().Tags(), Tags)`: the spoke's location, the hub's, and the transform from the hub's value to the spoke's.

## Hint

Bind `Status().ObservedGeneration()` and `Status().Conditions()` with `jigs.Bind`, as they're the same in both.

## Hint

`return Conversion.Convert(gizmo, to)`
