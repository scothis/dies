# 1. Blanks and reading fields

**What you'll learn**

- what a die is, and where the dies for Kubernetes' types come from
- blanks: the starting point of every die
- reading fields through their handles, and telling an unset field from one set to zero
- every die and field knows where it is

## Concepts

### A die wraps a Kubernetes object

A die holds a Kubernetes value, such as an `appsv1.Deployment`, and gives you an accessor for each of its fields. The dies for Kubernetes' own types are in `reconciler.io/dies/apis/v2`, one package for each API group and version. The packages mirror `k8s.io/api`, so the dies for `k8s.io/api/apps/v1` are in `reconciler.io/dies/apis/v2/apps/v1`:

```go
import dieappsv1 "reconciler.io/dies/apis/v2/apps/v1"
```

Each type has two dies: an immutable one, such as `*dieappsv1.DeploymentDie`, and a mutable one, `*dieappsv1.DeploymentDieMut`. This lesson only reads, so it only needs the immutable kind. The next lesson writes.

### Blanks

Every die starts from a **blank**: an empty, immutable die of its type. An object's blank already has its type metadata, its `apiVersion` and `kind`, as a Kubernetes object needs them:

```go
d := dieappsv1.DeploymentBlank // a *DeploymentDie: an empty Deployment
```

A blank can't be changed, so it's safe to share. Every die you make starts from one.

### Reading fields

Each field has an accessor of the same name. A field that holds a struct, such as a Deployment's `spec`, returns that struct's die, so you can follow the accessors down, as you'd follow a YAML path:

```go
d.Spec().Template().Spec() // the pod spec within the Deployment
```

A field that holds a value, such as a string or a number, returns a **handle** to it. A handle reads with `Get()`, and `Has()` says whether the field is set at all:

```go
d.Metadata().Name().Get() // "" when there's no name
d.Spec().Replicas().Has() // false when replicas aren't set
```

`Has()` matters because a field set to its zero value and a field that isn't there read alike. A Deployment with `replicas: 0` is scaled to nothing, while one without replicas gets the default of 1. `Get()` reads 0 for both, and `Has()` tells them apart.

A list of named items, such as a pod's containers, is looked up by name with `At`:

```go
d.Spec().Template().Spec().Containers().At("app").Image().Get()
```

Lesson 6 has the rest of what lists do. For now, it's enough that **reads never fail**: reading something that isn't there, such as a container the pod doesn't have, reads its zero value.

### Every die knows where it is

Each die and handle knows its location within the object it's part of, as a path such as `.spec.template.spec`. `DiePath()` returns it:

```go
d.Spec().Template().DiePath().String() // ".spec.template"
```

Locations come up again later: they choose what a patch sends, and where a validation error is.

## Your task

Fill in the functions in [`exercise.go`](exercise.go). Each `TODO(n)` matches a task below.

1. `BlankKind` returns the kind the Deployment blank has.
2. `AppImage` returns the image of the container named `app`. The Deployment has a sidecar too, listed first.
3. `Replicas` returns the replicas and whether they're set. A Deployment with `replicas: 0` has them set, to 0. One without replicas doesn't have them set.
4. `ReplicasPath` returns where a Deployment's replicas are, such as `.metadata.name` for its name.

## Check it

```sh
tutor test
```

Stuck? `tutor hint` reveals a hint at a time, and `tutor solution` shows a finished version.

## Going further

- [Using dies](../../../README.md#using-dies), and [Fields](../../../README.md#fields) in the README.
- `reconciler.io/dies/apis/v2` has a package for every group and version of Kubernetes' API.
