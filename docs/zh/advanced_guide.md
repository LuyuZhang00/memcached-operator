# KV缓存操作器高级使用指南

## 多集群管理

### 跨环境部署

在不同环境中部署KV缓存集群：

```yaml
# 开发环境
apiVersion: cache.example.com/v1alpha1
kind: KVCacheCluster
metadata:
  name: dev-kvcache-cluster
  namespace: dev
spec:
  replicas: 2
  resources:
    requests:
      memory: "1Gi"
      cpu: "0.5"
    limits:
      memory: "2Gi"
      cpu: "1"

---
# 生产环境
apiVersion: cache.example.com/v1alpha1
kind: KVCacheCluster
metadata:
  name: prod-kvcache-cluster
  namespace: prod
spec:
  replicas: 10
  resources:
    requests:
      memory: "8Gi"
      cpu: "4"
    limits:
      memory: "16Gi"
      cpu: "8"
```

### 集群联邦

管理多个地理位置分散的缓存集群：

```yaml
# 区域A集群
apiVersion: cache.example.com/v1alpha1
kind: KVCacheCluster
metadata:
  name: region-a-cluster
  namespace: caching
spec:
  replicas: 5
  network:
    serviceType: LoadBalancer

---
# 区域B集群
apiVersion: cache.example.com/v1alpha1
kind: KVCacheCluster
metadata:
  name: region-b-cluster
  namespace: caching
spec:
  replicas: 5
  network:
    serviceType: LoadBalancer
```

## 自定义驱逐策略

### 实现自定义驱逐策略

```go
// 自定义驱逐策略示例
type CustomEvictionPolicy struct {
    // 自定义参数
    WeightFactor float64
}

func (p *CustomEvictionPolicy) Name() string {
    return "custom"
}

func (p *CustomEvictionPolicy) ShouldEvict(item *CacheItem) bool {
    // 基于权重和访问频率的自定义驱逐逻辑
    return item.Weight < p.WeightFactor && item.AccessCount < 10
}

func (p *CustomEvictionPolicy) SelectForEviction(items []*CacheItem, limit int) []*CacheItem {
    // 按自定义权重排序
    sort.Slice(items, func(i, j int) bool {
        return items[i].Weight < items[j].Weight
    })
    
    if len(items) <= limit {
        return items
    }
    return items[:limit]
}
```

### 注册自定义策略

```go
// 在控制器中注册自定义策略
func (r *KVCacheClusterReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    // ... 其他代码 ...
    
    // 注册自定义驱逐策略
    evictionManager.RegisterPolicy("custom", &CustomEvictionPolicy{WeightFactor: 0.5})
    
    // ... 其他代码 ...
}
```

## 高级监控配置

### 自定义指标

```yaml
# 自定义Prometheus指标配置
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: kvcache-monitor
  namespace: monitoring
spec:
  selector:
    matchLabels:
      app: kvcache-metrics
  endpoints:
  - port: metrics
    interval: 30s
    path: /metrics
  namespaceSelector:
    matchNames:
    - default
```

### 告警规则

```yaml
# 高级告警规则
apiVersion: monitoring.coreos.com/v1
kind: PrometheusRule
metadata:
  name: kvcache-rules
  namespace: monitoring
spec:
  groups:
  - name: kvcache.rules
    rules:
    # 缓存命中率趋势告警
    - alert: CacheHitRateDeclining
      expr: rate(kvcache_hits[5m]) / rate(kvcache_requests[5m]) < 0.7
      for: 10m
      labels:
        severity: warning
      annotations:
        summary: "缓存命中率下降"
        description: "KV缓存命中率持续下降，可能需要调整策略"
    
    # 内存碎片化告警
    - alert: HighMemoryFragmentation
      expr: kvcache_memory_fragmentation > 0.3
      for: 5m
      labels:
        severity: warning
      annotations:
        summary: "内存碎片化严重"
        description: "KV缓存内存碎片化超过30%，建议重启实例"
```

## 性能调优

### 连接优化

```yaml
# 优化Memcached配置
spec:
  memcachedConfig:
    # 最大连接数
    maxConnections: 10000
    # 连接超时
    connectionTimeout: 30
    # 线程数
    threads: 8
```

### 内存优化

