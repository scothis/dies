## Hint

A binding pairs a location of the jig's type with the source's, both from blanks: `jigs.Bind(workload.WorkloadBlank.Metadata(), dieappsv1.DeploymentBlank.Metadata())`, and the same for `Template()` and `Spec().Template()`.

## Hint

A CronJob's template: `diebatchv1.CronJobBlank.Spec().JobTemplate().Spec().Template()`.

## Hint

`InjectSidecar` writes to the workload as to any mutable die: `w.Template().Spec().Containers().At("sidecar").Image().Set("proxy:1")` and `w.Template().Metadata().Annotations().Set(…)`, joined with `errors.Join`.

## Hint

```go
w, ok, err := Jig.HoldMut(d)
if err != nil || !ok {
	return false, err
}
return true, InjectSidecar(w)
```

## Hint

An unstructured die has no blank to navigate, so bind by path: `jigs.BindPath(workload.WorkloadBlank.Metadata(), ".metadata")`, and `".spec.template"` for the template.
