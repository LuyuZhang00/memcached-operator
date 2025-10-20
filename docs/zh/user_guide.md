# KV缓存操作器用户指南

## 概述

KV缓存操作器是一个Kubernetes原生的操作器，专门用于管理大模型推理工作负载中的KV缓存。它通过提供分布式、托管的缓存解决方案来解决大模型推理中的内存管理和缓存效率问题。

## 快速入门

### 前提条件

1. Kubernetes集群 (v1.11.3+)
2. kubectl命令行工具
3. Docker (用于构建和推送镜像)
4. Go语言环境 (v1.24.0+)

### 安装步骤

1. **克隆项目仓库**
   ```bash
   git clone <repository-url>
   cd memcached-operator
   ```

2. **安装CRD**
   ```bash
   make install
   ```

3. **构建和部署操作器**
   ```bash
   make docker-build docker-push IMG=<your-registry>/kvcache-operator:tag
   make deploy IMG=<your-registry>/kvcache-operator:tag
   ```

4. **验证部署**
   ```bash
   kubectl get pods -n memcached-operator-system
   ```

### 创建第一个KV缓存集群

创建一个简单的KVCacheCluster资源：

```yaml
apiVersion: cache.example.com/v1alpha1
kind: KVCacheCluster
metadata:
  name: my-kvcache-cluster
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

应用配置：
```bash
kubectl apply -f my-kvcache-cluster.yaml
```

## 核心概念

### KVCacheCluster

KVCacheCluster是管理Memcached实例集群的自定义资源。它自动创建和管理一个Memcached StatefulSet，提供分布式缓存功能。

主要特性：
- 自动扩缩容
- 网络配置管理
- 缓存策略配置
- 健康监控

### KVCachePool

KVCachePool是为特定模型或工作负载管理缓存池的自定义资源。它引用KVCacheCluster资源，提供模型特定的缓存配置。

主要特性：
- 模型特定配置
- 池级别指标
- 资源隔离

## 配置详解

### KVCacheCluster配置

```yaml
apiVersion: cache.example.com/v1alpha1
kind: KVCacheCluster
metadata:
  name: example-cluster
spec:
  # 副本数量
  replicas: 5
  
  # 资源配置
  resources:
    requests:
      memory: "4Gi"
      cpu: "2"
    limits:
      memory: "8Gi"
      cpu: "4"
  
  # 网络配置
  network:
    port: 11211
    serviceType: ClusterIP
  
  # 缓存策略
  cachePolicy:
    eviction: lru  # 驱逐策略: lru, lfu, fifo
    ttl: 2h        # 生存时间
    maxMemoryUsage: 80  # 最大内存使用率(%)
  
  # 监控配置
  monitoring:
    enabled: true
    metricsPort: 9150
```

### KVCachePool配置

```yaml
apiVersion: cache.example.com/v1alpha1
kind: KVCachePool
metadata:
  name: example-pool
spec:
  # 引用的集群
  clusterRef: example-cluster
  
  # 池大小
  size: 10000
  
  # 模型信息
  modelInfo:
    name: LLaMA-2
    version: "70B"
    type: llm
  
  # 缓存配置
  cacheConfig:
    evictionPolicy: lru
    ttl: 1h
    maxMemoryUsage: 90
```

## 日常操作

### 查看资源状态

```bash
# 查看KV缓存集群
kubectl get kvcacheclusters

# 查看KV缓存池
kubectl get kvcachepools

# 查看详细信息
kubectl describe kvcachecluster my-cluster
kubectl describe kvcachepool my-pool
```

### 扩缩容操作

```bash
# 扩容集群
kubectl patch kvcachecluster my-cluster -p '{"spec":{"replicas":7}}' --type=merge

# 缩容集群
kubectl patch kvcachecluster my-cluster -p '{"spec":{"replicas":3}}' --type=merge
```

### 更新配置

```bash
# 更新缓存策略
kubectl patch kvcachecluster my-cluster -p '{"spec":{"cachePolicy":{"ttl":"3h"}}}' --type=merge
```

## 客户端集成

### Python客户端示例

```python
from kvcache_client import KVCacheClient

# 初始化客户端
client = KVCacheClient(
    cluster_name="my-cluster",
    namespace="default"
)

# 存储缓存条目
request_id = "req-12345"
kv_data = b"serialized_tensor_data"
client.store(request_id, kv_data, ttl=3600)

# 检索缓存条目
retrieved_data = client.retrieve(request_id)
if retrieved_data:
    print(f"检索到 {len(retrieved_data)} 字节数据")

# 删除缓存条目
client.delete(request_id)
```

### 与vLLM集成

```python
# vLLM配置
class VLLMConfig:
    def __init__(self):
        self.kv_cache_backend = "kubernetes"
        self.kubernetes_kv_cache_config = {
            "cluster_name": "my-cluster",
            "namespace": "default",
            "pool_name": "vllm-pool",
            "eviction_policy": "lru"
        }
```

## 监控和指标

### 访问指标

如果启用了监控，可以通过以下方式访问指标：

```bash
# 端口转发
kubectl port-forward service/my-cluster-memcached-service 9150:9150

# 访问指标
curl http://localhost:9150/metrics
```

### 关键指标

1. **缓存命中率** - 衡量缓存效率
2. **内存使用率** - 监控资源消耗
3. **请求延迟** - 评估性能
4. **错误率** - 监控系统健康

## 故障排除

### 常见问题

1. **资源不足**
   - 检查Pod状态：`kubectl describe pod <pod-name>`
   - 调整资源请求和限制

2. **连接问题**
   - 检查服务状态：`kubectl get svc`
   - 验证网络策略

3. **缓存性能问题**
   - 检查驱逐策略
   - 调整TTL设置

### 日志查看

```bash
# 查看操作器日志
kubectl logs -n memcached-operator-system deployment/memcached-operator-controller-manager

# 查看Memcached实例日志
kubectl logs -l app=my-cluster
```

## 安全配置

### RBAC配置

```yaml
# 为用户创建角色绑定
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

### 网络策略

```yaml
# 限制对缓存集群的访问
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: kvcache-network-policy
spec:
  podSelector:
    matchLabels:
      app: my-cluster
  ingress:
  - from:
    - podSelector:
        matchLabels:
          app: my-inference-service
    ports:
    - protocol: TCP
      port: 11211
```

## 升级和维护

### 操作器升级

```bash
# 升级到新版本
make docker-build docker-push IMG=<your-registry>/kvcache-operator:new-tag
make deploy IMG=<your-registry>/kvcache-operator:new-tag
```

### 备份和恢复

```bash
# 备份资源配置
kubectl get kvcachecluster my-cluster -o yaml > my-cluster-backup.yaml

# 恢复资源配置
kubectl apply -f my-cluster-backup.yaml
```

## 性能调优

### 资源优化

1. **内存分配**：根据工作负载调整内存请求和限制
2. **CPU分配**：为高并发场景分配足够CPU资源
3. **存储优化**：使用高性能存储类

### 缓存策略优化

1. **驱逐策略**：根据访问模式选择LRU或LFU
2. **TTL设置**：平衡缓存命中率和内存使用
3. **预取策略**：对可预测的工作负载启用预取

## 最佳实践总结

1. **合理规划资源**：根据实际负载调整副本数量和资源配置
2. **监控关键指标**：持续监控缓存命中率和性能指标
3. **安全配置**：使用RBAC和网络策略保护缓存资源
4. **定期维护**：执行定期备份和版本升级
5. **性能调优**：根据工作负载特点优化缓存策略