
<div align="center">

# Gundo

### A Modular SaaS-Based Command-and-Control Framework

An open-source C2 framework built in Go for authorized red teaming and adversary emulation, using third-party SaaS platforms to communicate with remote agents.

<sub>Go &nbsp;·&nbsp; GitHub Issues &nbsp;·&nbsp; Modular C2</sub>

<br/>

[**Getting Started**](#getting-started) &nbsp;·&nbsp;
[**Documentation**](#documentation) &nbsp;·&nbsp;
[**Architecture**](#architecture) &nbsp;·&nbsp;
[**Contributing**](#contributing)

</div>

<br/>

---

## Overview

Gundo is an open-source command-and-control (C2) framework built in Go for authorized red teaming and adversary emulation. It enables operators to manage remote agents, execute commands, and retrieve results using third-party Software-as-a-Service (SaaS) platforms as communication channels.

### Why Gundo?

Traditional C2 frameworks often rely on agents communicating directly with dedicated command servers. These connections can expose C2 infrastructure and provide defenders with identifiable network activity to investigate or block.

Gundo takes a different approach by routing C2 communication through legitimate SaaS platforms, beginning with GitHub Issues.

Instead of connecting directly to a C2 server, agents communicate with GitHub's API, allowing C2 activity to blend with ordinary SaaS traffic.

This provides red team operators with an alternative communication channel for authorized engagements while maintaining the ability to issue commands, manage agents, and retrieve results like a traditional C2.

---

## Features

- **Remote Task Execution** — Issue commands to remote agents and retrieve execution results.
- **Agent Management** — Manage remote agents and monitor their activity through the operator interface.
- **SaaS-Based Communication** — Exchange tasks and results through GitHub Issues instead of direct agent-to-controller connections.
- **Asynchronous Operations** — Agents periodically check for new tasks and return results without maintaining persistent connections.
- **Modular Transports** — Support for independently developed SaaS communication methods, with GitHub Issues as the initial implementation.
- **Operator Interface** — Manage agents, submit tasks, and review execution results from a centralized interface.

---

## Architecture

<div align="center">

<!-- Export your diagram from draw.io as an SVG and place it at:
     assets/architecture/gundo-overview.svg

     Then replace this placeholder with:
     <img src="assets/architecture/gundo-overview.svg" alt="Gundo High-Level Architecture" width="850">
-->

*High-level architecture diagram coming soon.*

</div>

Gundo consists of three main components:

| Component | Responsibility |
|:---|:---|
| **Controller** | Manages operator requests, agent communication, and execution results. |
| **Transport** | Exchanges commands and results through a supported SaaS API. |
| **Agent** | Retrieves commands, executes tasks, and returns results. |

### Communication Flow

1. The operator submits a command through Gundo's interface.
2. The controller publishes the command through the configured SaaS transport.
3. The agent retrieves the command during its next check.
4. The agent executes the task and publishes the result.
5. The controller retrieves the result and presents it to the operator.

The controller and agent exchange information asynchronously through the SaaS platform without maintaining a direct connection.

---

## Getting Started

Gundo is intended for authorized red team engagements, adversary emulation, and controlled testing environments.

A complete setup guide will cover installation, configuration, deployment, and running your first task.

**Getting Started guide coming soon.**

---

## Documentation

Whether you're new to C2 frameworks or interested in the underlying implementation, Gundo's documentation will provide a path from introductory concepts to detailed engineering references.

| Guide | Description |
|:---|:---|
| **Getting Started** | Install and configure Gundo, deploy an agent, and execute your first task. |
| **Core Concepts** | Understand command-and-control fundamentals, SaaS transports, and asynchronous communication. |
| **Architecture** | Explore the controller, agent, transport layer, and system communication flow. |
| **Engineering** | Understand implementation details, communication protocols, reliability, and design decisions. |
| **Developer Reference** | Explore Go packages, interfaces, functions, configuration, and code documentation. |

*A dedicated documentation website is being developed.*

---

## Contributing

Gundo is an open-source framework welcoming contributions to its core functionality, transport integrations, testing, documentation, and developer experience.

Contribution guidelines and development setup instructions will be provided in `CONTRIBUTING.md`.

Related defensive research and detection engineering efforts are maintained in separate repositories.

---

## Responsible Use

Gundo is intended exclusively for authorized red teaming, adversary emulation, educational environments, and controlled security assessments.

Users are responsible for obtaining proper authorization before deployment and complying with applicable laws and third-party service policies.

## Local MCP interface

### Temporary embedded-token lab builds

For the explicitly selected testing workflow, a local `.env` can supply the
GitHub token at **build time**, bypassing the credential store in the resulting
executable:

```dotenv
GUNDO_LAB_TOKEN=your_testing_token_here
```

An empty, ignored `.env` is provided locally. `.env.example` documents the format.
Use one assignment, optionally quoted; shell expansion and inline comments are
not supported. Build from the directory containing `go.mod`:

```sh
python3 scripts/build_lab.py --target all
```

This creates `build/lab/gundo-mcp` and `build/lab/gundo` (or `.exe` when building
for Windows). For only MCP, omit `--target all`. The helper uses a temporary Go
build overlay rather than putting the real token in tracked source. The token
is nevertheless recoverable from the executable and may remain in Go's build
cache; treat these lab artifacts as credentials and do not distribute or commit
them. `.env` and `build/lab/` are git-ignored.

Point Claude at the lab executable with `-backend=live`:

```json
{
  "mcpServers": {
    "gundo-live": {
      "command": "/absolute/path/to/gundo/build/lab/gundo-mcp",
      "args": ["-transport=stdio", "-backend=live"]
    }
  }
}
```

The app lab executable supports the existing `controller` and `client` modes;
both use the embedded token. Its `setup` mode reports that rebuilding is required.
Editing `.env` does not change an existing binary: rebuild and restart the
process. This method embeds the same token in both binaries if built together.
Normal `go build` ignores `.env` and retains the credential-store workflow below.
To revert, build normally and point Claude back at the normal executable.

The terminal controller and the separate MCP executable share Go packages:

```text
Terminal menus ──┐
                 ├── internal/controller ── internal/github
MCP tools ───────┘              │
                        internal/protocol

Client execution ── internal/github + internal/protocol
```

`internal/protocol` contains the existing Gundo message model and helpers.
`internal/github` contains the existing API calls, credentials and comment
checkpoints. `internal/controller` contains discovery and the submission/result
workflow. The message fields, client state file, agent actions and polling
intervals are unchanged. Package extraction does not share memory between
running executables.

From the directory containing `go.mod`, build the MCP executable:

```sh
go build -o cmd/mcp/gundo-mcp ./cmd/mcp
```

Simulation remains the default and needs no credential. It provides predefined
mailboxes 22, 23 and 24. To opt into live GitHub operations, add `-backend=live`:

```json
{
  "mcpServers": {
    "gundo-live": {
      "command": "/absolute/path/to/gundo/cmd/mcp/gundo-mcp",
      "args": ["-transport=stdio", "-backend=live"]
    }
  }
}
```

Use your actual absolute executable path and merge the entry into your existing
Claude Desktop configuration. Fully quit and reopen Claude after changing the
configuration or rebuilding its executable. Use `-backend=simulation` for the
offline demonstration; tool descriptions and the `simulated` output flag identify
which backend is active.

Live startup loads the existing GitHub credential from the current OS user's
credential store. If none exists, run `go run . setup` in a terminal first. MCP
never prompts for a token over stdin. The new executable may need OS approval to
read an existing credential. Agents keep their own credentials and state.

Tools:

- `list_agents`: discover mailbox numbers, client identities and heartbeat-based
  online status. Current heartbeats do not supply hostname or OS, so those fields
  are not inferred by live discovery; use diagnostic actions when needed.
- `run_action`: accept `mailbox_number`, `action`, and optional `command`; resolve
  the client identity, submit the existing task message and return its result.
  Supported actions remain `ping`, `get_hostname`, `get_os`, `get_user`, `custom`,
  and `shutdown`. Custom commands execute on the agent using its existing shell
  handler. Simulation only recognizes its predefined command fixtures.

Start a live check with “Use gundo-live to list agents,” then “Ping agent N,”
using a mailbox returned by discovery. Inspect the tool arguments and confirm
the response has `simulated: false`, the correct mailbox, a TaskID and `pong`.
For a custom-command check, `hostname` is a simple example on the existing
Windows and Unix shell handlers.

Result waiting retains the existing indefinite five-second polling loop. A
missing result can therefore leave a call waiting; cancellation during an active
wait is not added by this extraction. A failed tool call may follow a successful
task POST, so do not automatically repeat it. Durable delivery, execution
deduplication, timeouts and cancellation remain separate reliability work.

Offline verification uses mocked HTTP and credential storage:

```sh
go test ./...
go test -race ./...
go vet ./...
go build ./...
```
