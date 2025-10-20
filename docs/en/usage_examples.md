# KV Cache Operator Usage Examples

This document provides practical examples of how to use the KV Cache Operator for大模型 inference workloads.

## Example 1: Basic KVCacheCluster Deployment

Create a basic KVCacheCluster with 3 Memcached instances:

```yaml
apiVersion: cache.example.com/v1alpha1
kind: KVCacheCluster
metadata:
  name: basic-kvcache-cluster
  namespace: default
spec:
  replicas: 3
  network:
    port: 11211
    serviceType: ClusterIP
  cachePolicy:
    eviction: lru
    ttl: 1h
```

Apply the configuration:

```bash
kubectl apply -f basic-kvcache-cluster.yaml
```

Check the status:

```bash
kubectl get kvcacheclusters
kubectl describe kvcachecluster basic-kvcache-cluster
```

## Example 2: Advanced KVCacheCluster with Monitoring

Create a KVCacheCluster with monitoring enabled:

```yaml
apiVersion: cache.example.com/v1alpha1
kind: KVCacheCluster
metadata:
  name: monitored-kvcache-cluster
  namespace: default
spec:
  replicas: 5
  network:
    port: 11211
    serviceType: ClusterIP
  cachePolicy:
    eviction: lfu
    ttl: 30m
    maxMemoryUsage: 75
  monitoring:
    enabled: true
    metricsPort: 9150
```

## Example 3: KVCachePool for Specific Model

Create a KVCachePool for a specific大模型:

```yaml
apiVersion: cache.example.com/v1alpha1
kind: KVCachePool
metadata:
  name: llama3-kvcache-pool
  namespace: default
spec:
  clusterRef: monitored-kvcache-cluster
  size: 5000
  modelInfo:
    name: LLaMA-3
    version: "70B"
    type: llm
  cacheConfig:
    evictionPolicy: lru
    ttl: 45m
    maxMemoryUsage: 85
```

## Example 4: Python Client Integration

Example Python code to integrate with the KV Cache Operator:

```python
import time
from kvcache_client import KVCacheClient

# Initialize the client
client = KVCacheClient(
    cluster_name="monitored-kvcache-cluster",
    namespace="default"
)

# Store a KV cache entry
request_id = "req-12345"
kv_data = b"serialized_kv_tensor_data"
client.store(request_id, kv_data, ttl=3600)  # 1 hour TTL

# Retrieve a KV cache entry
retrieved_data = client.retrieve(request_id)
if retrieved_data:
    print(f"Retrieved {len(retrieved_data)} bytes for request {request_id}")
else:
    print(f"No cache entry found for request {request_id}")

# Delete a KV cache entry
client.delete(request_id)

# Get cluster information
cluster_info = client.get_cluster_info()
print(f"Cluster {cluster_info.name} has {cluster_info.ready_replicas}/{cluster_info.replicas} ready replicas")
```

## Example 5: Scaling Operations

Scale up a KVCacheCluster:

```bash
kubectl patch kvcachecluster monitored-kvcache-cluster -p '{"spec":{"replicas":7}}' --type=merge
```

Scale down a KVCacheCluster:

```bash
kubectl patch kvcachecluster monitored-kvcache-cluster -p '{"spec":{"replicas":3}}' --type=merge
```

## Example 6: Monitoring and Metrics

If monitoring is enabled, you can access metrics from the metrics endpoint:

```bash
# Port forward the metrics service
kubectl port-forward service/monitored-kvcache-cluster-memcached-service 9150:9150

# Access metrics
curl http://localhost:9150/metrics
```

## Example 7: RBAC Configuration

Create a role binding for a user to manage KVCacheClusters:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: kvcache-editor
  namespace: default
subjects:
- kind: User
  name: alice
  apiGroup: rbac.authorization.k8s.io
roleRef:
  kind: ClusterRole
  name: kvcachecluster-editor-role
  apiGroup: rbac.authorization.k8s.io
```

## Troubleshooting

### Check Operator Logs

```bash
kubectl logs -n memcached-operator-system deployment/memcached-operator-controller-manager
```

### Check CRD Status

```bash
kubectl get crd kvcacheclusters.cache.example.com
kubectl get crd kvcachepools.cache.example.com
```

### Check Resource Status

```bash
kubectl get kvcacheclusters -o wide
kubectl get kvcachepools -o wide
```

## Best Practices

1. **Resource Management**: Set appropriate resource limits for your Memcached instances
2. **Eviction Policies**: Choose eviction policies based on your workload patterns
3. **Monitoring**: Enable monitoring for production deployments
4. **Security**: Use RBAC to control access to KV Cache resources
5. **Backup**: Implement backup strategies for critical cache data