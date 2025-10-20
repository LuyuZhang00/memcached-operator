# KV Cache Operator Technical Design

## Overview

This document details the technical implementation of the KV Cache Operator based on the memcached-operator foundation. The operator will manage distributed KV Cache clusters for大模型 inference workloads, addressing the痛点 of memory consumption and cache management.

## Kubebuilder Implementation Plan

### Project Structure

```
api/
├── v1alpha1/
│   ├── kvcachecluster_types.go
│   ├── kvcachepool_types.go
│   └── groupversion_info.go
cmd/
├── main.go
config/
├── crd/
├── rbac/
└── manager/
internal/
├── controller/
│   ├── kvcachecluster_controller.go
│   ├── kvcachepool_controller.go
│   └── suite_test.go
└── manager/
    ├── cache_manager.go
    └── eviction_policy.go
```

### Custom Resources

#### 1. KVCacheCluster

```go
type KVCacheClusterSpec struct {
    // 集群副本数
    Replicas *int32 `json:"replicas,omitempty"`
    
    // 资源配置
    Resources corev1.ResourceRequirements `json:"resources,omitempty"`
    
    // 缓存策略
    CachePolicy CachePolicySpec `json:"cachePolicy,omitempty"`
    
    // 网络配置
    Network NetworkSpec `json:"network,omitempty"`
    
    // 存储配置
    Storage StorageSpec `json:"storage,omitempty"`
    
    // 监控配置
    Monitoring MonitoringSpec `json:"monitoring,omitempty"`
}

type CachePolicySpec struct {
    // 淘汰策略 (lru, lfu, fifo)
    Eviction string `json:"eviction,omitempty"`
    
    // TTL配置
    TTL *metav1.Duration `json:"ttl,omitempty"`
    
    // 最大内存使用率
    MaxMemoryUsage *int32 `json:"maxMemoryUsage,omitempty"`
    
    // 预取配置
    Prefetch PrefetchSpec `json:"prefetch,omitempty"`
}

type KVCacheClusterStatus struct {
    // 集群状态 (Ready, Scaling, Error)
    Phase string `json:"phase,omitempty"`
    
    // 就绪副本数
    ReadyReplicas int32 `json:"readyReplicas,omitempty"`
    
    // 总副本数
    Replicas int32 `json:"replicas,omitempty"`
    
    // 集群地址
    Addresses []string `json:"addresses,omitempty"`
    
    // 性能指标
    Metrics CacheMetrics `json:"metrics,omitempty"`
    
    // 条件
    Conditions []metav1.Condition `json:"conditions,omitempty"`
}
```

#### 2. KVCachePool

```go
type KVCachePoolSpec struct {
    // 关联的集群
    ClusterRef string `json:"clusterRef,omitempty"`
    
    // 池大小
    Size *int32 `json:"size,omitempty"`
    
    // 模型信息
    ModelInfo ModelInfo `json:"modelInfo,omitempty"`
    
    // 缓存配置
    CacheConfig CacheConfig `json:"cacheConfig,omitempty"`
}

type KVCachePoolStatus struct {
    // 池状态
    Phase string `json:"phase,omitempty"`
    
    // 使用情况
    Usage CacheUsage `json:"usage,omitempty"`
    
    // 统计信息
    Stats CacheStats `json:"stats,omitempty"`
}
```

### Controllers Implementation

#### 1. KVCacheCluster Controller

##### Reconcile Loop
```go
func (r *KVCacheClusterReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    // 获取集群对象
    cluster := &kvcachev1alpha1.KVCacheCluster{}
    if err := r.Get(ctx, req.NamespacedName, cluster); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }
    
    // 处理删除
    if cluster.DeletionTimestamp != nil {
        return r.handleDeletion(ctx, cluster)
    }
    
    // 确保finalizer
    if !controllerutil.ContainsFinalizer(cluster, kvcacheFinalizer) {
        controllerutil.AddFinalizer(cluster, kvcacheFinalizer)
        return ctrl.Result{Requeue: true}, r.Update(ctx, cluster)
    }
    
    // 同步状态
    if err := r.syncClusterStatus(ctx, cluster); err != nil {
        return ctrl.Result{}, err
    }
    
    // 管理Memcached实例
    if err := r.manageMemcachedInstances(ctx, cluster); err != nil {
        return ctrl.Result{}, err
    }
    
    // 更新状态
    if err := r.updateClusterStatus(ctx, cluster); err != nil {
        return ctrl.Result{}, err
    }
    
    return ctrl.Result{RequeueAfter: defaultRequeueTime}, nil
}
```

