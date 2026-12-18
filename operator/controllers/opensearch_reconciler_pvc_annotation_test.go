// Copyright 2024-2025 NetCracker Technology Corporation
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build unit

package controllers

import (
	"context"
	"errors"
	"strings"
	"testing"

	opensearchservice "github.com/Netcracker/qubership-opensearch/operator/api/v1"
	"github.com/go-logr/logr"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
)

func newAnnotatedPVC(name string, annotations map[string]string) *corev1.PersistentVolumeClaim {
	return &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "ns", Annotations: annotations},
	}
}

func jobAnnotation() map[string]string {
	return map[string]string{pvcChangedByJobAnnotation: "5Gi"}
}

func newPVCAnnotationReconciler(c client.Client, withCurator bool, statefulSetNames string) OpenSearchReconciler {
	cr := &opensearchservice.OpenSearchService{
		ObjectMeta: metav1.ObjectMeta{Name: "opensearch", Namespace: "ns"},
		Spec: opensearchservice.OpenSearchServiceSpec{
			OpenSearch: &opensearchservice.OpenSearch{StatefulSetNames: statefulSetNames},
		},
	}
	if withCurator {
		cr.Spec.Curator = &opensearchservice.Curator{Name: "opensearch-curator"}
	}
	return OpenSearchReconciler{logger: logr.Discard(), cr: cr, reconciler: &OpenSearchServiceReconciler{Client: c}}
}

func getPVCAnnotations(t *testing.T, c client.Client, name string) map[string]string {
	t.Helper()
	pvc := &corev1.PersistentVolumeClaim{}
	if err := c.Get(context.Background(), types.NamespacedName{Namespace: "ns", Name: name}, pvc); err != nil {
		t.Fatalf("failed to get PVC %s: %v", name, err)
	}
	return pvc.Annotations
}

func TestRemovePVCResizerAnnotation(t *testing.T) {
	zero := int32(0)
	c := fake.NewClientBuilder().WithObjects(
		// StatefulSet is scaled to 0 by the resizer job: discovery must not depend on replicas.
		&appsv1.StatefulSet{ObjectMeta: metav1.ObjectMeta{Name: "opensearch-master", Namespace: "ns"},
			Spec: appsv1.StatefulSetSpec{Replicas: &zero}},
		newAnnotatedPVC("pvc-opensearch-master-0", map[string]string{
			pvcChangedByJobAnnotation: "5Gi", "keep": "me"}),
		newAnnotatedPVC("pvc-opensearch-master-1", jobAnnotation()),
		newAnnotatedPVC("pvc-opensearch-data-0", jobAnnotation()),
		newAnnotatedPVC("pvc-opensearch-snapshots", jobAnnotation()),
		newAnnotatedPVC("pvc-opensearch-curator", jobAnnotation()),
		newAnnotatedPVC("pvc-opensearch-arbiter-0", map[string]string{"other": "value"}),
		newAnnotatedPVC("pvc-another-app-0", jobAnnotation()),
	).Build()
	r := newPVCAnnotationReconciler(c, true, "opensearch-master, opensearch-data,opensearch-arbiter")

	if err := r.removePVCResizerAnnotation(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, name := range []string{"pvc-opensearch-master-1", "pvc-opensearch-data-0",
		"pvc-opensearch-snapshots", "pvc-opensearch-curator"} {
		if _, found := getPVCAnnotations(t, c, name)[pvcChangedByJobAnnotation]; found {
			t.Errorf("annotation was not removed from %s", name)
		}
	}
	master0 := getPVCAnnotations(t, c, "pvc-opensearch-master-0")
	if _, found := master0[pvcChangedByJobAnnotation]; found || master0["keep"] != "me" {
		t.Errorf("expected only the job annotation to be removed from pvc-opensearch-master-0, got %v", master0)
	}
	if got := getPVCAnnotations(t, c, "pvc-opensearch-arbiter-0"); got["other"] != "value" || len(got) != 1 {
		t.Errorf("PVC without the job annotation must stay untouched, got %v", got)
	}
	if _, found := getPVCAnnotations(t, c, "pvc-another-app-0")[pvcChangedByJobAnnotation]; !found {
		t.Error("PVC of another application must not be changed")
	}
}

func TestRemovePVCResizerAnnotationNamePrefixClash(t *testing.T) {
	c := fake.NewClientBuilder().WithObjects(
		newAnnotatedPVC("pvc-opensearch-0", jobAnnotation()),
		// Matches the prefix of the "opensearch" StatefulSet, but belongs to another StatefulSet.
		newAnnotatedPVC("pvc-opensearch-data-0", jobAnnotation()),
	).Build()
	r := newPVCAnnotationReconciler(c, false, "opensearch")

	if err := r.removePVCResizerAnnotation(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, found := getPVCAnnotations(t, c, "pvc-opensearch-0")[pvcChangedByJobAnnotation]; found {
		t.Error("annotation was not removed from pvc-opensearch-0")
	}
	if _, found := getPVCAnnotations(t, c, "pvc-opensearch-data-0")[pvcChangedByJobAnnotation]; !found {
		t.Error("pvc-opensearch-data-0 does not belong to the opensearch StatefulSet and must not be changed")
	}
}

func TestRemovePVCResizerAnnotationMissingPVCsAndNoPatch(t *testing.T) {
	patches := 0
	c := fake.NewClientBuilder().WithObjects(newAnnotatedPVC("pvc-opensearch-master-0", nil)).
		WithInterceptorFuncs(interceptor.Funcs{
			Patch: func(ctx context.Context, cl client.WithWatch, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
				patches++
				return cl.Patch(ctx, obj, patch, opts...)
			}}).Build()
	// Snapshots and curator PVCs do not exist (S3 snapshots, curator is disabled or uses its own claim).
	r := newPVCAnnotationReconciler(c, true, "opensearch-master")

	if err := r.removePVCResizerAnnotation(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if patches != 0 {
		t.Errorf("expected no patch requests, got %d", patches)
	}
}

func TestRemovePVCResizerAnnotationReturnsPatchError(t *testing.T) {
	c := fake.NewClientBuilder().WithObjects(newAnnotatedPVC("pvc-opensearch-master-0", jobAnnotation())).
		WithInterceptorFuncs(interceptor.Funcs{
			Patch: func(context.Context, client.WithWatch, client.Object, client.Patch, ...client.PatchOption) error {
				return errors.New("patch denied")
			}}).Build()
	r := newPVCAnnotationReconciler(c, false, "opensearch-master")

	err := r.removePVCResizerAnnotation(context.Background())
	if err == nil || !strings.Contains(err.Error(), "patch denied") {
		t.Fatalf("expected patch error to be returned, got %v", err)
	}
}
