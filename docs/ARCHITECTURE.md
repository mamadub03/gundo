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

### Maintainability

<!--
- What made Go a suitable language for a student-led project?
- How does static typing help during development?
- How much of the project relies on Go's standard library?
- What makes the codebase easier for new contributors to understand?

Avoid repeating the modularity and separation of concerns discussion.
-->

---

## Core Components

### What makes up Gundo?

<!--
Briefly introduce the major components of the architecture.

The overview explained the big picture. This section should
explain what each component is responsible for.
-->

<p align="center">
  <img src="../assets/architecture/components.svg"
       alt="Gundo Component Architecture"
       width="900">
</p>

<p align="center">
  <sub><i>Figure 2 — Component Architecture</i></sub>
</p>

### Operator Interface

<!--
- What is the operator interface?
- What information does it present?
- What responsibilities belong to the interface?
- What responsibilities belong elsewhere?
-->

**Source:** [`controller/`](../controller/)

### Communication Layer

<!--
- What responsibility does this layer represent?
- What external dependencies exist?
- What assumptions does the application make about those dependencies?
- What responsibilities fall outside this layer?
-->

**Source:** <!-- Link relevant package -->

### Agent

<!--
- What is the agent's role within the overall architecture?
- What information does it own?
- What platform-specific dependencies exist?
- What are its responsibility boundaries?
-->

**Source:** <!-- Link relevant package -->

### Shared Packages

<!--
- What functionality is shared across the application?
- Why is this functionality centralized?
- What duplication does this prevent?

Clarify the distinction between a shared package and an
independent architectural component.
-->

**Source:** [`shared/`](../shared/)

---

## Data Model

### How does Gundo represent information?

<!--
Introduce the application's approach to data modeling.

- Why does Gundo use Go structs?
- What role does JSON play?
- What is the difference between internal application
  models and external API models?
- Why are certain structures shared?
-->

<p align="center">
  <img src="../assets/architecture/data-model.svg"
       alt="Gundo Data Model"
       width="850">
</p>

<p align="center">
  <sub><i>Figure 3 — Data Model</i></sub>
</p>

### Core Data Structures

<!--
Document the important structures without copying
entire Go structs into the documentation.
-->

| Structure | Purpose | Source |
|---|---|---|
| `...` | | |
| `...` | | |
| `...` | | |
| `...` | | |

### Internal and External Models

<!--
Explain the distinction between data defined by Gundo
and data defined by third-party APIs.

Discuss why these models are represented separately
where applicable.
-->

### Data Validation

<!--
- What information is considered valid?
- How is incomplete or malformed information represented?
- What assumptions are made about external data?
- What validation limitations currently exist?
-->

---

## Application Lifecycle

### What happens when Gundo starts?

<!--
Introduce the application lifecycle.

Explain the distinction between initialization,
normal operation, and termination.

Describe what successful initialization means from
a user's perspective.
-->

### Enrollment and Identity

<!--
- What does enrollment mean within Gundo?
- What is the purpose of an application identity?
- What distinguishes an enrolled installation from a new one?
- What identity assumptions exist?
- What are the security implications of duplicate identities?

Keep persistence details in State Management.
-->

### Runtime Behavior

<!--
Describe what normal operation looks like.

- What information is visible to the user?
- What application status information is available?
- What information may become outdated?
- What assumptions should users avoid making?
-->

### Shutdown and Termination

<!--
Explain the difference between:
- Normal application shutdown.
- Unexpected termination.
- Loss of external service availability.

Describe the user-visible implications of each.
-->

### What happens after a restart?

<!--
Explain what information remains available to the
application after restarting.

Reference State Management for storage details.
-->

---
## Polling and API Considerations

### What is polling?

<!--
Introduce polling and explain why data freshness matters
in applications that periodically request information.
-->

### HTTP Requests

| HTTP Method | Purpose |
|---|---|
| GET | Retrieves information from a resource. |
| POST | Submits information to a resource. |

### Pagination

<!--
Explain pagination, dataset completeness, and the
limitations introduced by paginated API responses.
-->

### Conditional Requests

<!--
Introduce ETags, conditional requests, and HTTP 304
responses at a conceptual level.
-->

### API Rate Limits

<!--
Explain the restrictions imposed by external APIs
and their impact on application availability.
-->

---

### Performance and Optimization History

<!--
Introduce the engineering challenges encountered
throughout development.

Explain why performance became an important
architectural consideration.
-->

#### Initial Implementation

<!--
Describe the original design assumptions.

- What assumptions were made during development?
- What limitations became apparent during testing?
- What did the original design teach us?
-->

#### Engineering Challenges

<!--
Discuss the general challenges associated with:

- Growing datasets.
- Redundant processing.
- External API restrictions.
- Resource consumption.
- Data consistency.
-->

#### Evolution of the Design

<!--
Document significant architectural revisions in
chronological order.

Explain the problem that motivated each revision,
the engineering lessons learned, and any remaining
limitations.
-->

| Revision | Original Problem | Design Rationale | Trade-offs |
|---|---|---|---|
| Initial MVP | | | |
| Revision 1 | | | |
| Revision 2 | | | |
| Current Implementation | | | |

#### Complexity Analysis

<!--
Explain the distinction between computational
complexity and network performance.

Define the variables used in the analysis and
distinguish theoretical complexity from measured
performance.
-->

#### Testing and Evaluation

<!--
Document the methodology behind historical
performance measurements.

Include:
- Testing environment.
- Dataset characteristics.
- Measurement methodology.
- Assumptions and limitations.
- Sources of measurement uncertainty.

Clearly distinguish measured results from estimates.
-->

#### Lessons Learned

<!--
Summarize the engineering lessons gained throughout
development and the trade-offs that remain.
-->
---

## State Management

### How does Gundo maintain state?

<!--
Explain what state means within the application
and why certain information needs to be retained.
-->

### Persistent State

<!--
- What information exists beyond the application's lifetime?
- Why does that information need to persist?
- Who owns that information?
- What security considerations surround its storage?
-->

### In-Memory State

<!--
- What information exists temporarily?
- What information is lost when the application exits?
- Why is certain information not stored permanently?
-->

### State Ownership

| State | Owner | Storage | Persistence |
|---|---|---|---|
| | | | |
| | | | |
| | | | |

### How is application status represented?

<!--
Explain how users should interpret application status.

Distinguish confirmed information from inferred
or potentially outdated information.
-->

<p align="center">
  <img src="../assets/architecture/state-diagram.svg"
       alt="Gundo Application State Diagram"
       width="800">
</p>

<p align="center">
  <sub><i>Figure 4 — Application State Transitions</i></sub>
</p>

| Status | Meaning | User-Visible Behavior |
|---|---|---|
| | | |
| | | |
| | | |

### State Integrity

<!--
Discuss the implications of missing, corrupted,
duplicated, or outdated state.

Explain any existing limitations surrounding
state ownership and integrity.
-->

> [!NOTE]
> Document important assumptions regarding application
> identity and persistent state.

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
