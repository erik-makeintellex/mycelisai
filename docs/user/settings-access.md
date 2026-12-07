# Settings And Access
> Navigation: [Project README](../../README.md) | [Docs Home](../README.md) | [User Docs Home](README.md)

Use this guide when you need to understand profile, access, auth-provider, and connected-tool management without reading implementation docs.

## What Settings Is For

Settings is the administrative surface for account posture and operator preferences. It should help an owner answer:

- who is operating this node
- which edition/access posture is active
- whether external auth is configured or only planned
- which AI engine and MCP/tool surfaces are available
- what recovery action is needed when access is denied

Settings is not the default Soma workspace. Use Soma for normal work, groups, and execution requests; use Settings when you need account, provider, or access posture.

## Profile

Profile controls operator-facing identity preferences such as preferred name, timezone, and assistant naming.

Current expectations:

- profile preferences may change how the interface names the operator or assistant
- deploy-owned edition and access posture are read-only here
- profile edits must not override `.env` or deployment-owned auth configuration

## People And Access

`Settings -> People & Access` shows the current principal, 4-tier RBAC posture (`owner`, `admin`, `operator`, `viewer`), and account access settings.

In the self-hosted release this stays explicit and deploy-owned:

- `MYCELIS_API_KEY` (owner/admin) and `MYCELIS_BREAK_GLASS_API_KEY` (recovery admin) anchor local control
- `MYCELIS_OPERATOR_API_KEY` (`operator`) and `MYCELIS_VIEWER_API_KEY` (`viewer`) provide scoped local keys: `viewer` principals receive `403 Forbidden` on mutating HTTP routes, and trigger `auto_execute` rules require `admin` or `owner` role (`403` for `operator`/`viewer`)
- access-management tier, product edition, identity mode, and shared-Soma ownership are deployment-owned
- role and status fields are visibility surfaces unless the current edition enables management actions
- live OIDC/JWT bearer auth (HS256 and RS256/JWKS) works today via `MYCELIS_OIDC_*`, while interactive enterprise directory, SAML, and SCIM flows remain gated to Slice D4

Mycelis authorization remains internal. External identity providers prove who a user is, but they do not become the source of runtime authority for Soma, groups, approvals, capabilities, or audit visibility.

## Auth Providers

Auth Providers is the setup and inspection surface for local auth, live OIDC/JWT bearer validation, and planned SAML, Entra ID, Google Workspace, GitHub, and SCIM posture. Use [Authentication Modes](auth-modes.md) for the full enablement checklist.

Current expectations:

- provider rows may show planned or configured posture before full adapter activation
- secrets are referenced, not displayed
- raw client secrets, tokens, and SAML private material must stay in `.env` or the configured secret backend
- provider changes should be audited when mutation support is enabled

Mode summary:

- local 4-tier keys: set `MYCELIS_API_KEY` (owner/admin), optional `MYCELIS_OPERATOR_API_KEY` (`operator`), optional `MYCELIS_VIEWER_API_KEY` (`viewer`), local admin name/id, and `MYCELIS_IDENTITY_MODE=local_only`
- break-glass recovery: set a separate `MYCELIS_BREAK_GLASS_API_KEY`, username, and user id for hybrid/federated recovery
- live OIDC/JWT bearer: validate HS256 (`MYCELIS_OIDC_HS256_SECRET`) or RS256/JWKS (`MYCELIS_OIDC_JWKS_URL` / `MYCELIS_OIDC_JWKS_JSON`) with `MYCELIS_OIDC_ISSUER`, `MYCELIS_OIDC_AUDIENCE`, `MYCELIS_OIDC_ROLE_CLAIM`, and `MYCELIS_OIDC_DEFAULT_ROLE`
- Entra ID, Google Workspace, GitHub, SAML, and SCIM: interactive SSO/directory adapters and persisted user management remain Slice D4 / planned (keep GitHub login separate from GitHub MCP tool credentials)

## AI Engines & Mission Profiles

`Settings -> AI Engines` provides 1-click **Web Agentry** provider presets with secret-reference (`api_key_env`) wiring so secrets stay in `.env`:

- **Commercial / remote presets:** `OpenAI`, `Anthropic Claude`, `Google Gemini`, `OpenRouter`, `Groq Cloud`, `DeepSeek`, `Mistral AI`, and `xAI Grok`
- **Local / self-hosted providers:** `Ollama`, `vLLM`, and `LM Studio`
- **Mission Profiles (`Settings -> Mission Profiles`):** map specialist roles and default models to configured engines so teams inherit consistent routing without ad hoc chat overrides.

## Connected Tools And MCP

Connected-tool management lives in `Resources -> Connected Tools`, while Settings may expose related deep links.

Use Connected Tools to inspect:

- installed MCP servers
- each server's transport, command or endpoint, args, env/header references, and status
- available tools
- recent persisted MCP activity
- active search posture, including `local_sources`, self-hosted `searxng`, operator-owned `local_api`, optional `brave`, and disabled blockers

Soma should use the Mycelis-owned `web_search` path when search is configured. Brave is optional; self-hosted SearXNG and local API search do not require Brave tokens.

Use Library when you need to edit or reapply a curated MCP structure. Secrets stay in `.env` or the configured secret backend; the UI should show only references or redacted values.

Useful Soma prompts from this surface:

- `Search the web for "<topic>", summarize the strongest sources, and cite them.`
- `Use host data under workspace/shared-sources and list the files that shaped the answer.`
- `Review current MCP servers, tools, and recent use, then tell me which agents should have which tools.`
- `Review my latest team request, match it to prior action context, name the MCP servers needed, and ask me to confirm before enabling or assigning tools.`

When Soma infers that a team or agent needs a missing MCP server, it should guide rather than guess:

1. identify whether the server is already registered
2. name the library entry to install or reapply
3. name required `.env` variables without showing secret values
4. ask for confirmation before assigning the tool refs to a team/member template
5. return to the requesting Soma workflow after the server is enabled

Protected wording matters here. Requests that mention private services, credentials, customer/private data, production systems, or recurring behavior should map to protected interaction templates. Soma can review the request and explain the likely path, but it should ask for confirmation before using the service/data, binding a tool, or storing the behavior as a reusable template.

## Access Denied

If you land on Access Denied:

1. Check the account role and edition posture in Settings.
2. Open System Status to confirm the backend is reachable.
3. Confirm the deployment has the expected `.env` values for break-glass or enterprise-like recovery.
4. Ask an owner/admin to grant access when the edition supports user management.

Access-denied recovery should be explicit. The UI should not silently downgrade role checks or let Soma bypass policy.
