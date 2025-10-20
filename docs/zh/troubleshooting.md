# KV缓存操作器故障排除指南

## 常见问题和解决方案

### 部署问题

#### 1. CRD安装失败

**问题描述**：
```bash
make install
# 错误：unable to recognize "config/crd/bases/cache.example.com_kvcacheclusters.yaml": no matches for kind "CustomResourceDefinition" in version "apiextensions.k8s.io/v1"
```

**解决方案**：
1. 检查Kubernetes版本是否满足要求（v1.16+）
2. 确认kubectl配置正确
3. 手动应用CRD：
   ```bash
   kubectl apply -f config/crd/bases/
   ```

#### 2. 操作器Pod无法启动

**问题描述**：
```bash
kubectl get pods -n memcached-operator-system
# STATUS: CrashLoopBackOff
```

**解决方案**：
1. 查看Pod日志：
   ```bash
   kubectl logs -n memcached-operator-system deployment/memcached-operator-controller-manager
   ```
2. 检查RBAC权限：
   ```bash
   kubectl auth can-i get kvcacheclusters --as=system:serviceaccount:memcached-operator-system:memcached-operator-controller-manager
   ```
3. 验证镜像拉取：
   ```bash
   kubectl describe pod -n memcached-operator-system <pod-name>
   ```

### 资源管理问题

#### 3. KVCacheCluster创建失败

**问题描述**：
```bash
kubectl apply -f kvcachecluster.yaml
# 错误：admission webhook "vkvcachecluster.kb.io" denied the request
```

**解决方案**：
1. 检查资源配置是否符合验证规则
2. 查看验证Webhook日志：
   ```bash
   kubectl logs -n memcached-operator-system deployment/memcached-operator-controller-manager | grep webhook
   ```
3. 验证API服务器连接：
   ```bash
   kubectl api-resources | grep kvcache
   ```

#### 4. Memcached实例无法启动

**问题描述**：
```bash
kubectl get pods
# STATUS: Pending/ContainerCreating/ErrImagePull
```

**解决方案**：
1. 检查Pod事件：
   ```bash
   kubectl describe pod <pod-name>
   ```
2. 验证资源配额：
   ```bash
   kubectl describe quota
   ```
3. 检查存储类：
   ```bash
   kubectl get storageclass
   ```

### 网络和连接问题

#### 5. 客户端无法连接缓存集群

**问题描述**：
客户端连接超时或连接被拒绝。

**解决方案**：
1. 检查服务状态：
   ```bash
   kubectl get svc <cluster-name>-memcached-service
   ```
2. 验证网络策略：
   ```bash
   kubectl get networkpolicy
   ```
3. 测试连接：
   ```bash
   kubectl run -it --rm debug --image=busybox --restart=Never -- sh
   # 在容器内测试连接
   telnet <service-name> 11211
   ```

#### 6. 跨命名空间访问问题

**问题描述**：
不同命名空间中的服务无法访问KV缓存集群。

**解决方案**：
1. 检查服务DNS名称：
   ```bash
   # 完整DNS名称格式
   <service-name>.<namespace>.svc.cluster.local
   ```
2. 配置网络策略允许跨命名空间访问：
   ```yaml
   spec:
     ingress:
     - from:
       - namespaceSelector:
           matchLabels:
             name: <client-namespace>
   ```

### 性能问题

#### 7. 缓存命中率低

**问题描述**：
缓存命中率持续低于预期值。

**解决方案**：
1. 分析访问模式：
   ```bash
   # 查看缓存指标
   kubectl port-forward svc/<cluster-name>-memcached-service 9150:9150
   curl http://localhost:9150/metrics | grep hit
   ```
2. 调整TTL设置：
   ```yaml
   spec:
     cachePolicy:
       ttl: "4h"  # 增加TTL
   ```
3. 优化驱逐策略：
   ```yaml
   spec:
     cachePolicy:
       eviction: "lfu"  # 尝试不同的驱逐策略
   ```

#### 8. 内存使用率过高

**问题描述**：
内存使用率接近或超过限制。

**解决方案**：
1. 检查内存使用情况：
   ```bash
   kubectl top pod <pod-name>
   ```
2. 调整内存限制：
   ```yaml
   spec:
     resources:
       limits:
         memory: "16Gi"  # 增加内存限制
   ```
3. 优化缓存策略：
   ```yaml
   spec:
     cachePolicy:
       maxMemoryUsage: 75  # 降低内存使用率限制
   ```

### 监控和指标问题

#### 9. 指标无法收集

**问题描述**：
Prometheus无法收集KV缓存指标。

**解决方案**：
1. 检查指标端点：
   ```bash
   kubectl port-forward svc/<cluster-name>-memcached-service 9150:9150
   curl http://localhost:9150/metrics
   ```
2. 验证ServiceMonitor配置：
   ```bash
   kubectl get servicemonitor -n monitoring
   ```
3. 检查Prometheus配置：
   ```bash
   kubectl logs -n monitoring prometheus-k8s-0
   ```

#### 10. 告警频繁触发

**问题描述**：
监控告警频繁触发，产生噪音。

