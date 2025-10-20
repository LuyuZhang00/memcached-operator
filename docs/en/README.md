# KV Cache Operator

The KV Cache Operator extends the memcached-operator to provide specialized caching capabilities for大模型 (large model) inference workloads. It addresses the痛点 (pain points) of KV Cache management in大模型 inference by providing distributed, managed caching with intelligent eviction policies.

## Features

- **Distributed Memcached Clusters**: Automatically manages Memcached StatefulSets for distributed caching
- **Custom Resources**: 
  - `KVCacheCluster`: Manages a cluster of Memcached instances
  - `KVCachePool`: Manages cache pools for different models or workloads
- **Intelligent Eviction Policies**: Supports LRU, LFU, and other eviction strategies
- **Monitoring Integration**: Built-in metrics collection and monitoring
- **Kubernetes Native**: Fully integrated with Kubernetes APIs and tooling

## Quick Start

### Install CRDs

```bash
make install
```

### Deploy the Operator

```bash
make deploy IMG=<your-image>
```

### Create a KVCacheCluster

```bash
kubectl apply -f config/samples/cache_v1alpha1_kvcachecluster.yaml
```

### Create a KVCachePool

```bash
kubectl apply -f config/samples/cache_v1alpha1_kvcachepool.yaml
```

## Custom Resources

### KVCacheCluster

The `KVCacheCluster` resource manages a cluster of Memcached instances:

```yaml
apiVersion: cache.example.com/v1alpha1
kind: KVCacheCluster
metadata:
  name: kvcachecluster-sample
spec:
  replicas: 3
  network:
    port: 11211
    serviceType: ClusterIP
  cachePolicy:
    eviction: lru
    ttl: 1h
    maxMemoryUsage: 80
  monitoring:
    enabled: true
    metricsPort: 9150
```

### KVCachePool

The `KVCachePool` resource manages cache pools for specific models or workloads:

```yaml
apiVersion: cache.example.com/v1alpha1
kind: KVCachePool
metadata:
  name: kvcachepool-sample
spec:
  clusterRef: kvcachecluster-sample
  size: 1000
  modelInfo:
    name: llama-3
    version: "70b"
    type: llm
  cacheConfig:
    evictionPolicy: lru
    ttl: 30m
    maxMemoryUsage: 90
```

## Integration with大模型 Frameworks

The KV Cache Operator can be integrated with popular大模型 inference frameworks:

### vLLM Integration

```python
from kvcache_client import KVCacheClient

# Initialize client
client = KVCacheClient(cluster_name="kvcachecluster-sample", namespace="default")

# Store KV cache
client.store("request-123", kv_tensor_data, ttl=3600)

# Retrieve KV cache
kv_tensor_data = client.retrieve("request-123")
```

## Development

### Build and Run Locally

```bash
make build
make run
```

### Run Tests

```bash
make test
```

### Generate Code and Manifests

```bash
make generate
make manifests
```

## Architecture

The KV Cache Operator follows the standard Kubernetes operator pattern:

1. **Custom Resources**: Define the desired state of KV Cache clusters and pools
2. **Controllers**: Reconcile the actual state with the desired state
3. **Cache Management**: Provide client libraries for interacting with the cache
4. **Monitoring**: Collect and expose metrics for observability

## Contributing

Contributions are welcome! Please see the [CONTRIBUTING.md](CONTRIBUTING.md) file for more information.