```yaml
# 内存优化配置
spec:
  cachePolicy:
    # 内存分配策略
    memoryAllocator: "slab"
    # 预分配内存
    preallocateMemory: true
    # 内存回收策略
    memoryReclamation: "aggressive"
```

### 网络优化

```yaml
# 网络优化配置
spec:
  network:
    # 启用TCP_NODELAY
    tcpNoDelay: true
    # 设置TCP缓冲区大小
    tcpBufferSize: "64k"
    # 启用keepalive
    keepalive: true
```

## 高级客户端功能

### 连接池管理

```python
class AdvancedKVCacheClient(KVCacheClient):
    def __init__(self, *args, **kwargs):
        super().__init__(*args, **kwargs)
        self.connection_pool = self._create_connection_pool()
    
    def _create_connection_pool(self):
        return ConnectionPool(
            max_connections=100,
            connection_timeout=30,
            idle_timeout=300
        )
    
    def health_check(self):
        """健康检查"""
        try:
            # 执行简单的ping操作
            self.client.ping()
            return True
        except Exception:
            return False
    
    def reconnect(self):
        """重新连接"""
        self.connection_pool.close_all()
        self.connection_pool = self._create_connection_pool()
```

### 批处理优化

```python
class BatchOptimizer:
    def __init__(self, client, batch_size=100):
        self.client = client
        self.batch_size = batch_size
        self.pending_operations = []
    
    def add_operation(self, operation, *args):
        """添加操作到批处理队列"""
        self.pending_operations.append((operation, args))
        if len(self.pending_operations) >= self.batch_size:
            self.flush()
    
    def flush(self):
        """执行批处理操作"""
        if not self.pending_operations:
            return
        
        # 根据操作类型分组
        store_ops = [op for op in self.pending_operations if op[0] == 'store']
        retrieve_ops = [op for op in self.pending_operations if op[0] == 'retrieve']
        
        # 执行批处理
        if store_ops:
            self._batch_store(store_ops)
        if retrieve_ops:
            self._batch_retrieve(retrieve_ops)
        
        self.pending_operations.clear()
    
    def _batch_store(self, ops):
        """批量存储"""
        items = [(op[1][0], op[1][1]) for op in ops]
        self.client.batch_store(items)
    
    def _batch_retrieve(self, ops):
        """批量检索"""
        keys = [op[1][0] for op in ops]
        return self.client.batch_retrieve(keys)
```

## 数据持久化和备份

### 定期备份策略

```bash
#!/bin/bash
# KV缓存数据备份脚本

# 配置
BACKUP_DIR="/backups/kvcache"
DATE=$(date +%Y%m%d_%H%M%S)
NAMESPACE="default"

# 创建备份目录
mkdir -p $BACKUP_DIR/$DATE

# 备份配置
kubectl get kvcachecluster -n $NAMESPACE -o yaml > $BACKUP_DIR/$DATE/clusters.yaml
kubectl get kvcachepool -n $NAMESPACE -o yaml > $BACKUP_DIR/$DATE/pools.yaml

# 备份数据（如果支持）
# 这里需要根据具体的缓存实现来备份数据

# 清理旧备份（保留最近7天）
find $BACKUP_DIR -type d -mtime +7 -exec rm -rf {} \;

echo "备份完成: $BACKUP_DIR/$DATE"
```

### 灾难恢复

```yaml
# 灾难恢复配置
apiVersion: cache.example.com/v1alpha1
kind: KVCacheCluster
metadata:
  name: dr-kvcache-cluster
  namespace: disaster-recovery
spec:
  replicas: 3
  resources:
    requests:
      memory: "2Gi"
      cpu: "1"
    limits:
      memory: "4Gi"
      cpu: "2"
  # 启用数据复制
  replication:
    enabled: true
    replicationFactor: 2
```

## 安全增强

### TLS配置

```yaml
# 启用TLS的配置
spec:
  security:
    tls:
      enabled: true
      certSecret: "kvcache-tls-cert"
      keySecret: "kvcache-tls-key"
    authentication:
      enabled: true
      authSecret: "kvcache-auth"
```

### 网络策略增强

