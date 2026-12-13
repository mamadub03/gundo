# Gundo — Development Plan

## Temporary embedded-token testing option

- Explicitly authorized lab builds read `GUNDO_LAB_TOKEN` from ignored `.env`
  through `scripts/build_lab.py`, producing ignored `build/lab/` executables.
- Both terminal/client and live MCP initialization use the embedded token before
  any credential-store access. Normal builds retain their existing behavior.
- No real credential is added to tracked source or passed as a build argument.
  Lab binaries and build caches contain the credential; replacement requires
  rebuilding. This is a temporary testing option, not a deployment change.

## MCP simulation scaffold — December 12, 2026

- Added mailbox-based `list_agents` and `run_action` tools in `cmd/mcp`.
- Agent data and diagnostic/custom/shutdown responses are predefined simulations;
  there is no live task submission, command execution, or credential access.
- Stdio is the default; `-transport=http` retains the local HTTP option.
- Existing `greet`/`get_time` tools and the terminal application remain available.
- Shared functions now live in `internal/protocol`, `internal/github` and
  `internal/controller`; terminal menus and client execution remain in place.
- `-backend=live` opts into existing GitHub discovery, task submission and result
  waiting, loading a saved credential without prompting on MCP stdin.
- Mocked MCP tests cover live discovery, all existing action names, unchanged
  custom-command forwarding, task/result correlation, offline/unknown targets,
  POST/read failures and agent-reported errors. No real tasks were submitted.
- Manual live Claude/agent verification remains pending. Existing indefinite
  result waiting, in-flight cancellation and delivery reliability are unchanged.

> **Living backlog, last reconstructed October 2026.** Check the repository and tests before changing statuses. This is the only project-wide development checklist; no separate v1 release checklist or per-feature harness is required.

## MVP — demonstrated / discussed as working
- [x] Go controller/client modes with GitHub Issues/comments transport.
- [x] One GitHub Issue mailbox per client installation.
- [x] Persistent local `ClientID` and `IssueNumber` across restarts.
- [x] First-run Issue creation; controller discovery of client Issues.
- [x] Heartbeat comments and online/offline calculation.
- [x] Terminal client selection and fixed diagnostic task menu.
- [x] Structured task/result messages correlated by `TaskID`.
- [x] Allowlisted actions: `ping`, `get_hostname`, `get_os`, `get_user`.
- [x] Cross-machine test: Mac controller ↔ separate physical Windows client.
- [x] Separate GitHub credentials on operator and client machines.
- [x] Temporary `per_page=100` workaround for the 30-comment truncation bug.

These reflect the **last confirmed conversation milestone**, not a fresh source-code audit. The terminal workflow was confirmed; a completed web UI was not independently verified in the later code walkthroughs.

## Current focus — make comment transport correct and API-efficient

### P0 — Comment pagination correctness
- [x] Audit every `listComments()` caller (`pollTasks`, `discoverClients`, `waitForResult`); also inspect the unused `pollComments()` loop.
- [x] Support pagination beyond 100 comments by following GitHub `Link` `rel="next"` rather than stopping after the first page.
- [x] Preserve ordering and expose errors rather than silently returning incomplete history.
- [x] Test mocked Issues with 0, 1, 30, 99, 100, 101, 250, and 251 comments and multi-page failures.
- [ ] Confirm all three consumers see newer tasks, heartbeats, and results.

**Acceptance:** A new comment on an Issue with more than 100 historical comments is no longer invisible. No unrelated transport redesign.

**Verification (October 30, 2026):** Pagination is implemented with explanatory code comments. In-memory HTTP tests verify ordered complete retrieval, task/heartbeat/result fixtures beyond page one, missing/malformed links, repeated links, response-body closure, and subsequent-page HTTP/network/JSON failures. `gofmt`, `go test ./...`, `go vet ./...`, and `go build -o /private/tmp/gundo-pagination-verification-20261030 ./...` passed using the local toolchain with network dependency lookups disabled and `GITHUB_TOKEN` removed from the check processes. No real credentials or live GitHub requests were used. End-to-end consumer confirmation on the existing Mac-controller/Windows-client environment remains pending; the fixtures test retrieval and message parsing, not execution of the consumer loops.