##### Memcached实例管理
```go
func (r *KVCacheClusterReconciler) manageMemcachedInstances(ctx context.Context, cluster *kvcachev1alpha1.KVCacheCluster) error {
    // 计算期望的StatefulSet
    desiredSts := r.buildStatefulSet(cluster)
    
    // 获取现有的StatefulSet
    existingSts := &appsv1.StatefulSet{}
    err := r.Get(ctx, types.NamespacedName{
        Name:      cluster.Name + "-memcached",
        Namespace: cluster.Namespace,
    }, existingSts)
    
    if err != nil && !errors.IsNotFound(err) {
        return err
    }
    
    if errors.IsNotFound(err) {
        // 创建新的StatefulSet
        if err := r.Create(ctx, desiredSts); err != nil {
            return err
        }
    } else {
        // 更新现有的StatefulSet
        if err := r.updateStatefulSet(ctx, existingSts, desiredSts); err != nil {
            return err
        }
    }
    
    return nil
}
```

#### 2. KVCachePool Controller

##### Pool管理
```go
func (r *KVCachePoolReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
    pool := &kvcachev1alpha1.KVCachePool{}
    if err := r.Get(ctx, req.NamespacedName, pool); err != nil {
        return ctrl.Result{}, client.IgnoreNotFound(err)
    }
    
    // 验证关联的集群
    cluster := &kvcachev1alpha1.KVCacheCluster{}
    if err := r.Get(ctx, types.NamespacedName{
        Name:      pool.Spec.ClusterRef,
        Namespace: pool.Namespace,
    }, cluster); err != nil {
        return ctrl.Result{}, err
    }
    
    // 同步池状态
    if err := r.syncPoolStatus(ctx, pool, cluster); err != nil {
        return ctrl.Result{}, err
    }
    
    return ctrl.Result{RequeueAfter: poolRequeueTime}, nil
}
```

### Cache Management Components

#### 1. Cache Manager

```go
type CacheManager struct {
    client client.Client
    scheme *runtime.Scheme
    // 缓存客户端连接池
    cacheClients map[string]CacheClient
    // 策略执行器
    policyExecutor PolicyExecutor
}

func (cm *CacheManager) StoreKV(ctx context.Context, key string, kvData []byte, pool string) error {
    // 根据策略选择合适的缓存节点
    node := cm.selectNode(key, pool)
    
    // 存储KV数据
    client := cm.getCacheClient(node)
    return client.Set(key, kvData)
}

func (cm *CacheManager) RetrieveKV(ctx context.Context, key string, pool string) ([]byte, error) {
    // 根据key定位缓存节点
    node := cm.locateNode(key, pool)
    
    // 检索KV数据
    client := cm.getCacheClient(node)
    return client.Get(key)
}
```

#### 2. Eviction Policies

```go
type EvictionPolicy interface {
    Name() string
    ShouldEvict(item *CacheItem, config CachePolicySpec) bool
    SelectForEviction(items []*CacheItem, limit int) []*CacheItem
}

type LRUPolicy struct{}

func (p *LRUPolicy) Name() string {
    return "lru"
}

func (p *LRUPolicy) ShouldEvict(item *CacheItem, config CachePolicySpec) bool {
    // 基于访问时间和TTL判断是否应该淘汰
    return time.Since(item.LastAccessTime) > config.TTL.Duration
}

func (p *LRUPolicy) SelectForEviction(items []*CacheItem, limit int) []*CacheItem {
    // 按最后访问时间排序，选择最久未访问的项
    sort.Slice(items, func(i, j int) bool {
        return items[i].LastAccessTime.Before(items[j].LastAccessTime)
    })
    
    if len(items) <= limit {
        return items
    }
    return items[:limit]
}
```

### Integration with大模型推理服务

#### 1. Client SDK

```go
type KVCacheClient struct {
    manager *CacheManager
    pool    string
}

func NewKVCacheClient(manager *CacheManager, pool string) *KVCacheClient {
    return &KVCacheClient{
        manager: manager,
        pool:    pool,
    }
}

func (c *KVCacheClient) Store(ctx context.Context, key string, kvData []byte) error {
    return c.manager.StoreKV(ctx, key, kvData, c.pool)
}

func (c *KVCacheClient) Retrieve(ctx context.Context, key string) ([]byte, error) {
    return c.manager.RetrieveKV(ctx, key, c.pool)
}
```

