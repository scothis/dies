## Hint

`die.Intent(d)`, from `reconciler.io/dies/v2/die`.

## Hint

In one stamp of the blank: `errors.Join(m.DieFeed(server), m.Spec().Replicas().Set(replicas))`. The order matters: a feed discards the intent before it.

## Hint

`die.Tare(d)` returns a new immutable die.

## Hint

In a stamp of the update: `return die.Rebase(m, latest)`.
