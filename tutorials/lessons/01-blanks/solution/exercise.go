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

package blanks

import (
	dieappsv1 "reconciler.io/dies/apis/v2/apps/v1"
)

// BlankKind returns the kind of object the Deployment blank is a blank of.
func BlankKind() string {
	return dieappsv1.DeploymentBlank.Kind().Get()
}

// AppImage returns the image of the Deployment's container named "app".
func AppImage(d *dieappsv1.DeploymentDie) string {
	return d.Spec().Template().Spec().Containers().At("app").Image().Get()
}

// Replicas returns the Deployment's replicas, and whether they're set at
// all.
func Replicas(d *dieappsv1.DeploymentDie) (replicas int32, set bool) {
	r := d.Spec().Replicas()
	return r.Get(), r.Has()
}

// ReplicasPath returns where the replicas are within a Deployment, as a
// string such as ".metadata.name".
func ReplicasPath() string {
	return dieappsv1.DeploymentBlank.Spec().Replicas().DiePath().String()
}