#### 2. Metrics Collection

```go
type MetricsCollector struct {
    // Prometheus指标
    cacheHitRate     *prometheus.GaugeVec
    memoryUsage      *prometheus.GaugeVec
    requestLatency   *prometheus.HistogramVec
    evictionCount    *prometheus.CounterVec
}

func (mc *MetricsCollector) CollectMetrics(ctx context.Context, cluster *kvcachev1alpha1.KVCacheCluster) error {
    // 收集缓存指标
    metrics, err := mc.gatherCacheMetrics(cluster)
    if err != nil {
        return err
    }
    
    // 更新Prometheus指标
    mc.cacheHitRate.WithLabelValues(cluster.Name).Set(metrics.HitRate)
    mc.memoryUsage.WithLabelValues(cluster.Name).Set(metrics.MemoryUsage)
    
    return nil
}
```

### Deployment Configuration

#### 1. RBAC配置

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: kvcache-manager-role
rules:
- apiGroups: ["kvcache.example.com"]
  resources: ["kvcacheclusters", "kvcachepools"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
- apiGroups: ["kvcache.example.com"]
  resources: ["kvcacheclusters/status", "kvcachepools/status"]
  verbs: ["get", "update", "patch"]
- apiGroups: ["apps"]
  resources: ["statefulsets"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
- apiGroups: [""]
  resources: ["pods", "services", "configmaps", "secrets"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

#### 2. 部署配置

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: kvcache-controller-manager
spec:
  replicas: 1
  selector:
    matchLabels:
      control-plane: controller-manager
  template:
    metadata:
      labels:
        control-plane: controller-manager
    spec:
      containers:
      - command:
        - /manager
        args:
        - --leader-elect
        image: controller:latest
        name: manager
        resources:
          limits:
            cpu: 100m
            memory: 30Mi
          requests:
            cpu: 100m
            memory: 20Mi
```

## Implementation Roadmap

### Phase 1: Core Operator (2 weeks)
- 实现KVCacheCluster CRD
- 实现基本的Controller逻辑
- 集成Memcached StatefulSet管理
- 实现基本的状态同步

### Phase 2: Cache Management (2 weeks)
- 实现Cache Manager组件
- 实现基本的缓存策略
- 实现客户端SDK
- 集成监控指标

### Phase 3: Advanced Features (3 weeks)
- 实现KVCachePool CRD
- 实现高级缓存策略（LRU, LFU等）
- 实现自动扩缩容
- 实现数据分片和复制

### Phase 4: Production Ready (2 weeks)
- 实现完整的测试覆盖
- 实现监控和告警
- 实现备份和恢复机制
- 性能优化和压力测试

## Testing Strategy

### Unit Tests
- CRD验证测试
- Controller逻辑测试
- 缓存策略测试
- 客户端SDK测试

### Integration Tests
- Kubernetes集群集成测试
- Memcached实例管理测试
- 缓存操作集成测试
- 自动扩缩容测试

### Performance Tests
- 缓存读写性能测试
- 并发访问测试
- 内存使用效率测试
- 网络延迟测试

## Monitoring and Observability

### Metrics
- 缓存命中率
- 内存使用情况
- 请求延迟
- 错误率
- 集群健康状态

### Logging
- 操作日志
- 错误日志
- 性能日志
- 审计日志

### Alerting
- 集群健康告警
- 性能阈值告警
- 资源使用率告警
- 缓存异常告警

## Security Considerations

### Network Security
- 网络策略限制访问
- TLS加密通信
- 认证和授权机制

### Data Security
- 数据传输加密
- 数据存储加密
- 访问控制列表

### Operational Security
- 安全的镜像构建
- 最小权限原则
- 定期安全扫描

## 总结

This technical design provides a comprehensive方案 for implementing a KV Cache Operator based on Kubebuilder. The方案 addresses the痛点 of大模型KV Cache management through a combination of Kubernetes operators, distributed caching, and intelligent cache policies. The implementation follows Kubernetes best practices and leverages the existing memcached-operator as a foundation while extending it with大模型-specific features.