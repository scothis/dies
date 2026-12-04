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

package ovens_test

import (
	"testing"

	dietesting "reconciler.io/dies/v2/die/testing"

	"reconciler.io/dies/tutorials/course/kitchen"
	"reconciler.io/dies/tutorials/internal/check"
	ovens "reconciler.io/dies/tutorials/lessons/17-foreign"
)

func TestForeign(t *testing.T) {
	oven := ovens.OvenBlank.DieStamp(func(m *ovens.OvenDieMut) {
		dietesting.NoError(t, m.DieFeed(&kitchen.Oven{Spec: kitchen.OvenSpec{
			Temperature: 20,
			Racks:       []kitchen.Rack{{Level: 1}, {Level: 2, Dish: "bread"}},
		}}))
	})

	t.Run("task 1: dies of another package's types", func(t *testing.T) {
		check.Equal(t, "The Oven blank should be of kind Oven.", ovens.OvenBlank.Kind().Get(), "Oven")
		// ovens.Oven is the kitchen's Oven, aliased: one import has the types
		// and their dies
		var _ *ovens.Oven = &kitchen.Oven{}
	})

	t.Run("task 2: using the dies", func(t *testing.T) {
		d, err := check.Call2(t, func() (*ovens.OvenDie, error) { return ovens.Preheat(oven, 180) })
		check.NoError(t, "Preheat should succeed.", err)
		check.Todo(t, 2, d != nil)
		check.Equal(t, "The oven Preheat returns should be at 180.", d.Spec().Temperature().Get(), int32(180))
		check.Equal(t, "It should keep its bread.", len(d.Spec().Racks().Get()), 2, "stamp the oven you're given.")
	})

	t.Run("task 3: metadata for markers the library hasn't", func(t *testing.T) {
		twice := &kitchen.Oven{Spec: kitchen.OvenSpec{Racks: []kitchen.Rack{{Level: 1}, {Level: 1}}}}
		_, err := check.Call2(t, func() (*ovens.OvenDie, error) {
			return ovens.OvenBlank.DieStampE(func(m *ovens.OvenDieMut) error { return m.DieFeed(twice) })
		})
		check.True(t, "An oven with two racks at level 1 should be refused.", err != nil,
			"declare `type _ = kitchen.OvenSpec`, with the marker +die:field:name=racks,listType=map,listMapKey=level above it.")
	})

	t.Run("task 4: the list map", func(t *testing.T) {
		d, err := check.Call2(t, func() (*ovens.OvenDie, error) { return ovens.Bake(oven, 1, "pie") })
		check.NoError(t, "Bake should succeed.", err)
		check.Todo(t, 4, d != nil)
		check.DeepEqual(t, "The oven Bake returns should have pie on rack 1, and bread on rack 2.", d.Spec().Racks().Get(),
			[]kitchen.Rack{{Level: 1, Dish: "pie"}, {Level: 2, Dish: "bread"}},
			"with the racks a list map, m.Spec().Racks().At(level) is the rack at that level.")
	})
}
