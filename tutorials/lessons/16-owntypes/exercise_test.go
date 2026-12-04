/*
Copyright 2026 the original author or authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package recipes_test

import (
	"encoding/json"
	"testing"

	"reconciler.io/dies/v2/die"
	dietesting "reconciler.io/dies/v2/die/testing"

	"reconciler.io/dies/tutorials/internal/check"
	recipes "reconciler.io/dies/tutorials/lessons/16-owntypes"
)

func TestOwnTypes(t *testing.T) {
	t.Run("task 1: dies for your types", func(t *testing.T) {
		blank := recipes.RecipeBlank
		check.Equal(t, "The Recipe blank should be of kind Recipe.", blank.Kind().Get(), "Recipe",
			"mark Recipe +die:object:apiVersion=kitchen.example.dev/v1,kind=Recipe, which gives its blank its kind.")
		check.Equal(t, "The Recipe blank should be of kitchen.example.dev/v1.", blank.APIVersion().Get(), "kitchen.example.dev/v1")
	})

	t.Run("task 2: a list map", func(t *testing.T) {
		twice := &recipes.Recipe{Spec: recipes.RecipeSpec{Ingredients: []recipes.Ingredient{{Name: "egg"}, {Name: "egg"}}}}
		_, err := check.Call2(t, func() (*recipes.RecipeDie, error) {
			return recipes.RecipeBlank.DieStampE(func(m *recipes.RecipeDieMut) error { return m.DieFeed(twice) })
		})
		check.True(t, "A recipe with two ingredients named egg should be refused.", err != nil,
			"mark the ingredients +listType=map and +listMapKey=name: then a name is a key, and a die refuses two of the same.")
	})

	t.Run("task 3: a status subresource", func(t *testing.T) {
		rated := recipes.RecipeBlank.DieStamp(func(m *recipes.RecipeDieMut) {
			dietesting.NoError(t, m.Metadata().Name().Set("toast"), m.Status().Rating().Set(5))
		})
		b, err := check.Call2(t, func() ([]byte, error) { return die.ReleaseMergePatch(rated, die.MainResource()) })
		check.NoError(t, "Releasing a merge patch of the main resource should succeed.", err)
		var patch map[string]any
		check.NoError(t, "The patch should be JSON.", json.Unmarshal(b, &patch))
		_, status := patch["status"]
		check.Equal(t, "A patch of a Recipe's main resource should leave its status out.", status, false,
			"mark Recipe +kubebuilder:subresource:status: then its status is a subresource, which die.MainResource() drops.")
	})

	t.Run("task 4: using your dies", func(t *testing.T) {
		d, err := check.Call2(t, func() (*recipes.RecipeDie, error) { return recipes.Pancakes() })
		check.NoError(t, "Pancakes should succeed.", err)
		check.Todo(t, 4, d != nil)
		check.Equal(t, "The recipe should be named pancakes.", d.Metadata().Name().Get(), "pancakes")
		check.Equal(t, "It should serve 4.", d.Spec().Servings().Get(), int32(4))
		check.DeepEqual(t, "It should take 200g of flour and 2 eggs.", d.Spec().Ingredients().Get(), []recipes.Ingredient{
			{Name: "flour", Amount: "200g"},
			{Name: "egg", Amount: "2"},
		}, "with the ingredients a list map, m.Spec().Ingredients().At(\"flour\").Amount().Set(\"200g\") adds the flour.")
	})
}
