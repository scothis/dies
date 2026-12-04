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

package typed_test

import (
	"context"
	"testing"

	diecorev1 "reconciler.io/dies/apis/v2/core/v1"
	"reconciler.io/dies/client/v2"
	"reconciler.io/dies/client/v2/fake"
	"reconciler.io/dies/v2/die"
	"reconciler.io/dies/v2/die/schemes"
	dietesting "reconciler.io/dies/v2/die/testing"

	"reconciler.io/dies/tutorials/internal/check"
	typed "reconciler.io/dies/tutorials/lessons/13-client"
)

func TestClient(t *testing.T) {
	ctx := context.Background()
	palette := diecorev1.ConfigMapBlank.DieStamp(func(m *diecorev1.ConfigMapDieMut) {
		dietesting.NoError(t,
			m.Metadata().Namespace().Set("default"),
			m.Metadata().Name().Set("palette"),
			m.Data().Set("color", "blue"),
			m.Data().Set("shade", "dark"),
		)
	})
	// a fake API server, in memory, holding the palette
	server := func() *fake.Client { return fake.New(schemes.Default(), fake.WithObjects(palette)) }
	cms := func() client.TypedClient[*diecorev1.ConfigMapDie] {
		return client.For[*diecorev1.ConfigMapDie](server())
	}

	t.Run("task 1: a typed client", func(t *testing.T) {
		got := check.Call(t, func() client.TypedClient[*diecorev1.ConfigMapDie] { return typed.ConfigMaps(server()) })
		check.Todo(t, 1, got != nil)
		check.Equal(t, "The client ConfigMaps returns should be of ConfigMaps.", got.Kind().Kind, "ConfigMap",
			"client.For[*diecorev1.ConfigMapDie](c) makes a client of the kind the type is registered for.")
	})

	t.Run("task 2: getting an object", func(t *testing.T) {
		color, err := check.Call2(t, func() (string, error) { return typed.Color(ctx, cms(), "default", "palette") })
		check.NoError(t, "Color of the palette should succeed.", err)
		check.Todo(t, 2, color != "")
		check.Equal(t, "Color of the palette should return its color.", color, "blue")
		_, err = check.Call2(t, func() (string, error) { return typed.Color(ctx, cms(), "default", "missing") })
		check.True(t, "Color of a ConfigMap that doesn't exist should return the client's error.", err != nil,
			"return Get's error, rather than reading the zero die it returns with it.")
	})

	t.Run("task 3: an object that isn't there", func(t *testing.T) {
		color, err := check.Call2(t, func() (string, error) { return typed.ColorOr(ctx, cms(), "default", "missing", "gray") })
		check.NoError(t, "ColorOr of a ConfigMap that doesn't exist should succeed.", err,
			"apierrors.IsNotFound(err), of k8s.io/apimachinery/pkg/api/errors, reports whether the object isn't there.")
		check.Todo(t, 3, color != "")
		check.Equal(t, "ColorOr of a ConfigMap that doesn't exist should return the default.", color, "gray")
		color, err = check.Call2(t, func() (string, error) { return typed.ColorOr(ctx, cms(), "default", "palette", "gray") })
		check.NoError(t, "ColorOr of the palette should succeed.", err)
		check.Equal(t, "ColorOr of the palette should return its color.", color, "blue")
	})

	t.Run("task 4: creating an object", func(t *testing.T) {
		c := server()
		cm, err := check.Call2(t, func() (*diecorev1.ConfigMapDie, error) {
			return typed.CreatePalette(ctx, client.For[*diecorev1.ConfigMapDie](c), "default", "sunset", "orange")
		})
		check.NoError(t, "CreatePalette should succeed.", err)
		check.Todo(t, 4, cm != nil)
		check.True(t, "The ConfigMap CreatePalette returns should be as the server has it, with a uid.", cm.Metadata().UID().Get() != "",
			"return what Create returns: the object as the server created it, with its uid and resource version.")
		stored, err := client.For[*diecorev1.ConfigMapDie](c).Get(ctx, client.ObjectKey{Namespace: "default", Name: "sunset"})
		check.NoError(t, "The server should have the ConfigMap \"sunset\".", err,
			"set the ConfigMap's namespace and name, and create it with the client's Create.")
		check.Equal(t, "The server's ConfigMap should be orange.", stored.Data().At("color"), "orange")
	})

	t.Run("task 5: patching with intent", func(t *testing.T) {
		c := server()
		cm, err := check.Call2(t, func() (*diecorev1.ConfigMapDie, error) {
			return typed.Recolor(ctx, client.For[*diecorev1.ConfigMapDie](c), "default", "palette", "green")
		})
		check.NoError(t, "Recolor should succeed.", err)
		check.Todo(t, 5, cm != nil)
		check.Equal(t, "The ConfigMap Recolor returns should be green.", cm.Data().At("color"), "green")
		check.Equal(t, "It should keep its shade.", cm.Data().At("shade"), "dark")
		check.Equal(t, "It should have no intent, as it's what the server returned.", die.Intent(cm), "",
			"return what Patch returns, not the stamp you sent.")
		patches := c.ActionsOf(diecorev1.SchemeGroupVersion.WithKind("ConfigMap"), "patch")
		check.Equal(t, "Recolor should send one patch.", len(patches), 1,
			"cms.Patch(ctx, client.KeyOf(update), client.Intent(update)) sends a merge patch of the update's intent: only the color.")
	})
}
