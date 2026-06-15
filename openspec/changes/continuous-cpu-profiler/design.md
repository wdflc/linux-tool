## Context

本工具旨在解决生产环境 CPU 性能问题的应急处置难题——问题短暂、偶发、难以复现。现有方案如 `perf top`（实时查看，无历史）、手动 `perf record`（事后不可回溯）、商业 APM（开销高、覆盖不全）均无法满足 7×24 低成本持续采样的需求。本工具定位为 perf 的「黑匣子」管理器，而非替代 perf。

目标部署环境：Linux x86_64 服务器（kernel 4.9+），Go 1.22+ 编译为静态二进制，单文件部署，无外部运行时依赖。

## Goals / Non-Goals

**Goals:**
- 提供 systemd 集成的完整生命周期管理（安装、启动、停止、卸载）
- 以 <1% CPU 的额外开销持续执行 perf 采样
- 环形缓冲区磁盘管理，按容量和时间自动淘汰
- 按时间点/时间段导出采样数据，支持远程拉取
- 一键式火焰图生成
- Prometheus 指标暴露，可接入监控告警
- 安全降级与自动恢复机制

**Non-Goals:**
- 不实现自定义内核采样（始终通过 perf 子系统）
- 不做实时的 Profiling 数据聚合与分析（专注"存储+回放"）
- 不替代 ptrace/gdb 等调试工具
- 不提供 Java/JVM 特定栈帧解析（委托给 perf + FlameGraph）
- 不提供 Web UI（CLI + 火焰图 SVG 产出即可）

## Decisions

### 1. 编程语言：Go
- **选择**：Go 1.22+
- **理由**：静态编译、单二进制部署、原生并发模型适合管理多个 perf 子进程、丰富的 HTTP 和 CLI 生态（cobra/viper）
- **备选**：Rust（学习曲线高，团队维护成本大）、Python（无法静态编译，运行时依赖管理复杂）、C（手动内存管理，开发效率低）

### 2. 采样策略：周期转储 vs 持续流
- **选择**：固定周期（N秒/cycle）的 `perf record --sleep` 模式
- **理由**：（1）纯 perf 方式兼容性最好，无需额外内核模块；（2）固定文件粒度便于按时间点导出；（3）子进程隔离——perf 崩溃不影响主守护进程
- **备选**：`perf record --switch-output`（perf 自动切换，但对异常处理不够可控）、perf_event_open 系统调用直接操作（复杂，需要深入理解内核 API）

### 3. 存储格式：文件系统环形缓冲区
- **选择**：按时间分层的目录结构 + 简单文件索引
- **理由**：（1）零额外存储依赖（不需要数据库）；（2）文件天然按时间排序，淘汰即删除目录；（3）导出即 cp/rsync，数据可直接被 perf script 消费
- **备选**：SQLite 管理元数据（增加依赖和复杂度）、自定义块存储（过度设计）

### 4. 通信协议：HTTP REST (内部)
- **选择**：HTTP/1.1 JSON REST API，绑定 localhost
- **理由**：（1）CLI 远程操作不需要额外认证代理；（2）Prometheus 原生支持 HTTP scrape；（3）标准工具 curl/wget 即可交互，降低调试成本
- **备选**：gRPC（徒增 protobuf 依赖，单机场景大材小用）、Unix domain socket（远程场景不支持）

### 5. 火焰图生成：委托给 FlameGraph 脚本
- **选择**：调用 Perl 脚本 `stackcollapse-perf.pl` + `flamegraph.pl`
- **理由**：Brendan Gregg 的 FlameGraph 是业界标准，功能完善、持续维护，不重复造轮子
- **备选**：Go 内建火焰图生成（开发量大，质量难以匹敌）、inferno（较新，生态不如 FlameGraph）

### 6. 配置管理：CLI flags + 配置文件 + 环境变量
- **选择**：Viper 三源合并（flags > env > config file）
- **理由**：配置优先级清晰；配置文件适配生产环境 CMDB 变更管理；环境变量适配容器化部署（K8s/Docker）

## Risks / Trade-offs

| 风险 | 缓解措施 |
|------|----------|
| perf 在负载高峰期自身 CPU 开销波动 | 自监控 CPU 使用率，超过阈值自动降频 |
| 高采样频率（如 997Hz）下磁盘 IO 暴增 | 默认使用 99Hz（安全值），文档标注高频风险 |
| 内核升级导致 perf ABI 变化 | 持续集成测试覆盖多 kernel 版本；daemon 监控 perf 子进程退出码 |
| 磁盘写满导致系统故障 | 硬限制 max-disk，提前至 80% 告警，emergency eviction 兜底 |
| 权限不足无法采样 | 启动时预检，明确输出修复建议（CAP_PERFMON / paranoid / sudo） |
| 系统时间跳变（NTP 回拨） | 文件命名使用单调时钟（CLOCK_MONOTONIC）生成文件名，exporter 使用 wall clock 做索引映射 |
| 多实例冲突 | PID 文件锁 + systemd 单一实例保证 |
| 火焰图 Perl 脚本缺失 | 安装时预检，CLI 报错提示安装命令 |

## Open Questions

- 是否需要支持 `perf record --switch-output` 模式作为高级选项？当前周期模式已满足需求，可后续扩展。
- 默认开启 DWARF 调用链采集还是 frame pointer？DWARF 更通用但 perf 自身开销略高——建议做开机自适应检测。
- 远程 API 是否需要简单的 token 认证防止内网随意拉取？生产环境可通过 iptables/nftables 限制。
- 是否要支持 AI 自动分析火焰图（辨识热点函数的变化模式）？这是独立的研究课题，本期不包含。
