## Hint

`m.Spec().Template().Spec().Containers()` is the containers' list map. `At("app")` is the container named `app`, as a die: set its `Image()`.

## Hint

Reads are on the immutable die: `d.Spec().Template().Spec().Containers().Keys()`.

## Hint

```go
images := map[string]string{}
for name, c := range d.Spec().Template().Spec().Containers().All() {
	images[name] = c.Image().Get()
}
```

## Hint

`Remove(container)` on the mutable list map, in a stamp.

## Hint

A container's ports are a list map too, keyed by a `diecorev1.ContainerPortKey`: `….Containers().At(container).Ports().At(diecorev1.ContainerPortKey{ContainerPort: port}).Name().Set(name)`.

## Hint

`m.Spec().Template().Spec().Containers().Set(c)`
