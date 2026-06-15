---
name: cpu-profiling
description: c4p (Continuous CPU Profiler)：基于 Linux perf 的 7×24 持续采样工具。支持按时间点回溯导出 perf.data、生成火焰图、定位 CPU 热点根因。触发关键词：CPU 飙高、perf、火焰图、性能排查、时间点回溯、c4p。
license: MIT
metadata:
  author: yunzhimianshi
  version: "3.0"
---

# c4p — Continuous CPU Profiler Skill

c4p 是 Linux 服务器的 perf「黑匣子」管理器 — 以极低开销 7×24 小时持续执行 `perf record`，按周期转储采样文件到环形缓冲区。当 CPU 问题发生时，指定时间点即可导出当时的采样数据、生成火焰图、定位根因。

> **核心定位**：像飞机黑匣子一样，一直录着，出问题了回去查录像。

---

## When to Use This Skill

| 场景 | 用户可能说 |
|------|-----------|
| CPU 飙高回溯 | "今天下午 2:30 CPU 突然飙到 90%，当时在跑什么？" |
| 偶发性能问题 | "凌晨 3 点 CPU 有个尖刺，持续了几分钟" |
| 发版后排查 | "3 点刚发完版，3:05 CPU 就上去了，帮我看看" |
| 定时任务分析 | "每天凌晨的批处理任务，看下 CPU 热点" |
| 即时 profiling | "现在系统很卡，帮我 profile 一下" |
| 部署/配置 | "在测试环境部署 c4p"、"查看 c4p 运行状态" |

---

## Tool Architecture

### 项目结构

```
yunzhimianshi/
├── main.go                          # CLI 入口 → cmd.Execute()
├── go.mod                           # module github.com/yunzhimianshi/c4p
├── Makefile                         # build/install/clean
│
├── cmd/                             # Cobra CLI 命令
│   ├── root.go                      # c4p 根命令，注册所有子命令
│   ├── lifecycle.go                 # install/start/stop/restart/status/uninstall
│   ├── daemon.go                    # c4p daemon（systemd 内部调用）
│   ├── export.go                    # c4p export list/get（🎯 时间回溯）
│   ├── flamegraph.go                # c4p flamegraph
│   └── config.go                    # Viper 配置加载
│
└── pkg/
    ├── config/config.go             # 配置结构体、默认值、perf 参数生成
    ├── daemon/
    │   ├── daemon.go                # Daemon 主循环（初始化→采样→等待信号）
    │   ├── lifecycle.go             # ServiceManager（systemd 安装/启停/卸载）
    │   └── pidfile.go               # 单实例 PID 文件锁
    ├── sampler/
    │   ├── sampler.go               # 采样调度器（ticker loop, backoff）
    │   └── perf.go                  # perf record 子进程管理、权限检测
    ├── storage/storage.go           # 环形缓冲区存储（时间索引、LRU 淘汰）
    ├── export/export.go             # 按时间导出 perf.data + 元数据 + 列表格式化
    ├── flamegraph/flamegraph.go     # 火焰图生成（perf script → stackcollapse → flamegraph.pl）
    ├── breaker/breaker.go           # 安全断路器（CPU 自监控、自动降频）
    ├── log/
    │   ├── log.go                   # 结构化 JSON 日志
    │   └── rotate.go                # 按天轮转日志文件
    └── metrics/metrics.go           # Prometheus /metrics + /health HTTP 服务
```

### 数据流

```
perf record -F 99 -a -g --sleep 10
       │
       ▼
  ┌──────────┐     ┌──────────────────┐     ┌──────────────────┐
  │ perf     │────▶│  Data Directory  │────▶│  CLI 导出         │
  │ .data    │     │  YYYY-MM-DD/     │     │  c4p export get   │
  │ 文件     │     │  HHMMSS.mmm      │     │  "14:30:22"       │
  │          │     │  .perf.data      │     │  --flamegraph     │
  └──────────┘     └──────────────────┘     └────────┬─────────┘
                                                     │
                                             ┌───────▼─────────┐
                                             │ perf script     │
                                             │ → collapse      │
                                             │ → flamegraph.pl │
                                             │ → flame.svg     │
                                             └─────────────────┘
```

