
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

The diagram shows one client's dedicated Issue mailbox. Timing note: the current client polls for tasks approximately every 10 seconds; the controller polls for results approximately every **5 seconds**, rather than the 10 seconds shown in step 4 of the diagram.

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

NOTE: Currently we are developing an overhaul for the credential/enrollment managment system as we came to the stark realization that we had "over-engineered" our approach. You can walk through this setup process (will be a bit tedious if you're up for it) or wait until our next version release which will introduce our new enrollment system while making setup 10x easier.

Choose **macOS, Windows, or Linux for either role**. The controller and client can use different operating systems. Use only machines and repositories you are authorized to operate.

**The same Gundo program has three modes:**

| Mode | Where to run it | What it does |
|:---|:---|:---|
| `setup` | On the controller machine **and separately on every client machine** | Prompts for a GitHub token and saves it in that machine's OS credential store. |
| `controller` | On the operator's machine | Lists clients, submits tasks, and displays results. |
| `client` | On each authorized test machine | Creates its mailbox, checks for tasks, and returns results. |

**Setup on one machine does not configure another machine.** Tokens are not embedded in binaries. Both roles must use the same GitHub message repository, and each must have a locally stored token that can access it.

### Step 1 — Prepare GitHub

1. Create a dedicated GitHub repository for Gundo's messages and enable **Issues**. For example: `YOUR_ACCOUNT/gundo-mailboxes`. A private repository keeps task messages and results out of public view.
2. Create a fine-grained personal access token. Select the repository owner, select only that repository, and grant **Issues: Read and write**. Keep the automatically included Metadata read permission. Complete any organization approval requirements.
3. Have a token available when running setup on **each** machine. Separate tokens per machine are recommended for independent revocation; using the same token also works.

Token creation is under GitHub **Settings → Developer settings → Personal access tokens → Fine-grained tokens**. See GitHub's [token instructions](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens) and [Issues permission reference](https://docs.github.com/en/rest/issues/issues#create-an-issue).

The source repository you clone can be different from this **message repository**.

### Step 2 — Prepare each machine for its operating system

Every machine needs HTTPS access to `api.github.com`, an interactive terminal for setup, and a working credential store for the user running Gundo.

| Operating system | Terminal | Credential-store requirement |
|:---|:---|:---|
| **macOS** | Terminal (zsh or bash) | An available, unlocked macOS Keychain. Approve access if prompted. |
| **Windows** | PowerShell | Windows Credential Manager under the signed-in user. |
| **Linux** | Terminal (bash or another POSIX shell) | A running D-Bus user session and Secret Service provider, such as GNOME Keyring, with an unlocked `login` collection. |

**Linux setup:** install GNOME Keyring and the Seahorse keyring manager using your distribution's package manager if they are missing. In your desktop login session, open Seahorse (Passwords and Keys), ensure a password keyring named `login` exists, and unlock it before running Gundo. The credential library documents this requirement in its [Linux dependencies](https://github.com/zalando/go-keyring/tree/v0.2.6#dependencies).

A minimal Linux server, SSH session, or container may not have that user session/keyring available. Configure it before continuing; Gundo has no environment-token or plaintext-file fallback. Use the same OS user and credential-store session for setup and later launches. Running under a different user, including through `sudo`, does not reuse the original user's credentials.

Install **Git and Go 1.27.1 or newer** on machines where you will build from source. Build machines also need access to Go dependency downloads. A machine receiving an already configured binary does not need Git or Go; it still needs its OS credential store and its own `setup` step.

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

### Step 4 — On the CONTROLLER machine: build, enter its token, and run

Choose the commands for the controller machine's OS. If you already received a configured binary, skip `go mod download` and `go build`, and run `setup` from the binary's directory.

#### Controller on macOS or Linux

Build the executable and open the token prompt:

```sh
go mod download
go build -o gundo .
./gundo setup
```

When the terminal shows `GitHub token (input hidden):`, **paste the controller's fine-grained GitHub token and press Enter**. Nothing is displayed while you enter it. Use a token with Issues read/write access to the repository configured in `config.go`.

After `Token saved.` appears, start the controller in that terminal:

```sh
./gundo controller
```

#### Controller on Windows (PowerShell)

Build the executable and open the token prompt:

```powershell
go mod download
go build -o gundo.exe .
.\gundo.exe setup
```

When the terminal shows `GitHub token (input hidden):`, **paste the controller's fine-grained GitHub token and press Enter**. Nothing is displayed while you enter it. Use a token with Issues read/write access to the repository configured in `config.go`.

After `Token saved.` appears, start the controller in that PowerShell window:

```powershell
.\gundo.exe controller
```

**How the controller gets its key:** `setup` stores it in this OS user's Keychain (macOS), Credential Manager (Windows), or Secret Service keyring (Linux). `controller` loads it automatically at startup. Do not use `export GITHUB_TOKEN=...` or `$env:GITHUB_TOKEN=...`; this version does not read that variable. Do not pass the token as a command-line argument.

Keep the controller running. An empty agent list is expected until a client starts. This setup has configured only the controller machine; continue on the client machine below.

### Step 5 — On each CLIENT machine: build or copy, enter its token, and run

The client needs a binary for **its own OS and CPU**, configured for the same GitHub message repository as the controller. Either build from the configured source using the commands below, or transfer a binary built using the cross-compilation section.

#### Client on macOS or Linux

If building locally, run these commands in the configured source directory:

```sh
go mod download
go build -o gundo .
```

If you received a binary instead, name it `gundo`, open a terminal in its directory, and make it executable:

```sh
chmod +x ./gundo
```

Now run setup **on this client machine**:

```sh
./gundo setup
```

At `GitHub token (input hidden):`, **paste this client's token and press Enter**. It must have Issues read/write access to the same repository. After `Token saved.` appears, start the client:

```sh
./gundo client
```

#### Client on Windows (PowerShell)

If building locally, run these commands in the configured source directory:

```powershell
go mod download
go build -o gundo.exe .
```

If you received a binary instead, name it `gundo.exe` and open PowerShell in its directory. Git and Go are not needed for a transferred binary.

Now run setup **on this client machine**:

```powershell
.\gundo.exe setup
```

At `GitHub token (input hidden):`, **paste this client's token and press Enter**. It must have Issues read/write access to the same repository. After `Token saved.` appears, start the client:

```powershell
.\gundo.exe client
```

The client loads its token from its own OS credential store. It does not get the token from the controller or from the binary. Run setup and the client as the same OS user.

On the first launch, the client creates its dedicated GitHub Issue and local identity file, then prints its client ID and Issue number. Keep the process running. Later launches reuse the identity. Do not copy another client's state file or the controller's credential storage onto this machine.

### Step 6 — On the controller: verify the connection

1. Select **Refresh agents** in the running controller.
2. Find the client using the ID and Issue number printed in its terminal.
3. Select that online client and choose **Ping**.
4. Confirm that the result is `pong` with the matching TaskID.

You can then try **Get hostname**, **Get operating system**, or **Get current user**. Allow for approximately 10-second client polling, 5-second result polling, and GitHub latency.

### Later launches and token replacement

Once setup has succeeded on a machine, start only the role you need:

| Machine OS | Controller machine | Client machine |
|:---|:---|:---|
| macOS or Linux | `./gundo controller` | `./gundo client` |
| Windows (PowerShell) | `.\gundo.exe controller` | `.\gundo.exe client` |

Run as the same OS user who ran setup. If a token expires or needs replacement, rerun `setup` **on the affected machine**, then restart its Gundo process. Setup validates identity and Issues **read access**; successful enrollment and Ping verify the write path. Gundo does not read `GITHUB_TOKEN`.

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

**From macOS/Linux (example: build for Windows x64):**

```sh
GOOS=windows GOARCH=amd64 go build -o gundo.exe .
```

**From Windows PowerShell (example: build for Linux x64):**

```powershell
$env:GOOS = "linux"
$env:GOARCH = "amd64"
go build -o gundo .
Remove-Item Env:GOOS
Remove-Item Env:GOARCH
```

Substitute the destination values from the table. Use output filename `gundo.exe` for Windows or `gundo` for macOS/Linux. Keep outputs for different targets in separate folders to avoid overwriting them. Transfer the binary and follow Step 4 or Step 5 **on the destination machine**, including its credential-store preparation and local setup.

You can also run from source with `go run . setup`, `go run . controller`, or `go run . client`. Use `go run .`, not `go run main.go`.

**Verification status:** the previously demonstrated live workflow is macOS controller → Windows client. Instructions for other role/OS combinations describe the platform-specific setup; they do not claim live end-to-end verification on every combination. Linux keyring/session behavior still requires manual verification.

### Credentials, state, and existing installations

- **Credential storage:** service `gundo`, account `github:<owner>/<repository>`, under the current OS user. Run `setup` again to replace an expired/revoked token, then restart running processes. A locked or unavailable store must be resolved before startup.
- **Client identity on macOS:** `~/Library/Application Support/gundo/state.json`.
- **Client identity on Windows:** `%APPDATA%\gundo\state.json`.
- **Client identity on Linux:** `$XDG_CONFIG_HOME/gundo/state.json`, or `~/.config/gundo/state.json` when `XDG_CONFIG_HOME` is unset.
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
| Credential store fails | Run as the OS user who provisioned the token and unlock/enable that user's credential store. On Linux, also check the D-Bus user session, Secret Service provider, and unlocked `login` keyring. |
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

---

## License

License information will be available in the repository's `LICENSE` file once selected.
