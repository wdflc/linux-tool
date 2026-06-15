## Why

生产环境的性能问题具有偶发性和时效性——CPU 峰值往往出现在不可预测的时刻，传统按需 profiling 方式（登录机器再手动执行 perf）根本无法抓住瞬态异常。本工具旨在让 perf 像飞机「黑匣子」一样 7×24 小时常驻后台，以极低开销持续采集 CPU 采样数据并循环写入环形缓冲区。当问题发生时，运维人员只需指定时间点即可导出当时的采样数据，生成火焰图快速定位根因，从而将平均故障定位时间从小时级降至分钟级。

## What Changes

- **常驻守护进程**：开发一个 systemd 托管的守护进程（Go 语言实现），按可配置间隔循环执行 `perf record`，管理环形缓冲区的写入与淘汰
- **自动数据管理**：自动管理磁盘空间，按时间范围和容量上限滚动淘汰历史采样数据
- **按时间点导出**：提供 CLI 工具，根据指定的时间点/时间范围导出对应的 perf 采样数据文件
- **一键火焰图生成**：导出后自动调用 `perf script` + FlameGraph 工具生成 SVG 火焰图
- **可观测性集成**：暴露 Prometheus 指标（采样延迟、磁盘使用率、采集状态），便于接入监控告警
- **安全降级**：在磁盘空间不足或 `perf_event_paranoid` 权限不足时自动降级并告警，不影响业务进程

## Capabilities

### New Capabilities
- `daemon-lifecycle`: 守护进程管理（安装、启动、停止、卸载），支持 systemd 集成和开机自启
- `sampling-engine`: 采样引擎核心，管理 perf 子进程生命周期、环形缓冲区策略、采样频率控制
- `storage-management`: 存储管理，基于环形缓冲区语义的采样数据文件管理，支持容量上限、时间范围保留策略与自动淘汰
- `data-export`: 按时间点/时间范围导出数据，支持交互式列表查询和精确时间戳两种模式
- `flamegraph-generation`: 自动化火焰图生成，封装 perf script -> FlameGraph 管线，输出 SVG
- `observability-metrics`: 可观测性指标暴露，Prometheus `/metrics` 端点，关键指标包括采集轮次、数据量、磁盘使用率、错误计数
- `safety-circuit-breaker`: 安全断路器，检测 perf 不可用、权限不足、磁盘满载等异常状态，自动降级并输出结构化日志

### Modified Capabilities

<!-- 本项目为新项目，无现有 spec 需要修改 -->

## Impact

- **新项目**：独立的 Go 命令行工具项目，不修改现有代码库
- **依赖**：Go 1.22+、Linux kernel 4.9+（perf_event_open）、perf 工具集、Perl（FlameGraph 依赖）
- **运行时开销**：目标 CPU 占用 <1%，磁盘 IO 按采样频率线性增长（典型配置 99Hz 下约 1-2GB/天）
- **安全**：需 `CAP_PERFMON` 或 `perf_event_paranoid <= 1` 权限，不执行任意代码，不修改业务进程状态