### P1 — Incremental and conditional polling
- [x] Design per-consumer in-memory bookmarks so routine polls do **not** reread every historical page.
- [ ] Preserve comment/task delivery semantics across polling boundaries and restarts; investigate offline tasks and result retry behavior.
- [x] Evaluate GitHub comments `since` with update-time semantics and overlap/ID filtering safeguards.
- [ ] Use `ETag` / `If-None-Match` and handle `304 Not Modified` where request semantics permit.
- [x] Test zero-change polls, simultaneous timestamps, repeated/changed old IDs, and pagination during active posting.

**Acceptance:** Existing comment history does not make steady-state API usage grow linearly with Issue age, and newly posted messages are not missed.

**Phase 2 verification (October 30, 2026):** Implemented `since` filtering with a one-second overlap before the newest seen comment's GitHub `created_at`, retaining the existing comment-ID check. Bookmarks advance only after complete successful retrieval and metadata validation, independently for task polling, each discovery mailbox, and each result wait. Startup still skips existing tasks; bookmarks are not persisted. Discovery retains its latest valid heartbeat and recalculates its age. Result waiting starts from the task POST response's ID/timestamp, avoiding a separate baseline read. Mocked tests cover same-second arrivals, empty mailboxes, missing timestamps, 100/101/250/1,000 new comments, failed-page recovery, task filtering, cached heartbeat expiry, and immediate results. A request-count test verifies ten initialization requests for 1,000 comments followed by one request per recent/quiet poll. `gofmt`, `go test ./...`, `go vet ./...`, `go build -o /private/tmp/gundo-incremental-verification-20261030 ./...`, and `git diff --check` passed. Check processes had `GITHUB_TOKEN` removed and dependency network lookups disabled; no real credentials or live GitHub requests were used. Manual Mac/Windows verification remains pending. ETags (Phase 3) and rate-limit resilience (Phase 4) are not implemented.

### P2 — Rate-limit and HTTP resilience
- [ ] Centralize/reuse an `http.Client` with request timeouts and appropriate cancellation.
- [ ] Handle `401`, `403`, `404`, `429`, `5xx`, and network failures distinctly.
- [ ] Respect `Retry-After`, rate-limit remaining/reset headers, and secondary-limit guidance; avoid busy retries.
- [ ] Use bounded backoff with jitter when appropriate; do not blindly retry non-idempotent POSTs that may have succeeded.
- [ ] Review heartbeat frequency and total comment POST volume across clients; consider reducing unnecessary writes.
- [ ] Add mocked tests for throttling, exhaustion, recovery, and timeout paths.

**Acceptance:** The client/controller degrade predictably during GitHub errors or rate limits, without tight loops, duplicate operations, or silent failures.

## Remaining v1 reliability and polish

### Task and client lifecycle
- [ ] Give `waitForResult()` a timeout/cancellation and clear error messages; avoid indefinite blocking.
- [ ] Confirm task processing semantics at restart: current startup baseline may skip tasks sent while the client was offline.
- [ ] Avoid losing task results when a POST fails; evaluate idempotent TaskID processing and durable last-seen progress.
- [ ] Make `saveState()` robust (validated/atomic writes and appropriate local permissions); consider Issue-created/state-save-failed recovery.
- [ ] **Later:** handle a genuinely deleted/invalid mailbox: keep ClientID, replace IssueNumber only after confirmed missing-Issue detection, and persist updated state. Never recreate on temporary GitHub failures.
- [ ] Handle stale/offline clients and old Issues cleanly; improve refresh/status UX.

### GitHub discovery and credentials
- [ ] Review `listIssues()` pagination, issue filtering, and behavior when there are more than 100 mailbox Issues.
- [ ] Add clear startup checks for missing/invalid `GITHUB_TOKEN` and insufficient repo permissions.
- [ ] Document minimum fine-grained PAT permissions, expiration, rotation, and revocation; avoid tokens in logs/repo.
- [x] Implement operator-entered tokens stored in the OS credential store, with automatic loading and explicit replacement; managed bulk provisioning remains future work.

### Deployment, quality, and operator UX
- [ ] Build reproducible client/controller binaries for target operating systems; document supported architectures and setup.
- [ ] Add automated tests for API pagination, message correlation, heartbeat status, restart/state handling, and failure cases.
- [ ] Establish baseline build/test checks in Codex/CI (`gofmt`, `go test ./...`, `go vet ./...`, `go build ./...`).
- [ ] Improve friendly client labels, CLI output, and error visibility.
- [ ] Confirm scope and implementation status of the simple web dashboard; complete it if still pending, after transport reliability.
- [ ] Update README with actual run, token, test, and troubleshooting steps.

