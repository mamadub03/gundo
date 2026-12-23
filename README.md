
<div align="center">

# Gundo

### A Go Controller and Client Using GitHub Issues

An open-source C2 framework built in Go for authorized red teaming and adversary emulation, using third-party SaaS platforms to communicate with remote agents.

<sub>Go &nbsp;·&nbsp; GitHub Issues &nbsp;·&nbsp; Terminal Controller</sub>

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
- **GitHub Transport** — One Issue per client, with paginated and incremental comment retrieval. Interchangeable transports are planned.
- **Operator Interface** — Manage agents, submit tasks, and review execution results from a centralized interface.

This version is a terminal-operated prototype. MCP, glasses integration, a web dashboard, and additional SaaS transports are not implemented. The current source also contains custom-command and shutdown actions; use the diagnostic actions below for the initial setup check.

---

## Architecture

<div align="center">

<img src="assets/architecture/gundo-overview.png" alt="Gundo communication flow: controller posts a task to a client-specific GitHub Issue, the client polls and posts its result, and the controller retrieves the result." width="1000">

</div>

The diagram shows one client's dedicated Issue mailbox. Timing note: the current client polls for tasks approximately every 10 seconds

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

The same Gundo executable supports the `controller` and `client` roles. A fine-grained GitHub token is embedded in the executable at build time, so deployment does not require an OS credential store or a setup prompt on every machine.

| Mode | Where to run it | What it does |
|:---|:---|:---|
| `controller` | On the operator's machine | Lists clients, submits tasks, and displays results. |
| `client` | On each authorized test machine | Creates its mailbox, checks for tasks, and returns results. |

Both roles must use the same GitHub message repository and the same build-time token.

### Step 1 — Prepare GitHub

1. Create a dedicated GitHub repository for Gundo's messages and enable **Issues**. For example: `YOUR_ACCOUNT/gundo-mailboxes`. A private repository keeps task messages and results out of public view.
2. Create a fine-grained personal access token. Select the repository owner, select only that repository, and grant **Issues: Read and write**. Keep the automatically included Metadata read permission. Complete any organization approval requirements.
3. Keep the token in the local `.env` file used to build Gundo. It is not needed after the executable is built.

Token creation is under GitHub **Settings → Developer settings → Personal access tokens → Fine-grained tokens**. See GitHub's [token instructions](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens) and [Issues permission reference](https://docs.github.com/en/rest/issues/issues#create-an-issue).

The source repository you clone can be different from this **message repository**.

### Step 2 — Prepare each machine for its operating system

Every machine needs HTTPS access to `api.github.com`. Building from source requires Git and Go 1.27.1 or newer; machines receiving the configured executable do not need Git or Go. The executable has no runtime environment or OS credential-store requirement.

### Step 2 — Configure the build-time token

Copy the example file and replace the placeholder:

```sh
cp .env.example .env
```

Set `GITHUB_TOKEN` in `.env` to the fine-grained token that can access the configured repository:

```text
GITHUB_TOKEN=github_pat_your_token
```

`.env` is ignored by Git. It is build configuration, not a runtime configuration file. The build script reads it and linker-injects the token into the executable; Gundo itself does not read `GITHUB_TOKEN` from the environment.

### Step 3 — Configure the repository and build

**If you received a configured binary for your OS and CPU, skip to Step 4 or Step 5.** Otherwise, build from source using the instructions below. Repeat on each build machine, or use the cross-compilation instructions later in this guide.

These clone commands work in macOS/Linux terminals and Windows PowerShell. Replace `YOUR_SOURCE_OWNER` with the owner of the source repository:

```sh
git clone https://github.com/YOUR_SOURCE_OWNER/gundo.git
cd gundo
```

Open [`config.go`](config.go) and set the **message repository from Step 1**:

```go
const githubRepository = "YOUR_ACCOUNT/gundo-mailboxes"
```

Replace `YOUR_ACCOUNT` with your actual account or organization. Use `owner/repository` only, without a URL or `.git`. **This value is a repository name, not your token.** Never put a token in source code.

**There is one executable for both roles.** `go build` compiles the whole project; `controller` or `client` is selected when you run it. The next two steps give the complete build and startup commands for each role. Run them from the source directory containing `go.mod`, after configuring `config.go`.

### Step 4 — Build and run the controller

On macOS or Linux:

```sh
go mod download
./build.sh
./gundo controller
```

Running `./build.sh` opens a selection menu with common macOS, Windows, and Linux builds plus a custom-target option. Choose the target you need before building.

For scripts or CI, cross-build with the positional arguments `[output] [GOOS] [GOARCH]`:

```sh
./build.sh gundo.exe windows amd64
./build.sh gundo-macos-arm64 darwin arm64
./build.sh gundo-linux-arm64 linux arm64
```

On Windows, use PowerShell to build the executable:

```powershell
go mod download
$token = (Get-Content .env | Where-Object { $_ -match '^GITHUB_TOKEN=' }).Substring(13)
go build -ldflags "-X gundo/shared.embeddedGitHubToken=$token" -o gundo.exe .
.\gundo.exe controller
```

The build script or linker injects the token into the executable. A transferred binary already contains the token and can start the controller or client without an additional setup step.

Keep the controller running. An empty agent list is expected until a client starts.

### Step 5 — Build or copy the client executable and run

The client needs a binary for **its own OS and CPU**, configured for the same GitHub message repository and token as the controller. Build locally or transfer a binary produced by the cross-compilation section.

#### Client on macOS or Linux

```sh
chmod +x ./gundo
./gundo client
```

#### Client on Windows (PowerShell)

```powershell
.\gundo.exe client
```

No setup command or OS credential store is needed. The executable uses the token embedded during its build.

