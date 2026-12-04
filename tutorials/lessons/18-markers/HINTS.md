## Hint

Markers go in the field's comment, just above it: `// +kubebuilder:validation:Minimum=1` and `// +kubebuilder:validation:Maximum=12` above `Guests`.

## Hint

`// +required` needs the field present, and `// +k8s:format=k8s-short-name` checks it's a short name.

## Hint

An enum's values are separated by semicolons: `// +kubebuilder:validation:Enum=indoor;outdoor`.

## Hint

`// +listType=set` makes a list a set.

## Hint

A rule of the whole spec goes on the type, in its markers' comment or its doc comment:

```go
// +kubebuilder:validation:XValidation:rule="!has(self.seating) || self.seating != 'outdoor' || self.guests <= 6",message="an outdoor table seats at most 6"
```
