# 21. Unstructured dies

**What you'll learn**

- dies of kinds without Go types, such as another project's custom resources
- reading and writing them through nodes
- reaching into part of one with a typed die

## Concepts

### Kinds without types

You can't always import a kind's Go types: they may be another project's, or there may be none. Kubernetes code uses `unstructured.Unstructured` for those, a map of maps. `reconciler.io/dies/v2/die/unstructured` has dies of them: `dieunstructured.Object`, immutable, and `dieunstructured.ObjectMut`, mutable. They record intent and release patches like any other die, and they're `metav1.Object`s and `runtime.Unstructured`s, so clients take them.

```go
d, err := dieunstructured.BlankFor("example.dev/v1", "Widget").DieStampE(func(m *dieunstructured.ObjectMut) error {
	m.SetNamespace("default")
	m.SetName("web")
	return m.Node().Field("spec").Field("replicas").Set(int64(3))
})
```

### Nodes

An unstructured die has no accessors of its own fields, as it doesn't know them. You walk it through **nodes**: `Node()` is its root, and each step returns another node:

| Step                    | Into                                                     |
| ----------------------- | -------------------------------------------------------- |
| `Field(name)`           | an object's field                                        |
| `Item(key, value, …)`   | a list's element by its keys, such as `Item("name", "http")` |
| `Index(i)`              | a list's element by its position                         |

A node reads with `Get()`, an `any` of JSON's types (`int64` for integers, `string`, `bool`, `map[string]any`, `[]any`), and `Has()`, `Keys()`, `Len()` and `Type()`. A mutable die's node writes too: `Set(v)`, `Clear()`, `EmptyObject()` and `EmptyList()`. Writing to an item that isn't there adds it, as `At` does in a list map.

### A typed die of a part

Often the kind is unknown, but part of it isn't: a pod template is a pod template, whatever it's in. `dieunstructured.JigAs` reads a node through a typed die, with all its accessors, and `JigAsMut` writes through one, to the unstructured die, as intent:

```go
spec := dieunstructured.JigAsMut[*diecorev1.PodSpecDieMut](m.Node().Field("spec").Field("template").Field("spec"))
err := spec.Containers().At("app").Image().Set("app:2")
```

Such a die is a **jig**: it holds nothing of its own, and its reads and writes go to the die it's of. Lesson 25 makes jigs of your own.

## Your task

Fill in the functions in [`exercise.go`](exercise.go), of `example.dev/v1` Widgets, which have no Go types.

1. `Widget` returns a new widget with a namespace, a name and replicas.
2. `Replicas` returns a widget's replicas, and whether it has any.
3. `WithPort` returns a copy of a widget with a named port, in `.spec.ports`, a list keyed by name.
4. `AppImage` returns the image of the app container of a widget's pod template, at `.spec.template`, read through a typed die.
5. `WithAppImage` returns a copy of a widget whose app container runs an image, written through a typed die.

## Check it

```sh
tutor test
```

## Going further

- [Unstructured dies](../../../README.md#unstructured-dies) in the README.
- Lesson 22 gives an unstructured die the shape the server merges it by.
