## Hint

`dieunstructured.BlankFor("example.dev/v1", "Widget").DieStampE(func(m *dieunstructured.ObjectMut) error { … })`. Within it, `m.SetNamespace` and `m.SetName`, then `return m.Node().Field("spec").Field("replicas").Set(replicas)`.

## Hint

```go
n := d.Node().Field("spec").Field("replicas")
replicas, ok := n.Get().(int64)
return replicas, ok && n.Has()
```

## Hint

`m.Node().Field("spec").Field("ports").Item("name", name).Field("port").Set(port)`, in a stamp of `d`.

## Hint

`dieunstructured.JigAs[*diecorev1.PodSpecDie](d.Node().Field("spec").Field("template").Field("spec"))` is a pod spec's die of that node: read `.Containers().At("app").Image().Get()`.

## Hint

In a stamp of `d`, `dieunstructured.JigAsMut[*diecorev1.PodSpecDieMut](m.Node().Field("spec").Field("template").Field("spec"))`, then set the image through it.