## After v1 — ideas, not commitments
- Modular transport interface with additional authorized SaaS adapters.
- More capable operator UI and centralized task history/monitoring.
- MCP integration / wearable interface exploration, beginning with low-risk read-only status operations.
- Assisted transport-adapter development, contingent on security review and a clear use case.

## Working with Codex
1. Ask Codex to read `AGENTS.md`, this file, and relevant docs and **inspect the live code**.
2. For the current checkbox, request a read-only investigation and a concise implementation/test plan.
3. Review the plan and approve a bounded scope.
4. Have Codex implement and run observable tests; inspect its diff and explanation.
5. Check completed items and record any new architectural decision in `docs/DECISIONS.md`.

**Current starting point:** The user prioritized credential setup/deployment after the incremental-polling review. Credential-store setup is implemented and automated checks pass. Manual Mac/Windows credential-store and end-to-end verification remains pending. Conditional requests, rate-limit resilience, and deleted-Issue recovery remain separate, unimplemented work requiring approval.


## Credential setup verification — November 3, 2026

- [x] Hidden interactive input on missing credentials or explicit `setup`.
- [x] OS credential storage and one-time startup loading; all five API entry points
  use the in-memory token, with no `GITHUB_TOKEN` fallback or export.
- [x] Read-only setup validation of identity and Issues access, with bounded
  requests and distinct HTTP errors. Write permission is not certified.
- [x] Mocked tests for saved/missing/locked/empty credentials, cancellation,
  validation failure before replacement, storage failure, token replacement,
  response closure, and API credential-source wiring.
- [x] `gofmt`, `go test ./...` (passed), `go vet ./...`, native `go build`,
  Windows amd64 cross-build, and `git diff --check` passed. Build outputs:
  `/private/tmp/gundo-credentials-mac` and
  `/private/tmp/gundo-credentials-windows.exe`.
- [ ] Manually verify actual Keychain/Credential Manager setup, relaunch, replacement,
  and the Mac-controller/Windows-client task/result workflow per README.

Dependencies were downloaded with approval. Verification used fake credentials,
mocked HTTP/storage, no real credential-store access, and no live GitHub API
requests. Client identity, state-file schema, polling, and diagnostic actions
were preserved. README and credential architecture/decisions were updated.


## Operator console first increment — November 5, 2026

- [x] Compact banner, colors, searchable arrow-key selection and plain numbered fallback.
- [x] Online-first agent list with heartbeat age, shortened IDs plus Issue numbers,
  explicit refresh and offline visibility toggle; Online/Offline only.
- [x] Action/TaskID context and readable sanitized result output; removed discovery
  debug noise and retained operational errors. Confirm existing shutdown action.
- [x] Mocked tests passed for selection mapping, plain-input validation/EOF,
  cancelled actions, output controls, and a complete task/result path.
- [x] `gofmt`, `go test ./...`, `go vet ./...`, Mac build and Windows amd64
  cross-build passed. Local fake-agent PTY preview verified arrow navigation and
  selection. No real credentials or live GitHub API requests were used.
- [ ] Manually verify live operator flow and Windows terminal appearance.

Build outputs: `/private/tmp/gundo-console-mac` and
`/private/tmp/gundo-console-windows.exe`. Spinners, cancellation and theme/alias
configuration remain outside this increment.


Console visual refinement: green block-letter Gundo banner, all agents visible
initially, compact green Online/Offline labels with Issue numbers, and full
identity/heartbeat detail on selection. Removed polling-interval explanation
from task waiting output. Tests, vet, Mac/Windows builds and a fake-agent colored
PTY preview passed; no live GitHub or credential access.

Console navigation refinement: interactive screen redraws prevent stacked menus;
results/errors require Enter before returning. Plain mode retains a transcript.
Updated slanted ASCII banner. Screen/acknowledgement tests, full suite, vet,
Mac/Windows builds, and fake-agent PTY navigation through result dismissal passed.

Session-flow adjustment: removed extra Enter acknowledgements. Agent sessions
retain action/result history and immediately offer the next action; screen
clearing occurs at session/list navigation boundaries. Offline-selection feedback
appears on the redrawn list. Updated mocked flow regression, full tests, vet,
Mac/Windows builds passed; no live API requests.
