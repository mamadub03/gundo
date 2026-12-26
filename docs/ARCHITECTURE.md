<div align="center">

# Gundo Architecture (WORK-IN-PROGRESS)

An overview of Gundo's architecture, component responsibilities,
application lifecycle, and underlying engineering decisions.

[**README**](../README.md) &nbsp;·&nbsp;
[**Getting Started**](GETTING_STARTED.md) &nbsp;·&nbsp;
[**Design Decisions**](DECISIONS.md)

</div>

## Table of Contents

- [Architecture Overview](#architecture-overview)
- [Design Principles](#design-principles)
- [Core Components](#core-components)
- [Data Model](#data-model)
- [Runtime Behavior](#runtime-behavior)
- [State Management](#state-management)
- [Error Handling](#error-handling)
- [Security Considerations](#security-considerations)
- [Architectural Limitations](#architectural-limitations)
- [Project Structure](#project-structure)
- [Design Decisions](#design-decisions)

---

## Architecture Overview

### How is Gundo structured?

<!--
Introduce Gundo's overall architecture.

- What architectural pattern does Gundo follow?
- What are the major components?
- What external services does Gundo depend on?
- What are the boundaries of the system?

Keep this to 2-3 short paragraphs.
Assume the reader has already read the README.
-->

Gundo follows an asynchronous, polling-based architecture that uses GitHub Issues as an intermediary between the controller and its agents.

Each standalone GitHub issue thread represents one agent. All of the operations occur inside of the comment section of the the issue.

Communication is asynchronous because both components operate independently of one another. Messages can be published and retrieved at different points in time without requiring both components to be available simultaneously.

Communication is also indirect, as both the controller and agent interact with GitHub through the GitHub API rather than establishing a direct connection with one another. This provides the agents the capability to disguise as benign network traffic.

### Modularity and Separation of Concerns

Gundo's architecture is organized around three primary areas of
responsibility: the operator interface, communication layer, and agent.

- **Operator Interface:** This is the CLI that the operator uses to task and manage Gundo Agents.
- **Communication Component:** This is the layer responsible for handling GitHub API requests to manage actions like creating and polling tasks, agent enrollment, server enrollment, etc.
- **Agent Component:** This is the layer responsible for running on a target, receiving and executing tasks, and posting the execution results onto GitHub.

This separation of concerns was a deliberate architectural decision to reduce coupling between components, allowing each to be developed, tested, and maintained with minimal impact on the others.

Modularity also takes this a step further by allowing individual components to be modified or replaced without having to rewrite the rest of the application. If one decided to change to a different SaaS platform they would only need to focus on redesigning the communication component, not the whole application.

From a collaborative development standpoint, this also allows contributors to focus on individual components without requiring an extensive understanding of the entire codebase.


<p align="center">
  <img src="../assets/architecture/gundo.svg"
       alt="Gundo Architecture Overview"
       width="900">
</p>

<p align="center">
  <sub><i>Figure 1 — Gundo Architecture Overview</i></sub>
</p>

<!--
Explain how to interpret the diagram.

Introduce any terminology or architectural concepts
that the reader will encounter throughout this document.
-->

### How does communication work?

The diagram above illustrates the four stages of Gundo's
asynchronous communication model.

1. **Task Submission** — The operator submits a task through the controller. The controller makes a POST request with a structured message in an issue comment that represents the task that is to be sent to the target. GitHub Issues serves as the intermediary between the controller and the agent.

3. **Task Retrieval** — Through the agent polling system, the agent sends GET requests to check for available tasks. Since communication is asynchronous, a task may remain pending before the agent becomes aware of it. Agents poll for new tasks every 10 seconds.

4. **Task Completion** — Once the agent finishes executing a task, the agent makes a POST request with a comment with the resulting information onto the GitHub Issues thread.

5. **Result Retrieval** — Through the controller polling system, the controller sends GET requests to retrieve the result and presents it to the operator, completing the communication cycle. Controller polls for new tasks every 5 seconds.

Because Gundo relies on polling, communication is not instantaneous. The time between task submission and result retrieval depends on polling intervals, execution time, and GitHub API availability.

---
## Design Principles

### Portability

<!--
- Why was cross-platform compatibility important?
- How did Go contribute to portability?
- What are the benefits of compiling to native executables?
- Which operating systems have actually been tested?
- What platform-specific limitations currently exist?

Keep the language comparison and development story for the blog.
-->

One of the primary reasons GoLang was chosen for this tool was it's compatibility across different platforms. Go compiler provides compiling support for many operating systems including Linux, Windows, and macOS. Gundo has been tested across Linux, Windows, and macOS systems successfully. Using a compiled language like Go allows the agent binary to run without prerequisites that could be needed by other languages like Python. It also helps maintain operational security of the agent making it harder to reverse and understand what is going on.

### Maintainability

<!--
- What made Go a suitable language for a student-led project?
- How does static typing help during development?
- How much of the project relies on Go's standard library?
- What makes the codebase easier for new contributors to understand?

Avoid repeating the modularity and separation of concerns discussion.
-->


When developing Gundo we wanted a language that
was relatively easy to pick up for developers with varying levels of
programming experience. In fact, none of Gundo's original developers
had prior experience with Go when development began.

Go provides many of the benefits of C, such as native compilation,
strong performance, and access to low-level system functionality,
while reducing the complexity associated with manual memory management
and pointer arithmetic.

Go's simple syntax and static typing make it easier to read existing
code and catch type-related errors during compilation. Built-in tools
like `gofmt` also help maintain a consistent coding style across
contributions from different developers.

Much of Gundo's functionality relies on Go's standard library, including
packages such as `net/http`, `encoding/json`, and `os`. This reduces
the number of third-party dependencies we need to manage and makes it
easier for new contributors to familiarize themselves with the codebase.

---

## Core Components

Gundo consists of three primary components: the controller, communication layer, and agent. Each component handles a different stage of the task lifecycle.

Shared Go packages centralize credentials, GitHub transport, message structures, and comment checkpoints.

- Controller
- Communication Layer
- Agent
- Shared Packages

---

### Controller

The controller is the operator-facing process. This is equivalent to what has been referred to as the "Operator Interface" throughout the documentation. It discovers agent mailboxes, displays online and offline agents, posts tasks, waits for matching results, and presents output in the terminal.

The controller does not execute tasks or maintain agent local state.

#### Component Architecture

```mermaid
flowchart TB
    subgraph Controller["Controller Role"]
        Entry["main.go dispatch"]
        Console["console.go<br/>Terminal interface"]
        Discovery["controller.go<br/>Discovery"]
        Tasks["Task and result logic"]
        Checkpoint["Controller comment checkpoints"]
    end

    subgraph Shared["Shared Packages"]
        Transport["GitHub transport"]
        Messages["Gundo messages"]
    end

    Operator["Operator"]
    GitHub["GitHub Issues API"]

    Operator -->|"Selects agents and actions"| Entry
    Entry --> Console
    Console --> Tasks
    Discovery --> Transport
    Tasks --> Transport
    Tasks --> Messages
    Transport -->|"HTTPS"| GitHub
    GitHub -->|"Heartbeats and results"| Transport
    Discovery --> Checkpoint
    Tasks --> Checkpoint
```

#### Responsibilities

| Component | Responsibility | Source |
|---|---|---|
| Entry Dispatch | Initializes the embedded credential and selects the controller role | `main.go` |
| Terminal Console | Displays agents, menus, prompts, status, and result output | `controller/console.go` |
| Agent Discovery | Finds `Gundo Client -` Issues and reads heartbeat comments | `controller/controller.go` |
| Presence Logic | Marks agents offline after six minutes or after an explicit offline heartbeat | `controller/controller.go` |
| Task Menu | Creates supported task messages and tracks task IDs | `controller/controller.go` |
| Result Correlation | Matches results to task IDs and reassembles chunked output | `controller/controller.go` |
| Comment Checkpoints | Retains independent progress per mailbox in memory | `shared/comment_polling.go` |

Discovery runs when the operator selects **Refresh agents**. Results are polled every five seconds until a matching result arrives or the controller exits.

#### Operator Interface

The controller terminal supports interactive navigation and a plain numbered interface. This menu can be extended and tweaked by a developer.

The operator can currently:

- Refresh agent discovery
- Show or hide offline agents
- Ping an agent
- Read hostname, OS, or username
- Submit a custom command (Custom commands use `/bin/sh -c` on macOS/Linux and `powershell.exe -Command` on Windows.)
- Request shutdown
- View task status and returned output

<details>
<summary><b>View Controller Interface</b></summary>

<p align="center">
  <img src="../assets/architecture/controller.png"
       alt="Controller Interface"
       width="850">
</p>

</details>

**Source:** `controller/`

---

### Communication Layer

The communication layer connects Gundo processes to GitHub Issues. It owns HTTP requests, authentication, pagination, message posting, and API error handling.

GitHub acts as asynchronous transport rather than as a direct network link between the controller and agent.

#### Component Architecture

```mermaid
flowchart LR
    subgraph Gundo["Gundo Executable"]
        Controller["Controller role"]
        Agent["Agent role"]
    end

    subgraph Shared["Shared Communication Packages"]
        Credential["Build-time credential"]
        Transport["GitHub REST operations"]
        Checkpoint["Comment checkpoints"]
        Messages["Gundo message encoding"]
    end

    subgraph GitHub["GitHub"]
        Issues["Repository Issues"]
        Comments["Issue comments"]
    end

    Controller --> Credential
    Agent --> Credential
    Controller --> Transport
    Agent --> Transport
    Transport --> Checkpoint
    Transport --> Messages
    Transport -->|"Bearer HTTPS"| Issues
    Transport -->|"POST and GET"| Comments
```

#### Responsibilities

| Component | Responsibility | Source |
|---|---|---|
| Credential Initialization | Copies the build-injected token into process memory and validates identity and Issues access | `shared/credentials.go` |
| GitHub Transport | Creates Issues, lists mailboxes/comments, and posts comments | `shared/github.go` |
| Comment Checkpoints | Applies `since` boundaries and filters overlapping comments | `shared/comment_polling.go` |
| Message Utilities | Generates task IDs and splits or rejoins large results | `shared/messages.go` |
| API Models | Defines Issues, comments, API errors, and `GundoMessage` | `shared/models.go` |
| Repository Configuration | Defines the configured GitHub owner and repository | `shared/config.go` |

Comment reads request up to 100 comments per page and follow GitHub pagination links. Incremental reads use a timestamp `since` boundary with one-second overlap and a comment-ID filter.

#### External Dependencies

Gundo requires:

- HTTPS access to `api.github.com`
- A configured GitHub repository with Issues enabled
- A fine-grained token with Issues read/write access
- The token injected into the executable during build
- The same repository and token configuration for controller and agent deployments

GitHub availability, authorization policy, repository permissions, organization rules, and rate limits affect discovery and task execution.

<details>
<summary><b>View GitHub Issues Interface</b></summary>

<p align="center">
  <img src="../assets/architecture/github-issues.png"
       alt="GitHub Issues Interface"
       width="850">
</p>

</details>

For more information, see Polling and API Considerations.
**Source:** `shared/`

---

### Agent

The agent runs on the target machine. It maintains a persistent client identity and mailbox Issue, sends heartbeats, polls for tasks, executes supported actions, and posts results back to GitHub.

#### Component Architecture

```mermaid
flowchart TB
    subgraph Agent["Agent Role"]
        Entry["main.go dispatch"]
        Startup["startup.go<br/>Enrollment and lifecycle"]
        State["state.go<br/>Persistent state"]
        Client["agent.go<br/>Client behavior"]
        Heartbeat["Heartbeat loop"]
        Poller["Task polling loop"]
        Executor["Task executor"]
    end

    subgraph Local["Local Machine"]
        StateFile["OS config/gundo/state.json"]
        OS["Native shell and shutdown"]
    end

    GitHub["GitHub mailbox Issue"]

    Entry --> Startup
    Startup --> State
    State --> StateFile
    Startup --> Client
    Startup --> Heartbeat
    Startup --> Poller
    Heartbeat -->|"Online every 2 minutes"| GitHub
    Poller -->|"Task poll every 10 seconds"| GitHub
    Poller --> Executor
    Executor --> OS
    Executor -->|"Result comments"| GitHub
```

On first run, the agent generates a UUID, creates a dedicated GitHub Issue named `Gundo Client - <UUID>`, and saves its identity and mailbox Issue number to `state.json`.

Later runs load that state and resume from the saved comment checkpoint instead of creating another mailbox. However, if the state file is missing, a new mailbox will be created.

#### Responsibilities

| Component | Responsibility | Source |
|---|---|---|
| Enrollment | Loads or creates `ClientState` and creates the first mailbox Issue | `agent/startup.go` |
| Persistent State | Stores client ID, mailbox number, last comment ID, comment time, and checkpoint status | `agent/state.go` |
| Heartbeats | Sends immediate online status and heartbeats every two minutes | `agent/agent.go` |
| Task Polling | Reads the mailbox every ten seconds and filters tasks by client ID | `agent/agent.go` |
| Task Execution | Runs fixed actions or custom platform commands | `agent/agent.go` |
| Result Posting | Posts one or more result chunks back to the mailbox | `agent/agent.go` |
| Lifecycle | Coordinates cancellation, offline heartbeat, checkpoint persistence, and shutdown | `agent/startup.go` |


<details>
<summary><b>View Agent Screenshot</b></summary>

<p align="center">
  <img src="../assets/architecture/agent.png"
       alt="Agent Screenshot"
       width="850">
</p>

</details>


---

### Shared Packages

Several parts of Gundo rely on shared data structures and functionality. Centralizing these definitions keeps controller and agent behavior clean and consistent.

#### Shared Functionality

| Package or File | Purpose | Source |
|---|---|---|
| Credentials | Stores the build-injected token in private process memory | `shared/credentials.go` |
| GitHub Transport | Implements Issues and comment REST operations | `shared/github.go` |
| Polling Checkpoints | Tracks incremental comment progress | `shared/comment_polling.go` |
| Repository Configuration | Defines the GitHub owner and repository | `shared/config.go` |
| Message Utilities | Generates task IDs and chunks or rejoins results | `shared/messages.go` |
| Data Models | Defines API models and `GundoMessage` | `shared/models.go` |

For a deeper explanation, see Data Model.

**Source:** `shared/`

---

## Data Model

### How does Gundo represent information?

Gundo uses Go structs to define the shape of both local application data and GitHub API data. Struct fields provide compile-time structure, while JSON tags describe how data is converted to and from GitHub comments.

The main transport format is `GundoMessage`. It represents tasks, heartbeats, and results as JSON stored inside GitHub Issue comments.

Gundo separates:

- **Internal models**, such as `ClientState`, `ManagedClient`, and `CommentCheckpoint`
- **External models**, such as `IssueResponse`, `IssueComment`, and GitHub error responses
- **Shared protocol models**, such as `GundoMessage`, because both roles must interpret them identically

This separation keeps GitHub-specific fields out of local agent state and prevents communication changes from scattering across the controller and agent.

```mermaid
classDiagram
    class GundoMessage {
        +string Type
        +string TaskID
        +string TargetClientID
        +string ClientID
        +string Action
        +string Input
        +string Command
        +string Output
        +string Status
        +int ChunkIndex
        +int TotalChunks
        +string OS
        +string Version
        +string StartedAt
        +int64 UptimeSeconds
        +string Timestamp
    }

    class ClientState {
        +string ClientID
        +int IssueNumber
        +int64 LastCommentID
        +time.Time LastCommentAt
        +bool HasCheckpoint
    }

    class CommentCheckpoint {
        +int64 LastSeenCommentID
        +time.Time CreatedAt
        +Since() time.Time
        +Poll(issueNumber, list)
        +Accept(comments)
    }

    class ManagedClient {
        +string ClientID
        +int IssueNumber
        +time.Time LastSeen
        +bool Online
    }

    class DiscoveryMailbox {
        +string ClientID
        +CommentCheckpoint Checkpoint
        +time.Time LastSeen
        +bool Offline
    }

    class IssueRequest {
        +string Title
        +string Body
    }

    class IssueResponse {
        +int Number
        +string Title
        +string HTMLURL
    }

    class IssueComment {
        +int64 ID
        +string Body
        +time.Time CreatedAt
    }

    class CommentRequest {
        +string Body
    }

    class GitHubErrorResponse {
        +string Message
    }

    GundoMessage "1" --> "1" IssueComment : encoded in Body
    IssueComment "1" --> "1" IssueResponse : belongs to an Issue
    IssueRequest --> IssueResponse : creates
    ClientState "1" --> "1" CommentCheckpoint : converts into
    CommentCheckpoint "1" --> "*" IssueComment : tracks
    DiscoveryMailbox "1" --> "1" CommentCheckpoint : retains
    DiscoveryMailbox "1" --> "1" ManagedClient : produces
```

### Core Data Structures

| Structure | Purpose | Source |
|---|---|---|
| `GundoMessage` | Shared JSON protocol for tasks, heartbeats, and results | `shared/models.go` |
| `ClientState` | Persists the agent's identity, mailbox Issue, and comment checkpoint | `agent/state.go` |
| `CommentCheckpoint` | Tracks the newest successfully processed comment | `shared/comment_polling.go` |
| `ManagedClient` | Represents the controller's view of an agent | `controller/controller.go` |
| `IssueRequest` | Contains the title and body used to create a GitHub Issue | `shared/models.go` |
| `IssueResponse` | Contains the GitHub Issue number and mailbox metadata | `shared/models.go` |
| `IssueComment` | Contains a GitHub comment ID, body, and creation timestamp | `shared/models.go` |
| `CommentRequest` | Contains the body sent when adding a comment | `shared/models.go` |

### Message Types

```mermaid
classDiagram
    class GundoTask {
        +task
        +task_id
        +target_client_id
        +action
        +command
    }

    class GundoHeartbeat {
        +heartbeat
        +client_id
        +status
        +timestamp
    }

    class GundoResult {
        +result
        +task_id
        +client_id
        +output
        +status
        +chunk_index
        +total_chunks
        +timestamp
    }

    GundoTask <|-- GundoMessage
    GundoHeartbeat <|-- GundoMessage
    GundoResult <|-- GundoMessage
```

A `GundoMessage` is flexible because one type represents every kind of communication.

- A **task** identifies a target agent and action.
- A **heartbeat** identifies an agent and reports online or offline status.
- A **result** belongs to a task and contains its output or error status.

The `Type` field determines how receivers interpret the other fields.

### Internal and External Models

`GundoMessage`, `ClientState`, `ManagedClient`, and `CommentCheckpoint` are Gundo-defined models.

GitHub-defined models represent data returned or accepted by the GitHub API:

- `IssueRequest` sends Issue creation data.
- `IssueResponse` receives Issue metadata.
- `IssueComment` receives comment metadata.
- `CommentRequest` sends comment text.
- `GitHubErrorResponse` receives API error messages.

Gundo keeps these models separate because GitHub may change or add fields without changing Gundo's internal protocol. JSON tags establish the boundary between Go field names and GitHub/API field names.

For example, GitHub comment metadata is decoded into `IssueComment`. Gundo then reads the comment's `Body` field as a `GundoMessage`.

### State and Checkpoint Lifecycle

```mermaid
sequenceDiagram
    participant Agent as Agent
    participant State as state.json
    participant GitHub as GitHub Issue
    participant Checkpoint as CommentCheckpoint

    Agent->>State: Load ClientState
    alt State does not exist
        Agent->>GitHub: Create mailbox Issue
        Agent->>State: Save client ID and Issue number
    else State exists
        Agent->>State: Load last comment and timestamp
    end
    Agent->>Checkpoint: Resume from saved bookmark
    loop Every 10 seconds
        Agent->>GitHub: Poll comments since bookmark
        GitHub-->>Agent: New comments
        Agent->>Checkpoint: Validate and advance bookmark
        Agent->>State: Persist updated bookmark
    end
```

`ClientState` is stored in the operating system's user configuration directory:

- macOS: `~/Library/Application Support/gundo/state.json`
- Windows: `%APPDATA%\gundo\state.json`
- Linux: `$XDG_CONFIG_HOME/gundo/state.json` or `~/.config/gundo/state.json`

The file is written atomically and uses mode `0600` to limit local access.

### Result Chunking

GitHub limits Issue comment bodies to 65,536 characters. Gundo limits marshaled result chunks to a smaller safe size and allows up to 25 chunks.

```mermaid
flowchart LR
    Result["Large Gundo result"]
    Split["SplitResultMessage"]
    Chunk1["Chunk 1"]
    Chunk2["Chunk 2"]
    ChunkN["Chunk N"]
    GitHub["GitHub Issue comments"]
    Poll["Controller result polling"]
    Join["JoinChunkOutputs"]

    Result --> Split
    Split --> Chunk1
    Split --> Chunk2
    Split --> ChunkN
    Chunk1 --> GitHub
    Chunk2 --> GitHub
    ChunkN --> GitHub
    GitHub --> Poll
    Poll --> Join
```

Each chunk retains the same `TaskID` and `ClientID`. `ChunkIndex` identifies the chunk position, and `TotalChunks` tells the controller how many chunks it should expect.

### Data Validation

Gundo validates data at several boundaries:

- Comment JSON must decode into `GundoMessage`.
- The task and target client must match the receiving agent.
- Comment IDs must be greater than the saved bookmark.
- Comments without GitHub creation timestamps are rejected by checkpoint processing.
- Chunk indexes must be between 1 and `TotalChunks`.
- The number of received chunks must match `TotalChunks`.
- GitHub API responses must contain valid required fields.

Malformed or unrelated GitHub comments are ignored rather than crashing the process.

Validation still has limitations:

- JSON fields are not schema-validated against required combinations.
- A heartbeat with an invalid timestamp is ignored.
- A result for an unknown task is ignored.
- `GundoMessage.Type` determines most behavior, but unsupported types are rejected or ignored.
- Setup validation does not prove that an Issues write permission is usable.
- State files are decoded but not fully validated for logical consistency.
- Chunked results can be incomplete if the controller starts waiting from the wrong checkpoint.

Overall, Gundo assumes GitHub timestamps and IDs are trustworthy transport metadata, while validating only the minimum needed to prevent crashes and duplicate processing.

**Sources:** `shared/models.go`, `shared/messages.go`, `shared/comment_polling.go`, `agent/state.go`, `controller/controller.go`

---

## Application Lifecycle

### What happens when Gundo starts?

Gundo’s lifecycle has three stages:

1. **Initialization:** prepare credentials and identify which program should run.
2. **Normal operation:** discover agents, exchange tasks and results, and post heartbeats.
3. **Termination:** stop the running program and attempt any applicable cleanup.

The root [`main.go`](../main.go) selects the program to launch:

```go
switch os.Args[1] {
case "client", "agent":
    runTarget("agent", os.Args[2:])
case "controller":
    runTarget("controller", os.Args[2:])
```

`runTarget()` looks for a built executable. When running from the repository, it can fall back to `go run` for the selected directory.

The agent and controller then initialize their GitHub credential before entering normal operation. Their respective `main()` functions contain this sequence:

```go
if err := shared.InitializeGitHubToken(); err != nil {
    fmt.Fprintf(os.Stderr, "Authentication setup failed: %v\n", err)
    os.Exit(1)
}
Run()
```

From the user’s perspective:

| Program | What successful startup looks like |
|---|---|
| Agent | Displays its client identity and mailbox, then begins task polling and heartbeat posting. |
| Controller | Retrieves the agent list and displays the selection menu. |

Loading a saved credential does not itself prove that the next GitHub request will succeed. Network access and repository permissions are checked when those requests occur.

### Enrollment and Identity

Enrollment means creating a GitHub Issue that will serve as an agent’s mailbox.

On first startup, [`Run()` in agent/startup.go](../agent/startup.go) checks for existing local state:

```go
savedState, err := loadState()
```

If it loads successfully, the agent reuses the saved identity and mailbox.

If the state file does not exist, the agent creates a new identity and mailbox:

```go
clientID := uuid.New().String()

issue := shared.IssueRequest{
    Title: "Gundo Client - " + clientID,
    Body:  "Gundo client mailbox",
}

createdIssue, err := shared.CreateIssue(issue)
```

These are excerpts; the surrounding function handles errors and saves the new state.

There is no separate registration request after Issue creation. Creating the mailbox establishes the installation’s enrollment.

The identifiers serve different purposes:

- **ClientID:** identifies the agent installation.
- **IssueNumber:** identifies its GitHub mailbox.
- **TaskID:** connects an individual task with its result.

The agent checks `TargetClientID` before processing a task, so a mailbox number alone does not determine which installation should execute it.

The identity is an identifier, not a secret or authentication credential. GitHub access is controlled separately through the token.

Each independent installation should have its own identity and mailbox. Copying an existing state file onto another machine can cause both agents to accept tasks addressed to the same identity and post competing results.

See **State Management** for storage and persistence details.

### Runtime Behavior

#### Agent runtime

After loading or creating its identity, the agent creates its running client object:

```go
client := NewClient(state.ClientID)
```

`NewClient()` holds information needed during that run, including the client identity, version, and start time.

[`runAgentSession()`](../agent/startup.go) then starts two activities:

- **Heartbeat posting:** reports that the agent is running.
- **Task polling:** reads the mailbox and processes matching tasks.

The heartbeat activity starts in a Go goroutine, allowing it to run alongside task polling:

```go
go func() {
    defer hbWG.Done()
    client.heartbeatLoopWith(
        runCtx,
        state.IssueNumber,
        heartbeatInterval,
        postHeartbeat,
    )
}()
```

A goroutine lets another function run concurrently within the same program.

Task polling follows this path:

```text
Read new mailbox comments
        ↓
Find task messages addressed to this client
        ↓
Process each matching task
        ↓
Post the result, splitting large output when necessary
        ↓
Save polling progress
        ↓
Wait before checking again
```

The relevant functions are in [`agent/agent.go`](../agent/agent.go):

| Function | Responsibility |
|---|---|
| `heartbeatLoopWith()` | Posts an initial heartbeat and subsequent periodic heartbeats. |
| `pollTasksWith()` | Restores or establishes polling progress and runs the polling loop. |
| `pollTasksOnce()` | Processes one retrieved batch and coordinates result posting and checkpoint saving. |
| `handleTask()` | Handles the requested action and constructs its result. |

The agent console reports events such as received tasks, posted results, heartbeat failures, and polling errors.

#### Controller runtime

[`Run()` in controller/controller.go](../controller/controller.go) discovers agents and displays the menu.

When the operator selects an action, `runCommandMenuWith()` constructs the task:

```go
task := shared.CreateTaskMessage(action)
task.TargetClientID = client.ClientID
task.Command = command
```

It posts the task and uses the returned comment ID and timestamp as the starting position for result retrieval.

`waitForResultWithPolling()` then looks for the matching `TaskID`. For chunked results, it waits until all expected pieces have arrived before displaying the assembled output.

The controller displays the selected agent, task ID, result status, output, and elapsed time.

Agent availability is based on the latest heartbeat retrieved during discovery. A menu left open does not continuously refresh that information.

A posted task means GitHub accepted the task comment. It does not mean the agent has already retrieved or completed it.

### Shutdown and Termination

Stopping the controller and stopping an agent have different effects.

**Closing the controller does not stop the agents.** Agents continue polling their mailboxes. A task already posted to GitHub can still be retrieved and executed after the controller closes.

#### Normal agent shutdown

The agent listens for supported interruption and termination signals:

```go
sigCtx, stopSignals := signal.NotifyContext(
    context.Background(),
    os.Interrupt,
    syscall.SIGTERM,
)
```

When shutdown handling runs, `runAgentSession()` cancels the running context, waits for the heartbeat activity to finish, and attempts to post an offline heartbeat.

Waiting for the heartbeat activity prevents an older online heartbeat from arriving after the offline notice.

The offline POST has a four-second timeout. Delivery can fail if GitHub or the network is unavailable.

The controller notices the offline message on its next discovery refresh.

### What happens after a restart?

The agent first attempts to load its existing state.

When identity and mailbox information are available, it reuses them rather than creating another installation.

Polling resumes from the saved checkpoint **if checkpoint fields were saved by that version**. A state file containing only `client_id` and `issue_number` cannot restore a previous polling position.

The current code handles an older state file without an initialized checkpoint by establishing a baseline once and skipping the existing task history. Future saved checkpoints can then support resuming after restart.

The controller rebuilds its agent list from GitHub. Its previous selection, discovery cache, and active result wait are not automatically restored.

Tasks and results already posted remain in GitHub. Restarting the controller does not automatically resume waiting for the previous task.

See **State Management** for the exact saved fields, file locations, and limitations around replay and result delivery.

---

## Polling and API Considerations

### How a Task Moves Through Gundo

A basic task/result exchange involves four HTTP requests:

| Stage | Request | What happens |
|---|---|---|
| 1 | Controller POST | Places the task in the agent’s GitHub Issue. |
| 2 | Agent GET | Reads the mailbox and discovers the task. |
| 3 | Agent POST | Posts the result after processing the task. |
| 4 | Controller GET | Retrieves the result matching the task’s ID. |

```mermaid
flowchart TD
    A["1. Controller posts task<br/>POST to GitHub mailbox"]
    B["2. Agent checks mailbox<br/>GET recent comments"]
    C["3. Agent processes task<br/>POST result to mailbox"]
    D["4. Controller checks mailbox<br/>GET matching result"]

    A --> B
    B -->|"No matching task: wait 10 seconds"| B
    B -->|"Matching task found"| C
    C --> D
    D -->|"Result incomplete or absent: wait 5 seconds"| D
    D -->|"Display result; operator submits next task"| A
```

All four stages communicate through the agent’s dedicated GitHub Issue.

**Four requests describes the basic exchange.** Empty polling checks, heartbeat messages, additional response pages, and result chunks add requests.

### Requests and Commands Over Time

Using the simplified four-request model:

| Available request budget | Task exchanges represented |
|---|---:|
| 20 requests per minute | 5 tasks per minute |
| 40 requests per minute | 10 tasks per minute |
| 60 requests per minute | 15 tasks per minute |
| 1,000 requests per hour | 250 tasks per hour |
| 5,000 requests per hour | 1,250 tasks per hour |

These are request-budget examples, not measured execution rates. The running system also spends requests on idle polling, discovery, and heartbeats. Command duration, result size, and GitHub’s separate content-creation limits can reduce the achievable rate.

The current terminal submits one task and waits for its result before offering the next action.

### How Smart Polling Works

Smart polling asks GitHub for recent comments and remembers which ones have already been seen.

The implementation lives in [`shared/comment_polling.go`](../shared/comment_polling.go). Three pieces work together:

1. A **checkpoint** records retrieval progress.
2. A **timestamp filter** limits what GitHub returns.
3. A **comment ID check** removes overlapping comments.

#### 1. Remember the last retrieved comment

```go
type CommentCheckpoint struct {
    LastSeenCommentID int64
    CreatedAt         time.Time
}
```

`LastSeenCommentID` identifies the latest accepted comment. `CreatedAt` stores that comment’s GitHub creation time.

Each reader owns its checkpoint: agent task polling, controller discovery, and controller result waiting track their progress independently.

#### 2. Start slightly before the saved timestamp

`Since()` determines where the next read begins:

```go
func (checkpoint CommentCheckpoint) Since() time.Time {
    if checkpoint.CreatedAt.IsZero() {
        return time.Time{}
    }

    return checkpoint.CreatedAt.Add(-time.Second)
}
```

The one-second overlap allows comments created within the same second to remain visible.

For example:

```text
Saved checkpoint:
    Comment ID: 100
    Created at: 12:00:00Z

Next request begins at:
    11:59:59Z
```

Comment 100 may appear again, but a newer comment 101 created at `12:00:00Z` can also be retrieved.

With no saved timestamp, the read is unfiltered.

#### 3. Retrieve the matching comments

`Poll()` passes that boundary to the supplied retrieval function:

```go
func (checkpoint *CommentCheckpoint) Poll(
    issueNumber int,
    list func(int, time.Time) ([]IssueComment, error),
) ([]IssueComment, error) {
    comments, err := list(issueNumber, checkpoint.Since())
    if err != nil {
        return nil, err
    }

    return checkpoint.Accept(comments)
}
```

In the running application, the retrieval function is normally `shared.ListCommentsSince`.

[`ListCommentsSinceWithClient()`](../shared/github.go#L211) adds the timestamp to the request URL:

```go
nextURL := fmt.Sprintf(
    "%s/issues/%d/comments?per_page=100",
    githubRepositoryAPI, issueNumber,
)

if !since.IsZero() {
    nextURL += "&since=" +
        url.QueryEscape(since.UTC().Format(time.RFC3339))
}
```

GitHub applies the time filter before returning the comments. Gundo then retrieves every matching page.

#### 4. Skip previously seen IDs and update progress

Back in `shared/comment_polling.go`, `Accept()` filters the overlap:

```go
func (checkpoint *CommentCheckpoint) Accept(
    comments []IssueComment,
) ([]IssueComment, error) {
    next := *checkpoint
    var unseen []IssueComment

    for _, comment := range comments {
        if comment.ID <= next.LastSeenCommentID {
            continue
        }

        if comment.CreatedAt.IsZero() {
            return nil, fmt.Errorf(
                "GitHub comment %d is missing created_at",
                comment.ID,
            )
        }

        unseen = append(unseen, comment)
        next.LastSeenCommentID = comment.ID
        next.CreatedAt = comment.CreatedAt
    }

    *checkpoint = next
    return unseen, nil
}
```

The function uses a temporary checkpoint so invalid metadata does not partially advance progress.

```text
Saved comment ID: 100

Retrieved comments:
    100 → already seen; skip
    101 → new; accept
    102 → new; accept

Updated checkpoint:
    Comment ID: 102
    CreatedAt: comment 102's creation time
```

The caller then interprets the newly accepted comments. For example, [`pollTasksOnce()`](../agent/agent.go#L369) filters for tasks addressed to that agent:

```go
message, err := shared.ParseGundoMessage(comment.Body)
if err != nil {
    continue
}

if message.Type != "task" {
    continue
}

if message.TargetClientID != c.ID {
    continue
}
```

Retrieval progress includes all new comments, while execution accepts only matching tasks.

GitHub’s `since` filter uses update time. An edited old comment can therefore return again, but its existing ID prevents reprocessing. New tasks must be posted as new comments.

### How Pagination Fits Into Smart Polling

The timestamp filter selects **which comments match**. Pagination determines **how many requests are needed to retrieve them**.

Gundo requests up to 100 comments per page. If 250 comments match the current time filter, retrieval requires:

```text
GET page 1 → 100 comments
GET page 2 → 100 comments
GET page 3 →  50 comments
                   ↓
Combine all 250 comments
                   ↓
Accept() removes already-seen IDs
                   ↓
Return new comments and update the checkpoint
```

The pagination loop is in [`ListCommentsSinceWithClient()`](../shared/github.go#L211). Its core sequence is:

```go
page, headers, err := fetchCommentPage(client, token, nextURL)
if err != nil {
    return nil, err
}

comments = append(comments, page...)

nextURL, err = nextCommentPage(nextURL, headers.Values("Link"))
if err != nil {
    return nil, err
}
```

This sequence runs while `nextURL` is nonempty.

GitHub supplies the next page’s URL in the response’s `Link` header. [`nextCommentPage()`](../shared/github.go#L277) finds and validates the link marked `rel="next"`.

If a page fails, retrieval returns an error before `Accept()` runs. The checkpoint remains unchanged, allowing the next poll to retry from the same position.

This is the complete smart-polling read:

```text
Read checkpoint
      ↓
Calculate timestamp minus one second
      ↓
Request matching comments
      ↓
Follow every next-page link
      ↓
Remove previously seen comment IDs
      ↓
Update checkpoint
      ↓
Return new comments to the caller
```

A quiet mailbox still requires one GET. Pagination adds requests only when the matching response spans multiple pages.

**Current discovery limitation:** `ListIssues()` retrieves one page of open Issues. The complete pagination described here applies to mailbox comments.

### Where the Polling Intervals Are Set

The current agent startup supplies its heartbeat and task-poll intervals in [`agent/startup.go`](../agent/startup.go#L69):

```go
runAgentSession(
    sigCtx,
    stopSignals,
    client,
    state,
    2*time.Minute,  // Heartbeat interval.
    10*time.Second, // Task-poll interval.
    // Remaining callback arguments follow.
)
```

This is an excerpt of the startup call. The task-polling loop uses a timer after each iteration:

```go
timer := time.NewTimer(pollInterval)

select {
case <-ctx.Done():
    timer.Stop()
    return false
case <-timer.C:
}
```

The controller’s result-waiting interval is in [`controller/controller.go`](../controller/controller.go#L197):

```go
sleep(5 * time.Second)
```

Change the agent interval to affect task pickup. Change the controller interval to affect how quickly posted results are noticed.

Agent progress is saved through [`agent/state.go`](../agent/state.go), allowing retrieval to resume after restart. Controller discovery and result-wait checkpoints remain in memory.

### Why We Developed Smart Polling

Each agent’s mailbox keeps growing. Tasks, results, and heartbeats all become Issue comments.

We needed to solve two problems:

1. **Retrieve every relevant message.** Reading only the first page can hide newer tasks or heartbeats on later pages.
2. **Avoid repeatedly downloading old history.** Reading every page on every poll becomes increasingly expensive as the mailbox grows.

Pagination solves the first problem. Timestamp filtering and checkpoints solve the second.

Together, they allow Gundo to ask:

> “Give me all comments matching this recent time window, then let me identify which ones I have not already seen.”

The one-second overlap protects same-second arrivals. Comment IDs remove duplicates introduced by that overlap. Independent checkpoints let the agent, discovery process, and result waiter read the same mailbox without interfering with each other.

### Frequently Confused Things About Polling

The polling system can take a little time to understand. Smart polling reduces repeated history retrieval and helps manage API usage, although rate limits still apply.

<details>
<summary><strong>Does a ten-second interval mean one command every ten seconds?</strong></summary>

No. The interval controls when the agent checks for work.

One response can contain multiple tasks, which the agent processes sequentially. The current terminal controller submits one task and waits for its result before offering the next action.

The task-polling loop waits ten seconds **after processing finishes**. Execution, HTTP requests, and state saving make the actual period longer.

</details>

<details>
<summary><strong>Does polling generate requests when there are no commands?</strong></summary>

Yes. The agent must request the mailbox to discover whether anything has arrived.

With a ten-second interval and negligible processing time, one idle agent makes approximately 360 task-checking GETs per hour—even if no commands are submitted.

A quiet poll can return no new comments while still consuming a request.

</details>

<details>
<summary><strong>Does smart polling mean the interval adjusts automatically?</strong></summary>

No. The intervals are fixed in the current implementation.

“Smart” describes filtering recent comments and remembering progress. It reduces repeated history retrieval.

</details>

<details>
<summary><strong>Are pagination and smart polling the same thing?</strong></summary>

They work together but have different jobs:

- The timestamp filter selects the comments eligible for retrieval.
- Pagination retrieves every page of those matching comments.
- The checkpoint removes previously seen IDs and records progress.

A recent time window can still contain more than 100 comments, so incremental reads still need pagination.

</details>

<details>
<summary><strong>Why request comments we might have already read?</strong></summary>

The one-second overlap protects comments created within the same second as the saved checkpoint.

Previously seen IDs are skipped. Downloading a small overlap is intentional; it does not mean the agent executes those tasks again.

</details>

<details>
<summary><strong>Is the checkpoint the same thing as TaskID or the mailbox number?</strong></summary>

No.

- A **comment ID** tracks progress through GitHub comments.
- A **TaskID** connects a task to its result.
- A **ClientID** identifies the intended agent.
- A **mailbox number** identifies the Issue carrying the messages.

The poller reads a mailbox, uses comment IDs to identify new entries, and then inspects their message fields.

</details>

<details>
<summary><strong>Does an updated checkpoint prove the command succeeded?</strong></summary>

No. It records retrieval progress.

Task execution, result posting, and state persistence are separate operations. A task may execute even if its result fails to post. A crash before saving progress can also cause replay.

The checkpoint alone does not guarantee exactly-once execution.

</details>

<details>
<summary><strong>Does a successful GET mean we retrieved everything?</strong></summary>

Only after all matching pages have been retrieved.

A successful first page can still have a `rel="next"` link. Gundo follows those links before updating retrieval progress.

</details>

<details>
<summary><strong>Why might an agent be running but not appear online in the controller?</strong></summary>

The controller needs to retrieve a recent heartbeat from that agent’s mailbox.

Starting the agent does not directly notify the controller. Its heartbeat must reach GitHub, and the controller must refresh discovery to read it.

Leaving the menu open does not continuously update the displayed status. Refreshing discovery retrieves new heartbeat information.

</details>

<details>
<summary><strong>Does restarting the agent make it forget its polling position?</strong></summary>

The current agent saves its checkpoint in `state.json` and resumes from it after restart. This allows it to retrieve tasks posted while offline.

The state file also contains the mailbox number. Changing the configured repository does not automatically change that saved mailbox, so the agent can end up polling the wrong Issue after a repository change.

</details>

### Understanding the Request Budget

**One complete task cycle has four basic requests:**

| Request | Operation |
|---|---|
| 1 — Controller POST | Submit the task. |
| 2 — Agent GET | Retrieve the task. |
| 3 — Agent POST | Submit the result. |
| 4 — Controller GET | Retrieve the result. |

```text
POST task → GET task → POST result → GET result
                  1 complete task
                    4 requests
```

Using this basic model:

| Requests available during a time frame | Complete tasks represented |
|---|---:|
| 20 requests per minute | 5 tasks per minute |
| 40 requests per minute | 10 tasks per minute |
| 60 requests per minute | 15 tasks per minute |
| 1,000 requests per hour | 250 tasks per hour |
| 5,000 requests per hour | 1,250 tasks per hour |

For example, **100 complete task cycles represent 400 requests** when each cycle requires exactly those four requests.

These numbers show the capacity represented by a request allowance. The running application also spends requests outside a successful four-request cycle.

#### Background traffic

For one agent using the current intervals:

| Activity | Example frequency | Approximate requests in one hour |
|---|---|---:|
| Agent checks for tasks | Every 10 seconds | 360 GETs |
| Agent posts heartbeats | Every 2 minutes | 30 POSTs |
| Controller refreshes discovery | Assume 12 refreshes during the hour | 24 GETs |
| **Background total** | | **414 requests** |

The discovery example assumes one Issue-list GET and one mailbox GET per refresh.

Twelve refreshes per hour is an example of operator activity, not an automatic timer. The table excludes startup requests and assumes one-page reads with negligible processing time.

#### Complete tasks within that budget

Now suppose the operator runs 100 complete tasks during that hour or roughly one or two tasks per minute.

Each task still follows the four-stage cycle. However, the agent’s scheduled mailbox checks already include the GET that discovers the task.

For this example, assume:

- Each task produces one result comment.
- Each result takes three controller checks to retrieve.
- Each check fits on one page.

The hourly request count becomes:

| Activity | Requests |
|---|---:|
| Agent task checks, including checks that retrieve tasks | 360 |
| Heartbeat posts | 30 |
| Discovery reads | 24 |
| Controller posts 100 tasks | 100 |
| Agent posts 100 results | 100 |
| Controller makes three result checks per task | 300 |
| **Total for 100 complete tasks during the hour** | **914** |

Three result checks per task is an illustrative assumption, not a measured average.

**Do not add another agent GET per task on top of the 360 scheduled checks.** Those checks already perform the task-retrieval stage.

With an example allowance of **1,000 requests for the hour**, these same assumptions would accommodate approximately **117 complete tasks**, using 999 requests.

That is lower than the simple four-request estimate of 250 tasks because the allowance also covers ongoing polling, heartbeats, discovery, and repeated result checks. It is a planning example, not a measured execution limit.

#### What changes the number of tasks we can complete?

| Change | Effect |
|---|---|
| Shorter agent interval | More task-checking GETs, including idle checks. |
| Longer agent interval | Fewer idle GETs, but later task pickup. |
| More active agents | More task checks and heartbeat posts. |
| More discovery refreshes | More Issue-list and mailbox GETs. |
| Slower tasks | Potentially more controller checks before results arrive. |
| Results split into chunks | More result POSTs and possibly additional retrieval pages. |
| A large backlog | More GET pages during retrieval. |

Count comment writes separately as well. In the 100-task example, the 30 heartbeats, 100 tasks, and 100 results create **230 comments**.

GitHub applies content-creation restrictions in addition to its overall request allowance. Task duration and the terminal’s submit-and-wait behavior also affect how many tasks actually finish within the hour.

---

## State Management

### How does Gundo maintain state?

State is the information Gundo remembers about an agent and its progress.

We added persistent state so restarting an agent would reuse its existing identity and mailbox. Without that memory, every restart could create another `ClientID` and GitHub Issue, filling discovery with duplicate-looking agents and abandoned mailboxes.

Gundo also remembers where task polling stopped, allowing an agent to resume after a restart.

State is handled in two places:

- **Persistent storage** retains identity and polling progress between runs.
- **Memory** holds information needed during the current session.

### Persistent State

The agent stores its local state in `state.json`, managed by [`agent/state.go`](../agent/state.go).

```go
type ClientState struct {
    ClientID      string    `json:"client_id"`
    IssueNumber   int       `json:"issue_number"`
    LastCommentID int64     `json:"last_comment_id,omitempty"`
    LastCommentAt time.Time `json:"last_comment_at,omitempty"`
    HasCheckpoint bool      `json:"has_checkpoint,omitempty"`
}
```

| Field | Why it persists |
|---|---|
| `ClientID` | Preserves the agent’s identity across restarts. |
| `IssueNumber` | Reuses the existing GitHub mailbox instead of creating another Issue. |
| `LastCommentID` | Records the last accepted comment ID. |
| `LastCommentAt` | Supplies the timestamp boundary for the next incremental read. |
| `HasCheckpoint` | Distinguishes initialized polling state from legacy state that needs a baseline. |

On startup, [`agent/startup.go`](../agent/startup.go) loads this file:

```text
State exists and loads successfully
    → Reuse identity, mailbox, and saved progress.

State file does not exist
    → Generate an identity, create a mailbox, and save state.

State cannot be read or parsed
    → Report the error and stop startup.
```

The file belongs to the OS user running the agent. Typical locations are:

- **macOS:** `~/Library/Application Support/gundo/state.json`
- **Windows:** `%APPDATA%\gundo\state.json`
- **Linux:** `$XDG_CONFIG_HOME/gundo/state.json`, falling back to `~/.config/gundo/state.json`

GitHub also retains the mailbox’s tasks, results, and heartbeats independently of the agent process.

The token is not stored in `state.json`. The current credential implementation uses the OS credential store.

### In-Memory State

**In-memory state means information held in Go variables while Gundo is running.** It is stored in the computer’s RAM.

For example, when you select agent 22, the controller keeps that selection in a variable. It remembers your choice while the program runs. Closing the controller removes that variable; reopening it does not automatically select agent 22 again.

The same applies to other information Gundo is currently using:

| Information held in memory | Why Gundo needs it |
|---|---|
| Your selected agent | To know where to send the next task. |
| The latest comments it has read | To process new messages. |
| The last comment ID it has seen | To avoid processing the same comments repeatedly. |
| The latest heartbeat it has retrieved | To decide whether to display an agent as online. |
| The TaskID it is waiting for | To identify the correct result. |
| Pieces of a large result | To assemble the output before displaying it. |

**A Go variable is not automatically saved to a file.** If information must survive a restart, the code must explicitly write it somewhere.

For example:

```text
While running:
    A variable remembers “I have read through comment 100.”

If that value is only in memory:
    Closing the program loses that position.

If the code also saves it in state.json:
    The next run can read the file and restore that position.
```

The same information can therefore exist in both places: a variable used by the running program and a saved copy used after restart.


### State Ownership

“Ownership” means which part of Gundo is responsible for keeping and updating a piece of information.

| Information | Who manages it? | Where is it kept? | What happens after closing Gundo? |
|---|---|---|---|
| Agent identity and mailbox number | Agent | Local `state.json` | The agent reads them again on startup. |
| Current polling position | Each reader | Go variables in memory | The variables disappear. |
| Saved agent polling position | Agent | `state.json`, when checkpoint fields are saved | The agent can restore the saved position. |
| Discovered agents and your selection | Controller | Memory | Discovery runs again; you select an agent again. |
| Result currently being collected | Controller | Memory | That active wait is lost. Posted result comments remain on GitHub. |
| Tasks, results, and heartbeats | Agent and controller | GitHub Issue comments | They remain on GitHub. Closing Gundo does not delete them. |

Each agent manages its own local state file.

The controller finds agents by reading GitHub. It does not read the state file on another machine.

### How is application status represented?

The controller uses heartbeat comments to decide whether to display **Online** or **Offline**.

A heartbeat is the agent posting a message that effectively says:

> “I was running when I sent this.”

When discovery refreshes, the controller reads those messages and checks how recent they are.

```mermaid
flowchart TD
    A["Refresh the agent list"] --> B["Read heartbeat comments from GitHub"]
    B --> C{"What did the controller find?"}
    C -->|"Recent heartbeat, not marked offline"| D["Display Online"]
    C -->|"Offline message, no recent heartbeat, or read failure"| E["Display Offline"]
```

| Displayed status | How to interpret it |
|---|---|
| **Online** | The controller retrieved a heartbeat less than six minutes old that was not marked offline. |
| **Offline** | The agent reported offline, a recent heartbeat was unavailable, or the mailbox could not be read. Read failures also produce an error message. |

**Online does not mean the controller has a continuous connection to the agent.** The agent could stop after sending its last heartbeat.

**Offline does not always mean the machine is powered off.** A connection problem can prevent the controller from reading its heartbeat.

The displayed status updates when you refresh discovery. Leaving the menu open does not keep checking in the background.

Finally, agent status and task status answer different questions:

- **Online / Offline:** What does the latest heartbeat information tell us about the agent?
- **Success / Error:** What outcome did the agent report for this particular task?

---

## Error Handling

### What happens when something goes wrong?

<!--
Introduce how Gundo communicates errors to users.

Explain the distinction between errors that affect
an individual operation and errors that prevent
the application from functioning.
-->

### Failure Scenarios

| Failure | Expected Behavior | User Impact |
|---|---|---|
| Invalid configuration | | |
| Invalid credentials | | |
| Malformed data | | |
| Missing application state | | |
| External API unavailable | | |
| API rate limit exceeded | | |
| Unexpected termination | | |

### Error Reporting

<!--
- How are errors presented to the user?
- What diagnostic information is available?
- How is sensitive information handled in error messages?
- What limitations currently exist in error reporting?
-->

---

## Security Considerations

### What are Gundo's trust boundaries?

<!--
Explain the security assumptions surrounding Gundo.

Identify which parts of the application are controlled
locally and which depend on external services.
-->

<p align="center">
  <img src="../assets/architecture/trust-boundaries.svg"
       alt="Gundo Trust Boundaries"
       width="900">
</p>

<p align="center">
  <sub><i>Figure 5 — Trust Boundaries</i></sub>
</p>

### Credential Management

<!--
- What credentials does Gundo depend on?
- How are credentials handled?
- What exposure risks exist?
- What are the limitations of the current approach?

Never include actual credentials.

Explicitly document any risks associated with
embedding credentials in compiled executables.
-->

### Data Confidentiality

<!--
- What information should be considered sensitive?
- Who may have access to that information?
- What information is retained by third-party services?
- What privacy assumptions should users avoid making?
-->

### Third-Party Dependencies

<!--
Discuss the implications of relying on external services.

Consider availability, access control, data retention,
and changes to third-party policies.
-->

### Security Risks

| Risk | Potential Impact | Existing Mitigation |
|---|---|---|
| Credential exposure | | |
| Unauthorized access | | |
| Sensitive data exposure | | |
| State manipulation | | |
| Dependency compromise | | |

> [!WARNING]
> Document unresolved security risks and assumptions
> that users and contributors should understand.

---

## Architectural Limitations

### What are Gundo's current limitations?

<!--
Document verified architectural constraints.

Explain the practical impact of each limitation
without turning this section into a roadmap.
-->

| Limitation | Description | Impact |
|---|---|---|
| External service dependency | | |
| API restrictions | | |
| Data freshness | | |
| Platform compatibility | | |
| Credential management | | |

<!--
Link relevant GitHub Issues where appropriate.

Remove any limitations that do not apply to
the current implementation.
-->

---

## Project Structure

### How is the codebase organized?

<!--
Help developers navigate the repository.

Keep the directory tree limited to architecturally
significant packages and files.
-->

```text
gundo/
├── assets/
│   └── architecture/
├── controller/
├── docs/
├── shared/
├── ...
└── README.md
```

### Package Responsibilities

| Package | Responsibility |
|---|---|
| [`controller/`](../controller/) | |
| [`shared/`](../shared/) | |
| [`...`](../) | |

<!--
Verify all package names against the repository.

Avoid repeating the full Core Components section.
This should serve as a quick navigation reference.
-->

---

<div align="center">

[**Back to Top**](#gundo-architecture) &nbsp;·&nbsp;
[**README**](../README.md) &nbsp;·&nbsp;
[**Getting Started**](GETTING_STARTED.md)

</div>
