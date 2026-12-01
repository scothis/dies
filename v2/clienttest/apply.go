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

package clienttest

import (
	"testing"

	apierrors "k8s.io/apimachinery/pkg/api/errors"

	diecorev1 "reconciler.io/dies/v2/apis/core/v1"
	"reconciler.io/dies/v2/die/client"
)

var _ = register("ServerSideApply", func(t *testing.T, s *suite) {
	ctx := s.ctx()
	cms := client.For[*diecorev1.ConfigMapDie](s.Client)
	cm := func(fn func(*diecorev1.ConfigMapDieMut)) *diecorev1.ConfigMapDie {
		return diecorev1.ConfigMapBlank.DieStamp(func(m *diecorev1.ConfigMapDieMut) {
			_ = m.Metadata().Namespace().Set(s.namespace())
			_ = m.Metadata().Name().Set("web")
			fn(m)
		})
	}
	a, err := cms.Apply(ctx, cm(func(m *diecorev1.ConfigMapDieMut) { _ = m.Data().Set("a", "1") }).DieMustReleaseApplyConfiguration(), client.FieldOwner("a"))
	s.noError(err)
	if a.Data().At("a") != "1" {
		t.Errorf("applied %v", a.DieRelease().Data)
	}
	b, err := cms.Apply(ctx, cm(func(m *diecorev1.ConfigMapDieMut) { _ = m.Data().Set("b", "1") }).DieMustReleaseApplyConfiguration(), client.FieldOwner("b"))
	s.noError(err)
	if b.Data().At("a") != "1" || b.Data().At("b") != "1" {
		t.Errorf("both applied %v", b.DieRelease().Data)
	}
	takeOver := cm(func(m *diecorev1.ConfigMapDieMut) { _ = m.Data().Set("a", "2") }).DieMustReleaseApplyConfiguration()
	if _, err := cms.Apply(ctx, takeOver, client.FieldOwner("b")); !apierrors.IsConflict(err) {
		t.Errorf("b setting a's field: %v", err)
	}
	forced, err := cms.Apply(ctx, takeOver, client.FieldOwner("b"), client.ForceOwnership)
	s.noError(err)
	// b's apply is all of b's intent: its field b is no longer applied
	if forced.Data().At("a") != "2" || forced.Data().Has("b") {
		t.Errorf("forced %v", forced.DieRelease().Data)
	}
	if _, err := cms.Apply(ctx, cm(func(*diecorev1.ConfigMapDieMut) {}).DieMustReleaseApplyConfiguration()); err == nil {
		t.Error("applied without a field owner")
	}
})
