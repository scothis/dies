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

package nesting_test

import (
	"testing"

	dieappsv1 "reconciler.io/dies/apis/v2/apps/v1"
	diecorev1 "reconciler.io/dies/apis/v2/core/v1"
	"reconciler.io/dies/v2/die"
	dietesting "reconciler.io/dies/v2/die/testing"

	"reconciler.io/dies/tutorials/internal/check"
	nesting "reconciler.io/dies/tutorials/lessons/05-nesting"
)

func TestNesting(t *testing.T) {
	web := dieappsv1.DeploymentBlank.DieStamp(func(m *dieappsv1.DeploymentDieMut) {
		dietesting.NoError(t, m.Metadata().Name().Set("web"))
	})

	t.Run("task 1: writing deep within", func(t *testing.T) {
		d, err := check.Call2(t, func() (*dieappsv1.DeploymentDie, error) { return nesting.WithServiceAccount(web, "web-sa") })
		check.NoError(t, "WithServiceAccount should succeed.", err)
		check.Todo(t, 1, d != nil)
		check.Equal(t, "The pods of the Deployment WithServiceAccount returns should run as \"web-sa\".",
			d.Spec().Template().Spec().ServiceAccountName().Get(), "web-sa",
			"each struct field's accessor returns its die: m.Spec().Template().Spec() is the pod's spec.")
		check.Equal(t, "The Deployment WithServiceAccount returns should keep its name.", d.Metadata().Name().Get(), "web",
			"stamp the Deployment you're given, not the blank.")
	})

	t.Run("task 2: a die's root", func(t *testing.T) {
		got := check.Call(t, func() *dieappsv1.DeploymentDie { return nesting.Owner(web.Spec().Template().Spec()) })
		check.Todo(t, 2, got != nil)
		check.Equal(t, "Owner of a Deployment's pod spec should return the Deployment, named \"web\".", got.Metadata().Name().Get(), "web",
			"DieRoot() returns the die at the top, the Deployment, as a die.Die: assert its type with .(*dieappsv1.DeploymentDie).")
	})

	t.Run("task 3: stamping a child", func(t *testing.T) {
		m := web.DieMutable()
		err := check.Do(t, func() error { return nesting.Harden(m, 1000) })
		check.NoError(t, "Harden should succeed.", err)
		sc := m.Spec().Template().Spec().SecurityContext()
		check.Todo(t, 3, die.Has(sc))
		check.Equal(t, "Harden should set the pod's runAsNonRoot to true.", sc.RunAsNonRoot().Get(), true,
			"inside the security context's stamp, the function's die is the security context: sc.RunAsNonRoot().Set(true).")
		check.Equal(t, "Harden should set the pod's runAsUser to 1000.", sc.RunAsUser().Get(), int64(1000))
	})

	t.Run("task 4: a child as a root of its own", func(t *testing.T) {
		spec, err := check.Call2(t, func() (*diecorev1.PodSpecDie, error) { return nesting.PodSpecOf(web, "web-sa") })
		check.NoError(t, "PodSpecOf should succeed.", err)
		check.Todo(t, 4, spec != nil)
		check.Equal(t, "The pod spec PodSpecOf returns should run as \"web-sa\".", spec.ServiceAccountName().Get(), "web-sa")
		check.Equal(t, "The pod spec PodSpecOf returns should be a root of its own, at \".\".", spec.DiePath().String(), ".",
			"stamp the pod spec itself: d.Spec().Template().Spec().DieStampE(…) copies it into a new die of its own.")
		check.Equal(t, "The Deployment given to PodSpecOf should be as it was.",
			web.Spec().Template().Spec().ServiceAccountName().Get(), "",
			"an immutable die never changes: the stamp writes to a copy.")
	})

	t.Run("task 5: setting one member of a union", func(t *testing.T) {
		exec := diecorev1.ProbeBlank.DieStamp(func(m *diecorev1.ProbeDieMut) {
			dietesting.NoError(t, m.Exec().Command().SetValue("cat", "/tmp/ready"))
		})
		p, err := check.Call2(t, func() (*diecorev1.ProbeDie, error) { return nesting.HTTPProbe(exec, "/healthz") })
		check.NoError(t, "HTTPProbe should succeed.", err)
		check.Todo(t, 5, p != nil)
		check.Equal(t, "The probe HTTPProbe returns should check /healthz.", p.HTTPGet().Path().Get(), "/healthz",
			"m.HTTPGet().Path().Set(path)")
		check.Equal(t, "The probe HTTPProbe returns should no longer exec a command.", die.Has(p.Exec()), false,
			"a probe's handler is a union: setting httpGet clears exec. Stamp the probe you're given, so there's an exec to clear.")
	})
}
