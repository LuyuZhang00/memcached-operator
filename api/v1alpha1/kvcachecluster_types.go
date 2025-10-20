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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// KVCacheClusterSpec defines the desired state of KVCacheCluster
type KVCacheClusterSpec struct {
	// Replicas is the desired number of cache instances
	// +optional
	Replicas *int32 `json:"replicas,omitempty"`

	// Resources defines the resource requirements for each cache instance
	// +optional
	// Resources corev1.ResourceRequirements `json:"resources,omitempty"`

	// CachePolicy defines the caching policy configuration
	// +optional
	CachePolicy CachePolicySpec `json:"cachePolicy,omitempty"`

	// Network defines the network configuration
	// +optional
	Network NetworkSpec `json:"network,omitempty"`

	// Storage defines the storage configuration
	// +optional
	Storage StorageSpec `json:"storage,omitempty"`

	// Monitoring defines the monitoring configuration
	// +optional
	Monitoring MonitoringSpec `json:"monitoring,omitempty"`
}

// CachePolicySpec defines the cache policy configuration
type CachePolicySpec struct {
	// Eviction defines the eviction policy (lru, lfu, fifo)
	// +optional
	Eviction string `json:"eviction,omitempty"`

	// TTL defines the time-to-live for cache entries
	// +optional
	TTL *metav1.Duration `json:"ttl,omitempty"`

	// MaxMemoryUsage defines the maximum memory usage percentage
	// +optional
	MaxMemoryUsage *int32 `json:"maxMemoryUsage,omitempty"`

	// Prefetch defines the prefetch configuration
	// +optional
	Prefetch PrefetchSpec `json:"prefetch,omitempty"`
}

// PrefetchSpec defines the prefetch configuration
type PrefetchSpec struct {
	// Enabled enables prefetching
	// +optional
	Enabled bool `json:"enabled,omitempty"`

	// Pattern defines the key pattern for prefetching
	// +optional
	Pattern string `json:"pattern,omitempty"`

	// Count defines the number of entries to prefetch
	// +optional
	Count *int32 `json:"count,omitempty"`
}

// NetworkSpec defines the network configuration
type NetworkSpec struct {
	// Port defines the service port
	// +optional
	Port int32 `json:"port,omitempty"`

	// ServiceType defines the Kubernetes service type (ClusterIP, NodePort, LoadBalancer)
	// +optional
	ServiceType string `json:"serviceType,omitempty"`
}

// StorageSpec defines the storage configuration
type StorageSpec struct {
	// Size defines the storage size in string format (e.g., "10Gi")
	// +optional
	Size string `json:"size,omitempty"`

	// StorageClassName defines the storage class name
	// +optional
	StorageClassName string `json:"storageClassName,omitempty"`
}

// MonitoringSpec defines the monitoring configuration
type MonitoringSpec struct {
	// Enabled enables monitoring
	// +optional
	Enabled bool `json:"enabled,omitempty"`

	// MetricsPort defines the metrics port
	// +optional
	MetricsPort int32 `json:"metricsPort,omitempty"`
}

// KVCacheClusterStatus defines the observed state of KVCacheCluster
type KVCacheClusterStatus struct {
	// Phase represents the current phase of the cluster
	// +optional
	Phase string `json:"phase,omitempty"`

	// ReadyReplicas is the number of ready replicas
	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`

	// Replicas is the total number of replicas
	// +optional
	Replicas int32 `json:"replicas,omitempty"`

	// Addresses are the cluster addresses
	// +optional
	Addresses []string `json:"addresses,omitempty"`

	// Metrics contains cache metrics
	// +optional
	Metrics CacheMetrics `json:"metrics,omitempty"`

	// Conditions represent the current state of the cluster
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// CacheMetrics defines cache metrics
type CacheMetrics struct {
	// HitRate is the cache hit rate (stored as string to avoid float issues)
	// +optional
	HitRate string `json:"hitRate,omitempty"`

	// MemoryUsage is the current memory usage
	// +optional
	MemoryUsage int64 `json:"memoryUsage,omitempty"`

	// RequestCount is the total number of requests
	// +optional
	RequestCount int64 `json:"requestCount,omitempty"`

	// ErrorCount is the total number of errors
	// +optional
	ErrorCount int64 `json:"errorCount,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Replicas",type="integer",JSONPath=".spec.replicas"
// +kubebuilder:printcolumn:name="Ready",type="integer",JSONPath=".status.readyReplicas"
// +kubebuilder:printcolumn:name="Phase",type="string",JSONPath=".status.phase"

// KVCacheCluster is the Schema for the kvcacheclusters API
type KVCacheCluster struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   KVCacheClusterSpec   `json:"spec,omitempty"`
	Status KVCacheClusterStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// KVCacheClusterList contains a list of KVCacheCluster
type KVCacheClusterList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []KVCacheCluster `json:"items"`
}

func init() {
	SchemeBuilder.Register(&KVCacheCluster{}, &KVCacheClusterList{})
}
