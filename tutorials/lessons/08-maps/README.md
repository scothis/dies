# 8. Maps

**What you'll learn**

- reading and writing maps with string keys, such as labels and annotations
- an entry that's there and empty, as opposed to one that isn't there
- a map that's present and empty, as opposed to no map

## Concepts

### Map handles

A map with string keys, such as an object's labels, is a `die.Map`, and a mutable die's is a `die.MapMut`:

| Read                                | Write (mutable dies only)         |
| ----------------------------------- | --------------------------------- |
| `At(key)`: an entry's value         | `Set(key, value)`: one entry      |
| `Has(key)`: whether it's there      | `Remove(key)`: one entry          |
| `Keys()`: the keys, sorted          | `Clear()`: no map at all          |
| `Len()`, `All()`, `Get()`           | `Empty()`: a map with no entries  |

```go
err := errors.Join(
	m.Metadata().Labels().Set("tier", "web"),
	m.Metadata().Annotations().Remove("deprecated"),
)
```

Writes go entry by entry, so setting one label leaves the others as they are, and a patch from it (lesson 11) sends only that label. `Get()` returns a copy of the whole map, as a Go `map[string]string`.

### There, and empty

As with fields (lesson 3), a map tells an entry that's there with an empty value, `tier: ""`, from one that isn't there at all. `At(key)` reads `""` for both, so ask `Has(key)` when the difference matters.

The same goes for the map itself:

- `Clear()` removes it, as if it had never been set.
- `Empty()` makes it present, with nothing in it: `labels: {}`.

The difference matters when you send changes: an empty map you set is a map you own, empty.

### Ranging

`All()` is an iterator of each key and value, sorted by key:

```go
for k, v := range d.Metadata().Labels().All() {
	fmt.Println(k, v)
}
```

## Your task

Fill in the functions in [`exercise.go`](exercise.go).

1. `Labeled` returns a copy of a Deployment with a label.
2. `Unlabeled` returns a copy without a label.
3. `Tier` returns the `tier` label, and whether there is one, even an empty one.
4. `LabelKeys` returns the labels' keys, sorted.
5. `Annotated` returns a copy with annotations added, keeping the ones it has.
6. `NoPodLabels` returns a copy whose pod template has labels present, and empty.

## Check it

```sh
tutor test
```

## Going further

- [Fields](../../../README.md#fields) in the README.
- Lesson 12 copies a whole map from one die to another, as only the changes.
