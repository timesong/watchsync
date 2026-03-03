# watchsync

[![CI](https://github.com/watchsync/watchsync/actions/workflows/ci.yml/badge.svg)](https://github.com/watchsync/watchsync/actions/workflows/ci.yml)

一个基于 Go 语言的轻量级单向文件夹实时同步工具。监控源文件夹的任何变化（新增、修改、删除、重命名），并即时同步到目标文件夹。

## 特性

- ✅ **实时监控**：基于 `fsnotify`，跨平台支持 Linux / Windows / macOS
- ✅ **递归监控**：自动监控所有子目录，并动态注册新建子目录
- ✅ **事件防抖**：合并短时间内同一文件的频繁写入事件，避免重复拷贝
- ✅ **启动全量同步**：程序启动时可选执行一次全量对比同步，保证基础一致性
- ✅ **原子写入**：使用临时文件 + rename 保证目标文件写入完整性
- ✅ **零依赖部署**：CGO_ENABLED=0 静态编译，单一二进制，无需运行时依赖
- ✅ **完善单元测试**：覆盖 syncer / handler / watcher 各层逻辑

## 快速开始

### 直接使用命令行参数

```bash
./watchsync --src /path/to/source --dst /path/to/target
```

### 使用配置文件（YAML）

```bash
./watchsync --config watchsync.yaml
```

`watchsync.yaml` 示例：

```yaml
src: /data/source
dst: /data/backup
full_sync: true
debounce_ms: 300
ignores:
  - "*.tmp"
  - ".git"
```

### 全部参数说明

| 参数           | 默认值  | 说明                             |
|----------------|---------|----------------------------------|
| `--src`        | *(必填)* | 源文件夹路径                    |
| `--dst`        | *(必填)* | 目标文件夹路径                  |
| `--full-sync`  | `true`  | 启动时执行全量同步               |
| `--debounce`   | `200`   | 事件防抖延迟（毫秒）             |
| `--config`     | *(可选)* | YAML 配置文件路径               |

## 构建

```bash
# 本地构建
go build -o watchsync ./

# 跨平台构建 Linux amd64
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o watchsync-linux-amd64 ./

# 跨平台构建 Windows amd64
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o watchsync-windows-amd64.exe ./
```

## 运行测试

```bash
go test ./... -v -race -count=1
```

## 作为系统服务运行

### Linux（systemd）

```ini
[Unit]
Description=watchsync file sync daemon
After=network.target

[Service]
ExecStart=/usr/local/bin/watchsync --src /data/source --dst /data/backup
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl enable --now watchsync
```

### Windows（NSSM）

```powershell
nssm install watchsync "C:\tools\watchsync.exe" "--src C:\source --dst C:\backup"
nssm start watchsync
```

## 架构

```
main.go                  # 程序入口：初始化、全量同步、启动监控
internal/
  config/config.go       # 配置解析（CLI flags + YAML）
  syncer/syncer.go       # 文件 I/O：复制、删除、全量同步
  handler/handler.go     # 事件防抖 + 分发
  watcher/watcher.go     # fsnotify 递归封装
.github/workflows/ci.yml # CI/CD：lint + test + 多平台构建 + Release
```

## License

MIT