---

## Core Commands（完全对齐实际 CLI）

### 1. 生命周期管理

```bash
c4p install                          # 安装 systemd service + 启动
c4p start                            # 启动 daemon
c4p stop                             # 停止 daemon
c4p restart                          # 重启 daemon
c4p status                           # 查看 daemon 状态
c4p uninstall                        # 卸载（保留数据）
c4p uninstall --purge-data           # 卸载 + 清除所有数据
```

### 2. 🎯 时间回溯导出

```bash
# 查询有哪些数据
c4p export list --latest 20                      # 最近 20 个快照
c4p export list --since "14:00" --until "15:00"   # 指定时间范围

# 按时间点导出（🎯 核心）
c4p export get "2026-06-15T14:30:22"               # 完整时间格式
c4p export get "14:30:22"                          # 简写（默认当天）

# 导出 + 一步生成火焰图（最常用的排查场景）
c4p export get "14:30:22" --flamegraph -o /tmp/issue/

# 导出附带元数据
c4p export get "14:30:22" -o /tmp/issue/ -m        # -m = --meta
```

> `export get` 会自动在存储中二分查找最接近请求时间点的快照，输出差异时间。

### 3. 火焰图生成（独立命令）

```bash
c4p flamegraph -i perf.data -o flame.svg                    # 从 perf.data 生成 SVG
c4p flamegraph -i perf.data -o f.svg --colors java           # Java 配色
c4p flamegraph -i perf.data -o f.svg --title "My Profile"    # 自定义标题
c4p flamegraph -i perf.data -o f.svg --width 1600            # 更宽
```

### 4. 健康与监控

```bash
curl http://localhost:9877/health        # 健康检查：{"status":"ok","uptime_seconds":1234}
curl http://localhost:9877/metrics       # Prometheus 指标
```

---

## Workflows

### Workflow 1: 🎯 时间点回溯 — "当时发生了什么？"

```
用户: "今天下午 14:30:22 那会儿CPU飙到90%，当时在跑什么？"

Claude 执行:
  1. c4p export list --since "14:00" --until "15:00"   # 确认有数据
  2. c4p export get "14:30:22" --flamegraph -o /tmp/report/  # 导出+火焰图

产出:
  /tmp/report/
  ├── 143022.000.perf.data        # 原始采样
  ├── 143022.000.perf.data.meta.json  # 元数据（主机名/采样频率/内核版本）
  └── flame.svg                   # 🔥 火焰图

分析输出:
  Matched snapshot: 14:30:20 (diff 2s)
  → 从火焰图顶部看最宽的条就是 CPU 热点
```

### Workflow 2: 即时 Profiling（无 daemon 模式）

```
用户: "现在系统很卡，帮我 profile 一下"

Claude 执行:
  1. perf record -F 99 -a -g --sleep 30 -o /tmp/now.perf.data  # 手动采样 30s
  2. c4p flamegraph -i /tmp/now.perf.data -o /tmp/now.svg       # 生成火焰图
  3. 打开 /tmp/now.svg 分析热点

注意：如果已部署 c4p daemon，直接用 export get 回溯即可，
不需要手动跑 perf。
```

### Workflow 3: 部署 c4p 持续监控

```
用户: "在生产环境部署 c4p"

Claude 执行:
  sudo c4p install         # 一键安装 + 启动
  c4p status               # 验证

验证输出:
  Service installed: true
  Service status:    active
  Data dir:          /var/lib/c4p/ (0B used)
```

之后任何时候发生 CPU 问题：
```
  c4p export get "问题时间点" --flamegraph -o /tmp/rootcause/
```

### Workflow 4: 查看 daemon 运行状况