**解决方案**：
1. 调整告警阈值：
   ```yaml
   - alert: LowCacheHitRate
     expr: kvcache_hit_rate < 0.9  # 提高阈值
     for: 10m  # 增加持续时间
   ```
2. 优化告警规则：
   ```yaml
   - alert: HighMemoryUsage
     expr: kvcache_memory_usage > 95
     for: 5m
     annotations:
       summary: "内存使用率过高 (当前: {{ $value }}%)"
   ```

## 诊断工具和命令

### 基础诊断命令

```bash
# 查看所有KV缓存资源
kubectl get kvcacheclusters,kvcachepools

# 查看资源详细信息
kubectl describe kvcachecluster <name>

# 查看Pod状态
kubectl get pods -l app=<cluster-name>

# 查看服务状态
kubectl get svc <cluster-name>-memcached-service

# 查看事件
kubectl get events --sort-by=.metadata.creationTimestamp

# 查看日志
kubectl logs -l app=<cluster-name> --tail=100
```

### 高级诊断命令

```bash
# 实时查看日志
kubectl logs -l app=<cluster-name> -f

# 查看Pod资源使用情况
kubectl top pod -l app=<cluster-name>

# 进入Pod调试
kubectl exec -it <pod-name> -- sh

# 端口转发进行调试
kubectl port-forward svc/<cluster-name>-memcached-service 11211:11211

# 测试连接
echo "stats" | nc localhost 11211
```

### 性能分析命令

```bash
# 启用pprof分析
kubectl port-forward svc/<cluster-name>-memcached-service 6060:6060

# 获取CPU分析
go tool pprof http://localhost:6060/debug/pprof/profile

# 获取内存分析
go tool pprof http://localhost:6060/debug/pprof/heap

# 获取goroutine分析
go tool pprof http://localhost:6060/debug/pprof/goroutine
```

## 日志分析

### 关键日志模式

```bash
# 查找错误日志
kubectl logs -l app=<cluster-name> | grep -i error

# 查找警告日志
kubectl logs -l app=<cluster-name> | grep -i warn

# 查找连接相关日志
kubectl logs -l app=<cluster-name> | grep -i connect

# 查找内存相关日志
kubectl logs -l app=<cluster-name> | grep -i memory
```

### 日志级别调整

```yaml
# 调整操作器日志级别
spec:
  logging:
    level: "debug"  # 可选: debug, info, warn, error
```

## 性能调优建议

### 资源调优

1. **CPU调优**：
   ```yaml
   spec:
     resources:
       requests:
         cpu: "2"
       limits:
         cpu: "4"
   ```

2. **内存调优**：
   ```yaml
   spec:
     resources:
       requests:
         memory: "8Gi"
       limits:
         memory: "16Gi"
   ```

3. **存储调优**：
   ```yaml
   spec:
     storage:
       storageClassName: "fast-ssd"
       size: "100Gi"
   ```

### 网络调优

```yaml
spec:
  network:
    tcpNoDelay: true
    tcpBufferSize: "128k"
    keepalive: true
```

## 安全问题排查

### 认证和授权问题

```bash
# 检查RBAC权限
kubectl auth can-i get kvcacheclusters --as=system:serviceaccount:<namespace>:<service-account>

# 查看角色绑定
kubectl get rolebinding,clusterrolebinding -n <namespace>

# 测试权限
kubectl auth can-i create kvcacheclusters --as=<user>
```

### 网络策略问题

```bash
# 查看网络策略
kubectl get networkpolicy -n <namespace>

# 描述网络策略
kubectl describe networkpolicy <policy-name> -n <namespace>

# 测试网络连接
kubectl run -it --rm debug --image=busybox --restart=Never -- sh
```

## 备份和恢复问题

### 备份失败

```bash
# 手动备份资源配置
kubectl get kvcachecluster <name> -o yaml > backup.yaml

# 验证备份文件
cat backup.yaml | grep -A 5 "metadata:"
```

### 恢复失败

```bash
# 应用备份配置
kubectl apply -f backup.yaml

# 检查恢复状态
kubectl get kvcachecluster <name>
```

## 升级和维护问题

### 版本兼容性

```bash
# 检查当前版本
kubectl get deployment memcached-operator-controller-manager -n memcached-operator-system -o yaml | grep image

# 验证CRD版本
kubectl get crd kvcacheclusters.cache.example.com -o yaml | grep version
```

### 滚动更新问题

```bash
# 查看更新状态
kubectl rollout status deployment/<deployment-name> -n <namespace>

# 回滚更新
kubectl rollout undo deployment/<deployment-name> -n <namespace>
```

## 总结

本故障排除指南涵盖了KV缓存操作器使用过程中可能遇到的常见问题和解决方案。当遇到问题时，建议按照以下步骤进行排查：

1. **查看日志**：首先检查相关Pod的日志信息
2. **验证配置**：确认资源配置是否正确
3. **检查权限**：验证RBAC权限配置
4. **网络诊断**：测试网络连接和策略
5. **性能分析**：分析资源使用情况和性能指标
6. **安全检查**：验证认证和授权配置

通过系统性的排查方法，大多数问题都能得到有效解决。如果问题仍然存在，建议查看官方文档或寻求社区支持。