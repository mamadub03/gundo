<div align="center">

<img src="./assets/gundo_logo.png" alt="Gundo Logo" width="600">


An open-source C2 framework built in Go for authorized red teaming and adversary emulation, utilizing GitHub Issues to mask operator traffic as normal network traffic

<img src="https://img.shields.io/badge/Go-1A2838?style=for-the-badge&logo=go&logoColor=6CABDD" />
<img src="https://img.shields.io/badge/GitHub_Issues-1A2838?style=for-the-badge&logo=github&logoColor=white" />
<img src="https://img.shields.io/badge/C2-1A2838?style=for-the-badge&logo=gnubash&logoColor=6CABDD" />

<br/>

</div>


## Overview

Gundo is a command-and-control (C2) framework originally built for RITSEC Red Team that uses GitHub Issues to mask red team telemetry in normal network traffic built with GoLang. It enables operators to manage remote agents, execute commands, and retrieve results using GitHub Issues as a communication channel.

[MITRE ATT&CK's T1102 Web Service Technique](https://attack.mitre.org/techniques/T1102/) has a couple examples of this technique used in the wild by APTs that this tool was inspired off of. Highly recommend checking this out as it will provide better context as to how Gundo works.

Traditional Command and Control (C2) frameworks often rely on agents communicating directly with dedicated command servers. To conceal the location of these servers, operators typically use redirectors, which act as intermediaries between the agent and the command server.

However, setting up and managing redirector infrastructure can quickly become a hassle. Throw in the suspicion surrounding newly registered domains and unfamiliar IP addresses, and defenders have identifiable network activity to investigate or block.

Gundo takes a different approach by using GitHub Issues as the intermediary through the GitHub API. This removes the need for operators to provision and maintain dedicated redirector infrastructure. From the compromised machine's perspective, the network connection is to GitHub, a legitimate cloud service that many organizations already use every day.

This provides red team operators with an alternative communication channel for authorized engagements while retaining the core functionality of a traditional C2 framework, including issuing commands, managing agents, and retrieving execution results.

> [!IMPORTANT]
> This tool is a proof-of-concept designed and developed for the RITSEC Red Team, security research, and defensive analysis demonstrating the feasibility of SaaS platforms like GitHub as a C2 channel. Gundo is intended exclusively for authorized red teaming, adversary emulation, educational environments, approved red team vs blue team competition environments, and controlled security assessments. As permitted under GitHub's Acceptable Use Policy regarding dual-use research content, the maintainers bear no responsibility for any damages or unauthorized use arising from this tool. Users are responsible for obtaining proper authorization before deployment and complying with applicable laws and third-party service policies.

---

## Features

- **Remote Task Execution:** Issue commands to remote agents and retrieve execution results.
- **Agent Management:** Manage remote agents and monitor their activity through the interactive CLI operator interface.
- **SaaS-Based Communication:** Exchange tasks and results through GitHub Issues instead of direct agent-to-controller connections.
- **Asynchronous Operations:** Agents periodically check for new tasks and return results instead of maintaining persistent connections.
- **GitHub Transport:** One Issue per agent, with paginated and incremental comment retrieval to allow completeness.
- **Operator Interface:** Manage agents, submit tasks, and review execution results from a centralized interface.
- **State Management:** State files are generated on enrollment to allow agents to continue in same repository when the agent process is killed.


## Setup

**NOTE:** The **same** Gundo executable supports both the `controller` and `agent` roles. 

| Mode | Where to run it | What it does |
|:---|:---|:---|
| `controller` | On the operator's machine | Lists agents, submits tasks, and displays results. |
| `client` | On the target machine | Creates its mailbox, checks for tasks, runs tasks, and returns results. |

Both the `controller` and `client` must use the same GitHub repository and the same build-time token.

### Step 1: Prepare GitHub

1. Create a dedicated GitHub repository for Gundo's messages and enable **Issues**. This repository can be either public or private.

2. Create a fine-grained personal access token. Select the repository owner, select only that repository, and grant **Issues: Read and write**. Keep the automatically included Metadata read permission. Complete any organization approval requirements.

3. Keep the token in the local `.env` file used to build Gundo. It is not needed after the executable is built.

Token creation is under GitHub **Settings → Developer settings → Personal access tokens → Fine-grained tokens**. See GitHub's [token instructions](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens) and [Issues permission reference](https://docs.github.com/en/rest/issues/issues#create-an-issue).

You do not need to create an issue for an agent. That process is done automatically on agent startup.

### Step 2: Configure the local build

Both machines need HTTPS access to `api.github.com`. Building from source requires Git and Go 1.27.1 or newer; a target machine needs only the transferred binaries.

Copy the environment template:

```sh
cp .env.example .env
```

Set `GITHUB_TOKEN` in `.env`, then open [`shared/config.go`](shared/config.go) and set the mailbox repository:

```text
GITHUB_TOKEN=github_pat_your_token
```

```go
const githubRepository = "YOUR_ACCOUNT/gundo-mailboxes"
```

`.env` is ignored by Git and is read only while building. The repository value uses `owner/repository` without a URL or `.git`.

## Start

### 1. Configure and build

From the source directory containing `go.mod`, run:

```sh
go mod download
```

Make sure `.env` contains the fine-grained token and [`shared/config.go`](shared/config.go) contains the mailbox repository.

On macOS or Linux, run:

```sh
./build.sh
```

Choose the target in the build menu. The build creates one platform executable, such as `gundo-macos-arm64`, `gundo-macos-amd64`, or `gundo-linux-amd64`. It contains both controller and agent roles.

At the moment, a build script is only provided for macOS/Linux machines. If you would like to build for Windows, build the single executable with the linker-injected token via the following PowerShell command:

```powershell
go mod download
$token = (Get-Content .env | Where-Object { $_ -match '^GITHUB_TOKEN=' }).Substring(13)
go build -ldflags "-X gundo/shared.embeddedGitHubToken=$token" -o gundo.exe .
```

### MCP server

Build the MCP executable with the same build-time token:

```sh
./build-mcp.sh
```

`build-mcp.sh` requires Bash or another compatible Unix shell. On macOS or Linux, run it from the source directory containing `build-mcp.sh` and `go.mod`.

On Windows PowerShell, read the token and build the MCP executable directly:

```powershell
$token = (Get-Content .env | Where-Object { $_ -match '^GITHUB_TOKEN=' }).Substring(13)
go build -ldflags "-X gundo/shared.embeddedGitHubToken=$token" -o gundo-mcp.exe ./cmd/mcp
```

For another OS or CPU, pass the output name, `GOOS`, and `GOARCH`:

```sh
./build-mcp.sh gundo-mcp-macos-arm64 darwin arm64
./build-mcp.sh gundo-mcp.exe windows amd64
./build-mcp.sh gundo-mcp-linux-amd64 linux amd64
```

The MCP server exposes `list_agents` and `run_action`; it does not change the existing controller or agent modes.

For local MCP setup instructions, use the client documentation below:

| AI or development service | Local MCP connection guide |
|:---|:---|
| Claude Desktop | [Anthropic: Connect Claude to local MCP servers](https://modelcontextprotocol.io/docs/develop/connect-local-servers) |
| Claude Code | [Anthropic: Add MCP servers to Claude Code](https://docs.anthropic.com/en/docs/claude-code/mcp) |
| ChatGPT | [OpenAI: Model Context Protocol](https://platform.openai.com/docs/guides/tools-remote-mcp) |
| VS Code / GitHub Copilot | [VS Code: Use MCP servers](https://code.visualstudio.com/docs/copilot/customization/mcp-servers) |
| Cursor | [Cursor: Model Context Protocol](https://docs.cursor.com/context/mcp) |
| DeepSeek-compatible clients | [DeepSeek API documentation](https://api-docs.deepseek.com/) |

Local stdio support depends on the client. DeepSeek itself does not require MCP support in Gundo, so use a DeepSeek-compatible MCP client or proxy when one is available.

<p align="center">
  <img src="./assets/architecture/MCPClaudeScreen.png"
       alt="Claude Desktop using Gundo MCP"
      width="600">
</p>

<p align="center">
  <sub><i>Gundo MCP running in Claude Desktop</i></sub>
</p>

See [MCP.md](docs/MCP.md) for the Gundo MCP architecture and tool behavior.

### 2. Start the controller

macOS or Linux, using the launcher name created by the menu:

```sh
./gundo-macos-arm64 controller
```

Use `./gundo-macos-amd64 controller` or `./gundo-linux-amd64 controller` for those targets.

Windows:

```powershell
.\gundo.exe controller
```

An empty agent list is normal until an agent starts.

### 3. Start the agent

Build or copy the matching platform binaries, then run:

On the agent platform, use the matching launcher name:

```sh
./gundo-macos-arm64 client
```

Use `./gundo-macos-amd64 client` or `./gundo-linux-amd64 client` for those targets.

Windows:

```powershell
.\gundo.exe client
```

On first launch, the agent creates its GitHub Issue mailbox and local identity file.

NOTE: If the agent is running on a separate build from the controller, you can build another binary. As long as both binaries are built with the same token the build type of either binary does not matter. 

### 4. Verify

1. Refresh agents in the controller.
2. Select the agent shown by ID and Issue number.
3. Choose **Ping**.
4. Confirm the response is `pong` with the matching TaskID.

Allow for agent polling, result polling, and GitHub latency.

### Later launches and token replacement

Start the role you need from the configured executable:

| Machine OS | Controller machine | Agent machine |
|:---|:---|:---|
| macOS or Linux | `./gundo-macos-arm64 controller` | `./gundo-macos-arm64 client` |
| Windows (PowerShell) | `.\gundo.exe controller` | `.\gundo.exe client` |

If a token expires or needs replacement, rebuild the executable with the replacement token and restart the controller or agent.

### Cross-build for another OS or CPU

Run this from macOS or Linux. Set the destination OS and CPU for the intended target

| Destination | `GOOS` | `GOARCH` |
|:---|:---|:---|
| macOS, Apple Silicon | `darwin` | `arm64` |
| macOS, Intel | `darwin` | `amd64` |
| Windows, x64 | `windows` | `amd64` |
| Windows, ARM64 | `windows` | `arm64` |
| Linux, x64 | `linux` | `amd64` |
| Linux, ARM64 | `linux` | `arm64` |

Build with the script from macOS or Linux:

```sh
./build.sh gundo.exe windows amd64
./build.sh gundo-linux linux amd64
./build.sh gundo-macos darwin arm64
```

Scripted or cross builds use:

```sh
./build.sh <output> <GOOS> <GOARCH>
```

For example:

```sh
./build.sh gundo.exe windows amd64
./build.sh gundo-macos-arm64 darwin arm64
./build.sh gundo-linux-arm64 linux arm64
```
---
### How does Gundo manage state?

What happens when an agent restarts after it dies? How does Gundo remember which agent it currently is and which GitHub Issue belongs to it?

On startup, each Gundo agent automatically creates and stores each agent's identity locally in a `state.json` file, allowing it to retain its identity and associated mailbox across restarts. That way a new issue does not have to be created every time an agent were to restart. This would only occur if the state.json file was found and removed.  

The location of this file depends on the operating system.

| Operating System | State File Location |
|---|---|
| Windows | `%APPDATA%\gundo\state.json` |
| macOS | `~/Library/Application Support/gundo/state.json` |
| Linux | `$XDG_CONFIG_HOME/gundo/state.json` or `~/.config/gundo/state.json` |

Each state file is unique to its installation and should never be shared between agents. The controller does not require access to these files.

> [!WARNING]
> Agent state does not store repository information. Switching repositories while retaining existing state may cause an agent to reference an unrelated GitHub Issue and error. Repository migration is currently unsupported.

For a deeper explanation of agent identity, credential management, and state persistence, see [ARCHITECTURE.md](Architecture.md).

---
### Troubleshooting and current limits

| Symptom | Check |
|:---|:---|
| Startup reports no embedded token | Build with `./build.sh` and a valid `.env`, or pass `-ldflags=-X gundo/shared.embeddedGitHubToken=<token>` explicitly. |
| Startup rejects the token with 401 | Token validity, expiration, or revocation. |
| Startup rejects the token with 404 | The configured owner/repository, token repository selection, resource owner, and repository existence. A private repository without access can return 404. |
| GitHub returns 403 or 429 | Repository/organization policy, token permissions, approval status, or rate limiting. Do not recreate agent mailboxes to work around these errors. |
| Enrollment/task posting fails | Issues must be enabled and the token needs Issues write access. Startup validation checks reads only. |
| No agent appears | Same configured repository and embedded token on both binaries, agent running, Issue open, successful heartbeat, then refresh the controller. |
| No task result arrives | Confirm the agent is still running and inspect its errors. Waiting currently has no timeout; Ctrl+C stops the controller, but does not retract a posted task. |

Startup skips existing task comments, so tasks sent while an agent is offline can be skipped on restart. Failed result posts are not durably retried, and automatic recovery for deleted mailboxes is not implemented. If an issue thread is deleted the best course of action is to remove the state.json file and re-run the agent. Discovery currently reads up to 100 open Issues. Use a small controlled test environment while these reliability items are developed.

### Development checks

```sh
go test ./...
go vet ./...
```

Then build using the Quick Start commands above.

Automated transport and credential tests use mocked HTTP/storage boundaries. They do not require live tokens or create real GitHub Issues. The manual Ping workflow above checks actual credential storage and communication between machines.

---

## Documentation

For more information regarding the different areas of the framework, feel free to reference the following documentation.

| Guide | Description |
|:---|:---|
| [Architecture](docs/ARCHITECTURE.md) | Controller/agent flow, message identity, polling, and credentials. |
| [MCP](docs/MCP.md) | Live agent tools, MCP architecture, and AI client connections. |
| [Decisions](docs/DECISIONS.md) | Established implementation choices and their rationale for coding agents. |
| [Agent instructions](AGENTS.md) | Repository conventions for coding agents. |
