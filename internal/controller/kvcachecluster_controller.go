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

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	cachev1alpha1 "github.com/LuyuZhang00/memcached-operator/api/v1alpha1"
)

// KVCacheClusterReconciler reconciles a KVCacheCluster object
type KVCacheClusterReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

//+kubebuilder:rbac:groups=cache.example.com,resources=kvcacheclusters,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=cache.example.com,resources=kvcacheclusters/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=cache.example.com,resources=kvcacheclusters/finalizers,verbs=update
//+kubebuilder:rbac:groups=apps,resources=statefulsets,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=core,resources=services,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=core,resources=pods,verbs=get;list;watch

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
func (r *KVCacheClusterReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx)

	// Fetch the KVCacheCluster instance
	kvcachecluster := &cachev1alpha1.KVCacheCluster{}
	err := r.Get(ctx, req.NamespacedName, kvcachecluster)
	if err != nil {
		if errors.IsNotFound(err) {
			// Request object not found, could have been deleted after reconcile request.
			// Owned objects are automatically garbage collected. For additional cleanup logic use finalizers.
			// Return and don't requeue
			log.Info("KVCacheCluster resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
		// Error reading the object - requeue the request.
		log.Error(err, "Failed to get KVCacheCluster")
		return ctrl.Result{}, err
	}

	// Check if the KVCacheCluster instance is marked to be deleted, which is
	// indicated by the deletion timestamp being set.
	isKVCacheClusterMarkedToBeDeleted := kvcachecluster.GetDeletionTimestamp() != nil
	if isKVCacheClusterMarkedToBeDeleted {
		if controllerutil.ContainsFinalizer(kvcachecluster, kvcacheFinalizer) {
			// Run finalization logic for kvcacheFinalizer. If the
			// finalization logic fails, don't remove the finalizer so
			// that we can retry during the next reconciliation.
			if err := r.finalizeKVCacheCluster(ctx, kvcachecluster); err != nil {
				return ctrl.Result{}, err
			}

			// Remove kvcacheFinalizer. Once all finalizers have been
			// removed, the object will be deleted.
			controllerutil.RemoveFinalizer(kvcachecluster, kvcacheFinalizer)
			err := r.Update(ctx, kvcachecluster)
			if err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// Add finalizer for this CR
	if !controllerutil.ContainsFinalizer(kvcachecluster, kvcacheFinalizer) {
		controllerutil.AddFinalizer(kvcachecluster, kvcacheFinalizer)
		err = r.Update(ctx, kvcachecluster)
		if err != nil {
			return ctrl.Result{}, err
		}
	}

	// Create or update the StatefulSet for Memcached instances
	statefulSet, err := r.createOrUpdateStatefulSet(ctx, kvcachecluster)
	if err != nil {
		log.Error(err, "Failed to create or update StatefulSet")
		return ctrl.Result{}, err
	}

	// Create or update the Service for the Memcached cluster
	service, err := r.createOrUpdateService(ctx, kvcachecluster)
	if err != nil {
		log.Error(err, "Failed to create or update Service")
		return ctrl.Result{}, err
	}

	// Update the KVCacheCluster status
	err = r.updateKVCacheClusterStatus(ctx, kvcachecluster, statefulSet, service)
	if err != nil {
		log.Error(err, "Failed to update KVCacheCluster status")
		return ctrl.Result{}, err
	}

	log.Info("Successfully reconciled KVCacheCluster", "KVCacheCluster.Name", kvcachecluster.Name)
	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *KVCacheClusterReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&cachev1alpha1.KVCacheCluster{}).
		Owns(&appsv1.StatefulSet{}).
		Owns(&corev1.Service{}).
		Complete(r)
}

// finalizeKVCacheCluster performs cleanup operations when a KVCacheCluster is deleted
func (r *KVCacheClusterReconciler) finalizeKVCacheCluster(ctx context.Context, kvcachecluster *cachev1alpha1.KVCacheCluster) error {
	log := log.FromContext(ctx)
	log.Info("Finalizing KVCacheCluster", "Name", kvcachecluster.Name)
	// Add any cleanup logic here
	return nil
}

// createOrUpdateStatefulSet creates or updates the StatefulSet for Memcached instances
func (r *KVCacheClusterReconciler) createOrUpdateStatefulSet(ctx context.Context, kvcachecluster *cachev1alpha1.KVCacheCluster) (*appsv1.StatefulSet, error) {
	log := log.FromContext(ctx)

	// Define the desired StatefulSet
	statefulSet := &appsv1.StatefulSet{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("%s-memcached", kvcachecluster.Name),
			Namespace: kvcachecluster.Namespace,
		},
		Spec: appsv1.StatefulSetSpec{
			Replicas: kvcachecluster.Spec.Replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"app": kvcachecluster.Name,
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						"app": kvcachecluster.Name,
					},
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{
							Name:  "memcached",
							Image: "memcached:1.6.23-alpine",
							Ports: []corev1.ContainerPort{
								{
									Name:          "memcached",
									ContainerPort: 11211,
								},
							},
							// Add resource limits if specified
							Resources: getContainerResources(kvcachecluster),
							Command: []string{
								"memcached",
								"-m", "64", // Memory limit in MB
								"-o", "modern",
								"-v",
							},
						},
					},
				},
			},
		},
	}

	// Set the KVCacheCluster instance as the owner and controller
	if err := controllerutil.SetControllerReference(kvcachecluster, statefulSet, r.Scheme); err != nil {
		return nil, err
	}

	// Create or update the StatefulSet
	found := &appsv1.StatefulSet{}
	err := r.Get(ctx, types.NamespacedName{Name: statefulSet.Name, Namespace: statefulSet.Namespace}, found)
	if err != nil && errors.IsNotFound(err) {
		log.Info("Creating a new StatefulSet", "StatefulSet.Namespace", statefulSet.Namespace, "StatefulSet.Name", statefulSet.Name)
		err = r.Create(ctx, statefulSet)
		if err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	} else {
		// Update existing StatefulSet
		log.Info("Updating existing StatefulSet", "StatefulSet.Namespace", statefulSet.Namespace, "StatefulSet.Name", statefulSet.Name)
		found.Spec = statefulSet.Spec
		err = r.Update(ctx, found)
		if err != nil {
			return nil, err
		}
		statefulSet = found
	}

	return statefulSet, nil
}

