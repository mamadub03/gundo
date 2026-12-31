<div align="center">

# Gundo MCP Server

How Gundo exposes live agent discovery and actions to MCP-compatible AI clients.

[**README**](../README.md) &nbsp; [**Architecture**](ARCHITECTURE.md) &nbsp;

</div>

## Table of Contents

- [Overview](#overview)
- [How It Works](#how-it-works)
- [Available Tools](#available-tools)
- [Build and Start](#build-and-start)
- [Connecting an AI Client](#connecting-an-ai-client)
- [Security Notes](#security-notes)

---

## Overview

The Gundo MCP server is a small local process that lets an MCP-compatible AI client request live Gundo information. It does not replace the Gundo controller or agent. It uses the existing controller and GitHub packages to discover agents and submit tasks.

The server communicates with the AI client over standard input and standard output. It communicates with Gundo agents indirectly through GitHub Issues, using the same messages and polling behavior as the terminal controller.

<p align="center">
  <img src="../assets/architecture/mcp.svg"
       alt="Gundo MCP Server Architecture"
       width="900">
</p>

<p align="center">
  <sub><i>Figure 1 — Gundo MCP Server Architecture</i></sub>
</p>

The diagram shows the MCP client as the operator-facing interface. The MCP server converts tool calls into existing Gundo controller operations. GitHub carries those operations to agents and returns their results.

---

## How It Works

1. The AI client starts `gundo-mcp` as a local process.
2. The MCP server initializes the embedded GitHub credential.
3. The client asks MCP for available tools.
4. `list_agents` discovers agent mailboxes and heartbeat-based online status.
5. `run_action` selects a mailbox, creates a Gundo task, posts it to GitHub, and waits for the matching result.
6. The server returns a structured result to the AI client.

The server and controller share [controller/controller.go](../controller/controller.go), [shared/github.go](../shared/github.go), and [shared/messages.go](../shared/messages.go). No agent protocol is duplicated in the MCP package.

---

## Available Tools

| Tool | Purpose |
|:---|:---|
| `list_agents` | Returns mailbox numbers, client IDs, labels, and online status. |
| `run_action` | Runs `ping`, `get_hostname`, `get_os`, `get_user`, `custom`, or `shutdown` on one live agent. |

`run_action` requires the mailbox number and action. A custom action also requires a `command`. The server rejects offline mailboxes and unknown mailbox numbers.

A failed or rejected operation is returned with a visible MCP error. Shutdown requests are commands sent to the selected agent, not local shutdown requests against the MCP machine.

<p align="center">
  <img src="../assets/architecture/MCPClaudeScreen.png"
       alt="Claude Desktop using Gundo MCP run_action"
       width="900">
</p>

<p align="center">
  <sub><i>Figure 2 — Gundo MCP in Claude Desktop</i></sub>
</p>

<p align="center">
  <img src="../assets/architecture/MCPTaskScreen.png"
       alt="Gundo agent receiving and executing an MCP task"
       width="900">
</p>

<p align="center">
  <sub><i>Figure 3 — MCP Task Execution on the Gundo Agent</i></sub>
</p>

---

## Build and Start

Configure `.env` and `shared/config.go` the same way as the terminal Gundo build:

```sh
./build-mcp.sh
```

`build-mcp.sh` requires Bash or another compatible Unix shell. It is intended for macOS and Linux. It does not run directly in Windows Command Prompt or PowerShell.

On Windows PowerShell, build the MCP executable directly:

```powershell
$token = (Get-Content .env | Where-Object { $_ -match '^GITHUB_TOKEN=' }).Substring(13)
go build -ldflags "-X gundo/shared.embeddedGitHubToken=$token" -o gundo-mcp.exe ./cmd/mcp
```

The Bash script creates `gundo-mcp` for the current machine. Cross-build by passing the output name, `GOOS`, and `GOARCH`:

```sh
./build-mcp.sh gundo-mcp-macos-arm64 darwin arm64
./build-mcp.sh gundo-mcp.exe windows amd64
./build-mcp.sh gundo-mcp-linux-amd64 linux amd64
```

Start the server over stdio:

```sh
./gundo-mcp
```

The MCP client normally starts this executable itself. MCP startup writes protocol data to stdout, so normal diagnostics should be sent to stderr or logs.

---

## Connecting an AI Client

Each AI or development client has a separate configuration format. Use the official setup guide for the client you are installing:

| AI or development service | Local MCP connection guide |
|:---|:---|
| Claude Desktop | [Anthropic: Connect Claude to local MCP servers](https://modelcontextprotocol.io/docs/develop/connect-local-servers) |
| Claude Code | [Anthropic: Add MCP servers to Claude Code](https://docs.anthropic.com/en/docs/claude-code/mcp) |
| ChatGPT | [OpenAI: MCP and remote tools](https://platform.openai.com/docs/guides/tools-remote-mcp) |
| VS Code / GitHub Copilot | [VS Code: Use MCP servers](https://code.visualstudio.com/docs/copilot/customization/mcp-servers) |
| Cursor | [Cursor: Model Context Protocol](https://docs.cursor.com/context/mcp) |
| DeepSeek-compatible clients | [DeepSeek API documentation](https://api-docs.deepseek.com/) |

A typical Claude Desktop stdio entry uses an absolute executable path:

```json
{
  "mcpServers": {
    "gundo-live": {
      "command": "/absolute/path/to/gundo/gundo-mcp",
      "args": []
    }
  }
}
```

Local stdio support varies by client. DeepSeek compatibility should be verified against the specific DeepSeek client or MCP proxy being used.

---

## Security Notes

- Build the MCP executable only for an authorized Gundo deployment.
- The executable embeds the GitHub fine-grained token. Do not distribute the binary as if it were credential-free.
- The MCP server can submit actions to live agents. Custom and shutdown actions are especially powerful.
- `run_action` only acts on agents discovered in the configured repository.
- Use the existing controller result and task rules: do not automatically retry failed tasks.
