# 24. Observers

**What you'll learn**

- observers: functions a die calls after each change, which may write in response
- observing a die, a location, and each element of a list map
- atomic stamps, which make several writes one change, or none

## Concepts

### Rules that keep themselves

Some fields follow from others: a Ready condition from the conditions it depends on, a condition's `lastTransitionTime` from its status. Code that writes the others has to remember to update them, every time. An **observer** does it for you: a function a die calls after each change to what it observes, which may write in response.

```go
err := m.Spec().DieObserve(func(spec *dieappsv1.DeploymentSpecDieMut, c die.Change[*dieappsv1.DeploymentSpecDie]) error {
	replicas := c.After.Replicas()
	return spec.Paused().Set(replicas.Has() && replicas.Get() == 0)
})
```

The observer gets the die, mutable, to write, and a `die.Change` of immutable dies of it, `Before` and `After`, to read.

### Three ways to observe

| Register                                   | Observes                                         |
| ------------------------------------------ | ------------------------------------------------ |
| `d.DieObserve(fn)`                         | a die                                            |
| `die.ObserveAt(m, location, fn)`           | a location within a die: a field, a list map, a map |
| `listMap.DieObserveEach(fn)`               | each element of a list map: called once for each element added, removed or changed |

`die.ObserveAt` takes a function that returns the location from the die, and its observer gets the location's mutable handle, such as a list map of conditions:

```go
err := die.ObserveAt(m, func(m *gizmov2.GizmoDieMut) *diemetav1.ConditionListMapMut {
	return m.Status().Conditions()
}, func(conditions *diemetav1.ConditionListMapMut, c die.Change[*diemetav1.ConditionListMap]) error {
	// …
})
```

`DieObserveEach`'s change is of one element: for an added element, `die.Has(c.Before)` is false, and for a removed one, `die.Has(c.After)` is.

### How they run

- **A change is compared, not just written.** An observer is called only if what it observes is different from what it last saw.
- **Observers cascade.** An observer's writes notify the other observers: Ready's observer adds a Ready condition, and a lastTransitionTime observer stamps its time.
- **Observers settle.** An observer isn't called for its own writes while it runs, but it is called again afterward if its location changed, until it stops changing. So an observer writes only when what it would write differs, or it never settles.
- **Copies keep them.** A die's observers are copied to its stamps and copies.

### Atomic stamps

Observers see each write as it's made, so writing a condition's status, then its reason, calls them twice, the first time half done. `DieStampAtomic` holds the notifications until its function returns, so its writes are one change. If the function fails, it rolls back everything: its writes, and what the observers wrote in response.

```go
_, err := m.DieStampAtomic(func(m *gizmov2.GizmoDieMut) error {
	return deploy(m) // all or nothing
})
```

## Your task

Fill in the functions in [`exercise.go`](exercise.go). Each registers observers on a mutable die, which the tests then write to.

1. `PauseAtZero` keeps a Deployment paused while its replicas are present and 0.
2. `ReadyWhen` keeps a gizmo's `Ready` condition the aggregate of its `Configured` and `Deployed` conditions: True when both are True, False when either is False, and Unknown otherwise.
3. `TrackTransitions` sets a condition's `lastTransitionTime` to now when it's added, or its status changes.
4. `Try` runs a function's writes, and its observers', as one change, kept only if it succeeds.

## Check it

```sh
tutor test
```

## Going further

- [Observers](../../../README.md#observers) in the README.
- [`examples/conditions`](../../../examples/conditions) has condition sets that cascade, and messages and reasons too.
