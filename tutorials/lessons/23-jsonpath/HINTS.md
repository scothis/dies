## Hint

`found, err := jsonpath.FindValues[string](d, ".spec.template.spec.containers[*].image")`, then `Get()` each.

## Hint

`jsonpath.FindValues[string](spec, "$.metadata.namespace")` finds one value, if the root has it.

## Hint

`return jsonpath.FindDies[*diecorev1.ContainerDie](spec, ".containers[?(@.name!='app')]")`

## Hint

In a stamp: `jsonpath.FindValuesMut[string](m, ".spec.template.spec['containers','initContainers'][*].image")`, then `Set(image)` each, joining their errors.
