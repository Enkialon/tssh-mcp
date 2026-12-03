# tssh-mcp

> 把本机 `tssh` 包装成标准 **stdio MCP Server**，供 Claude Code、Codex、OpenCode 等 AI 客户端调用。  
> Wrap your local `tssh` client as a standard **stdio MCP Server** for Claude Code, Codex, OpenCode and other AI clients.

[中文](#中文) · [English](#english) · [安装文档 / Installation](INSTALL.md)

```
AI 客户端 / AI client
        ↓ MCP (stdio)
tssh-mcp (Go)
        ↓ exec
tssh
        ↓ SSH
远程服务器 / remote server
```

Go 只负责 MCP 协议、参数校验、进程管理、超时、输出截断和错误返回；连接、认证（密钥 / 密码 / 跳板机）全部沿用 tssh 自己的配置。  
Go only handles the MCP protocol, argument validation, process management, timeouts, output truncation and error reporting. Connections and authentication (keys, passwords, jump hosts) stay entirely in tssh's own configuration.

---

## 中文

### 工具

| 工具 | 作用 | 只读 |
| --- | --- | --- |
| `ssh_list_hosts` | 列出 `~/.ssh/config` 中可用（且通过白名单）的主机别名 | 是 |
| `ssh_exec` | 在远程执行 shell 命令，返回 `stdout`、`stderr`、`exit_code` | 否 |
| `ssh_read_file` | 读取远程 UTF-8 文本文件（默认最多 256 KiB） | 是 |

`ssh_exec` 参数：`host`、`command`、`timeout_seconds`（默认 60，最大 600）、`max_output_bytes`（默认 256 KiB，最大 4 MiB）。

`ssh_read_file` 参数：`host`、`path`、`max_bytes`（默认 256 KiB，最大 4 MiB）。

### 安装

最简单的方式是让 AI 或你自己运行安装脚本，详见 [INSTALL.md](INSTALL.md)，也可以直接下载发布包：

| 平台 | 文件 |
| --- | --- |
| Linux amd64 | `tssh-mcp_<version>_linux_amd64.tar.gz` |
| Linux arm64 | `tssh-mcp_<version>_linux_arm64.tar.gz` |
| Windows amd64 | `tssh-mcp_<version>_windows_amd64.zip` |
| Windows arm64 | `tssh-mcp_<version>_windows_arm64.zip` |

到 [Releases](https://github.com/Enkialon/tssh-mcp/releases) 下载，解压后得到 `tssh-mcp`（Windows 为 `tssh-mcp.exe`）、`README.md` 和 `INSTALL.md`，放到任意目录即可。发布页同时提供 `SHA256SUMS.txt` 校验文件。推送 `v*` 标签后 GitHub Actions 会自动构建并发布这些包。

### 本地构建

要求 Go **1.26+**（`go.mod` 声明的版本，官方 MCP SDK 要求 1.25+）。

```powershell
cd V:\project\github\tssh-mcp
go build -o tssh-mcp.exe ./cmd/tssh-mcp
```

自检（不会连接远程主机）：

```powershell
.\tssh-mcp.exe -check
.\tssh-mcp.exe -version
```

> 如果 PATH 里的 Go 太旧，例如 scoop 装的旧版本，先切换到新版再构建：
> `scoop reset go@1.26.4`

### 本地打包

不想等 CI 时，可以在本机直接产出与 Release 相同的压缩包：

```powershell
# Windows（PowerShell）
.\scripts\build.ps1              # 版本号取 git describe
.\scripts\build.ps1 -Version 1.0.0
```

```bash
# Linux / macOS
./scripts/build.sh              # 版本号取 git describe
./scripts/build.sh 1.0.0
```

产物在 `dist/`：

- `tssh-mcp_<version>_linux_{amd64,arm64}.tar.gz`
- `tssh-mcp_<version>_windows_{amd64,arm64}.zip`
- `SHA256SUMS.txt`

> Linux 下需要 `zip` 命令，例如 `sudo apt install zip`。

发布新版本：

```bash
git tag v1.0.0
git push origin v1.0.0
```

推送标签后 `.github/workflows/release.yml` 会自动构建四个平台的包并创建 GitHub Release；也可以在 Actions 页面手动运行该 workflow，只产出构建产物、不发布。

### 接入 AI 客户端

路径按你的实际位置替换。建议在客户端配置里同时设置 `TSSH_MCP_ALLOWED_HOSTS`。

#### Claude Code

```bash
claude mcp add tssh -- ~/.local/bin/tssh-mcp
```

Windows：

```powershell
claude mcp add tssh -- V:\project\github\tssh-mcp\tssh-mcp.exe
```

带环境变量：

```bash
claude mcp add tssh \
  -e TSSH_MCP_ALLOWED_HOSTS=vhyng,腾讯云Beijing \
  -e TSSH_MCP_POLICY=guarded \
  -- ~/.local/bin/tssh-mcp
```

或项目内 `.mcp.json`：

```json
{
  "mcpServers": {
    "tssh": {
      "command": "/home/you/.local/bin/tssh-mcp",
      "args": [],
      "env": {
        "TSSH_MCP_ALLOWED_HOSTS": "vhyng,腾讯云Beijing",
        "TSSH_MCP_POLICY": "guarded"
      }
    }
  }
}
```

#### Codex（`~/.codex/config.toml`）

```toml
[mcp_servers.tssh]
command = '/home/you/.local/bin/tssh-mcp'
args = []

[mcp_servers.tssh.env]
TSSH_MCP_ALLOWED_HOSTS = "vhyng,腾讯云Beijing"
TSSH_MCP_POLICY = "guarded"
```

#### OpenCode（`opencode.json`）

```json
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "tssh": {
      "type": "local",
      "command": ["/home/you/.local/bin/tssh-mcp"],
      "enabled": true,
      "environment": {
        "TSSH_MCP_ALLOWED_HOSTS": "vhyng,腾讯云Beijing",
        "TSSH_MCP_POLICY": "guarded"
      }
    }
  }
}
```

### 配置项（环境变量）

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `TSSH_MCP_TSSH_PATH` | PATH 中的 `tssh` | 指定 tssh 可执行文件路径 |
| `TSSH_MCP_SSH_CONFIG` | `~/.ssh/config` | 主机列表来源，支持 `Include` |
| `TSSH_MCP_ALLOWED_HOSTS` | 空（= config 中全部主机） | 逗号分隔的白名单，支持 `*` 通配，匹配别名或 HostName。**不能**用 `user@host` 绕过 |
| `TSSH_MCP_POLICY` | `guarded` | `guarded`：拦截危险命令；`readonly`：只允许只读命令；`full`：不做命令级检查 |
| `TSSH_MCP_ALLOW_DANGEROUS` | `0` | `1` 时 `guarded` 模式跳过危险命令拦截 |
| `TSSH_MCP_EXTRA_ARGS` | 空 | 追加给每次 tssh 调用的参数，按空格切分，例如 `-o ConnectTimeout=10` |
| `TSSH_MCP_AUDIT_LOG` | `%APPDATA%\tssh-mcp\audit.log`（Windows）/ `~/.config/tssh-mcp/audit.log`（Linux） | JSONL 审计日志；设置 `off` 关闭 |
| `TSSH_MCP_DEBUG` | `0` | `1` 输出 SDK/服务日志到 stderr |

### 安全模型

第一版就按“最小权限”设计：

1. **主机白名单**：AI 只能传 `ssh_list_hosts` 返回的别名。不在 ssh config 里、或不在 `TSSH_MCP_ALLOWED_HOSTS` 中的目标一律拒绝，避免 AI 把数据发往任意主机。
2. **危险命令拦截**（默认 `guarded`）：`rm -rf`、`shutdown/reboot`、`dd of=/dev/`、`mkfs`、`systemctl stop`、`kubectl delete`、`git push --force`、SQL `DROP/DELETE`、`curl | sh` 等会被服务端拒绝，并写入审计日志。拒绝后应让用户手工执行，而不是绕过。
3. **readonly 模式**：`TSSH_MCP_POLICY=readonly` 时只允许 `ls/cat/df/ps/journalctl status/docker ps/...` 等命令，并拒绝 `; & | $ > <` 等 shell 操作符。
4. **审批在客户端**：MCP Server 无法弹窗向用户确认。真正的“逐次审批”由 Claude Code / Codex / OpenCode 的工具权限提示完成。**不要把 `ssh_exec` 设为 always allow**。
5. **审计日志**：每次调用记录 host、命令/路径、策略结果、退出码、耗时，默认在用户配置目录下的 `tssh-mcp/audit.log`。

> 注意：命令黑名单是纵深防御，不是沙箱。对抗性命令（base64、脚本文件、编译执行等）总能绕过文本匹配。真正的安全边界是主机白名单 + 客户端审批 + tssh 的账号权限。

### 使用前提

- 先在本机用 tssh 手工连接一次目标主机，确认密钥/密码、host key 都已处理好。MCP 调用的 tssh 没有交互终端，无法替你输入密码或确认 host key。
- 远程需要 POSIX shell（`ssh_read_file` 用 `head -c`，路径用 POSIX 单引号转义）。Windows OpenSSH 远程主机不支持 `ssh_read_file`，可改用 `ssh_exec` + `type`。
- 单次输出有上限；日志特别大时用 `tail`/`grep` 或调大 `max_output_bytes`。

### 排障

```bash
tssh-mcp -check
```

会打印策略、tssh 路径、ssh config、白名单、审计日志位置和解析到的主机。常见问题：

- `tssh executable not found`：安装 tssh，或设置 `TSSH_MCP_TSSH_PATH`。
- `unknown host`：别名必须来自 ssh config（`Host xxx`），可先用 `ssh_list_hosts` 查看。
- `blocked by the allowlist`：检查 `TSSH_MCP_ALLOWED_HOSTS` 是否包含该别名或 HostName。
- 命令被 policy 拒绝：错误里会带规则名；确认安全后手工执行，或按需调整策略。

### 后续

当前只实现 stdio。以后如果多个 AI 客户端需要共享同一个 MCP 进程，可增加 Streamable HTTP transport；核心工具逻辑不需要重写。

---

## English

### Tools

| Tool | Purpose | Read-only |
| --- | --- | --- |
| `ssh_list_hosts` | List host aliases from `~/.ssh/config` that are available (and pass the allowlist) | Yes |
| `ssh_exec` | Run a shell command remotely and return `stdout`, `stderr`, `exit_code` | No |
| `ssh_read_file` | Read a remote UTF-8 text file (256 KiB by default) | Yes |

`ssh_exec` parameters: `host`, `command`, `timeout_seconds` (default 60, max 600), `max_output_bytes` (default 256 KiB, max 4 MiB).

`ssh_read_file` parameters: `host`, `path`, `max_bytes` (default 256 KiB, max 4 MiB).

### Installation

The easiest way is to let an AI or yourself run the install script — see [INSTALL.md](INSTALL.md). You can also download a release archive directly:

| Platform | File |
| --- | --- |
| Linux amd64 | `tssh-mcp_<version>_linux_amd64.tar.gz` |
| Linux arm64 | `tssh-mcp_<version>_linux_arm64.tar.gz` |
| Windows amd64 | `tssh-mcp_<version>_windows_amd64.zip` |
| Windows arm64 | `tssh-mcp_<version>_windows_arm64.zip` |

Download from [Releases](https://github.com/Enkialon/tssh-mcp/releases). After extracting you get `tssh-mcp` (`tssh-mcp.exe` on Windows), `README.md` and `INSTALL.md`; put the binary anywhere you like. Each release also ships `SHA256SUMS.txt`. Pushing a `v*` tag makes GitHub Actions build and publish these archives automatically.

### Build from source

Go **1.26+** is required (the version declared in `go.mod`; the official MCP SDK needs 1.25+).

```bash
go build -o tssh-mcp ./cmd/tssh-mcp
```

Self-check (does not connect to any remote host):

```bash
./tssh-mcp -check
./tssh-mcp -version
```

### Package locally

If you don't want to wait for CI, build the same archives locally:

```bash
# Linux / macOS
./scripts/build.sh              # version from git describe
./scripts/build.sh 1.0.0
```

```powershell
# Windows (PowerShell)
.\scripts\build.ps1
.\scripts\build.ps1 -Version 1.0.0
```

Output in `dist/`:

- `tssh-mcp_<version>_linux_{amd64,arm64}.tar.gz`
- `tssh-mcp_<version>_windows_{amd64,arm64}.zip`
- `SHA256SUMS.txt`

> On Linux the `zip` command is required, e.g. `sudo apt install zip`.

Release a new version:

```bash
git tag v1.0.0
git push origin v1.0.0
```

Pushing the tag makes `.github/workflows/release.yml` build all four platforms and create a GitHub Release. You can also run the workflow manually from the Actions page to build artifacts without publishing.

### Client setup

Replace the paths with your own. Setting `TSSH_MCP_ALLOWED_HOSTS` in the client config is strongly recommended.

#### Claude Code

```bash
claude mcp add tssh -- ~/.local/bin/tssh-mcp
```

Windows:

```powershell
claude mcp add tssh -- V:\project\github\tssh-mcp\tssh-mcp.exe
```

With environment variables:

```bash
claude mcp add tssh \
  -e TSSH_MCP_ALLOWED_HOSTS=vhyng,腾讯云Beijing \
  -e TSSH_MCP_POLICY=guarded \
  -- ~/.local/bin/tssh-mcp
```

Or `.mcp.json` in your project:

```json
{
  "mcpServers": {
    "tssh": {
      "command": "/home/you/.local/bin/tssh-mcp",
      "args": [],
      "env": {
        "TSSH_MCP_ALLOWED_HOSTS": "vhyng,腾讯云Beijing",
        "TSSH_MCP_POLICY": "guarded"
      }
    }
  }
}
```

#### Codex (`~/.codex/config.toml`)

```toml
[mcp_servers.tssh]
command = '/home/you/.local/bin/tssh-mcp'
args = []

[mcp_servers.tssh.env]
TSSH_MCP_ALLOWED_HOSTS = "vhyng,腾讯云Beijing"
TSSH_MCP_POLICY = "guarded"
```

#### OpenCode (`opencode.json`)

```json
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "tssh": {
      "type": "local",
      "command": ["/home/you/.local/bin/tssh-mcp"],
      "enabled": true,
      "environment": {
        "TSSH_MCP_ALLOWED_HOSTS": "vhyng,腾讯云Beijing",
        "TSSH_MCP_POLICY": "guarded"
      }
    }
  }
}
```

### Configuration (environment variables)

| Variable | Default | Description |
| --- | --- | --- |
| `TSSH_MCP_TSSH_PATH` | `tssh` on PATH | Path to the tssh executable |
| `TSSH_MCP_SSH_CONFIG` | `~/.ssh/config` | Source of hosts; `Include` is supported |
| `TSSH_MCP_ALLOWED_HOSTS` | empty (= all hosts in the config) | Comma-separated allowlist, supports `*`; matches aliases or HostName. **Cannot** be bypassed with `user@host` |
| `TSSH_MCP_POLICY` | `guarded` | `guarded`: block dangerous commands; `readonly`: only read-only commands; `full`: no command-level checks |
| `TSSH_MCP_ALLOW_DANGEROUS` | `0` | `1` skips the dangerous-command denylist in `guarded` mode |
| `TSSH_MCP_EXTRA_ARGS` | empty | Extra arguments appended to every tssh call, split on spaces, e.g. `-o ConnectTimeout=10` |
| `TSSH_MCP_AUDIT_LOG` | `%APPDATA%\tssh-mcp\audit.log` (Windows) / `~/.config/tssh-mcp/audit.log` (Linux) | JSONL audit log; set to `off` to disable |
| `TSSH_MCP_DEBUG` | `0` | `1` writes SDK/server logs to stderr |

### Security model

Designed around least privilege from the start:

1. **Host allowlist**: the AI may only pass aliases returned by `ssh_list_hosts`. Targets that are not in the ssh config, or not in `TSSH_MCP_ALLOWED_HOSTS`, are always rejected — the AI cannot send data to an arbitrary host.
2. **Dangerous-command blocking** (default `guarded`): `rm -rf`, `shutdown/reboot`, `dd of=/dev/`, `mkfs`, `systemctl stop`, `kubectl delete`, `git push --force`, SQL `DROP/DELETE`, `curl | sh`, etc. are rejected by the server and written to the audit log. When blocked, ask the user to run the command manually instead of bypassing the policy.
3. **readonly mode**: with `TSSH_MCP_POLICY=readonly` only commands such as `ls/cat/df/ps/journalctl status/docker ps/...` are allowed, and shell operators `; & | $ > <` are refused.
4. **Approval lives in the client**: an MCP server cannot pop up a confirmation dialog. Real per-call approval comes from Claude Code / Codex / OpenCode tool-permission prompts. **Do not set `ssh_exec` to always allow.**
5. **Audit log**: every call records host, command/path, policy result, exit code and duration, under `tssh-mcp/audit.log` in the user config directory by default.

> Note: the command denylist is defense in depth, not a sandbox. Adversarial commands (base64, script files, compiling and running code, etc.) can always evade text matching. The real security boundary is the host allowlist + client approval + the permissions of the tssh account.

### Prerequisites

- Connect to the target host manually with tssh once so keys/passwords and the host key are handled. The tssh invoked by the MCP server has no interactive terminal, so it cannot enter a password or confirm a host key for you.
- The remote side needs a POSIX shell (`ssh_read_file` uses `head -c` and POSIX single-quote escaping). Windows OpenSSH remote hosts do not support `ssh_read_file`; use `ssh_exec` with `type` instead.
- A single output is capped; for very large logs use `tail`/`grep` or raise `max_output_bytes`.

### Troubleshooting

```bash
tssh-mcp -check
```

Prints the policy, tssh path, ssh config, allowlist, audit log location and resolved hosts. Common issues:

- `tssh executable not found`: install tssh, or set `TSSH_MCP_TSSH_PATH`.
- `unknown host`: the alias must come from the ssh config (`Host xxx`); list hosts with `ssh_list_hosts` first.
- `blocked by the allowlist`: check whether `TSSH_MCP_ALLOWED_HOSTS` contains that alias or HostName.
- A command rejected by policy: the error includes the rule name; run it manually once you are sure, or adjust the policy.

### Roadmap

Only stdio is implemented for now. If several AI clients ever need to share one MCP process, Streamable HTTP transport can be added without rewriting the core tool logic.
