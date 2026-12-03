# 安装 / Installation

[中文](#中文) · [English](#english)

`tssh-mcp` 是一个单文件 Go 程序，运行时不需要 Go 环境。安装 = 下载对应平台的发布包 + 把可执行文件放到 PATH。  
`tssh-mcp` is a single Go binary; no Go toolchain is needed at runtime. Installing means downloading the archive for your platform and putting the binary on your PATH.

---

## 中文

### 前置条件

- 已安装并配置好 `tssh`。先用它手工连接一次目标主机，确认密钥/密码和 host key 都已处理（MCP 调用的 tssh 没有交互终端）。
- 能访问 GitHub Releases。

### 一键安装

Linux / macOS（macOS 暂未发布，需从源码构建）：

```bash
curl -fsSL https://raw.githubusercontent.com/Enkialon/tssh-mcp/master/scripts/install.sh | bash
```

Windows（PowerShell）：

```powershell
irm https://raw.githubusercontent.com/Enkialon/tssh-mcp/master/scripts/install.ps1 | iex
```

脚本会从 [GitHub Releases](https://github.com/Enkialon/tssh-mcp/releases) 下载最新版本的 `amd64` / `arm64` 包，用 `SHA256SUMS.txt` 校验后安装：

- Linux：`~/.local/bin/tssh-mcp`
- Windows：`%LOCALAPPDATA%\Programs\tssh-mcp\tssh-mcp.exe`，并自动加入用户 PATH

指定版本或安装目录：

```bash
TSSH_MCP_VERSION=1.0.0 TSSH_MCP_INSTALL_DIR=/usr/local/bin \
  curl -fsSL https://raw.githubusercontent.com/Enkialon/tssh-mcp/master/scripts/install.sh | bash
```

```powershell
$env:TSSH_MCP_VERSION = "1.0.0"
$env:TSSH_MCP_INSTALL_DIR = "C:\tools\tssh-mcp"
irm https://raw.githubusercontent.com/Enkialon/tssh-mcp/master/scripts/install.ps1 | iex
```

### 让 AI 自动安装

把下面整段复制给 Claude Code、Codex、OpenCode 等能执行 shell 命令的 AI 客户端：

```text
请在这台机器上安装 tssh-mcp（https://github.com/Enkialon/tssh-mcp）。
步骤：
1. 判断操作系统和 CPU 架构：Linux 或 Windows，amd64 或 arm64。
2. Linux 执行：
   curl -fsSL https://raw.githubusercontent.com/Enkialon/tssh-mcp/master/scripts/install.sh | bash
   Windows PowerShell 执行：
   irm https://raw.githubusercontent.com/Enkialon/tssh-mcp/master/scripts/install.ps1 | iex
3. 执行 tssh-mcp -version 确认安装成功；如果提示 command not found，把安装目录加入 PATH 后重试。
4. 执行 tssh-mcp -check，把输出里的 tssh 路径、白名单和审计日志位置告诉我。
5. 不要修改 ~/.ssh/config，不要安装或改动 tssh。
6. 最后告诉我：可执行文件绝对路径、版本号、以及注册到 MCP 客户端的命令。
```

AI 只需要执行命令；脚本自带校验，失败会直接退出，不会留下半成品。

### 手动安装

#### Linux

从 [Releases](https://github.com/Enkialon/tssh-mcp/releases) 下载对应架构的 `tar.gz`，或按下面命令操作（以 `1.0.0`、`amd64` 为例）：

```bash
VERSION=1.0.0
ARCH=amd64   # ARM 机器改成 arm64
NAME="tssh-mcp_${VERSION}_linux_${ARCH}"
BASE="https://github.com/Enkialon/tssh-mcp/releases/download/v${VERSION}"

curl -fLO "${BASE}/${NAME}.tar.gz"
curl -fLO "${BASE}/SHA256SUMS.txt"
grep -F "${NAME}.tar.gz" SHA256SUMS.txt | sha256sum -c -

tar -xzf "${NAME}.tar.gz"
install -m 0755 "${NAME}/tssh-mcp" ~/.local/bin/tssh-mcp
tssh-mcp -version
```

#### Windows（PowerShell）

```powershell
$VERSION = "1.0.0"
$ARCH = "amd64"   # ARM 机器改成 arm64
$NAME = "tssh-mcp_${VERSION}_windows_${ARCH}"
$BASE = "https://github.com/Enkialon/tssh-mcp/releases/download/v$VERSION"

Invoke-WebRequest "$BASE/$NAME.zip" -OutFile "$NAME.zip"
Invoke-WebRequest "$BASE/SHA256SUMS.txt" -OutFile "SHA256SUMS.txt"
$expected = ((Select-String -Path SHA256SUMS.txt -Pattern ([regex]::Escape("$NAME.zip"))).Line -split '\s+')[0]
$actual = (Get-FileHash "$NAME.zip" -Algorithm SHA256).Hash
if ($expected -ne $actual) { throw "sha256 mismatch" }

Expand-Archive "$NAME.zip" -DestinationPath .
$dest = "$env:LOCALAPPDATA\Programs\tssh-mcp"
New-Item -ItemType Directory -Force $dest | Out-Null
Copy-Item "$NAME\tssh-mcp.exe" $dest -Force

# 加入用户 PATH（新开终端生效）
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if (($userPath -split ';') -notcontains $dest) {
  [Environment]::SetEnvironmentVariable("Path", "$userPath;$dest", "User")
}
```

### 注册到 MCP 客户端

安装目录按实际位置替换。

#### Claude Code

```bash
claude mcp add tssh -- ~/.local/bin/tssh-mcp
```

```powershell
claude mcp add tssh -- "$env:LOCALAPPDATA\Programs\tssh-mcp\tssh-mcp.exe"
```

建议同时设置主机白名单：

```bash
claude mcp add tssh \
  -e TSSH_MCP_ALLOWED_HOSTS=vhyng,腾讯云Beijing \
  -e TSSH_MCP_POLICY=guarded \
  -- ~/.local/bin/tssh-mcp
```

#### 其他客户端

Codex、OpenCode 和 `.mcp.json` 的配置示例见 [README.md](README.md#接入-ai-客户端)。

### 验证

```bash
tssh-mcp -version
tssh-mcp -check
```

`-check` 不会连接远程主机，只打印策略、tssh 路径、ssh config、白名单、审计日志位置和解析到的主机。确认配置无误后，在 AI 客户端里调用 `ssh_list_hosts` 测试。

### 升级 / 卸载

- 升级：重新运行安装脚本即可覆盖旧版本；也可以指定 `TSSH_MCP_VERSION` 固定版本。
- 卸载：删除可执行文件，并移除 MCP 客户端里对应的 server 配置。
  - Linux：`rm ~/.local/bin/tssh-mcp`
  - Windows：`Remove-Item "$env:LOCALAPPDATA\Programs\tssh-mcp" -Recurse -Force`

---

## English

### Prerequisites

- `tssh` is installed and configured. Connect to your target host manually once so keys/passwords and the host key are handled (the tssh invoked by the MCP server has no interactive terminal).
- Access to GitHub Releases.

### One-line install

Linux (macOS builds are not published yet; build from source):

```bash
curl -fsSL https://raw.githubusercontent.com/Enkialon/tssh-mcp/master/scripts/install.sh | bash
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/Enkialon/tssh-mcp/master/scripts/install.ps1 | iex
```

The script downloads the latest `amd64` / `arm64` archive from [GitHub Releases](https://github.com/Enkialon/tssh-mcp/releases), verifies it against `SHA256SUMS.txt`, and installs it to:

- Linux: `~/.local/bin/tssh-mcp`
- Windows: `%LOCALAPPDATA%\Programs\tssh-mcp\tssh-mcp.exe` (also added to the user PATH)

Pin a version or choose a directory:

```bash
TSSH_MCP_VERSION=1.0.0 TSSH_MCP_INSTALL_DIR=/usr/local/bin \
  curl -fsSL https://raw.githubusercontent.com/Enkialon/tssh-mcp/master/scripts/install.sh | bash
```

```powershell
$env:TSSH_MCP_VERSION = "1.0.0"
$env:TSSH_MCP_INSTALL_DIR = "C:\tools\tssh-mcp"
irm https://raw.githubusercontent.com/Enkialon/tssh-mcp/master/scripts/install.ps1 | iex
```

### Let an AI install it

Paste the whole block below into Claude Code, Codex, OpenCode or any AI client that can run shell commands:

```text
Install tssh-mcp (https://github.com/Enkialon/tssh-mcp) on this machine.
Steps:
1. Detect the operating system and CPU architecture: Linux or Windows, amd64 or arm64.
2. On Linux run:
   curl -fsSL https://raw.githubusercontent.com/Enkialon/tssh-mcp/master/scripts/install.sh | bash
   On Windows PowerShell run:
   irm https://raw.githubusercontent.com/Enkialon/tssh-mcp/master/scripts/install.ps1 | iex
3. Run `tssh-mcp -version` to confirm the install; if the command is not found, add the install directory to PATH and retry.
4. Run `tssh-mcp -check` and report the tssh path, allowlist and audit log location from the output.
5. Do not modify ~/.ssh/config and do not install or change tssh.
6. Finally report the absolute binary path, the version, and the command to register the server with my MCP client.
```

The AI only needs to run commands; the script verifies checksums and exits on failure, so nothing is left half-installed.

### Manual install

#### Linux

Download the archive for your architecture from [Releases](https://github.com/Enkialon/tssh-mcp/releases), or run (using `1.0.0` / `amd64` as an example):

```bash
VERSION=1.0.0
ARCH=amd64   # use arm64 on ARM
NAME="tssh-mcp_${VERSION}_linux_${ARCH}"
BASE="https://github.com/Enkialon/tssh-mcp/releases/download/v${VERSION}"

curl -fLO "${BASE}/${NAME}.tar.gz"
curl -fLO "${BASE}/SHA256SUMS.txt"
grep -F "${NAME}.tar.gz" SHA256SUMS.txt | sha256sum -c -

tar -xzf "${NAME}.tar.gz"
install -m 0755 "${NAME}/tssh-mcp" ~/.local/bin/tssh-mcp
tssh-mcp -version
```

#### Windows (PowerShell)

```powershell
$VERSION = "1.0.0"
$ARCH = "amd64"   # use arm64 on ARM
$NAME = "tssh-mcp_${VERSION}_windows_${ARCH}"
$BASE = "https://github.com/Enkialon/tssh-mcp/releases/download/v$VERSION"

Invoke-WebRequest "$BASE/$NAME.zip" -OutFile "$NAME.zip"
Invoke-WebRequest "$BASE/SHA256SUMS.txt" -OutFile "SHA256SUMS.txt"
$expected = ((Select-String -Path SHA256SUMS.txt -Pattern ([regex]::Escape("$NAME.zip"))).Line -split '\s+')[0]
$actual = (Get-FileHash "$NAME.zip" -Algorithm SHA256).Hash
if ($expected -ne $actual) { throw "sha256 mismatch" }

Expand-Archive "$NAME.zip" -DestinationPath .
$dest = "$env:LOCALAPPDATA\Programs\tssh-mcp"
New-Item -ItemType Directory -Force $dest | Out-Null
Copy-Item "$NAME\tssh-mcp.exe" $dest -Force

# Add to the user PATH (takes effect in a new terminal)
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if (($userPath -split ';') -notcontains $dest) {
  [Environment]::SetEnvironmentVariable("Path", "$userPath;$dest", "User")
}
```

### Register with an MCP client

Replace the install path with yours.

#### Claude Code

```bash
claude mcp add tssh -- ~/.local/bin/tssh-mcp
```

```powershell
claude mcp add tssh -- "$env:LOCALAPPDATA\Programs\tssh-mcp\tssh-mcp.exe"
```

Setting a host allowlist is recommended:

```bash
claude mcp add tssh \
  -e TSSH_MCP_ALLOWED_HOSTS=vhyng,腾讯云Beijing \
  -e TSSH_MCP_POLICY=guarded \
  -- ~/.local/bin/tssh-mcp
```

#### Other clients

See [README.md](README.md#client-setup) for Codex, OpenCode and `.mcp.json` examples.

### Verify

```bash
tssh-mcp -version
tssh-mcp -check
```

`-check` does not connect to any remote host; it prints the policy, tssh path, ssh config, allowlist, audit log location and resolved hosts. Once it looks right, call `ssh_list_hosts` from your AI client.

### Upgrade / uninstall

- Upgrade: re-run the install script (it overwrites the old binary), optionally with `TSSH_MCP_VERSION` pinned.
- Uninstall: delete the binary and remove the server entry from your MCP client.
  - Linux: `rm ~/.local/bin/tssh-mcp`
  - Windows: `Remove-Item "$env:LOCALAPPDATA\Programs\tssh-mcp" -Recurse -Force`
