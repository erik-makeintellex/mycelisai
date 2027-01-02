# Resources
> Navigation: [Project README](../../README.md) | [Docs Home](../README.md)

> Advanced-mode support surface for connected tools, Knowledge intake, managed exchange, workspace files, AI engine setup, and reusable role definitions.

---

## Overview

In **default Operator Mode** (`mycelis-advanced-mode` off), **`Library`** (`/resources`) renders the focused **`Deliverables`** experience (**Files & Outputs**, `DurableFilesOperatorView`) without advanced infrastructure tabs:
- Inspect retained workspace deliverables across all 12 multi-file bundle kinds (`marketing_launch_bundle`, `interactive_game_bundle`, `customer_onboarding_bundle`, `kpi_dashboard_bundle`, `product_wireframe_bundle`, `codex_task_bundle`, `dev_project_bundle`, `multi_app_bundle`, `team_execution_bundle`, `chained_pipeline_bundle`, `mission_blueprint_bundle`, `mcp_addition_bundle`) with package folder badges, `Preview`, `Open`, `Download`, **`Ask Soma to Refine`**, **`+ Queue Follow-Up`**, and **`Export Bundle`** actions, plus the **Review Team Audit Certificate** (`VERIFIED BY IDEAL REVIEWER & DELIVERY REVIEW TEAM`).
- For playable HTML deliverables (`.html` / `text/html`, such as the Sliding-Tile Puzzle Game, Executive KPI Dashboard, or interacting multi-app frontends), click **`Play / Live Preview`** to mount an interactive sandboxed `<iframe sandbox="allow-scripts">` directly inside `/resources`.

Turning on **Advanced Mode** (or clicking **`Connected Tools & AI Engines`**) keeps `Deliverables` as the first tab and unlocks the remaining operator support tabs alongside it:

| Tab | Purpose |
|-----|---------|
| Deliverables | Durable Files & Deliverables (`DurableFilesOperatorView`) across all 12 bundles with package folder badges, live HTML5 preview, and `+ Queue Follow-Up` |
| Connected Tools | Installed MCP servers, `Standard Deployment MCPs` vs. `Custom Developed MCPs` filter tabs, and tool capability visibility |
| Exchange | Inspect managed channels, research/result threads, trust labels, and review posture |
| Knowledge | Load governed private/user records, customer context, approved company knowledge, Soma operating context, and reflection/synthesis observations into separate governed context lanes |
| Workspace Files | Filesystem MCP-backed browsing and file operations inside workspace boundary |
| AI Engines | Global AI engine configuration, Web Agentry presets, and health |
| Role Library | Reusable specialist-role definitions |

---

## AI Engines

AI engines define the curated model posture available to operators (`Resources -> AI Engines` in Advanced mode, or `Settings -> AI Engines`).

Provider families & 1-click presets:
- **Local / self-hosted:** `Ollama`, `vLLM`, `LM Studio`
- **Remote / commercial (8 Web Agentry presets with `api_key_env` secret-ref wiring):** `OpenAI`, `Anthropic`, `Google`, `OpenRouter`, `Groq Cloud`, `DeepSeek`, `Mistral AI`, `xAI Grok`

What you can do:
- add/edit/delete providers from 1-click presets without pasting raw secrets into UI config
- probe health
- manage role routing through `Mission Profiles`

---

## Connected Tools

MCP servers expose tool capabilities agents can invoke during execution.

The Dashboard readiness strip summarizes search/tool posture for Soma, but
Resources is the primary place to inspect or change MCP servers, web search
readiness, and recent tool activity.

Current baseline posture:
- curated library installs are the default path, and `MCPLibraryBrowser` includes `All MCPs`, `Standard Deployment MCPs` (`STANDARD`), and `Custom Developed MCPs` (`CUSTOM DEVELOPED` plus `+ Develop Custom MCP in Soma`) filter tabs
- `filesystem` and `fetch` are common curated entries, not assumed bootstrap defaults in the supported runtime lanes
- `memory` remains curated install and should not be treated as equivalent to Mycelis-governed memory/context lanes
- `artifact-renderer` remains planned