```yaml
# 增强的网络策略
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: enhanced-kvcache-policy
spec:
  podSelector:
    matchLabels:
      app: kvcache-cluster
  policyTypes:
  - Ingress
  - Egress
  ingress:
  # 限制源IP
  - from:
    - ipBlock:
        cidr: 10.0.0.0/8
    ports:
    - protocol: TCP
      port: 11211
  egress:
  # 限制目标
  - to:
    - namespaceSelector:
        matchLabels:
          name: monitoring
    ports:
    - protocol: TCP
      port: 9150
```

## 自定义资源扩展

### 扩展KVCacheCluster

```yaml
# 扩展的KVCacheCluster配置
apiVersion: cache.example.com/v1alpha1
kind: KVCacheCluster
metadata:
  name: extended-cluster
spec:
  replicas: 5
  # 自定义注解
  annotations:
    kvcache.example.com/owner: "ml-team"
    kvcache.example.com/environment: "production"
  # 自定义标签
  labels:
    team: "ml"
    environment: "prod"
    version: "v2.0"
  # 高级配置
  advancedConfig:
    # 自定义指标端点
    customMetricsEndpoint: "/custom-metrics"
    # 自定义健康检查
    healthCheckPath: "/health"
    # 自定义日志配置
    logLevel: "info"
```

### 自定义控制器逻辑

```go
// 自定义控制器逻辑
func (r *KVCacheClusterReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    // 获取集群实例
    cluster := &cachev1alpha1.KVCacheCluster{}
    if err := r.Get(ctx, req.NamespacedName, cluster); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }
    
    // 处理自定义注解
    if owner, exists := cluster.Annotations["kvcache.example.com/owner"]; exists {
        // 根据所有者执行特定逻辑
        r.handleOwnerSpecificLogic(owner, cluster)
    }
    
    // 处理自定义标签
    if env, exists := cluster.Labels["environment"]; exists && env == "production" {
        // 生产环境特殊处理
        r.handleProductionEnvironment(cluster)
    }
    
    // ... 其他标准逻辑 ...
    
    return ctrl.Result{}, nil
}
```

## 集成第三方工具

### 与Prometheus集成

```yaml
# Prometheus服务监控配置
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: kvcache-servicemonitor
  namespace: monitoring
spec:
  selector:
    matchLabels:
      app: kvcache-metrics
  endpoints:
  - port: metrics
    interval: 15s
    scrapeTimeout: 10s
    path: /metrics
    scheme: https  # 如果启用了TLS
    tlsConfig:
      insecureSkipVerify: true
  namespaceSelector:
    matchNames:
    - default
```

### 与Grafana集成

```json
{
  "dashboard": {
    "title": "KV缓存监控面板",
    "panels": [
      {
        "title": "缓存命中率",
        "type": "graph",
        "targets": [
          {
            "expr": "rate(kvcache_hits[5m]) / rate(kvcache_requests[5m])",
            "legendFormat": "命中率"
          }
        ]
      },
      {
        "title": "内存使用情况",
        "type": "graph",
        "targets": [
          {
            "expr": "kvcache_memory_usage_bytes",
            "legendFormat": "内存使用"
          }
        ]
      }
    ]
  }
}
```

## 故障诊断和调试

### 调试模式

```yaml
# 启用调试模式
spec:
  debug:
    enabled: true
    logLevel: "debug"
    profiling: true
    metrics:
      detailed: true
```

### 性能分析

```bash
# 启用pprof分析
kubectl port-forward svc/kvcache-cluster-service 6060:6060

# 获取性能分析数据
go tool pprof http://localhost:6060/debug/pprof/profile
```

### 高级日志配置

```yaml
# 高级日志配置
spec:
  logging:
    level: "debug"
    format: "json"
    output: "both"  # 文件和标准输出
    rotation:
      maxSize: "100MB"
      maxAge: 7
      maxBackups: 10
```

## 总结

高级使用指南涵盖了KV缓存操作器的复杂功能和配置选项。通过掌握这些高级特性，您可以：

1. **优化性能**：通过连接池、批处理和内存优化提高性能
2. **增强安全性**：通过TLS、网络策略和认证增强安全性
3. **提高可靠性**：通过备份、灾难恢复和监控提高可靠性
4. **扩展功能**：通过自定义策略和扩展实现特定需求
5. **集成工具**：与Prometheus、Grafana等监控工具集成

记住在生产环境中谨慎使用这些高级功能，并在实施前进行充分测试。