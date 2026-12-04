# 7. Atomic lists

**What you'll learn**

- lists without keys, which the server replaces whole
- setting, appending to and removing from them
- writing to an element by its index

## Concepts

### Lists the server replaces whole

Not every list has keys. A container's `args` are a list of strings, in order, and a role's `rules` are a list of rules that nothing tells apart. The server treats such a list as one value, an **atomic** list: a change to any element sends the whole list.

A die's atomic list is a `fields.List`. Its elements are found by index:

| Read                     | Write (mutable dies only)                        |
| ------------------------ | ------------------------------------------------ |
| `At(i)`: the element at i | write through `At(i)`                           |
| `Len()`, `All()`, `Get()`, `Has()` | `SetValue(values...)`, `Set(dies...)`: the whole list |
|                          | `AppendValue(values...)`, `Append(dies...)`      |
|                          | `Remove(i)`, `Clear()`, `Empty()`                |

### Values and dies

An element whose type has a die, such as a `PolicyRule`, is read as a die: `role.Rules().At(0)` is a `*PolicyRuleDie`. An element without one, such as a string, is read through a handle: `args.At(0).Get()`.

The writes come in pairs:

- `SetValue` and `AppendValue` take Go values: `args.SetValue("--port=8080", "--tls")`.
- `Set` and `Append` take dies, or handles, of the element's type, and copy them. They may come from any die, mutable or immutable.

```go
err := errors.Join(
	m.Rules().Set(readRule, writeRule),
	m.Rules().At(0).Verbs().AppendValue("list"),
)
```

### Indexes

`At(i)` and `Remove(i)` take an index, as a slice does. Reading an index past the end reads zero values. Writing one panics, as indexing a slice past its end does: that's a mistake in the code, not in the data. `Remove(i)` moves the elements after `i` down one.

### Ranging

`All()` is an iterator of each index and its element, as ranging over a slice gives:

```go
for i, rule := range role.Rules().All() {
	fmt.Println(i, rule.Verbs().Get())
}
```

## Your task

Fill in the functions in [`exercise.go`](exercise.go).

1. `WithArgs` returns a copy of a Deployment whose app container runs with args, in place of any it had.
2. `Verbose` returns a copy whose app container's args end with `--verbose`.
3. `Resources` returns the resources of each of a Role's rules, in order.
4. `GrantWatch` returns a copy of a Role whose rule at an index may also `watch`.
5. `WithoutRule` returns a copy of a Role without its rule at an index.
6. `WithRules` returns a copy of a Role with two rules, from dies, in place of any it had.

## Check it

```sh
tutor test
```

## Going further

- [Fields](../../../README.md#fields) in the README, on lists.
