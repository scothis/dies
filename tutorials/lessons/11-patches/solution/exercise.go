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

package patches

import (
	dieappsv1 "reconciler.io/dies/apis/v2/apps/v1"
	"reconciler.io/dies/v2/die"
)

// MergePatch returns a JSON merge patch of a Deployment's changes.
func MergePatch(d *dieappsv1.DeploymentDie) ([]byte, error) {
	return die.ReleaseMergePatch(d)
}

// ApplyPatch returns a server-side apply request of a Deployment's changes.
func ApplyPatch(d *dieappsv1.DeploymentDie) ([]byte, error) {
	return die.ReleaseApplyPatch(d)
}

// StatusApply returns a server-side apply request of only the changes to a
// Deployment's status subresource.
func StatusApply(d *dieappsv1.DeploymentDie) ([]byte, error) {
	return die.ReleaseApplyPatch(d, die.Subresource("status"))
}

// MainApply returns a server-side apply request of the changes to a
// Deployment, but not its status.
func MainApply(d *dieappsv1.DeploymentDie) ([]byte, error) {
	return die.ReleaseApplyPatch(d, die.MainResource())
}

// ScalePatch returns a merge patch of only the changes to a Deployment's
// replicas.
func ScalePatch(d *dieappsv1.DeploymentDie) ([]byte, error) {
	return die.ReleaseMergePatch(d, die.Only(d.Spec().Replicas()))
}
