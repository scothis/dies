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

package conversions

import (
	"strings"

	"k8s.io/apimachinery/pkg/runtime/schema"
	"reconciler.io/dies/v2/die/conversion"
	"reconciler.io/dies/v2/die/jigs"

	gizmov1 "reconciler.io/dies/tutorials/course/gizmo/v1"
	gizmov2 "reconciler.io/dies/tutorials/course/gizmo/v2"
)

// Tags presents v2's list of tags as v1's one string of them, separated by
// commas: ["red", "round"] is "red,round", and no tags are "".
var Tags = jigs.Transform[[]string, string]{
	To: func(tags []string) string {
		return strings.Join(tags, ",")
	},
	From: func(tags string, _ []string) []string {
		if tags == "" {
			return nil
		}
		return strings.Split(tags, ",")
	},
}

// Conversion converts a Gizmo between v1 and v2, its hub.
var Conversion = conversion.New(gizmov2.GizmoBlank).
	AddSpoke(gizmov1.GizmoBlank, bindings...)

// bindings bind each location of v1 to its place in v2, from the blanks.
var bindings = []jigs.Binding{
	jigs.Bind(gizmov1.GizmoBlank.Spec().Size(), gizmov2.GizmoBlank.Spec().Diameter()),
	jigs.BindVia(gizmov1.GizmoBlank.Spec().Tags(), gizmov2.GizmoBlank.Spec().Tags(), Tags),
	jigs.Bind(gizmov1.GizmoBlank.Status().ObservedGeneration(), gizmov2.GizmoBlank.Status().ObservedGeneration()),
	jigs.Bind(gizmov1.GizmoBlank.Status().Conditions(), gizmov2.GizmoBlank.Status().Conditions()),
}

// Convert converts a Gizmo's JSON to a version.
func Convert(gizmo []byte, to schema.GroupVersion) ([]byte, error) {
	return Conversion.Convert(gizmo, to)
}
