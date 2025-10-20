# KV缓存操作器最佳实践

## 资源规划和配置

### 副本数量规划

1. **初始部署**：从小规模开始（3-5个副本）
2. **生产环境**：根据并发请求数和可用性要求确定副本数
3. **高可用性**：奇数个副本以避免脑裂问题

```yaml
# 推荐的副本配置
spec:
  replicas: 5  # 生产环境推荐
```

### 资源请求和限制

合理设置资源请求和限制以确保稳定性和性能：

```yaml
spec:
  resources:
    requests:
      memory: "4Gi"
      cpu: "2"
    limits:
      memory: "8Gi"
      cpu: "4"
```

**最佳实践**：
- 请求值应基于实际使用情况
- 限制值应留有余量以应对峰值
- 定期监控资源使用情况并调整

### 存储配置

```yaml
spec:
  storage:
    size: "50Gi"
    storageClassName: "fast-ssd"
```

**建议**：
- 使用高性能存储类
- 根据缓存数据量规划存储大小
- 考虑存储的持久化需求

## 缓存策略优化

### 驱逐策略选择

1. **LRU（最近最少使用）**：适用于访问模式相对均匀的场景
2. **LFU（最不经常使用）**：适用于有明显热点数据的场景
3. **FIFO（先进先出）**：适用于简单场景

```yaml
spec:
  cachePolicy:
    eviction: "lru"  # 根据工作负载选择
```

### TTL（生存时间）设置

```yaml
spec:
  cachePolicy:
    ttl: "2h"  # 根据数据更新频率设置
```

**指导原则**：
- 频繁更新的数据设置较短TTL
- 相对静态的数据设置较长TTL
- 平衡缓存命中率和数据新鲜度

### 内存使用率控制

```yaml
spec:
  cachePolicy:
    maxMemoryUsage: 85  # 预留15%内存用于系统操作
```

## 网络和安全配置

### 服务类型选择

```yaml
spec:
  network:
    serviceType: "ClusterIP"  # 内部访问推荐
    # 或 "LoadBalancer"  # 外部访问需要时
```

### 网络策略

```yaml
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
    - namespaceSelector:
        matchLabels:
          name: inference-namespace
    ports:
    - protocol: TCP
      port: 11211
```

### RBAC配置

为不同角色配置适当的权限：

```yaml
# 管理员角色
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: kvcache-admin
subjects:
- kind: User
  name: admin-user
roleRef:
  kind: ClusterRole
  name: kvcachecluster-admin-role
  apiGroup: rbac.authorization.k8s.io

# 开发者角色
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: kvcache-developer
subjects:
- kind: User
  name: dev-user
roleRef:
  kind: ClusterRole
  name: kvcachecluster-editor-role
  apiGroup: rbac.authorization.k8s.io
```

## 监控和告警

### 关键指标监控

1. **缓存命中率**：应保持在90%以上
2. **内存使用率**：避免超过90%
3. **请求延迟**：保持在可接受范围内
4. **错误率**：应接近0%

### Prometheus告警规则

```yaml
# 缓存命中率过低告警
- alert: LowCacheHitRate
  expr: kvcache_hit_rate < 0.8
  for: 5m
  labels:
    severity: warning
  annotations:
    summary: "缓存命中率过低"
    description: "KV缓存 {{ $labels.cluster }} 的命中率低于80%"

# 内存使用率过高告警
- alert: HighMemoryUsage
  expr: kvcache_memory_usage > 90
  for: 2m
  labels:
    severity: critical
  annotations:
    summary: "内存使用率过高"
    description: "KV缓存 {{ $labels.cluster }} 的内存使用率超过90%"
```

## 性能优化

### 连接池配置

在客户端配置适当的连接池大小：

```python
# Python客户端连接池配置
client = KVCacheClient(
    cluster_name="my-cluster",
    namespace="default",
    connection_pool_size=50  # 根据并发需求调整
)
```

### 批处理操作

尽可能使用批处理操作以提高效率：

