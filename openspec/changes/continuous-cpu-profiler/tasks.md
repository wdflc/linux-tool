## 1. 项目脚手架

- [x] 1.1 初始化 Go module (`c4p`)，配置 cobra CLI 框架
- [x] 1.2 配置 Viper 三源配置管理（flags + config file + 环境变量）
- [x] 1.3 搭建项目目录结构（cmd/、pkg/daemon/、pkg/export/、pkg/storage/ 等）
- [x] 1.4 实现日志模块（结构化 JSON 日志，支持多级别）
- [x] 1.5 添加 Makefile：build/test/lint/install 目标
- [x] 1.6 编写 README 和快速开始文档

## 2. Daemon 生命周期管理

- [x] 2.1 实现 systemd service unit 文件的模板生成
- [x] 2.2 实现 `c4p install` 命令（写 unit 文件 + systemctl enable/start）
- [x] 2.3 实现 `c4p uninstall` 命令（stop + disable + 清理 unit 文件）
- [x] 2.4 实现 `c4p start/stop/restart` 命令（代理 systemctl）
- [x] 2.5 实现 `c4p status` 命令（查询 daemon 运行状态、资源使用、采样统计）
- [x] 2.6 实现 PID 文件锁防止多实例冲突

## 3. 采样引擎

- [x] 3.1 实现周期调度器（ticker-driven loop：perf record → save → next）
- [x] 3.2 实现 perf 子进程管理器（启动、监控、超时终止 SIGTERM → SIGKILL）
- [x] 3.3 实现 perf 崩溃/非零退出的检测、日志记录和 backoff 重试
- [x] 3.4 实现调用链采集策略（自动检测 fp / dwarf / fp+dwarf）
- [x] 3.5 实现 CPU 过滤（--cpus 参数）
- [x] 3.6 实现采样频率和周期时长配置化

## 4. 存储管理（环形缓冲区）

- [x] 4.1 实现按时间分层目录结构（<data-dir>/YYYY-MM-DD/HHMMSS.perf.data）
- [x] 4.2 实现采样文件索引（内存 map[timestamp]path + 定期持久化）
- [x] 4.3 实现基于磁盘容量上限的淘汰策略（LRU 按天淘汰至 80% 水位）
- [x] 4.4 实现基于时间窗口的淘汰策略（--retention 天）
- [x] 4.5 实现写失败（ENOSPC）的紧急淘汰和降级逻辑
- [x] 4.6 实现 startup 时的数据目录自检和异常恢复

## 5. CLI 数据导出

- [x] 5.1 实现 `c4p export list` 子命令（按时间范围/最新N条查询展示）
- [x] 5.2 实现 `c4p export get` 子命令（按时间点导出最近 snapshot）
- [x] 5.3 实现 `c4p export get --from --to` 时间范围导出
- [x] 5.4 实现导出元数据 sidecar（.meta.json 包含时间戳/hostname/配置等）
- [ ] 5.5 实现远程导出模式（通过 HTTP 读取远端 daemon 数据）

## 6. 火焰图生成

- [x] 6.1 实现 FlameGraph 脚本路径搜索逻辑（多路径 + 环境变量）
- [x] 6.2 实现 `c4p flamegraph` 命令（perf script → stackcollapse → flamegraph.pl 管线）
- [x] 6.3 实现 flamegraph.pl 参数透传（--title, --width, --colors, --minwidth）
- [x] 6.4 实现 `c4p export get --flamegraph` 一步导出并生成 SVG
- [ ] 6.5 验证和适配 stackcollapse-perf.pl 的 wall-clock / event-count 模式

## 7. 可观测性指标

- [x] 7.1 实现 HTTP 服务器（默认 127.0.0.1:9877）
- [x] 7.2 实现采样引擎指标（cycles_total, duration_seconds histogram, last_sample_timestamp）
- [x] 7.3 实现存储指标（disk_usage_bytes, disk_available_bytes, files_total）
- [x] 7.4 实现断路器指标（throttle_active, errors_total by reason）
- [x] 7.5 实现 `/health` 端点（健康/降级状态区分）
- [x] 7.6 实现 `/metrics` Prometheus 端点

## 8. 安全断路器

- [x] 8.1 实现启动时 perf 可用性检测（perf --version + 内核版本检测）
- [x] 8.2 实现 perf_event_paranoid 读取和 CAP_PERFMON 检测
- [x] 8.3 实现权限不足时的智能降级（per-thread fallback + 清晰告警）
- [x] 8.4 实现 CPU 使用率自监控和采样频率自动降级/恢复
- [x] 8.5 实现系统时间跳变保护（单调时钟文件名 + wall clock 索引）
- [x] 8.6 实现所有异常场景的结构化日志（机器可解析的 JSON 格式）

## 9. 工程化与测试

- [ ] 9.1 编写采样引擎单元测试（mock perf 子进程）
- [ ] 9.2 编写存储管理单元测试（淘汰策略边界测试）
- [ ] 9.3 编写 CLI 集成测试（golden file 测试输出格式）
- [ ] 9.4 在 Docker 多内核版本容器中执行集成测试
- [x] 9.5 配置 GitHub Actions CI（lint + unit test + build）
- [ ] 9.6 性能基准测试（验证 CPU 开销 <1% 目标）
- [ ] 9.7 压力测试：7×24 运行稳定性验证
