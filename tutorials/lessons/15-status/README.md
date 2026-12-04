# 15. Status and lists

**What you'll learn**

- the status subresource, and why a controller writes status apart
- conditions
- listing, by namespace and by label

## Concepts

### The status subresource

An object's spec is what its user wants, and its status what a controller has observed. Most kinds keep them apart, with status as a **subresource**: the server ignores status in a write of the object, and a write to its `/status` endpoint changes only the status. So a user's write can't overwrite what the controller reported, and a controller's status write can't change the spec.

A typed client's `SubResource("status")` is a client of that endpoint. Apply status through it, with a status scope (lesson 11), so the apply sends only the status:

```go
ac, err := die.ReleaseApplyConfiguration(d, die.Subresource("status"))
applied, err := deployments.SubResource("status").Apply(ctx, ac, client.FieldOwner("my-controller"))
```

Build the apply from a blank of the object's identity, as lesson 14 did: it says only what this controller reports.

### Conditions

Many kinds report what they've observed as **conditions**: a list map keyed by type, each with a status, `True`, `False` or `Unknown`, a reason and a message. A Deployment's include `Available` and `Progressing`:

```go
available := m.Status().Conditions().At(dieappsv1.DeploymentAvailable)
err := errors.Join(
	available.Status().Set(diecorev1.ConditionTrue),
	available.Reason().Set("MinimumReplicasAvailable"),
)
```

As conditions merge by type, a controller applies only the conditions it owns, and others' survive.

### Lists

`List` returns a **list die**, such as `*dieappsv1.DeploymentListDie`, whose `Items` are dies:

```go
list, err := deployments.List(ctx, client.InNamespace("default"), client.MatchingLabels{"tier": "web"})
for _, d := range list.Items {
	fmt.Println(d.Metadata().Name().Get())
}
```

Without `client.InNamespace`, `List` lists every namespace. `client.MatchingLabels` selects by labels, and `client.HasLabels`, `client.MatchingFields` and `client.Limit` narrow and page a list too.

## Your task

Fill in the functions in [`exercise.go`](exercise.go). The tests' fake server has four Deployments: `web` (tier frontend), `api` and `cache` (tier backend) in `default`, and `db` in `other`.

1. `ReportReady` applies a Deployment's ready replicas to its status.
2. `MarkAvailable` applies a Deployment's `Available` condition, true, with a reason.
3. `Names` returns the names of the Deployments in a namespace.
4. `Tier` returns the names of a namespace's Deployments with a `tier` label.

## Check it

```sh
tutor test
```

## Going further

- [Lists](../../../README.md#lists) in the README.
- Lesson 24 keeps conditions up to date with observers.
