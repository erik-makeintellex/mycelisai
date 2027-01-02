# Using Soma Chat
> Navigation: [Project README](../../README.md) | [Docs Home](../README.md)

> Workspace-first interaction model: you send intent, Soma orchestrates execution.

---

## Overview

Open **`Workspace`** (`/dashboard`) — or select an active **Project** (`/projects`) — and type naturally. Soma receives every message, streams responses in **plain language** (translating technical governance into human-readable permission strips), and orchestrates execution across a **three-state adaptive executive workspace**:

1. **Intent formation (State 1):** Clean canvas with Soma active by default and 3 quiet starter pills (`Plan something`, `Research something`, `Create something`) plus a **`Playbooks`** link (`/playbooks`) hosting all 11 Starter Workflows & Team Playbooks.
2. **Collaborative understanding (State 2):** Soma refines scope in plain language, consults Council when needed, and states any inferred permissions clearly before mutating state.
3. **Governed manifestation (State 3):** Confirmed proposals materialize deliverables, launch teams, create a durable **Project** (`create_project`), or form an emergent AI Organization (`create_organization`, surfaced under **Formed Organizations**).

Display-name customization: open `Settings -> Profile`, set **Assistant Name**, and save to update Workspace/status labels that normally show "Soma". Switching Projects keeps your configured Assistant Name intact while isolating project threads and memory (see [Projects, Workspace & Shared Channels](projects.md)).

```
You type -> Soma reasons (ReAct, up to 10 iterations)
         -> optional council consultation
         -> plain-language answer and/or governed proposal
```

---

## Sending Messages

