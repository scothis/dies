# 4. Errors

**What you'll learn**

- why reads never fail, and writes always return an error
- checking many writes at once
- the errors a die returns, and how to tell them apart

## Concepts

### Reads can't fail; writes can

A die checks content where it comes in: a write, a feed or a decode that would leave the die holding something it can't, such as two containers with the same name, is refused. So the die always holds something valid, and `Get`, `Has` and the other reads always have an answer.

Every write returns an error, even `Set`, which rarely fails. Linters such as errcheck make sure you look at it.

### Many writes, one error

`DieStampE` returns the first error your function returns. Within it, `errors.Join` checks a block of writes at once:

```go
d, err := dieappsv1.DeploymentBlank.DieStampE(func(m *dieappsv1.DeploymentDieMut) error {
	return errors.Join(
		m.Metadata().Name().Set("web"),
		m.Spec().Replicas().Set(3),
	)
})
```

Every write runs, as each is an argument, and `errors.Join` returns nil when all of them succeed, or else all of their errors.

`DieStamp`, without the E, takes a function that returns nothing. It suits code that can't fail, or a test, where `dietesting.NoError(t, …)` fails the test with the first error:

```go
d := dieappsv1.DeploymentBlank.DieStamp(func(m *dieappsv1.DeploymentDieMut) {
	dietesting.NoError(t, m.Spec().Replicas().Set(3))
})
```

### Feeding a value

`DieFeed` replaces a mutable die's value with a Go value. It's a write, so it returns an error:

```go
d, err := dieappsv1.DeploymentBlank.DieStampE(func(m *dieappsv1.DeploymentDieMut) error {
	return m.DieFeed(deployment) // a *appsv1.Deployment
})
```

A Deployment whose pod has two containers of the same name can't be fed: containers are a list keyed by name (lesson 6), and a key can't be there twice.

### Which error?

A die's errors are `*die.Error`s, and some wrap a cause, such as a JSON syntax error. Use the `errors` package to ask about them:

- `errors.As(err, &target)`, with `var target *die.Error`, asks whether an error is any die's error.
- `errors.Is(err, die.ErrImmutable)` asks whether it's a write to an immutable die, such as decoding JSON into one.

Both look through wrapping, such as `fmt.Errorf("saving: %w", err)`.

### Mistakes panic

Some mistakes don't depend on the data, such as a die definition that doesn't match its type. Those panic, as Go's own APIs do, so a test catches them the first time it runs. Lessons later on point them out as they come.

## Your task

Fill in the functions in [`exercise.go`](exercise.go).

1. `Release` returns a new Deployment with a name, a namespace and replicas, returning the error of any of the writes.
2. `Load` returns a die of a Deployment, or the error when the die can't hold it.
3. `IsDieError` reports whether an error is, or wraps, a die's error.
4. `IsImmutable` reports whether an error is from a write to an immutable die.

## Check it

```sh
tutor test
```

## Going further

- [Errors](../../../README.md#errors) in the README, including which mistakes panic.
