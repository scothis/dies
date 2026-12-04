# 16. Dies for your own types

**What you'll learn**

- generating dies for your own Go types with `diegen`
- the markers that make a die an object's, a list a list map, and status a subresource
- the tests diegen generates

## Concepts

### diegen

Every die so far was generated, from Kubernetes' Go types, by `diegen`. It generates dies for your types too, such as a custom resource's: you mark the types, and it writes their dies beside them.

A module adds diegen as a tool, so it's always the version of the dies it generates code for, and runs it with `go generate`:

```sh
go get -tool reconciler.io/dies/v2/diegen
```

```go
//go:generate go tool diegen -header ../hack/boilerplate.go.txt ./...
```

In this lesson, `tutor test` runs it for you: `go tool diegen ./lessons/16-owntypes`.

### Markers

Markers are comments that start with `+`, just above a type or a field, as controller-gen reads them:

```go
// +die:object:apiVersion=example.dev/v1,kind=Widget
// +kubebuilder:subresource:status

// Widget runs a pod template with named ports.
type Widget struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   WidgetSpec   `json:"spec,omitempty"`
	Status WidgetStatus `json:"status,omitempty"`
}

// +die
type WidgetSpec struct {
	// +listType=map
	// +listMapKey=name
	Ports []WidgetPort `json:"ports,omitempty"`
}
```

| Marker                                       | Makes                                                     |
| -------------------------------------------- | --------------------------------------------------------- |
| `+die`                                       | a die for the type                                        |
| `+die:object:apiVersion=…,kind=…`            | an object's die: its blank has its kind, and it's registered in the scheme, with a list die |
| `+listType=map` and `+listMapKey=…`          | a list map, keyed by those fields (lesson 6)              |
| `+kubebuilder:subresource:status`            | status a subresource, for `die.Subresource` and `die.MainResource` (lesson 11) |

A struct field whose type has no die is a plain value, so mark every type you want to reach into. A field whose type is from another package, such as a `corev1.PodTemplateSpec`, uses that type's die.

The markers are the same as Kubernetes' and kubebuilder's, so the types of a custom resource need few new ones: a list a CRD merges by key is already marked so.

### What diegen writes

For each package, diegen writes:

- `zz_generated.dies.go`: the dies, their blanks and accessors, and the scheme registration;
- `zz_generated.dies_test.go`: tests that each die still matches its type. A field added to a type fails them, until the dies are generated again.

Don't edit them: generate them again when the types change.

## Your task

[`exercise.go`](exercise.go) has the types of a recipe, without markers.

1. Mark `Recipe` for an object's die, of `kitchen.example.dev/v1` and kind `Recipe`, and each of the other types for a die. Until then, the tests can't compile: they use `RecipeBlank`, which doesn't exist yet.
2. Make the ingredients a list map, keyed by name.
3. Give `Recipe` a status subresource.
4. Write `Pancakes`, which returns a recipe for pancakes, for 4: 200g of flour and 2 eggs, in that order.

`tutor test` generates your dies, then tests them. Their files are only yours: git ignores them.

## Check it

```sh
tutor test
```

## Going further

- [Dies for your own types](../../../README.md#dies-for-your-own-types) and [Markers](../../../README.md#markers) in the README.
- [`examples/widget`](../../../examples/widget) is a custom resource's types, with their dies.
