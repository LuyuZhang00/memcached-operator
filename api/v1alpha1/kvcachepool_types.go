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

// KVCachePoolSpec defines the desired state of KVCachePool
type KVCachePoolSpec struct {
	// ClusterRef is the reference to the KVCacheCluster
	// +optional
	ClusterRef string `json:"clusterRef,omitempty"`

	// Size is the size of the pool
	// +optional
	Size *int32 `json:"size,omitempty"`

	// ModelInfo contains model information
	// +optional
	ModelInfo ModelInfo `json:"modelInfo,omitempty"`

	// CacheConfig contains cache configuration
	// +optional
	CacheConfig CacheConfig `json:"cacheConfig,omitempty"`
}

// ModelInfo contains model information
type ModelInfo struct {
	// Name is the model name
	// +optional
	Name string `json:"name,omitempty"`

	// Version is the model version
	// +optional
	Version string `json:"version,omitempty"`

	// Type is the model type
	// +optional
	Type string `json:"type,omitempty"`
}

// CacheConfig contains cache configuration
type CacheConfig struct {
	// EvictionPolicy is the eviction policy for this pool
	// +optional
	EvictionPolicy string `json:"evictionPolicy,omitempty"`

	// TTL is the time-to-live for cache entries in this pool
	// +optional
	TTL *metav1.Duration `json:"ttl,omitempty"`

	// MaxMemoryUsage is the maximum memory usage for this pool
	// +optional
	MaxMemoryUsage *int32 `json:"maxMemoryUsage,omitempty"`
}

// KVCachePoolStatus defines the observed state of KVCachePool
type KVCachePoolStatus struct {
	// Phase represents the current phase of the pool
	// +optional
	Phase string `json:"phase,omitempty"`

	// Usage contains usage information
	// +optional
	Usage CacheUsage `json:"usage,omitempty"`

	// Stats contains statistics
	// +optional
	Stats CacheStats `json:"stats,omitempty"`

	// Conditions represent the current state of the pool
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// CacheUsage contains usage information
type CacheUsage struct {
	// CurrentSize is the current size of the pool
	// +optional
	CurrentSize int64 `json:"currentSize,omitempty"`

	// MaxSize is the maximum size of the pool
	// +optional
	MaxSize int64 `json:"maxSize,omitempty"`

	// Utilization is the utilization percentage (stored as string to avoid float issues)
	// +optional
	Utilization string `json:"utilization,omitempty"`
}

// CacheStats contains statistics
type CacheStats struct {
	// HitCount is the number of cache hits
	// +optional
	HitCount int64 `json:"hitCount,omitempty"`

	// MissCount is the number of cache misses
	// +optional
	MissCount int64 `json:"missCount,omitempty"`

	// EvictionCount is the number of evictions
	// +optional
	EvictionCount int64 `json:"evictionCount,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Cluster",type="string",JSONPath=".spec.clusterRef"
// +kubebuilder:printcolumn:name="Phase",type="string",JSONPath=".status.phase"

// KVCachePool is the Schema for the kvcachepools API
type KVCachePool struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   KVCachePoolSpec   `json:"spec,omitempty"`
	Status KVCachePoolStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// KVCachePoolList contains a list of KVCachePool
type KVCachePoolList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []KVCachePool `json:"items"`
}

func init() {
	SchemeBuilder.Register(&KVCachePool{}, &KVCachePoolList{})
}
