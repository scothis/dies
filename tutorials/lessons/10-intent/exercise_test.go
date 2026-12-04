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

package intent_test

import (
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	dieappsv1 "reconciler.io/dies/apis/v2/apps/v1"
	"reconciler.io/dies/v2/die"
	dietesting "reconciler.io/dies/v2/die/testing"

	"reconciler.io/dies/tutorials/internal/check"
	intent "reconciler.io/dies/tutorials/lessons/10-intent"
)

func TestIntent(t *testing.T) {
	one := int32(1)
	server := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "web", ResourceVersion: "10", Labels: map[string]string{"app": "web"}},
		Spec:       appsv1.DeploymentSpec{Replicas: &one},
	}
	replicas := "set .spec.replicas = 3"

	t.Run("task 1: describing intent", func(t *testing.T) {
		d := dieappsv1.DeploymentBlank.DieStamp(func(m *dieappsv1.DeploymentDieMut) {
			dietesting.NoError(t, m.Spec().Replicas().Set(3))
		})
		got := check.Call(t, func() string { return intent.Describe(d) })
		check.Todo(t, 1, got != "")
		check.Equal(t, "Describe of a Deployment scaled to 3 should describe setting its replicas.", got, replicas,
			"die.Intent(d) describes a die's intent, one change per line.")
	})

	t.Run("task 2: an update of the server's object", func(t *testing.T) {
		d, err := check.Call2(t, func() (*dieappsv1.DeploymentDie, error) { return intent.Update(server, 3) })
		check.NoError(t, "Update should succeed.", err)
		check.Todo(t, 2, d != nil)
		check.Equal(t, "The Deployment Update returns should have 3 replicas.", d.Spec().Replicas().Get(), int32(3))
		check.Equal(t, "The Deployment Update returns should be the server's, at resource version 10.", d.Metadata().ResourceVersion().Get(), "10",
			"feed the server's Deployment to the mutable die, then set the replicas.")
		check.Equal(t, "Its only intent should be the replicas.", die.Intent(d), replicas,
			"feeding replaces a die's value and discards its intent, so feed first, and then set the replicas: the feed is the value, and the replicas the change.")
	})

	t.Run("task 3: taring", func(t *testing.T) {
		update, _ := intent.Update(server, 3)
		if update == nil {
			update = dieappsv1.DeploymentBlank
		}
		d := check.Call(t, func() *dieappsv1.DeploymentDie { return intent.Settled(update) })
		check.Todo(t, 3, d != nil)
		check.Equal(t, "The Deployment Settled returns should have no intent.", die.Intent(d), "",
			"die.Tare(d) folds a die's intent into its value, as taring a scale makes what's on it the new zero.")
		check.Equal(t, "The Deployment Settled returns should keep its value: 3 replicas.", d.Spec().Replicas().Get(), int32(3),
			"taring keeps the value, and forgets only that it was a change.")
	})

	t.Run("task 4: rebasing", func(t *testing.T) {
		update := dieappsv1.DeploymentBlank.DieStamp(func(m *dieappsv1.DeploymentDieMut) {
			dietesting.NoError(t, m.DieFeed(server), m.Spec().Replicas().Set(3))
		})
		latest := server.DeepCopy()
		latest.ResourceVersion = "11"
		latest.Labels["team"] = "a"
		d, err := check.Call2(t, func() (*dieappsv1.DeploymentDie, error) { return intent.Retry(update, latest) })
		check.NoError(t, "Retry should succeed.", err)
		check.Todo(t, 4, d != nil)
		check.Equal(t, "The Deployment Retry returns should be at the latest resource version, 11.", d.Metadata().ResourceVersion().Get(), "11",
			"die.Rebase(m, latest) replaces the die's value with latest.")
		check.Equal(t, "It should have the label the server added meanwhile.", d.Metadata().Labels().At("team"), "a")
		check.Equal(t, "It should keep the update's intent: 3 replicas.", die.Intent(d), replicas,
			"feeding latest would discard the intent; die.Rebase keeps it, on top of the new value.")
	})
}
