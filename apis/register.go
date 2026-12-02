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

package apis

import (
	"reconciler.io/dies/apis/v2/admission"
	"reconciler.io/dies/apis/v2/admissionregistration"
	"reconciler.io/dies/apis/v2/apidiscovery"
	"reconciler.io/dies/apis/v2/apiextensions"
	"reconciler.io/dies/apis/v2/apiregistration"
	"reconciler.io/dies/apis/v2/apiserverinternal"
	"reconciler.io/dies/apis/v2/apps"
	"reconciler.io/dies/apis/v2/authentication"
	"reconciler.io/dies/apis/v2/authorization"
	"reconciler.io/dies/apis/v2/autoscaling"
	"reconciler.io/dies/apis/v2/batch"
	"reconciler.io/dies/apis/v2/certificates"
	"reconciler.io/dies/apis/v2/coordination"
	"reconciler.io/dies/apis/v2/core"
	"reconciler.io/dies/apis/v2/discovery"
	"reconciler.io/dies/apis/v2/events"
	"reconciler.io/dies/apis/v2/extensions"
	"reconciler.io/dies/apis/v2/flowcontrol"
	"reconciler.io/dies/apis/v2/imagepolicy"
	"reconciler.io/dies/apis/v2/lifecycle"
	"reconciler.io/dies/apis/v2/meta"
	"reconciler.io/dies/apis/v2/networking"
	"reconciler.io/dies/apis/v2/node"
	"reconciler.io/dies/apis/v2/policy"
	"reconciler.io/dies/apis/v2/rbac"
	"reconciler.io/dies/apis/v2/resource"
	"reconciler.io/dies/apis/v2/scheduling"
	"reconciler.io/dies/apis/v2/storage"
	"reconciler.io/dies/apis/v2/storagemigration"
	"reconciler.io/dies/v2/die/schemes"
)

// SchemeBuilder registers the dies of every API group.
var SchemeBuilder = schemes.NewBuilder(
	admission.SchemeBuilder.Add,
	admissionregistration.SchemeBuilder.Add,
	apidiscovery.SchemeBuilder.Add,
	apiextensions.SchemeBuilder.Add,
	apiregistration.SchemeBuilder.Add,
	apiserverinternal.SchemeBuilder.Add,
	apps.SchemeBuilder.Add,
	authentication.SchemeBuilder.Add,
	authorization.SchemeBuilder.Add,
	autoscaling.SchemeBuilder.Add,
	batch.SchemeBuilder.Add,
	certificates.SchemeBuilder.Add,
	coordination.SchemeBuilder.Add,
	core.SchemeBuilder.Add,
	discovery.SchemeBuilder.Add,
	events.SchemeBuilder.Add,
	extensions.SchemeBuilder.Add,
	flowcontrol.SchemeBuilder.Add,
	imagepolicy.SchemeBuilder.Add,
	lifecycle.SchemeBuilder.Add,
	meta.SchemeBuilder.Add,
	networking.SchemeBuilder.Add,
	node.SchemeBuilder.Add,
	policy.SchemeBuilder.Add,
	rbac.SchemeBuilder.Add,
	resource.SchemeBuilder.Add,
	scheduling.SchemeBuilder.Add,
	storage.SchemeBuilder.Add,
	storagemigration.SchemeBuilder.Add,
)

// AddToScheme registers the dies of every API group with a scheme.
var AddToScheme = SchemeBuilder.AddToScheme
