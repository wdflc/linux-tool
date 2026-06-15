# c4p 使用文档

## 触发方式

### 自然语言触发

| 你说 | 触发动作 |
|------|---------|
| "CPU 飙高到 90%，帮我查一下" | → 按时间点回溯或即时采样 |
| "今天下午 14:30 那会儿CPU很高" | → `c4p export get "14:30" --flamegraph` |
| "部署 c4p" | → `sudo c4p install` |
| "c4p 状态怎么样" | → `c4p status` |
| "帮我生成火焰图" | → `c4p flamegraph` |
| "10:15 那个时间点的采样导出来" | → `c4p export get "10:15:00"` |

### 显式调用

```
/cpu-profiling 帮我查一下今天下午14:30的CPU情况
/cpu-profiling 在测试环境部署c4p
/cpu-profiling 查看c4p运行状态
```

---

## 命令总览

### 1. 部署与生命周期

```bash
sudo c4p install                         # 安装 systemd service + 开机自启 + 立即启动
c4p start                                # 启动 daemon（通过 systemctl）
c4p stop                                 # 停止 daemon
c4p restart                              # 重启 daemon
c4p status                               # 查看 daemon 运行状态
sudo c4p uninstall                        # 卸载（保留数据目录）
sudo c4p uninstall --purge-data           # 卸载 + 清除所有采样数据
```

### 2. 🎯 时间回溯导出（核心功能）

```bash
# 查询数据
c4p export list --latest 20                          # 最近20个快照
c4p export list --since "14:00" --until "15:00"       # 指定时间范围列出

# 按时间点导出（自动二分查找最接近的快照）
c4p export get "2026-06-15T14:30:22"                  # 完整时间格式
c4p export get "14:30:22"                             # 简写（默认当天）
c4p export get "14:30:22" -o /tmp/issue/               # 指定输出目录
c4p export get "14:30:22" -o /tmp/issue/ -m            # 附带元数据 sidecar
c4p export get "14:30:22" --flamegraph -o /tmp/issue/  # 🎯 导出 + 火焰图一步生成
```

### 3. 火焰图生成

```bash
# 从已导出的 perf.data 生成 SVG
c4p flamegraph -i /tmp/issue/143020.000.perf.data -o /tmp/flame.svg

# 自定义标题和配色
c4p flamegraph -i perf.data -o fg.svg --title "CPU Profile" --colors java --width 1600
```

### 4. 健康与监控

```bash
curl http://localhost:9877/health        # {"status":"ok","uptime_seconds":12345}
curl http://localhost:9877/metrics       # Prometheus 指标
```

---

## 常用场景

### 场景一：CPU 飙高回溯

```
你: "今天下午 14:30:22 CPU 飙到 90%，当时在跑什么？"

Claude 执行:
  → c4p export list --since "14:00" --until "15:00"    # 确认时间段有数据
  → c4p export get "14:30:22" --flamegraph -o /tmp/report/  # 导出+火焰图

产出:
  /tmp/report/
  ├── 143020.000.perf.data          # 原始采样
  ├── 143020.000.perf.data.meta.json # 元数据（主机名/采样频率/时长/内核版本）
  └── flame.svg                     # 火焰图（浏览器直接打开查看）
```

### 场景二：部署 c4p

```
你: "在测试环境部署 c4p"

Claude 执行:
  → sudo c4p install
  → c4p status

验证:
  ✓ systemd service 已安装并启动
  ✓ 开机自启已启用
  ✓ 采样引擎正常运行
```

### 场景三：即时采样（无 daemon 环境）

```
你: "现在系统很卡，帮我 profile 一下"

Claude 执行:
  → perf record -F 99 -a -g --sleep 30 -o /tmp/now.perf.data
  → c4p flamegraph -i /tmp/now.perf.data -o /tmp/now.svg
```

---

## 输出产物说明

| 产物 | 格式 | 说明 |
|------|------|------|
| `*.perf.data` | 二进制 | perf 原始采样数据，可用 `perf script` 自行分析 |
| `*.meta.json` | JSON | 元数据：时间戳、主机名、采样频率、内核版本等 |
| `flame.svg` | SVG | 交互式火焰图，浏览器直接打开，悬停查看调用栈 |

---

## 配置文件

路径：`/etc/c4p/c4p.yaml`

```yaml
freq: 99               # 采样频率 (Hz)
cycle: 10s             # 每轮采集时长
call-graph: fp         # 调用链：fp(默认) | dwarf
cpus: ""               # 采集指定CPU，空=全部
data-dir: /var/lib/c4p/ # 数据目录
max-disk: 5120          # 最大磁盘占用 (MB)
retention: 7            # 数据保留天数
listen: 127.0.0.1:9877  # HTTP 监听地址
log-level: info         # 日志级别
log-dir: /var/log/c4p/  # 日志目录
log-max-files: 7        # 日志保留文件数
flamegraph-dir: ""      # FlameGraph 脚本目录（自动搜索）
```

环境变量覆盖：`C4P_DATA_DIR=/data/c4p C4P_FREQ=199 c4p daemon`

---

## 依赖

- Linux x86_64（kernel 4.9+）
- `perf` 工具集（`sudo apt install linux-tools-common`）
- Go 1.22+（编译）
- Perl 5（FlameGraph 脚本）
- 权限：`CAP_PERFMON` 或 `sysctl -w kernel.perf_event_paranoid=1`
