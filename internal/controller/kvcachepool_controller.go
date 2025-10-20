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
	"fmt"

	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	cachev1alpha1 "github.com/LuyuZhang00/memcached-operator/api/v1alpha1"
)

// KVCachePoolReconciler reconciles a KVCachePool object
type KVCachePoolReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

//+kubebuilder:rbac:groups=cache.example.com,resources=kvcachepools,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=cache.example.com,resources=kvcachepools/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=cache.example.com,resources=kvcachepools/finalizers,verbs=update
//+kubebuilder:rbac:groups=cache.example.com,resources=kvcacheclusters,verbs=get;list;watch

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
func (r *KVCachePoolReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx)

	// Fetch the KVCachePool instance
	kvcachepool := &cachev1alpha1.KVCachePool{}
	err := r.Get(ctx, req.NamespacedName, kvcachepool)
	if err != nil {
		if errors.IsNotFound(err) {
			// Request object not found, could have been deleted after reconcile request.
			// Owned objects are automatically garbage collected. For additional cleanup logic use finalizers.
			// Return and don't requeue
			log.Info("KVCachePool resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
		// Error reading the object - requeue the request.
		log.Error(err, "Failed to get KVCachePool")
		return ctrl.Result{}, err
	}

	// Check if the KVCachePool instance is marked to be deleted, which is
	// indicated by the deletion timestamp being set.
	isKVCachePoolMarkedToBeDeleted := kvcachepool.GetDeletionTimestamp() != nil
	if isKVCachePoolMarkedToBeDeleted {
		if controllerutil.ContainsFinalizer(kvcachepool, kvcachepoolFinalizer) {
			// Run finalization logic for kvcachepoolFinalizer. If the
			// finalization logic fails, don't remove the finalizer so
			// that we can retry during the next reconciliation.
			if err := r.finalizeKVCachePool(ctx, kvcachepool); err != nil {
				return ctrl.Result{}, err
			}

			// Remove kvcachepoolFinalizer. Once all finalizers have been
			// removed, the object will be deleted.
			controllerutil.RemoveFinalizer(kvcachepool, kvcachepoolFinalizer)
			err := r.Update(ctx, kvcachepool)
			if err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// Add finalizer for this CR
	if !controllerutil.ContainsFinalizer(kvcachepool, kvcachepoolFinalizer) {
		controllerutil.AddFinalizer(kvcachepool, kvcachepoolFinalizer)
		err = r.Update(ctx, kvcachepool)
		if err != nil {
			return ctrl.Result{}, err
		}
	}

	// Validate that the referenced KVCacheCluster exists
	if kvcachepool.Spec.ClusterRef != "" {
		kvcachecluster := &cachev1alpha1.KVCacheCluster{}
		err := r.Get(ctx, types.NamespacedName{
			Name:      kvcachepool.Spec.ClusterRef,
			Namespace: kvcachepool.Namespace,
		}, kvcachecluster)
		if err != nil {
			if errors.IsNotFound(err) {
				// The referenced KVCacheCluster doesn't exist
				log.Error(err, "Referenced KVCacheCluster not found", "KVCacheCluster.Name", kvcachepool.Spec.ClusterRef)
				// Update status to indicate the error
				r.updateKVCachePoolStatusError(ctx, kvcachepool, fmt.Sprintf("Referenced KVCacheCluster %s not found", kvcachepool.Spec.ClusterRef))
				return ctrl.Result{}, err
			}
			// Error reading the object
			log.Error(err, "Failed to get referenced KVCacheCluster", "KVCacheCluster.Name", kvcachepool.Spec.ClusterRef)
			return ctrl.Result{}, err
		}
	}

	// Update the KVCachePool status
	err = r.updateKVCachePoolStatus(ctx, kvcachepool)
	if err != nil {
		log.Error(err, "Failed to update KVCachePool status")
		return ctrl.Result{}, err
	}

	log.Info("Successfully reconciled KVCachePool", "KVCachePool.Name", kvcachepool.Name)
	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *KVCachePoolReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&cachev1alpha1.KVCachePool{}).
		Complete(r)
}

// finalizeKVCachePool performs cleanup operations when a KVCachePool is deleted
func (r *KVCachePoolReconciler) finalizeKVCachePool(ctx context.Context, kvcachepool *cachev1alpha1.KVCachePool) error {
	log := log.FromContext(ctx)
	log.Info("Finalizing KVCachePool", "Name", kvcachepool.Name)
	// Add any cleanup logic here
	return nil
}

// updateKVCachePoolStatus updates the status of the KVCachePool
func (r *KVCachePoolReconciler) updateKVCachePoolStatus(ctx context.Context, kvcachepool *cachev1alpha1.KVCachePool) error {
	// Get the latest version of the KVCachePool
	found := &cachev1alpha1.KVCachePool{}
	err := r.Get(ctx, types.NamespacedName{Name: kvcachepool.Name, Namespace: kvcachepool.Namespace}, found)
	if err != nil {
		return err
	}

	// Update status fields
	found.Status.Phase = "Ready"

	// Update the status
	return r.Status().Update(ctx, found)
}

// updateKVCachePoolStatusError updates the status of the KVCachePool with an error
func (r *KVCachePoolReconciler) updateKVCachePoolStatusError(ctx context.Context, kvcachepool *cachev1alpha1.KVCachePool, errorMsg string) error {
	// Get the latest version of the KVCachePool
	found := &cachev1alpha1.KVCachePool{}
	err := r.Get(ctx, types.NamespacedName{Name: kvcachepool.Name, Namespace: kvcachepool.Namespace}, found)
	if err != nil {
		return err
	}

	// Update status fields
	found.Status.Phase = "Error"

	// Add error condition
	condition := metav1.Condition{
		Type:    "Ready",
		Status:  metav1.ConditionFalse,
		Reason:  "ReferenceError",
		Message: errorMsg,
	}

	// Update conditions (simplified for now)
	found.Status.Conditions = []metav1.Condition{condition}

	// Update the status
	return r.Status().Update(ctx, found)
}

// Finalizer name
const kvcachepoolFinalizer = "kvcachepool.example.com/finalizer"