Key outcome:
Operators should be able to determine "what the system can access" directly from this tab.

Review/edit expectation:
- the installed server card should expand into an MCP structure view with transport, status, command or endpoint, arguments, env/header references, discovered tools, and recent use
- secrets should appear only as references or redacted values; set or rotate values in `.env` or the configured secret backend
- use Library to install, reapply, or edit the curated server shape instead of pasting raw MCP config into the UI
- after changing structure or secrets, return to Installed and confirm the server card, tool list, and recent MCP activity match the expected shape

Current posture:
- curated library installs are the default path
- `/api/v1/mcp/library/apply` is the one-call API for applying a curated potential source: it returns `installed` with server/tools/governance when allowed, or `requires_approval` with the inspection report when a policy boundary is still required
- curated `filesystem` installs are repeat-safe and bind to the deployment workspace root, such as `/data/workspace` in the supported Docker Compose runtime
- local-first current-group configuration can install directly when policy allows
- remote or higher-risk entries can return an explicit approval boundary instead of silently installing
- credentialed external SaaS entries such as Slack, GitHub, hosted search, and hosted media should now be expected to require approval rather than behaving like low-risk local tools
- `brave-search` provides governed web search when installed with `BRAVE_API_KEY`; `fetch` retrieves explicit URLs for analysis, and together they form the default curated research toolset without making web access unrestricted trust
- `Mycelis Search Capability` shows the active Soma search posture directly in Connected Tools: the selected provider, whether Soma can call `web_search`, whether local shared sources or public web are supported, and whether the current path needs hosted Brave credentials
- self-hosted search does not have to depend on Brave tokens: `local_sources` searches governed Mycelis context, `local_api` can call an operator-owned HTTP search endpoint, and the supported Compose release path starts SearXNG for public web search through an operator-owned endpoint
- the same Connected Tools surface should make the workflow legible end to end: add from the curated library, confirm the server is connected, and inspect recent persisted MCP activity plus live in-session usage showing which server/tool agents are using, including team, agent, and run labels when the runtime supplies them
- the curated MCP library is now being standardized around the MCP registry `server.json` concepts so future registrations stay recognizable outside Mycelis too: each entry should carry a canonical server name, version, published package + transport metadata, repository/homepage metadata when known, and typed environment-variable declarations instead of only a local command block
- curated MCP install is repeat-safe by server name; reapplying an allowed entry updates and reconnects the existing server instead of creating duplicate registry state
- Connected Tools should also make package-version policy visible instead of hiding it in install internals; the current library now also carries deployment-boundary and bundle-posture metadata, while the next interoperability slice should preserve enough metadata to round-trip against published `server.json` records without flattening Mycelis governance-specific fields
- enterprise packaging may later ship pinned supported bundle profiles for entries such as `filesystem`, `fetch`, `github`, `slack`, `postgres`, and `brave-search`, but free self-hosted deployments should still be able to install curated entries manually through the same governed path

Useful Soma prompts from this surface:
- `Search the web for "<topic>", summarize the strongest sources, and cite them.`
- `Use host data under workspace/shared-sources and list the files that shaped the answer.`
- `Review current MCP servers, tools, and recent use, then tell me which agents should have which tools.`
- `Review the private-service or private-data boundary for this action, name the needed MCP server and .env variables, and ask me to confirm before enabling or assigning tools.`

When the request includes private services, credentials, production systems, customer/private data, or recurring tool behavior, Soma should use the protected interaction-template path: identify the matched theme, name the protection reason, confirm the scope, and then use the governed proposal path before action.

## Exchange

Exchange is the inspectable context-security surface for advanced operators.

What you can inspect:
- normalized channels such as research/result outputs
- active review threads
- recent exchange items
- trust and sensitivity posture on outputs

Typical labels:
- `sensitivity_class`
- `trust_class`
- `review_required`
- capability-linked output context

