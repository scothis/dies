# 10. Intent

**What you'll learn**

- intent: a die's record of what you changed
- what discards intent, and what keeps it
- taring and rebasing

## Concepts

### A value, and what you changed

A die holds a value, and a record of each change you made to it since it was fed: its **intent**. `Set`, `Clear`, `Remove` and every other write add to it. Reads see the value with the intent applied, so you rarely notice it, until you send the change to a server.

A controller reads an object, changes one field, and sends it back. A plain Go value can only send the whole object, which overwrites whatever another writer changed meanwhile. A die can send just its intent (lesson 11): the one field.

`die.Intent(d)` describes the intent, one change per line, which helps when debugging:

```
set .spec.replicas = 3
clear .metadata.labels["canary"]
```

### Feeding starts over

Feeding a die (lesson 9) replaces its value and discards its intent: what's fed is the new starting point, as the server sent it. So feed first, then write:

```go
update, err := dieappsv1.DeploymentBlank.DieStampE(func(m *dieappsv1.DeploymentDieMut) error {
	return errors.Join(
		m.DieFeed(fromServer),      // the value
		m.Spec().Replicas().Set(3), // the intent
	)
})
```

Decoding JSON into a mutable die, as a client does with a response, is a feed too.

### Taring

`die.Tare(d)` folds a die's intent into its value, so the value stays, and there's no intent: the current value is what later writes are measured from, as taring a scale makes what's on it the new zero. Tare after a write succeeds, so the next patch doesn't send it again.

### Rebasing

A write can fail because the object changed on the server meanwhile: a conflict. Then you read it again and retry the same change. `die.Rebase(m, latest)` replaces a mutable root die's value with `latest`, and keeps its intent on top:

```go
retry, err := update.DieStampE(func(m *dieappsv1.DeploymentDieMut) error {
	return die.Rebase(m, latest)
})
```

### Functions, not methods

`die.Intent`, `die.Tare` and `die.Rebase` are functions of the `die` package, like the feeds, as is `die.Has` from lesson 3. Methods would be compiled once for each type of die; a function is compiled once.

## Your task

Fill in the functions in [`exercise.go`](exercise.go).

1. `Describe` returns a description of a Deployment's intent.
2. `Update` returns a die of a Deployment as the server sent it, with its replicas changed as its only intent.
3. `Settled` returns a copy of a die with its intent folded into its value.
4. `Retry` returns a copy of an update moved onto the server's latest Deployment, keeping the update's intent.

## Check it

```sh
tutor test
```

## Going further

- [Patch with intent](../../../README.md#patch-with-intent) in the README.