```
用户: "c4p 运行正常吗？"

Claude 执行:
  c4p status

或通过 HTTP:
  curl http://localhost:9877/health
  curl http://localhost:9877/metrics

Prometheus 关键指标:
  c4p_sampling_cycles_total{status="success"}
  c4p_sampling_cycles_total{status="failed"}
  c4p_sampling_duration_seconds_bucket
  c4p_last_sample_timestamp_seconds
  c4p_disk_usage_bytes
  c4p_disk_available_bytes
  c4p_data_files_total
  c4p_throttle_active
  c4p_errors_total{reason="..."}
  c4p_start_time_seconds
  c4p_uptime_seconds
```

---

## Configuration

配置文件路径：`/etc/c4p/c4p.yaml`（可通过 `--config` 参数或 `C4P_` 环境变量覆盖）

```yaml
# 采样引擎
freq: 99                    # 采样频率 (Hz)
cycle: 10s                  # 每轮采样时长
call-graph: fp              # 调用链: fp | dwarf
cpus: ""                    # 采样指定CPU, "0-3,7"

# 存储
data-dir: /var/lib/c4p/     # 数据目录
max-disk: 5120              # 最大磁盘占用 (MB)
retention: 7                # 保留天数

# 网络
listen: "127.0.0.1:9877"    # HTTP 监听地址

# 日志
log-level: info             # debug | info | warn | error
log-dir: /var/log/c4p/      # 日志目录
log-max-files: 7            # 日志保留文件数

# FlameGraph 脚本路径（空=自动搜索）
flamegraph-dir: ""
```

### 环境变量覆盖

所有配置项均支持通过 `C4P_` 前缀的环境变量覆盖：

```bash
export C4P_DATA_DIR=/data/c4p
export C4P_FREQ=199
export C4P_MAX_DISK=10240
```

优先级：CLI flags > 环境变量 > 配置文件 > 默认值

---

## Storage Model

### 目录结构

```
/var/lib/c4p/
├── 2026-06-15/
│   ├── 143020.000.perf.data        # 14:30:20 那一轮的采样
│   ├── 143030.000.perf.data        # 14:30:30
│   ├── 143040.000.perf.data        # 14:30:40
│   └── ...
├── 2026-06-16/
│   └── ...
```

文件名格式：`HHMMSS.mmm.perf.data`（UTC 时间）

### 淘汰策略

- **按时间**：超过 `retention` 天的数据自动删除
- **按容量**：超过 `max-disk` 限制时，按天淘汰最旧的数据，直到低于 80% 水位
- **紧急淘汰**：磁盘空间不足时，立即淘汰最旧的 10% 文件

### Export 查询逻辑

```
c4p export get "2026-06-15T14:30:22"

1. 重建存储索引（扫描所有 YYYY-MM-DD/*.perf.data）
2. 二分查找最接近 14:30:22 的文件
3. 找到: 2026-06-15/143020.000.perf.data (差 2s)
4. 复制到输出目录
5. 如果 --flamegraph:
   perf script -i 143020.000.perf.data \
     | stackcollapse-perf.pl \
     | flamegraph.pl > flame.svg
6. 如果 --meta: 生成 .meta.json 侧边文件
```

---

## Safety Circuit Breaker

### 启动预检

| 检查项 | 失败处理 |
|--------|---------|
| `perf --version` 是否可用 | Fatal，退出码 3 |
| 内核版本 >= 4.9 | Warning，继续 |
| `perf_event_paranoid` | ≥2 时输出告警，设置 degraded |

### CPU 自监控

```
触发降频: CPU 使用率 > 5% 持续 ≥ 10 个采样点
恢复:     CPU 使用率 < 3% 持续 ≥ 300 秒
效果:     当前仅记录 throttled 状态（未自动降频，预留能力）
```
metrics 指标 `c4p_throttle_active` 反映当前状态。

### 单实例保护