Key outcome:
Operators should be able to answer "what entered the system, how trusted is it, and does it need review?" without reading raw logs.

---

## Knowledge

Knowledge (formerly labeled "Deployment Context") is the governed intake surface for private/user-owned content and deployment-shaping knowledge that should influence future Soma reasoning without being treated as ordinary Soma memory.

It is not the same as team-shared execution memory. Team-shared continuity belongs in `AGENT_MEMORY`, while Knowledge is for governed source material and promoted doctrine.

Typical inputs:
- private records or diary/journal notes the user explicitly wants Soma to use
- finance, legal, health, household, or business references tied to target goal sets
- customer deployment notes
- architecture briefs
- provider and MCP constraints
- security policies
- curated external research or handoff documents
- approved company-authored playbooks or guidance
- reflection/synthesis observations such as distilled lessons, inferred patterns, contradictions, shifts in user trajectory, and meta-observations about what is changing over time

Operational behavior:
- every load creates a durable document artifact plus vector-backed chunks in governed context lanes within the shared recall substrate
- each entry carries `knowledge_class`, visibility, sensitivity, trust, and provenance metadata
- uploaded text files are read into the same governed intake contract as pasted content
- `knowledge_class=user_private_context` is for private user-owned records, diary entries, finance notes, and other sensitive references; it defaults to private visibility, restricted sensitivity, and explicit goal-set metadata
- `knowledge_class=customer_context` is for operator/customer-provided material
- `knowledge_class=company_knowledge` is for approved company-authored guidance only
- `knowledge_class=soma_operating_context` is for root-admin or delegated-owner guidance that shapes shared Soma behavior across users
- `knowledge_class=reflection_synthesis` is the promotion target for distilled lessons, inferred patterns, contradictions, trajectory shifts, and meta-observations; agent-driven reflection should start as a Managed Exchange `LearningCandidate` with classification, confidence, and review posture before it is promoted
- team-shared execution memory should stay in scoped `AGENT_MEMORY`; loading a document here does not make it team memory by default
- promotion from customer context into company knowledge should happen through a governed approval path with lineage preserved, not by rewriting the original entry in place
- Soma operating context is stricter than ordinary deployment intake: it is normalized into admin guidance, stays globally scoped, and is intended for durable shared output/identity/stance shaping rather than personal chat preferences
- reflection/synthesis context is separate from Soma memory and from user-private/customer/company lanes so Soma can reason about what is changing over time without mixing those meta-observations into raw source material
- Soma, Council, and teams can recall allowed context during planning and answer generation without treating it as raw unrestricted web input
- private user context is only intended to enter agent work when its visibility/scope and target goal sets match the user’s request; it is not company knowledge and should not be promoted silently
- use `source_kind=web_research` or a stricter trust/sensitivity class when the content came from external sources

Key outcome:
Operators should be able to answer "what governed context did we intentionally load into Soma, which store did it enter, what target goals can use it, and under what trust boundary?" from one surface.

---

## Workspace Files

Workspace Files uses the `filesystem` MCP server directly from Resources.

Supported operator actions:
- browse directories (`list_dir`)
- read files (`read_file`)
- create directories (`create_dir`)
- write files (`write_file`)

Operational behavior:
- if `filesystem` is not installed or not connected, explorer shows actionable recovery controls
- all tool calls run through the same API request contract used by other resource channels
- workspace boundaries still apply (sandboxed filesystem rules)

---

## Role Library

Role Library is the catalogue surface for reusable specialist definitions and templates.

Typical template fields:
- role
- model/provider expectations
- allowed tools
- input/output contracts
- validation strategy

---

## Operational Guidance

Use `Resources` to answer these operator questions quickly:
1. Which AI engines are online?
2. Which tools are accessible right now?
3. How is external or research context classified and reviewed?
4. What deployment knowledge has been intentionally loaded into long-term context?
5. Are workspace file operations available?
6. Which role definitions are available for advanced workflow work?
