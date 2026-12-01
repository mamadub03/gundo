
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

These instructions cover the current GitHub Issues transport and terminal controller. The demonstrated environment is a macOS controller and a Windows client. Use only machines and repositories you are authorized to operate.

### 1. Prepare the environment

- Install Git and Go **1.27.1 or newer**, matching the minimum in [`go.mod`](go.mod).
- Allow HTTPS access to `api.github.com` from both machines. Building also requires access to Go dependency downloads.
- Use macOS Keychain on the Mac and Windows Credential Manager on Windows. Run setup and Gundo as the same OS user on each machine. Linux credential-store integration requires an available Secret Service; it has not been manually verified for this project.
- Create a dedicated GitHub repository with **Issues enabled**. A private repository is recommended because task messages and results are stored as Issue comments.

The source-code repository and the mailbox repository can be different. For example, you can fork the source into `YOUR_ACCOUNT/gundo` and use `YOUR_ACCOUNT/gundo-mailboxes` for communication. Every controller and client in one environment must use the same mailbox repository.

### 2. Clone the source and set your repository

Replace `YOUR_SOURCE_OWNER` with the account or organization hosting your fork or source checkout:

```sh
git clone https://github.com/YOUR_SOURCE_OWNER/gundo.git
cd gundo
```

In [`config.go`](config.go), replace the placeholder with your **mailbox** repository:

```go
const githubRepository = "YOUR_GITHUB_OWNER/YOUR_MAILBOX_REPOSITORY"
```

Use `owner/repository` only, without `https://github.com/` or `.git`. This single setting supplies all repository API URLs and the credential-store account name. It is compiled into the binary: configure it **before building**, and build both controller and client from that configuration. There is currently no repository flag, environment override, or configuration file.

Do not put a GitHub token in `config.go`, any other source file, or client state. No personal GitHub account or test repository is supplied as a default.

### 3. Create GitHub credentials

On GitHub, open **Settings → Developer settings → Personal access tokens → Fine-grained tokens** and create a token:

1. Select the resource owner of your mailbox repository.
2. Under repository access, select only that repository.
3. Grant repository **Issues: Read and write**. Keep the automatically included Metadata read permission; Gundo does not need source-code Contents write access.
4. Choose an expiration and complete any organization approval requirements.

See GitHub's [token setup instructions](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens) and [Issues API permission reference](https://docs.github.com/en/rest/issues/issues#create-an-issue).

Each machine can use its own token, but all tokens must have access to the configured mailbox repository. Provision credentials locally on each machine; they are not packaged into binaries or copied through `state.json`.

### 4. Build and provision the controller

From the directory containing `go.mod`, on macOS:

```sh
go mod download
go test ./...
go build -o gundo .
./gundo setup
```

Enter the token at the hidden prompt. Setup validates your GitHub identity and Issues **read** access, then saves the token in your OS credential store. This validation does not prove write permission; the first task/client enrollment checks that path.

Start the controller:

```sh
./gundo controller
```

You can also use `go run . setup`, `go run . controller`, or `go run . client` from the source directory. Use `go run .`, rather than `go run main.go`, because Gundo spans multiple Go files. `GITHUB_TOKEN` is not read.

### 5. Build and run a Windows client

For a Windows x64 test machine, cross-compile from the same configured source on macOS:

```sh
GOOS=windows GOARCH=amd64 go build -o gundo-windows-amd64.exe .
```

Use `GOARCH=arm64` and an appropriate filename for a Windows ARM64 target. Transfer the resulting binary to the authorized test machine. A prebuilt client does not require Go on Windows.

In PowerShell, from the binary's directory:

```powershell
.\gundo-windows-amd64.exe setup
.\gundo-windows-amd64.exe client
```

Enter that machine's token during `setup`. On first client startup, Gundo generates a persistent client ID, creates its dedicated GitHub Issue, and saves the ID and Issue number locally. It then posts heartbeats and polls for tasks. Keep the process running while testing; it is a foreground program, not an installed background service.

If building directly on Windows instead, install Go, clone and configure the source, then run `go build -o gundo.exe .`, `.\gundo.exe setup`, and `.\gundo.exe client`.

### 6. Run your first diagnostic

1. With the client running, select **Refresh agents** in the controller.
2. Match the client's displayed ID and Issue number to its startup output.
3. Select that online client and choose **Ping**. A successful result is `pong` with the corresponding TaskID.
4. Try **Get hostname**, **Get operating system**, or **Get current user** to check the remaining diagnostic paths.

Client polling is approximately every 10 seconds; result waiting polls approximately every 5 seconds. Allow for those intervals and GitHub latency. Online/Offline is based on the latest observed heartbeat, with an approximately six-minute threshold; refresh the list to update its snapshot.

### Credentials, state, and existing installations

- **Credential storage:** service `gundo`, account `github:<owner>/<repository>`, under the current OS user. Run `setup` again to replace an expired/revoked token, then restart running processes. A locked or unavailable store must be resolved before startup.
- **Client identity on macOS:** `~/Library/Application Support/gundo/state.json`.
- **Client identity on Windows:** `%APPDATA%\gundo\state.json`.
- **Restart:** keep the state file to reuse the client's identity and mailbox. Do not copy one client's state to another installation. The controller does not need the remote client's state file.
- **Existing deployment:** set `githubRepository` to the repository your existing clients already use before rebuilding. The credential account name stays the same when the repository stays the same. New repository names use a separate credential entry and require setup.
- **Changing mailbox repositories:** client state contains no repository name. Reusing old state against a different repository can reference the wrong Issue. Repository migration is not implemented; use a separate OS-user profile for a fresh test installation and retain the original state for the original environment.

### Troubleshooting and current limits

| Symptom | Check |
|:---|:---|
| Setup fails with 401 | Token validity, expiration, or revocation. |
| Setup fails with 404 | The configured owner/repository, token repository selection, resource owner, and repository existence. A private repository without access can return 404. |
| GitHub returns 403 or 429 | Repository/organization policy, token permissions, approval status, or rate limiting. Do not recreate client mailboxes to work around these errors. |
| Setup succeeds but enrollment/task posting fails | Issues must be enabled and the token needs Issues write access. Setup validates reads only. |
| No client appears | Same compiled repository on both machines, client running, Issue open, successful heartbeat, then refresh the controller. |
| Credential store fails | Run as the OS user who provisioned the token and unlock/enable that user's credential store. |
| No task result arrives | Confirm the client is still running and inspect its errors. Waiting currently has no timeout; Ctrl+C stops the controller, but does not retract a posted task. |

Startup skips existing task comments, so tasks sent while a client is offline can be skipped on restart. Failed result posts are not durably retried, and automatic recovery for deleted mailboxes is not implemented. Discovery currently reads up to 100 open Issues; comprehensive rate-limit/backoff handling remains pending. Use a small controlled test environment while these reliability items are developed.

### Development checks

```sh
go test ./...
go vet ./...
go build -o gundo .
```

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

---

## License

License information will be available in the repository's `LICENSE` file once selected.
