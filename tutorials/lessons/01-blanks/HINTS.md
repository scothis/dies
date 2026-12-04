## Hint

A blank is a die like any other: `dieappsv1.DeploymentBlank.Kind()` is the handle of its kind, and `Get()` reads it.

## Hint

Follow the accessors from the Deployment down to the container, as its YAML nests: `d.Spec().Template().Spec().Containers()`. `At("app")` is the container named `app`, wherever it is in the list.

## Hint

`d.Spec().Replicas()` is a handle. Keep it in a variable, and return both `Get()` and `Has()`.

## Hint

A handle is a location too: `DiePath()` returns it. Navigate from the blank, `dieappsv1.DeploymentBlank.Spec().Replicas()`, and call `String()` on the path.