// createOrUpdateService creates or updates the Service for the Memcached cluster
func (r *KVCacheClusterReconciler) createOrUpdateService(ctx context.Context, kvcachecluster *cachev1alpha1.KVCacheCluster) (*corev1.Service, error) {
	log := log.FromContext(ctx)

	// Determine service type
	serviceType := corev1.ServiceTypeClusterIP
	if kvcachecluster.Spec.Network.ServiceType != "" {
		serviceType = corev1.ServiceType(kvcachecluster.Spec.Network.ServiceType)
	}

	// Determine service port
	servicePort := int32(11211)
	if kvcachecluster.Spec.Network.Port != 0 {
		servicePort = kvcachecluster.Spec.Network.Port
	}

	// Define the desired Service
	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("%s-memcached-service", kvcachecluster.Name),
			Namespace: kvcachecluster.Namespace,
		},
		Spec: corev1.ServiceSpec{
			Type: serviceType,
			Ports: []corev1.ServicePort{
				{
					Name:       "memcached",
					Port:       servicePort,
					TargetPort: intstr.FromInt(11211),
					Protocol:   corev1.ProtocolTCP,
				},
			},
			Selector: map[string]string{
				"app": kvcachecluster.Name,
			},
		},
	}

	// Set the KVCacheCluster instance as the owner and controller
	if err := controllerutil.SetControllerReference(kvcachecluster, service, r.Scheme); err != nil {
		return nil, err
	}

	// Create or update the Service
	found := &corev1.Service{}
	err := r.Get(ctx, types.NamespacedName{Name: service.Name, Namespace: service.Namespace}, found)
	if err != nil && errors.IsNotFound(err) {
		log.Info("Creating a new Service", "Service.Namespace", service.Namespace, "Service.Name", service.Name)
		err = r.Create(ctx, service)
		if err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	} else {
		// Update existing Service
		log.Info("Updating existing Service", "Service.Namespace", service.Namespace, "Service.Name", service.Name)
		found.Spec = service.Spec
		err = r.Update(ctx, found)
		if err != nil {
			return nil, err
		}
		service = found
	}

	return service, nil
}

// updateKVCacheClusterStatus updates the status of the KVCacheCluster
func (r *KVCacheClusterReconciler) updateKVCacheClusterStatus(ctx context.Context, kvcachecluster *cachev1alpha1.KVCacheCluster, statefulSet *appsv1.StatefulSet, service *corev1.Service) error {
	// Get the latest version of the KVCacheCluster
	found := &cachev1alpha1.KVCacheCluster{}
	err := r.Get(ctx, types.NamespacedName{Name: kvcachecluster.Name, Namespace: kvcachecluster.Namespace}, found)
	if err != nil {
		return err
	}

	// Update status fields
	found.Status.Replicas = *statefulSet.Spec.Replicas
	found.Status.ReadyReplicas = statefulSet.Status.ReadyReplicas
	found.Status.Phase = "Running"
	found.Status.Addresses = []string{fmt.Sprintf("%s.%s.svc.cluster.local:%d", service.Name, service.Namespace, service.Spec.Ports[0].Port)}

	// Update the status
	return r.Status().Update(ctx, found)
}

// getContainerResources returns resource requirements for the container
func getContainerResources(kvcachecluster *cachev1alpha1.KVCacheCluster) corev1.ResourceRequirements {
	// For now, return empty resources. In a real implementation, we would
	// parse the resources from the spec and convert them to corev1.ResourceRequirements
	return corev1.ResourceRequirements{}
}

// Finalizer name
const kvcacheFinalizer = "kvcache.example.com/finalizer"
