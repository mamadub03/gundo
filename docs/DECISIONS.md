# Gundo — Architecture Decisions

> This file records decisions we actually discussed and the rationale behind them. It is not a feature wish list. Verify exact implementation against the current code before making changes.

## D1 — One GitHub Issue per client (adopted)
**Decision:** Each client installation gets a dedicated Issue that serves as its GitHub mailbox. **Why:** Client messages and lifecycle are separated without a shared global comment stream. **Do not:** replace this with a single shared Issue as a casual simplification.

## D2 — Persistent client identity, separate mailbox identity (adopted)
**Decision:** `ClientID` is stable across ordinary process restarts; `IssueNumber` identifies the remote mailbox; both live in client-local state. **Why:** Restarting a process should not create a new logical client. A lost/deleted Issue and a lost local identity are different failures. **Implication:** Future mailbox recovery keeps `ClientID` and replaces only `IssueNumber` after a verified missing-Issue condition.

## D3 — Creating the Issue is enrollment (adopted)
**Decision:** A successful initial `createIssue()` establishes the client's mailbox and discoverability. **Why:** A separate `register()` message would duplicate what Issue creation already establishes. **Qualification:** Enrollment is not proof of current availability; heartbeats supply liveness.

## D4 — Controller discovers clients remotely (adopted)
**Decision:** The controller discovers client Issues and interprets heartbeats from GitHub rather than reading any remote client's `state.json`. **Why:** The controller and client can run on separate systems with separate credentials and local files.

## D5 — Three identifier roles, not one (adopted)
**Decision:** Keep `ClientID` (installation), `IssueNumber` (mailbox), `TaskID` (logical operation), and GitHub comment ID (transport event) conceptually distinct. **Why:** Results must correlate with the right task; deduplication of comments is not the same as deduplication of tasks.

## D6 — Async SaaS transport and logical layer separation (adopted direction)
**Decision:** The MVP exchanges instructions/results through GitHub's API rather than maintaining a direct controller-to-client socket. Operations, transport, and client execution have separate responsibilities. **Why:** A transport adapter should eventually be replaceable without rewriting the operator workflow or diagnostic action handler. **Current limit:** A complete plug-in adapter interface/multi-SaaS suite is a *future design goal*, not a verified implementation.

## D7 — Fixed diagnostic actions for the MVP (adopted)
**Decision:** Initial client actions are `ping`, `get_hostname`, `get_os`, and `get_user`; unsupported actions fail cleanly. **Why:** It gives a testable task/result lifecycle without introducing arbitrary remote execution or destructive operations. Maintenance tasks must preserve this boundary.

## D8 — Credentials belong outside client state (adopted)
**Decision:** Keep credentials outside client state. D12 replaces runtime credential enrollment with build-time token embedding. **Why:** Identity state should remain a stable non-secret record, and distributed binaries should not require machine-specific setup. **Limits:** The executable contains a credential and is not a secret-safe distribution format; token rotation requires rebuilding binaries.

## D9 — Correctness before API optimization (current engineering sequence)
**Decision:** Fix truncated comment retrieval first, then incremental/conditional polling, then comprehensive rate-limit/retry behavior. **Why:** `per_page=100` alone fails on larger Issues, while naive pagination alone can increase request volume. The final design must avoid missed messages **and** repetitive history scans.

## D10 — Preserve learning and review in Codex workflow (adopted)
**Decision:** Use `AGENTS.md` + architecture/decisions/plan as the only permanent development scaffold. Agent workflow: inspect → propose → review → implement → test → explain diff. **Why:** The agent should understand the existing system without requiring giant pasted chat histories, while the developer retains control and learns the changes. No per-feature harness directory is required.

## D11 — Incremental polling with independent comment bookmarks (adopted, updated December 2026)
**Decision:** After initialization, use the newest seen comment's GitHub `created_at` minus one second as the `since` query boundary, and retain its comment ID to filter overlap. Discovery mailboxes and result waiters keep in-memory progress, while the client persists its task-polling bookmark (`LastCommentID`, `LastCommentAt`, `HasCheckpoint`) in `state.json`. **Why:** The issue-specific endpoint supports `since` but does not document newest-first sorting or an after-ID filter. Filtering before pagination avoids repeatedly downloading old pages, and persisting the client's bookmark lets restarted clients pick up tasks sent while offline instead of skipping them at startup. **Failure behavior:** Retrieve every matching page and validate required creation timestamps before advancing the bookmark; a failed batch leaves it unchanged. For `shutdown` tasks, persist the bookmark up to that comment *before* triggering OS shutdown (aborting OS shutdown if saving fails) so rebooting does not replay `shutdown` while later tasks wait until restart. **Lifecycle:** Legacy state files without `HasCheckpoint` establish an initial baseline once without replaying old history, then persist progress thereafter. Discovery caches the latest valid heartbeat (including explicit `"offline"` status for immediate offline marking, falling back to `offlineThreshold` for abrupt disconnects) and recalculates its age. Result waits seed their bookmark from the task POST response. ETags and rate-limit handling remain later phases.

## Not yet adopted as completed v1 functionality
A polished web dashboard, alternative SaaS transports (Calendar/Sheets/Reddit/etc.), generalized plugin system, MCP/Meta-glasses controller, AI-generated transport adapters, automated deployment and deleted-Issue recovery were discussed as possibilities or follow-up work. **Do not describe them as shipped without checking the live repository.**

## D13 — Independent `package main` directories (`agent/`, `controller/`), `shared/`, and graceful shutdown signaling (adopted December 2026)
**Decision:** Organize the Go codebase into `shared/` (`package shared`), `agent/` (`package main`), `controller/` (`package main`), and root `main.go` (`package main` launcher/dispatcher that executes an installed/built `controller`/`agent` binary or falls back to `go run` in the repo), preserving `shared/config.go`. The client catches `os.Interrupt` / `syscall.SIGTERM` (covering Windows `CTRL_C_EVENT`, `CTRL_BREAK_EVENT`, `CTRL_CLOSE_EVENT`, `CTRL_LOGOFF_EVENT`, and `CTRL_SHUTDOWN_EVENT` in console builds) and cancels its heartbeat loop before posting a bounded-timeout `"offline"` heartbeat (`Status: "offline"`), doing the same on `"shutdown"` tasks before invoking OS shutdown. **Why:** Allow `go build` / `go run .` directly inside `controller/` and `agent/` without nested `cmd/` folders, keep binaries separated, prevent stale `"online"` status after shutdown, and prevent in-flight `"online"` heartbeats from racing past `"offline"`. **Limits:** Hard crashes or `kill -9` cannot post `"offline"` and still rely on the 6-minute `offlineThreshold` fallback; hidden GUI (`-H=windowsgui`) or service builds would require `WM_QUERYENDSESSION` or Windows SCM handlers respectively.


## D12 — Build-time GitHub token embedding (adopted December 2026)
**Decision:** Read `GITHUB_TOKEN` only from an ignored local `.env` file during a build and inject it through Go linker flags. Initialize the private process-memory token before either mode starts, validate identity and Issues read access, and reject missing or malformed embedded credentials. **Why:** Remove per-machine OS credential enrollment while preserving the existing process-memory API behavior. **Scope:** Controller and client binaries for the same account and repository can be built with the same fine-grained token. Replacement requires rebuilding and redistributing binaries. **Limits:** Linker embedding is not encryption or a hardware-backed secret boundary. Read-only validation cannot prove write access, and anyone who can extract or distribute the executable may recover the credential.
Store-access errors are not treated as absence. ETags, broad HTTP resilience,
repository migration, and service installation remain separate work.
