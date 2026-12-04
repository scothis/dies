# 17. Dies for another package's types

**What you'll learn**

- generating dies for types you don't own, such as another team's library
- aliased types: one import for the types and their dies
- adding markers the other package doesn't have

## Concepts

### A die package for another package

The dies of Kubernetes' types, such as `reconciler.io/dies/apis/v2/apps/v1`, are in packages of their own, apart from the types in `k8s.io/api/apps/v1`. Such a die package needs only a `doc.go`, with a marker saying where its types come from:

```go
// +die:types:package=k8s.io/api/apps/v1

// Package v1 has dies for k8s.io/api/apps/v1.
package v1
```

diegen generates a die for each of the other package's types, and finds its objects' kinds from its group and version.

### Aliased

By default, the die package **aliases** the other package's types and constants, `type Deployment = appsv1.Deployment`, so one import has both the types and their dies: `dieappsv1.Deployment` is an `appsv1.Deployment`, and `dieappsv1.DeploymentDie` its die. `mode=clone` copies the types instead, so the die package doesn't depend on the other package at all.

### Markers the other package hasn't

The markers that shape a die, such as `+listType=map`, are read from the other package's source. When it lacks one, add it with **metadata**: a declaration of the blank identifier, which adds markers to a type without declaring anything:

```go
// +die:field:name=selector,structType=atomic
type _ = v1.WidgetSpec
```

`+die:field` sets a field's markers, by its wire name: `listType`, `listMapKey`, `mapType`, `structType`, `default`, `nullable`, and more.

## Your task

[`course/kitchen`](../../course/kitchen) is a library of Go types without dies: an `Oven`, with a temperature and racks, each at a level. This lesson's package is a die package for it.

1. Mark [`doc.go`](doc.go)'s package for dies of `reconciler.io/dies/tutorials/course/kitchen`.
2. Write `Preheat`, which returns a copy of an oven set to a temperature.
3. Make an oven's racks a list map, keyed by level, with metadata on `kitchen.OvenSpec`.
4. Write `Bake`, which returns a copy of an oven with a dish on the rack at a level.

`tutor test` generates the dies, and their aliases, then tests them.

## Check it

```sh
tutor test
```

## Going further

- [Dies for types from another package](../../../README.md#dies-for-types-from-another-package) in the README.
- [`apis/`](../../../apis) is the die packages of every built-in type: [`apis/core/v1/unions.go`](../../../apis/core/v1/unions.go) adds unions with metadata.