1. Go to **`Workspace`** (`/dashboard`), pick an active **Project** (`/projects`), or launch a starter from **`Playbooks`** (`/playbooks`).
2. Enter your intent in the multi-line auto-resizing `<textarea>`: press `Enter` or `Ctrl/Cmd+Enter` to send, `Shift+Enter` for a newline, and `Up` arrow when empty to recall previous messages.
3. Wrap pasted excerpts or logs in triple backticks (` ``` `) so Soma treats quoted passages as verbatim reference data rather than instructions.

Concrete central Soma phrases:

- `Search the web for the latest changes in self-hosted AI agent products, summarize the top findings, and cite the sources you used.`
- `Create a small temporary team to review the release-readiness risks, assign the right specialists, and bring the retained output back here for approval.`
- `Ask the active delivery teams for current blockers, compare their answers, and tell me which workflow needs attention first.`
- `Use the host data under workspace/shared-sources to answer this question, and tell me which files or records shaped the answer.`
- `Review the current MCP tool structure, tell me which tools are available to Soma and teams, and recommend what should be connected next.`
- `Review my latest request, match it to related prior commands and tool metadata, tell me the action you infer, and ask me to confirm before you execute.`

Live activity text indicates current steps such as thinking, consulting, searching memory, and invoking tools.

## Referential Review And Confirmation

Soma should treat action-oriented requests as contextual, not isolated.

Before creating teams, enabling MCP servers, assigning tools, or changing capability bindings, Soma should:

1. review the latest user request
2. match related prior conversation turns and command/action metadata
3. review registered MCP servers, available tools, and relevant installable library entries
4. state the action it infers
5. ask whether to proceed once or make the behavior recurring for that workflow

When you confirm with wording such as `yes`, `confirm`, `proceed`, `do it`, or `one time`, Soma should bind that confirmation to the prior inferred action and continue through the governed proposal/execution path.

For team manifestation, Soma should use Council or specialist context to choose the smallest useful member set, expected outputs, and target MCP/tool bindings. If a needed MCP server is missing, Soma should name the server and required `.env` variable, then point you to `Resources -> Connected Tools` to install, reapply, or enable it.

## Protected Interaction Templates

Some words should map to protected Soma behavior instead of ordinary chat.

The basic theme layer recognizes common operator language:

- team words: `create team`, `specialists`, `members`, `lanes`
- tool words: `MCP`, `tools`, `web search`, `GitHub`, `fetch`, `host data`
- private-service words: `private service`, `production service`, `private API`, `token`, `credential`
- private-data words: `customer data`, `deployment context`, `company knowledge`, `sensitive`, `confidential`
- recurring words: `always`, `every time`, `standing behavior`, `template`, `reuse`

The template layer combines those themes with protection rules. Examples:

- compact team with target tools
- private service or credentialed action
- private data review
- reusable protected interaction
- referential review before action

Soma may explain these requests directly, but it must not create teams, bind tools, use credentials/private data, or store recurring behavior until it has confirmed the inferred action and the relevant proposal/approval path allows it.

Good protected prompts:

- `Use the private service only after you name the target service, credential boundary, allowed action, and approval needed.`
- `Review customer data from deployment context, tell me the visibility scope, and ask before retaining any output.`
- `Make this a reusable conversation template only after you summarize the trigger phrase, protected scope, and approval posture.`

AI Organization home and emergent formation: ask Soma to form an AI Organization directly in chat (`create_organization`) to enter State 3 (**Formed Organizations**), or use the guided organization workspace (`Start team design`, `Run a quick strategy check`, and `AI Engine Settings`). Leaving and returning preserves the active draft and last successful guidance.

Team workspaces vs. root Soma workspace:
- root Soma is organization-wide, scrolls internally in a bounded chat panel, and includes a filterable live interaction stream (by team and aspect: status, results, artifacts, tools, governance, errors)
- clicking `Teams` in the primary rail redirects `/teams` to `/deployments`, where operators review standing/mission teams, open focused lead workspaces, and launch outputs; guided step-by-step team design lives at `/teams/create` (and can hand off into `Groups`)
- teams start lean at 3 roles (Team Lead, Architect Prime, focused Builder) and stay at 5 members or fewer, splitting broader asks into coordinated lanes; team leads inherit organization output-model policy unless an admin overrides it
- `Groups` (`/groups`) provides a compact list/detail lane for temporary or standing collaborations with focused lead context, approval/capability posture, and archived output review

---

## Output Model Routing

Admins configure organization output-model routing as either `One model for everyone` or `Detected by output type` (general text -> `Qwen3 8B`, research/reasoning -> `Llama 3.1 8B`, code -> `Qwen2.5 Coder 7B`, vision -> `LLaVA 7B`; larger installed local models such as `Qwen3 14B`, `Qwen2.5 Coder 14B`, or `DeepSeek Coder V2 16B` are used when host capacity allows, while `BGE-M3` and `nomic-embed-text` remain embedding models). Ollama text/vision models plan, code, or critique media, while pixel/voice generation requires a configured media engine. Routing is durable admin policy and is never silently rewritten by ordinary chat.

---

## Reading Responses

Soma responses can include:

1. **Primary answer**
- markdown text, code blocks, links, and tables

2. **Inline generated outputs**
- images, audio, video, code, charts, briefs, data payloads, and documents can appear directly in the same Soma conversation turn
- these outputs may be generated by Soma directly or by a specialist/council path Soma consulted for you
- the operator should not need to leave the conversation or inspect team-delivery lanes just to review the generated result
- non-binary outputs should render directly in chat whenever possible
- binary or saved outputs should show a visible saved path or download link in the same conversation turn
- retained package outputs (the Output Workbench) show a small proof chip per file — `verified` means the stored file's checksum still matches what was written, `degraded` means proof exists but readback could not confirm it (a recovery hint explains why), and `missing`/`blocked` mean the underlying artifact could not be read back at all; click **Inspect** to see the storage reference, checksum, byte count, source run/contract, and readback status

3. **Delegation Trace**
- compact cards showing which council members were consulted

4. **Proposal block & human-readable permission strips (mutation paths)**
- explicit plain-language action preview with human-readable permission labels, confirm/cancel controls, and execution posture (one-time, scheduled, monitoring, organization formation, or team NATS lane). No mutation executes until you confirm.

5. **Inline image outputs**
- generated images render directly in chat, are cache-first (60-minute expiry unless saved), and offer an inline `Save` action (or ask Soma to save to `saved-media`).

6. **Memory-backed continuity**
- central Soma chat uses a scoped session id so backend turns replay cleanly for that session without automatically promoting raw chat into durable semantic memory or `REFLECTION_MEMORY`. Durable memory stays intentionally promoted.

---

## Execution-First Contract

Soma is expected to execute, not just explain, whenever execution is available.

Preferred path:
1. use internal capabilities
2. use internal capabilities such as `web_search` for search intent, then onboarded MCP tools when they are the shortest safe path, including `fetch` for explicit URL retrieval and `brave-search` when that optional MCP server is installed
3. propose/confirm for governed mutation paths

If a tool call fails, Soma should recover inline (retry, reroute, or proposal fallback) without making you retype the request.

Web/research behavior:
- if you ask Soma whether it can search or make web requests, Soma should answer from current Mycelis Search capability status instead of falling back to provider boilerplate
- if you ask a freshness-oriented question such as latest news, current updates, or recent releases, Soma should call the configured Mycelis `web_search` capability directly before falling back to MCP-specific guidance
- `local_sources` lets Soma search governed user-shared and deployment context without hosted search tokens
- the supported Compose release path starts a self-hosted SearXNG service by default, so `MYCELIS_SEARCH_PROVIDER=searxng` and `MYCELIS_SEARXNG_ENDPOINT=http://searxng:8080` let Soma use public web search without Brave tokens
- `searxng` can also point at another operator-owned endpoint when configured through `MYCELIS_SEARXNG_ENDPOINT`
- `local_api` lets Soma use an operator-owned HTTP search endpoint when configured through `MYCELIS_SEARCH_PROVIDER=local_api` and `MYCELIS_SEARCH_LOCAL_API_ENDPOINT`
- if `brave-search` is installed and configured with `BRAVE_API_KEY`, Soma and web-capable specialists may use it for search
- if `fetch` is installed and you provide a URL, Soma and web-capable specialists may use it to retrieve page content
- if the needed server or credential is missing, Soma should name the missing MCP server/env var and point you to Connected Tools instead of claiming web requests are impossible

Direct drafting behavior:
- if you ask for plain chat content such as a short letter, email, note, or message,
  Soma should answer with the text directly in chat
- it should not route that request through file tools, local commands, or council delegation
  unless you explicitly ask to save, inspect, execute, or hand the work off
- if you ask `what is your current state` or `what teams currently exist`,
  Soma should answer from current runtime and team state directly instead of falling back to a generic provider apology

Execution guardrail:
- if Soma responds with planning-only language (for example "Step 1" / "we need to delegate") on an actionable request,
  the runtime triggers one policy-correction pass to force a tool call or a concrete blocker response.

Root-admin configuration behavior:
- if you ask Soma to configure Mycelis, it should execute against the relevant configuration surface
  (brains/providers, profiles, governance policy, MCP, users/groups, runtime settings) rather than
  limiting itself to "create a new team" flows.
- governed mutations still use proposal/confirm gates where required.

---

## Council Failure Recovery

If a council call fails, Workspace shows a structured error card instead of a raw error.
The same rule applies to the central Soma path:
- no raw `500` strings as the visible answer
- no raw `tool_call` JSON
- no raw structured runtime envelopes in the main conversation body

The card includes:
- what failed
- likely cause
- next actions

Available actions:
- `Retry`
- `Switch to Soma`
- `Continue with Soma Only`
- `Copy Diagnostics`

This keeps recovery inline without retyping or page switching.
`Switch to Soma` is specifically a recovery path for when you were using a direct specialist route and want to return to the default orchestration path.

---

## Direct Council Access

To send directly to a specialist:

1. Click `Direct` in chat header.
2. Pick Architect, Coder, Creative, or Sentry.
3. Send your message.
4. Use `Soma` option to return to default orchestration.

---

## Launch Crew & Playbooks Flow

For multi-step deliverables, team runs, or emergent organization formation:

1. Open **`Workspace`** (`/dashboard`), pick an active **Project** (`/projects`), choose any of the **11 Starter Workflows & Team Playbooks** in **`Playbooks`** (`/playbooks`), or open `/teams/create`.
2. Describe your deliverable, team execution, or organization goal in natural language.
3. Receive a `<50ms` deterministic fast-path proposal across all 12 starter/playbook bundles (see `/playbooks` and [User & Operator Guide](../USER_GUIDE.md)) or a tailored team/organization proposal.
4. When work is active or queued, use the contextual **`+ Queue` / `Run Next`** controls (`Stacked Work Queue for Soma`) to queue follow-on instructions.
5. Review the plain-language proposal, human-readable permission strips, Ideal Reviewer gate (`council-sentry`), or blocker guidance, then confirm (`POST /api/v1/intent/confirm-action`).

On success, a system message includes a run link (`/runs/{run_id}`). Crews start from 3 lean roles (Team Lead, Architect Prime, Focused Builder), adding at most a 4th/5th specialist or splitting into coordinated lanes when larger scope is needed, while inheriting the organization's governed output-model policy.

---

## Operational Helpers

While chatting, you can use:
- **Status Drawer** (global health visibility)
- **Degraded Mode Banner** actions
- **Focus Mode** (`F`) to prioritize chat height
- **Advanced Mode** toggle (Settings footer) to show/hide high-density telemetry surfaces

---

## Good Prompting Practices

- be explicit about desired outputs
- reference recent context ("continue from step 2")
- review delegation trace to understand specialist contributions
- confirm only when proposal intent matches your goal