On the first launch, the client creates its dedicated GitHub Issue and local identity file, then prints its client ID and Issue number. Keep the process running. Later launches reuse the identity. Do not copy another client's state file or the controller's credential storage onto this machine.

### Step 6 — On the controller: verify the connection

1. Select **Refresh agents** in the running controller.
2. Find the client using the ID and Issue number printed in its terminal.
3. Select that online client and choose **Ping**.
4. Confirm that the result is `pong` with the matching TaskID.

You can then try **Get hostname**, **Get operating system**, or **Get current user**. Allow for approximately 10-second client polling, 5-second result polling, and GitHub latency.

### Later launches and token replacement

Start the role you need from the configured executable:

| Machine OS | Controller machine | Client machine |
|:---|:---|:---|
| macOS or Linux | `./gundo controller` | `./gundo client` |
| Windows (PowerShell) | `.\gundo.exe controller` | `.\gundo.exe client` |

If a token expires or needs replacement, rebuild the executable with the replacement token and restart the controller or client. Startup validates identity and Issues read access; successful enrollment and Ping verify the write path. Gundo does not read `GITHUB_TOKEN` from the environment.

### Optional — Build for another OS or CPU

You can build on one machine and transfer the result to another. Set the destination OS and CPU when building; do not copy a native binary to a different OS and expect it to run.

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

Substitute the destination values from the table. Use `./build.sh` for the interactive menu or `./build.sh <output> <GOOS> <GOARCH>` for a scriptable build. For example, `./build.sh gundo.exe windows amd64` creates the dispatcher and embedded role executables for Windows x64. The script disables CGO and builds all binaries with the token from `.env`.
Keep outputs for different targets in separate folders or filenames to avoid overwriting them. Transfer a binary that was built with the same repository and token configuration.

You can run from source with `go run . controller` or `go run . client`, but source runs do not receive the linker-injected token. Use `./build.sh` to create a runnable executable.

**Verification status:** deployment instructions describe supported role and OS combinations; the embedded-token workflow requires verification on each target platform.

### Credentials, state, and existing installations

- **Credential storage:** the fine-grained token is embedded by the build script and copied into private process memory at startup. The executable has no runtime OS credential store or environment-variable fallback.
- **Client identity on macOS:** `~/Library/Application Support/gundo/state.json`.
- **Client identity on Windows:** `%APPDATA%\gundo\state.json`.
- **Client identity on Linux:** `$XDG_CONFIG_HOME/gundo/state.json`, or `~/.config/gundo/state.json` when `XDG_CONFIG_HOME` is unset.
- **Restart:** keep the state file to reuse the client's identity and mailbox. Do not copy one client's state to another installation. The controller does not need the remote client's state file.
- **Existing deployment:** set `githubRepository` to the repository your existing clients already use before rebuilding. Rebuild with the same token and repository configuration for controller/client compatibility.
- **Changing mailbox repositories:** client state contains no repository name. Reusing old state against a different repository can reference the wrong Issue. Repository migration is not implemented; use a separate OS-user profile for a fresh test installation and retain the original state for the original environment.

### Troubleshooting and current limits

| Symptom | Check |
|:---|:---|
| Startup reports no embedded token | Build with `./build.sh` and a valid `.env`, or pass `-ldflags=-X gundo/shared.embeddedGitHubToken=<token>` explicitly. |
| Startup rejects the token with 401 | Token validity, expiration, or revocation. |
| Startup rejects the token with 404 | The configured owner/repository, token repository selection, resource owner, and repository existence. A private repository without access can return 404. |
| GitHub returns 403 or 429 | Repository/organization policy, token permissions, approval status, or rate limiting. Do not recreate client mailboxes to work around these errors. |
| Enrollment/task posting fails | Issues must be enabled and the token needs Issues write access. Startup validation checks reads only. |
| No client appears | Same configured repository and embedded token on both binaries, client running, Issue open, successful heartbeat, then refresh the controller. |
| No task result arrives | Confirm the client is still running and inspect its errors. Waiting currently has no timeout; Ctrl+C stops the controller, but does not retract a posted task. |

Startup skips existing task comments, so tasks sent while a client is offline can be skipped on restart. Failed result posts are not durably retried, and automatic recovery for deleted mailboxes is not implemented. Discovery currently reads up to 100 open Issues; comprehensive rate-limit/backoff handling remains pending. Use a small controlled test environment while these reliability items are developed.

### Development checks

```sh
go test ./...
go vet ./...
```

Then build using the controller or client commands in Step 4 or Step 5.

Automated transport and credential tests use mocked HTTP/storage boundaries. They do not require live tokens or create real GitHub Issues. The manual Ping workflow above checks actual credential storage and communication between machines.

---

## Documentation

The checked-in references describe the current implementation and remaining work:

| Guide | Description |
|:---|:---|
| [Getting Started](#getting-started) | Configure the mailbox repository, provision credentials, build, and run the first diagnostic. |
| [Architecture](docs/ARCHITECTURE.md) | Controller/client flow, message identity, polling, and credentials. |
| [Decisions](docs/DECISIONS.md) | Established implementation choices and their rationale. |
| [Development plan](PLANS.md) | Completed milestones, verification notes, and known reliability work. |
| [Agent instructions](AGENTS.md) | Repository conventions for coding agents. |

---

## Contributing

Gundo is an open-source framework welcoming contributions to its core functionality, transport integrations, testing, documentation, and developer experience.

Contribution guidelines and development setup instructions will be provided in `CONTRIBUTING.md`.

Related defensive research and detection engineering efforts are maintained in separate repositories.

---

## Responsible Use

Gundo is intended exclusively for authorized red teaming, adversary emulation, educational environments, and controlled security assessments.

Users are responsible for obtaining proper authorization before deployment and complying with applicable laws and third-party service policies.
