# 13. A typed client

**What you'll learn**

- the dies client: reading and writing objects on a server as dies
- testing against a fake server, in memory
- getting, creating and patching, and telling a missing object from an error

## Concepts

### The dies client

`reconciler.io/dies/client/v2` is a Kubernetes client in the spirit of controller-runtime's, for dies. A `client.Client` sends requests of any kind, and `client.For` makes a **typed client** of one type, whose kind it finds in the scheme:

```go
cms := client.For[*diecorev1.ConfigMapDie](c)
```

A typed client's methods take and return that type:

| Method                       | Does                                                    |
| ---------------------------- | ------------------------------------------------------- |
| `Get(ctx, key)`              | the object of a key: its namespace and name             |
| `List(ctx, opts...)`         | the objects, as a list die (lesson 15)                  |
| `Create(ctx, obj)`           | creates an object, the whole of it                      |
| `Update(ctx, obj)`           | replaces an object, at its resource version             |
| `Patch(ctx, key, patch)`     | patches an object                                       |
| `Apply(ctx, ac, opts...)`    | server-side apply (lesson 14)                           |
| `Delete(ctx, key)`           | deletes an object                                       |

Unlike controller-runtime's client, it never writes to what you give it. It returns what the server returned, as a new die. An immutable die goes in, and an immutable die comes out, with no intent, exactly as the server has it.

```go
cm, err := cms.Get(ctx, client.ObjectKey{Namespace: "default", Name: "palette"})
color := cm.Data().At("color")
```

### Patching with intent

A patch of a die's intent (lesson 11) sends only what you changed, so a change someone else made meanwhile survives. `client.Intent(d)` is such a patch, and `client.KeyOf(d)` is a die's key:

```go
update, err := cm.DieStampE(func(m *diecorev1.ConfigMapDieMut) error {
	return m.Data().Set("color", "green")
})
patched, err := cms.Patch(ctx, client.KeyOf(update), client.Intent(update))
```

### Errors from the server

A server's errors are apimachinery's, which `k8s.io/apimachinery/pkg/api/errors` asks about: `apierrors.IsNotFound(err)`, `IsConflict`, `IsInvalid` and so on. On an error, the client returns the zero value, a nil die, so check the error first.

### A fake server

`reconciler.io/dies/client/v2/fake` is a client of objects held in memory, which serves requests as the API server does: resource versions, managed fields, conflicts, validation and status subresources. The lessons' tests use it, so you needn't run a cluster:

```go
c := fake.New(schemes.Default(), fake.WithObjects(palette))
```

`schemes.Default()` has the kinds of every die package your program imports.

## Your task

Fill in the functions in [`exercise.go`](exercise.go). The tests give each a client of a fake server that holds a ConfigMap, `default/palette`, whose color is blue.

1. `ConfigMaps` returns a typed client of ConfigMaps.
2. `Color` returns the color in a ConfigMap's data, or the client's error.
3. `ColorOr` returns the color, or a default if there's no such ConfigMap.
4. `CreatePalette` creates a ConfigMap with a color, and returns it as the server has it.
5. `Recolor` changes a ConfigMap's color with a patch of only that change.

## Check it

```sh
tutor test
```

## Going further

- [Dies with Kubernetes clients](../../../README.md#dies-with-kubernetes-clients) in the README, and the client's package documentation.
- [`examples/clients/controller`](../../../examples/clients/controller) is a controller written with the dies client.
- [`examples/clients/crclient`](../../../examples/clients/crclient) uses dies with controller-runtime's client.
