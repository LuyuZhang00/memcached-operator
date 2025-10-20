/*
Copyright 2025.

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

package controller

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	cachev1alpha1 "github.com/LuyuZhang00/memcached-operator/api/v1alpha1"
)

var _ = Describe("KVCachePool Controller", func() {
	Context("When reconciling a resource", func() {
		const resourceName = "test-kvcachepool"

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: "default",
		}
		kvcachepool := &cachev1alpha1.KVCachePool{}

		BeforeEach(func() {
			By("creating the custom resource for the Kind KVCacheCluster")
			clusterNamespacedName := types.NamespacedName{
				Name:      "test-cluster",
				Namespace: "default",
			}
			cluster := &cachev1alpha1.KVCacheCluster{}
			err := k8sClient.Get(ctx, clusterNamespacedName, cluster)
			if err != nil && errors.IsNotFound(err) {
				clusterResource := &cachev1alpha1.KVCacheCluster{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "test-cluster",
						Namespace: "default",
					},
					Spec: cachev1alpha1.KVCacheClusterSpec{
						Replicas: int32Ptr(1),
						Network: cachev1alpha1.NetworkSpec{
							Port:        11211,
							ServiceType: "ClusterIP",
						},
					},
				}
				Expect(k8sClient.Create(ctx, clusterResource)).To(Succeed())
			}

			By("creating the custom resource for the Kind KVCachePool")
			err = k8sClient.Get(ctx, typeNamespacedName, kvcachepool)
			if err != nil && errors.IsNotFound(err) {
				resource := &cachev1alpha1.KVCachePool{
					ObjectMeta: metav1.ObjectMeta{
						Name:      resourceName,
						Namespace: "default",
					},
					Spec: cachev1alpha1.KVCachePoolSpec{
						ClusterRef: "test-cluster",
						Size:       int32Ptr(100),
						ModelInfo: cachev1alpha1.ModelInfo{
							Name:    "test-model",
							Version: "1.0",
							Type:    "llm",
						},
					},
				}
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			// Cleanup KVCachePool
			resource := &cachev1alpha1.KVCachePool{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			Expect(err).NotTo(HaveOccurred())

			By("Cleanup the specific resource instance KVCachePool")
			Expect(k8sClient.Delete(ctx, resource)).To(Succeed())

			// Cleanup KVCacheCluster
			clusterNamespacedName := types.NamespacedName{
				Name:      "test-cluster",
				Namespace: "default",
			}
			cluster := &cachev1alpha1.KVCacheCluster{}
			err = k8sClient.Get(ctx, clusterNamespacedName, cluster)
			if err == nil {
				By("Cleanup the specific resource instance KVCacheCluster")
				Expect(k8sClient.Delete(ctx, cluster)).To(Succeed())
			}
		})

		It("should successfully reconcile the resource", func() {
			By("Reconciling the created resource")
			controllerReconciler := &KVCachePoolReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())
			// TODO(user): Add more specific assertions depending on your controller's reconciliation logic.
			// Example: If you expect a certain status condition after reconciliation, verify it here.
		})
	})
})
