# 3. Field handles and presence

**What you'll learn**

- what a field's handle does: reading, setting and clearing
- presence: a field set to its zero value is not the same as a field that isn't there
- whether a die, a whole struct, is present

## Concepts

### A handle is a field

A value field's accessor returns its handle. An immutable die's handles read, and a mutable die's handles write too:

| Read            | Write (mutable dies only)               |
| --------------- | --------------------------------------- |
| `Get()`: the value, or its zero value | `Set(v)`: set the value       |
| `Has()`: whether it's present         | `Clear()`: remove the field   |

A field that Go holds by pointer, such as a Deployment's `*int32` replicas, has an **optional** handle. It reads and writes values, not pointers, so you never write `ptr.To(3)`:

```go
err := m.Spec().Replicas().Set(3)
p := d.Spec().Replicas().Ptr() // a *int32, or nil when there are none
```

### Presence

Kubernetes tells a field that's set to its zero value from one that isn't there, and so do dies:

| Replicas         | `Get()` | `Has()` | What the server does |
| ---------------- | ------- | ------- | -------------------- |
| `replicas: 3`    | 3       | true    | runs 3 pods          |
| `replicas: 0`    | 0       | true    | runs none            |
| no replicas      | 0       | false   | runs the default, 1  |

`Set(0)` makes the field present, at 0. `Clear()` removes it. To read a field whose absence means something, check `Has()` before trusting `Get()`.

Presence matters most when you send changes to a server. A die records what you set and what you cleared, and lesson 10 shows how it sends exactly that: a cleared field is sent as a removal, and a field you never touched isn't sent at all.

### Is a die present?

A struct field is a die, not a handle, and its presence is asked through a function of the `die` package:

```go
import "reconciler.io/dies/v2/die"

die.Has(d.Spec().Template().Spec().SecurityContext())
```

A security context that's present but empty, `securityContext: {}`, is present, though every field in it is unset. Writing any field within a die makes the die present, and reading never does.

## Your task

Fill in the functions in [`exercise.go`](exercise.go).

1. `Paused` returns a copy of a Deployment with `.spec.paused` set to true.
2. `ScaledToZero` returns a copy with 0 replicas: present, and 0.
3. `DefaultReplicas` returns a copy without replicas at all, so the server would set its default.
4. `ReplicasOr` returns the replicas, or a default when they aren't set. A Deployment with `replicas: 0` returns 0.
5. `HasPodSecurityContext` reports whether the pod template's spec has a security context, even an empty one.

## Check it

```sh
tutor test
```

## Going further

- [Fields](../../../README.md#fields) in the README.
- `Empty()` makes a field present and empty, such as a list with no items, `[]`, as opposed to no list.
