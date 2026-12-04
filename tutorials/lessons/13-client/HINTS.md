## Hint

`client.For[*diecorev1.ConfigMapDie](c)` makes a typed client: the type parameter says what it reads and writes.

## Hint

`cm, err := cms.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name})`, then check `err` before reading `cm.Data().At("color")`.

## Hint

`apierrors "k8s.io/apimachinery/pkg/api/errors"` has `apierrors.IsNotFound(err)`. Call your `Color`, and return the default when it's not found.

## Hint

Stamp the blank with a namespace, a name and the color, then `return cms.Create(ctx, cm)`.

## Hint

After the `Get` and a stamp of what it returned: `return cms.Patch(ctx, client.KeyOf(update), client.Intent(update))`.
