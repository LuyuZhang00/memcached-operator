# KV缓存操作器

KV缓存操作器扩展了memcached-operator，为大模型推理工作负载提供专门的缓存功能。它通过提供分布式、托管的缓存和智能驱逐策略，解决了大模型推理中KV缓存管理的痛点。

## 功能特性

- **分布式Memcached集群**：自动管理Memcached StatefulSet以实现分布式缓存
- **自定义资源**：
  - `KVCacheCluster`：管理Memcached实例集群
  - `KVCachePool`：管理不同模型或工作负载的缓存池
- **智能驱逐策略**：支持LRU、LFU和其他驱逐策略
- **监控集成**：内置指标收集和监控
- **Kubernetes原生**：完全集成Kubernetes API和工具

## 快速开始

### 安装CRD

```bash
make install
```

### 部署操作器

```bash
make deploy IMG=<your-image>
```

### 创建KVCacheCluster

```bash
kubectl apply -f config/samples/cache_v1alpha1_kvcachecluster.yaml
```

### 创建KVCachePool

```bash
kubectl apply -f config/samples/cache_v1alpha1_kvcachepool.yaml
```

## 自定义资源

### KVCacheCluster

`KVCacheCluster`资源管理Memcached实例集群：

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

`KVCachePool`资源管理特定模型或工作负载的缓存池：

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

## 与大模型框架集成

KV缓存操作器可以与流行的大模型推理框架集成：

### vLLM集成

```python
from kvcache_client import KVCacheClient

# 初始化客户端
client = KVCacheClient(cluster_name="kvcachecluster-sample", namespace="default")

# 存储KV缓存
client.store("request-123", kv_tensor_data, ttl=3600)

# 检索KV缓存
kv_tensor_data = client.retrieve("request-123")
```

## 开发

### 本地构建和运行

```bash
make build
make run
```

### 运行测试

```bash
make test
```

### 生成代码和清单

```bash
make generate
make manifests
```

## 架构

KV缓存操作器遵循标准的Kubernetes操作器模式：

1. **自定义资源**：定义KV缓存集群和池的期望状态
2. **控制器**：协调实际状态与期望状态
3. **缓存管理**：提供与缓存交互的客户端库
4. **监控**：收集和暴露指标以实现可观察性

## 贡献

欢迎贡献！请查看[CONTRIBUTING.md](CONTRIBUTING.md)文件了解更多信息。