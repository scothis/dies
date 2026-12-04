## Hint

Markers are comments, just above a type: `// +die:object:apiVersion=kitchen.example.dev/v1,kind=Recipe` above `Recipe`, and `// +die` above each of the others.

## Hint

A list map is two markers, on the field: `// +listType=map` and `// +listMapKey=name`.

## Hint

The status subresource is kubebuilder's marker, beside the object's: `// +kubebuilder:subresource:status`.

## Hint

`Pancakes` stamps `RecipeBlank`, as any blank: `RecipeBlank.DieStampE(func(m *RecipeDieMut) error { … })`, setting the name, the servings, and each ingredient's amount through `m.Spec().Ingredients().At(name)`.