```python
# 批量存储
items = [("key1", b"data1"), ("key2", b"data2")]
client.batch_store(items, ttl=3600)

# 批量检索
keys = ["key1", "key2", "key3"]
results = client.batch_retrieve(keys)
```

### 本地缓存层

对于高频访问的数据，考虑添加本地缓存层：

```python
class CachedKVCacheClient(KVCacheClient):
    def __init__(self, *args, local_cache_size=1000, **kwargs):
        super().__init__(*args, **kwargs)
        self.local_cache = LRUCache(maxsize=local_cache_size)
```

## 扩展和维护

### 水平扩展

根据负载情况动态调整副本数量：

```bash
# 基于指标的自动扩缩容
kubectl autoscale kvcachecluster my-cluster --cpu-percent=70 --min=3 --max=10
```

### 版本升级

1. **蓝绿部署**：创建新版本集群并逐步迁移
2. **滚动更新**：配置适当的更新策略

```yaml
spec:
  updateStrategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 1
      maxSurge: 1
```

### 备份和灾难恢复

```bash
# 定期备份配置
kubectl get kvcachecluster my-cluster -o yaml > backup/my-cluster-$(date +%Y%m%d).yaml

# 备份脚本示例
#!/bin/bash
DATE=$(date +%Y%m%d)
kubectl get kvcachecluster -o yaml > backups/kvcacheclusters-$DATE.yaml
kubectl get kvcachepool -o yaml > backups/kvcachepools-$DATE.yaml
```

## 故障排除

### 常见问题和解决方案

1. **Pod无法启动**
   - 检查资源配额
   - 验证存储类可用性
   - 查看事件日志：`kubectl describe pod <pod-name>`

2. **性能下降**
   - 检查资源使用情况
   - 分析缓存命中率
   - 调整驱逐策略

3. **连接超时**
   - 检查网络策略
   - 验证服务配置
   - 查看客户端连接池配置

### 日志分析

```bash
# 查看操作器日志
kubectl logs -n memcached-operator-system deployment/memcached-operator-controller-manager

# 查看Memcached实例日志
kubectl logs -l app=my-cluster --tail=100

# 实时监控日志
kubectl logs -l app=my-cluster -f
```

## 安全最佳实践

### 访问控制

1. **最小权限原则**：只授予必要的权限
2. **定期审计**：检查和清理不必要的权限
3. **多因素认证**：对管理员账户启用MFA

### 数据保护

1. **传输加密**：使用TLS加密客户端通信
2. **数据备份**：定期备份重要缓存数据
3. **访问日志**：记录所有缓存访问操作

### 网络安全

1. **网络隔离**：使用网络策略限制访问
2. **服务网格**：在服务网格中部署缓存集群
3. **防火墙规则**：配置适当的防火墙规则

## 监控和可观测性

### 指标收集

确保启用并正确配置监控：

```yaml
spec:
  monitoring:
    enabled: true
    metricsPort: 9150
```

### 日志管理

1. **结构化日志**：使用统一的日志格式
2. **日志轮转**：配置适当的日志轮转策略
3. **集中式日志**：将日志收集到集中式日志系统

### 分布式追踪

在客户端集成分布式追踪：

```python
# 添加追踪上下文
with tracer.start_span("kv_cache_operation"):
    client.store(key, value)
```

## 成本优化

### 资源优化

1. **右 sizing**：定期审查和调整资源配置
2. **自动扩缩容**：根据实际负载动态调整资源
3. **Spot实例**：在允许的情况下使用Spot实例

### 存储优化

1. **数据压缩**：对大对象启用压缩
2. **分层存储**：根据访问频率使用不同存储类型
3. **数据清理**：定期清理过期和无用数据

## 总结

通过遵循这些最佳实践，您可以确保KV缓存操作器在生产环境中稳定、高效地运行。记住要：

1. **持续监控**：建立完善的监控和告警体系
2. **定期审查**：定期审查配置和性能
3. **渐进优化**：逐步优化而非一次性大幅调整
4. **文档记录**：记录所有重要的配置和变更
5. **团队培训**：确保团队成员了解最佳实践