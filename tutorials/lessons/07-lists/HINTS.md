## Hint

`m.Spec().Template().Spec().Containers().At("app").Args()` is the args list. `SetValue(args...)` sets it.

## Hint

`AppendValue("--verbose")` on the same list.

## Hint

```go
var resources []string
for _, rule := range role.Rules().All() {
	resources = append(resources, rule.Resources().Get()...)
}
return resources
```

## Hint

In a stamp of the role: `m.Rules().At(i).Verbs().AppendValue("watch")`.

## Hint

`m.Rules().Remove(i)`

## Hint

`Set` takes dies, where `SetValue` takes values: `m.Rules().Set(read, write)`.