PID 文件锁（`/var/run/c4p.pid`），启动时检测：
- 存在且进程存活 → 拒绝启动
- 存在但进程已死 → 清理后继续
- 正常退出时自动清理

### systemd 自愈

`Restart=on-failure`，崩溃后 5 秒自动重启。

---

## Common Optimization Directions

```
火焰图中看到的热点类型        → 可能的优化方向
──────────────────────────────────────────────────
锁竞争/自旋                 → 减少锁粒度 / 无锁数据结构
序列化(JSON/Protobuf)      → 只序列化必要字段 / 减少次数
正则表达式                   → 预编译 Pattern / 简化
日志打印                     → 减少日志级别 / 异步日志
内存分配频繁                 → 复用对象 / 调整初始容量
系统调用频繁                 → 批处理 / 缓存 / 调整内核参数
中断/上下文切换过多           → 中断合并 / 中断亲缘性绑定
```

---

## Flame Graph 阅读指南

```
火焰图 = CPU 采样"热力图"

  ┌────────────────────────────────────────────────┐
  │ 倒置的调用栈图，顶层 = CPU 正在执行的方法         │
  │ 宽度 = 该调用路径在采样中的占比                    │
  │                                                 │
  │ 读图要点:                                        │
  │  ▸ 顶层宽条 + 无子调用 → 方法自身就是热点           │
  │  ▸ 顶层宽条 + 深调用链 → 顺着宽条往下找真凶         │
  │  ▸ 多个顶层宽条并列 → 多个热点并存                  │
  │  ▸ 和正常时段的火焰图对比 → 新出现的宽条是罪魁祸首   │
  └────────────────────────────────────────────────┘
```

---

## Quick Reference

```bash
# 部署
sudo c4p install                      # 安装 + 启动
c4p status                            # 查看状态
sudo c4p uninstall                     # 卸载（保留数据）
sudo c4p uninstall --purge-data        # 卸载 + 清数据

# 启停
c4p stop                              # 停止
c4p start                             # 启动
c4p restart                           # 重启

# 🎯 时间回溯（核心）
c4p export list --latest 20                                     # 最近 20 个快照
c4p export list --since "14:00" --until "15:00"                  # 按时间范围列出
c4p export get "2026-06-15T14:30:22" -o /tmp/                    # 按时间点导出
c4p export get "14:30:22" --flamegraph -o /tmp/                  # 导出 + 火焰图一步生成

# 火焰图
c4p flamegraph -i perf.data -o flame.svg                         # perf.data → SVG
c4p flamegraph -i perf.data -o f.svg --colors java --width 1600  # Java 配色

# 监控
curl localhost:9877/health
curl localhost:9877/metrics
```

---

## 开发指南

```bash
make build          # 编译到 build/c4p
make install        # 编译后安装到 /usr/local/bin/c4p
make clean          # 清理 build 目录
make fmt            # go fmt 格式化
```

### 依赖

- **平台**: Linux x86_64 (kernel 4.9+)
- **语言**: Go 1.22+
- **系统工具**: `perf` 工具集（`linux-tools-common`）
- **可选**: Perl 5（FlameGraph 火焰图脚本需要）
- **权限**: `CAP_PERFMON` 或 `perf_event_paranoid <= 1`

### 运行时开销

| 配置 | CPU 开销 | 磁盘占用 |
|------|---------|---------|
| 默认 (99Hz, 10s/cycle) | < 1% | ~1-2GB/天 |
| 低开销 (49Hz, 5s/cycle) | < 0.5% | ~0.5GB/天 |

---

## Future Work（代码中尚未实现）

以下功能在 SKILL.md 中有设计但代码尚未落地：

- ~~`c4p export get --remote`~~ 远程导出（设计已预留 HTTP API 端口 9877，待实现）
- ~~单调时钟文件名~~ 当前使用 `time.Now()`，受 NTP 影响
- ~~`c4p daemon` 自动检测 `--per-thread` fallback~~ 当前检测权限但未自动 fallback
