# 25. Jigs

**What you'll learn**

- jigs: dies of one type that hold dies of others, so one function works on all of them
- binding a jig's locations to each kind's, by die or by path
- writing through a jig, as intent of the die it holds

## Concepts

### Holding different kinds as one

A sidecar injector, a policy, a label propagator: they work on anything that runs pods, a Deployment, a CronJob, a custom resource. Each kind keeps its pod template somewhere else, so code written for one kind doesn't work on another.

A **jig** holds material in place so that a tool can work on it. Here, a jig holds dies of different kinds as one type, a die of the jig's own, such as the course's [`Workload`](../../course/workload): an object's metadata and its pod template. Code written once for a `Workload` works on every kind the jig holds.

### Clamping kinds

A jig is made from the blank of its type, and **clamped** to each kind it holds, with **bindings** of its locations to the kind's:

```go
var Jig = jigs.NewJig(workload.WorkloadBlank).
	MustClamp(dieappsv1.DeploymentBlank,
		jigs.Bind(workload.WorkloadBlank.Metadata(), dieappsv1.DeploymentBlank.Metadata()),
		jigs.Bind(workload.WorkloadBlank.Template(), dieappsv1.DeploymentBlank.Spec().Template()),
	)
```

Both locations are navigated from blanks, so binding locations of different types doesn't compile. A kind without Go types, an unstructured die (lesson 21), is bound by paths, `jigs.BindPath(location, ".spec.template")`, for a kind, `MustClampKind(gvk, …)`, or for every kind the jig doesn't otherwise know, `MustClampUnknownKinds(…)`.

### Holding

`Jig.Hold(d)` holds an immutable die and returns an immutable `*WorkloadDie`, which reads; `Jig.HoldMut(m)` holds a mutable die and returns a `*WorkloadDieMut`, which also writes. The second result reports whether the jig holds the die's kind:

```go
w, ok, err := Jig.HoldMut(deployment)
if ok {
	err = w.Template().Spec().Containers().At("sidecar").Image().Set("proxy:1")
}
```

A jig holds nothing of its own: its reads and writes go to the die it holds, at the kind's own locations, as that die's intent. So a patch of the Deployment sends the sidecar, at `.spec.template.spec.containers`. Writing a location the jig doesn't bind for the kind panics, as it's a mistake in the code.

Converting between versions (lesson 20) was a jig too, of one version held as another.

## Your task

Fill in [`exercise.go`](exercise.go), whose `Jig` presents Deployments, CronJobs and other kinds as `Workload`s.

1. Bind a Deployment's metadata and template.
2. Bind a CronJob's metadata and template, at `.spec.jobTemplate.spec.template`.
3. Write `InjectSidecar`, which adds a `sidecar` container running `proxy:1` to a workload's pods, and annotates them `sidecar.example.dev/injected: "true"`.
4. Write `Inject`, which injects a sidecar into a mutable die of any kind the jig holds, reporting whether it did.
5. Bind the metadata and template of unstructured dies of other kinds, by their paths.

## Check it

```sh
tutor test
```

## Going further

- [Jigs](../../../README.md#jigs) in the README, on transforms and lists of several sources.
- [`examples/jigs`](../../../examples/jigs) has jigs of workloads, images and ServiceBinding's mappings.
