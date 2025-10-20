# KV缓存操作器使用示例

本文档提供了如何将KV缓存操作器用于大模型推理工作负载的实际示例。

## 示例1：基本KVCacheCluster部署

创建一个包含3个Memcached实例的基本KVCacheCluster：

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

应用配置：

```bash
kubectl apply -f basic-kvcache-cluster.yaml
```

检查状态：

```bash
kubectl get kvcacheclusters
kubectl describe kvcachecluster basic-kvcache-cluster
```

## 示例2：启用监控的高级KVCacheCluster

创建一个启用监控的KVCacheCluster：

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

## 示例3：特定模型的KVCachePool

为特定大模型创建KVCachePool：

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

## 示例4：Python客户端集成

与KV缓存操作器集成的Python代码示例：

```python
import time
from kvcache_client import KVCacheClient

# 初始化客户端
client = KVCacheClient(
    cluster_name="monitored-kvcache-cluster",
    namespace="default"
)

# 存储KV缓存条目
request_id = "req-12345"
kv_data = b"serialized_kv_tensor_data"
client.store(request_id, kv_data, ttl=3600)  # 1小时TTL

# 检索KV缓存条目
retrieved_data = client.retrieve(request_id)
if retrieved_data:
    print(f"为请求{request_id}检索到{len(retrieved_data)}字节")
else:
    print(f"未找到请求{request_id}的缓存条目")

# 删除KV缓存条目
client.delete(request_id)

# 获取集群信息
cluster_info = client.get_cluster_info()
print(f"集群{cluster_info.name}有{cluster_info.ready_replicas}/{cluster_info.replicas}个就绪副本")
```

## 示例5：扩缩容操作

扩容KVCacheCluster：

```bash
kubectl patch kvcachecluster monitored-kvcache-cluster -p '{"spec":{"replicas":7}}' --type=merge
```

缩容KVCacheCluster：

```bash
kubectl patch kvcachecluster monitored-kvcache-cluster -p '{"spec":{"replicas":3}}' --type=merge
```

## 示例6：监控和指标

如果启用了监控，您可以从指标端点访问指标：

```bash
# 端口转发指标服务
kubectl port-forward service/monitored-kvcache-cluster-memcached-service 9150:9150

# 访问指标
curl http://localhost:9150/metrics
```

## 示例7：RBAC配置

为用户创建角色绑定以管理KVCacheCluster：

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

## 故障排除

### 检查操作器日志

```bash
kubectl logs -n memcached-operator-system deployment/memcached-operator-controller-manager
```

### 检查CRD状态

```bash
kubectl get crd kvcacheclusters.cache.example.com
kubectl get crd kvcachepools.cache.example.com
```

### 检查资源状态

```bash
kubectl get kvcacheclusters -o wide
kubectl get kvcachepools -o wide
```

## 最佳实践

1. **资源管理**：为Memcached实例设置适当的资源限制
2. **驱逐策略**：根据工作负载模式选择驱逐策略
3. **监控**：为生产部署启用监控
4. **安全**：使用RBAC控制对KV缓存资源的访问
5. **备份**：为关键缓存数据实施备份策略