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

package fake

import (
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/watch"
	clienttesting "k8s.io/client-go/testing"
)

// A custom resource's objects are held once, of the version its definition
// stores, and served of each version it serves, as the API server serves
// them, converted. The fake converts as a definition's None strategy does:
// only their apiVersion changes, of the version requested. A built-in kind
// has no conversions the fake knows, so its versions are held apart.

// storageOf returns the resource a request of a custom resource's version
// is held as, of the version its definition stores, or false if it is held
// as requested.
func (t *managedTracker) storageOf(gvr schema.GroupVersionResource) (schema.GroupVersionResource, bool) {
	gvk, err := t.mapper.KindFor(gvr)
	if err != nil {
		return gvr, false
	}
	ck := t.custom(gvk)
	if ck == nil || ck.storage == "" || ck.storage == gvr.Version {
		return gvr, false
	}
	stored := gvr
	stored.Version = ck.storage
	return stored, true
}

// retarget returns a request of the version an object is held as.
func retarget(action clienttesting.Action, gvr schema.GroupVersionResource) clienttesting.Action {
	switch a := action.(type) {
	case clienttesting.GetActionImpl:
		a.Resource = gvr
		return a
	case clienttesting.ListActionImpl:
		a.Resource = gvr
		a.Kind.Version = gvr.Version
		return a
	case clienttesting.CreateActionImpl:
		a.Resource = gvr
		a.Object = relabel(a.Object, gvr.GroupVersion())
		return a
	case clienttesting.UpdateActionImpl:
		a.Resource = gvr
		a.Object = relabel(a.Object, gvr.GroupVersion())
		return a
	case clienttesting.PatchActionImpl:
		a.Resource = gvr
		return a
	case clienttesting.DeleteActionImpl:
		a.Resource = gvr
		return a
	case clienttesting.DeleteCollectionActionImpl:
		a.Resource = gvr
		return a
	case clienttesting.WatchActionImpl:
		a.Resource = gvr
		return a
	}
	return action
}

// relabel returns an object, or a list of them, as of a version.
func relabel(obj runtime.Object, gv schema.GroupVersion) runtime.Object {
	switch o := obj.(type) {
	case *unstructured.Unstructured:
		u := o.DeepCopy()
		u.SetAPIVersion(gv.String())
		return u
	case *unstructured.UnstructuredList:
		l := o.DeepCopy()
		l.SetAPIVersion(gv.String())
		for i := range l.Items {
			l.Items[i].SetAPIVersion(gv.String())
		}
		return l
	}
	return obj
}

// relabelWatch returns a watch of objects as of a version.
func relabelWatch(w watch.Interface, gv schema.GroupVersion) watch.Interface {
	return watch.Filter(w, func(e watch.Event) (watch.Event, bool) {
		if e.Object != nil {
			e.Object = relabel(e.Object, gv)
		}
		return e, true
	})
}
