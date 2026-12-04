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
)

// MergePatch returns a JSON merge patch of a Deployment's changes.
func MergePatch(d *dieappsv1.DeploymentDie) ([]byte, error) {
	// TODO(1): release the die's intent as a merge patch.
	return nil, nil
}

// ApplyPatch returns a server-side apply request of a Deployment's changes.
func ApplyPatch(d *dieappsv1.DeploymentDie) ([]byte, error) {
	// TODO(2): release the die's intent as an apply patch.
	return nil, nil
}

// StatusApply returns a server-side apply request of only the changes to a
// Deployment's status subresource.
func StatusApply(d *dieappsv1.DeploymentDie) ([]byte, error) {
	// TODO(3): release an apply patch, scoped to the status subresource.
	return nil, nil
}

// MainApply returns a server-side apply request of the changes to a
// Deployment, but not its status.
func MainApply(d *dieappsv1.DeploymentDie) ([]byte, error) {
	// TODO(4): release an apply patch, scoped to the main resource.
	return nil, nil
}

// ScalePatch returns a merge patch of only the changes to a Deployment's
// replicas.
func ScalePatch(d *dieappsv1.DeploymentDie) ([]byte, error) {
	// TODO(5): release a merge patch, scoped to only the replicas.
	return nil, nil
}
