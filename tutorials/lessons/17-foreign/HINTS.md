## Hint

The package's marker goes above its package clause, in `doc.go`: `// +die:types:package=reconciler.io/dies/tutorials/course/kitchen`, then a blank line, then the package's doc comment.

## Hint

`Preheat` stamps the oven: `o.DieStampE(func(m *OvenDieMut) error { return m.Spec().Temperature().Set(temperature) })`.

## Hint

Metadata is a declaration of the blank identifier, which adds markers to a type without declaring anything:

```go
import "reconciler.io/dies/tutorials/course/kitchen"

// +die:field:name=racks,listType=map,listMapKey=level
type _ = kitchen.OvenSpec
```

## Hint

`m.Spec().Racks().At(level).Dish().Set(dish)`
