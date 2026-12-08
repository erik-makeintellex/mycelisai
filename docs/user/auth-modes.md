# Authentication Modes
> Navigation: [Project README](../../README.md) | [Docs Home](../README.md) | [User Docs Home](README.md)

Use this guide when enabling or reviewing local auth, break-glass recovery, or enterprise authentication posture.

## Current Boundary

Current self-hosted release authentication is deploy-owned and enforces **4-tier RBAC** (`owner`, `admin`, `operator`, `viewer`):

- `.env` is the local secret store
- `MYCELIS_API_KEY` is the primary local owner/admin credential (`MYCELIS_LOCAL_ADMIN_USERNAME` and `MYCELIS_LOCAL_ADMIN_USER_ID` name that principal)
- `MYCELIS_BREAK_GLASS_API_KEY` provides a separate recovery admin credential
- `MYCELIS_OPERATOR_API_KEY` provisions a scoped `operator` principal (can run day-to-day workflows and `propose` rules, but cannot create/edit `auto_execute` triggers)
- `MYCELIS_VIEWER_API_KEY` provisions a read-only `viewer` principal; mutating HTTP routes reject `viewer` principals with `403 Forbidden`
- Creating or updating a trigger rule in `auto_execute` mode requires `admin` or `owner` role (`403 Forbidden` for `operator` and `viewer`)
- Bearer tokens support live OIDC/JWT validation (HS256 and RS256/JWKS); query-string `?token=` authentication is restricted strictly to SSE event-stream endpoints
- Settings shows access posture, but user chat cannot rewrite it

Persisted multi-user directory records, role memberships, and identity audit events are live via `/api/v1/identity/users` and `/api/v1/identity/audit` (Slice D4). External interactive IdP federation workflows (SAML, Entra ID, Google Workspace, GitHub, SCIM) remain planned enterprise adapters. External providers prove identity, while Mycelis still owns roles, organization membership, Soma access, approvals, capabilities, and audit visibility.

## Deployment Posture

Set these in `.env` or through the deployment secret/config layer:

```env
MYCELIS_ACCESS_MANAGEMENT_TIER=release
MYCELIS_PRODUCT_EDITION=self_hosted_release
MYCELIS_IDENTITY_MODE=local_only
MYCELIS_SHARED_AGENT_SPECIFICITY_OWNER=root_admin
```

Enterprise-like posture uses:

```env
MYCELIS_ACCESS_MANAGEMENT_TIER=enterprise
MYCELIS_PRODUCT_EDITION=self_hosted_enterprise
MYCELIS_IDENTITY_MODE=hybrid
MYCELIS_SHARED_AGENT_SPECIFICITY_OWNER=root_admin
```

Use `federated` only when normal users are expected to authenticate through an external identity provider. Any `hybrid` or `federated` posture needs a separate break-glass principal.

## Local Owner Mode & 4-Tier Local Keys

Use this for Free Node and simple self-hosted release.

1. Generate or set `MYCELIS_API_KEY` (local `owner`/`admin` key).
2. Set `MYCELIS_LOCAL_ADMIN_USERNAME` and `MYCELIS_LOCAL_ADMIN_USER_ID`.
3. Optionally configure scoped local keys for least-privilege access:
   - `MYCELIS_OPERATOR_API_KEY` (`operator` role — runs workflows and `propose`-mode automations; blocked with `403` on `auto_execute` triggers)
   - `MYCELIS_VIEWER_API_KEY` (`viewer` role — read-only inspection; blocked with `403` on all mutating routes and `auto_execute` triggers)
4. Keep `MYCELIS_IDENTITY_MODE=local_only` (or `hybrid` when combining local keys with OIDC/JWT bearer auth).
5. Run `uv run inv auth.posture` or `uv run inv auth.posture --compose`.
6. Verify Settings -> People & Access shows local-only/self-hosted release posture.

Do not reuse the same value across `MYCELIS_API_KEY`, `MYCELIS_BREAK_GLASS_API_KEY`, `MYCELIS_OPERATOR_API_KEY`, and `MYCELIS_VIEWER_API_KEY`.

## Break-Glass Recovery

Use break-glass only for explicit recovery when enterprise, hybrid, or federated identity is unavailable.

```env
MYCELIS_BREAK_GLASS_API_KEY=change-this-recovery-key
MYCELIS_BREAK_GLASS_USERNAME=recovery-admin
MYCELIS_BREAK_GLASS_USER_ID=00000000-0000-0000-0000-000000000001
```

Rules:

- set all three break-glass values together
- keep the API key separate from `MYCELIS_API_KEY`
- keep the user id separate from the primary local admin id
- audit recovery use when audit-backed auth is active

## Live OIDC / JWT Bearer Validation

Mycelis ships live OIDC/JWT bearer-token validation (`Authorization: Bearer <jwt>`) for both symmetric **HS256** and asymmetric **RS256/JWKS** tokens:

- **HS256:** Set `MYCELIS_OIDC_HS256_SECRET` in `.env` (or secret backend).
- **RS256 / JWKS:** Set `MYCELIS_OIDC_JWKS_URL` (remote JWKS discovery) or `MYCELIS_OIDC_JWKS_JSON` (inline JWKS keyset).
- **Claim & role validation:**
  - `MYCELIS_OIDC_ISSUER` — required token issuer (`iss`)
  - `MYCELIS_OIDC_AUDIENCE` — required token audience (`aud`)
  - `MYCELIS_OIDC_ROLE_CLAIM` — claim name carrying the Mycelis role (`owner`, `admin`, `operator`, or `viewer`)
  - `MYCELIS_OIDC_DEFAULT_ROLE` — fallback role when the role claim is absent (keep least-privileged)
- **Persisted Enterprise User Directory (Slice D4):** Multi-user creation/invitations, role memberships, status management, and audit logs are backed by PostgreSQL (`039_identity_auth_foundation`) via `/api/v1/identity/users` and `/api/v1/identity/audit` (`admin`/`owner` RBAC on mutations and audit reads).
- **SSE transport note:** Query-string `?token=` auth is accepted only on SSE stream routes where browser `EventSource` cannot send custom `Authorization` headers; standard API routes require the header.

Secret values and private signing keys must never appear in UI, logs, docs, or state files.

## Entra ID (Planned Federation Adapter)

Full interactive Entra ID login/directory sync remains planned (federated RS256/JWKS bearer tokens issued by Entra ID already validate via `MYCELIS_OIDC_*` and persisted account users live in `/api/v1/identity/users`).

1. Register an enterprise app in Entra ID.
2. Record tenant id, issuer, client id, and redirect URI.
3. Store the client secret in `.env` or the enterprise secret backend.
4. Configure group or app-role claims and map them via `MYCELIS_OIDC_ROLE_CLAIM`.
5. Keep Mycelis approval authority internal even when Entra supplies groups.

## Google Workspace (Planned Federation Adapter)

Interactive Google Workspace OAuth login flows remain planned (persisted user directories are live via `/api/v1/identity/users`).

1. Create an OAuth client in Google Cloud and restrict allowed domains where required.
2. Store the client secret outside committed config.
3. Configure issuer, audience, and verified email/domain mapping to internal Mycelis roles.
4. Keep organization access and approval rights in Mycelis roles.

## GitHub (Slice D4 / Planned)

Interactive GitHub OAuth/App login and persisted user mapping are planned for Slice D4.

1. Create a GitHub OAuth app or GitHub App and set the callback/redirect URI.
2. Store client secret or app private key by secret reference and restrict allowed GitHub organizations/teams when needed.
3. Do not confuse GitHub login with GitHub MCP/tool access; tool credentials remain separate Connected Tools configuration.

## SAML (Planned Federation Adapter)

SAML metadata exchange and assertion validation remain planned enterprise federation adapters.

1. Create the SAML app in the IdP and configure entity ID, ACS URL, and IdP metadata.
2. Validate signing certificates, signatures, and NameID/email/group claim mapping into internal Mycelis principals.
3. Never log or display SAML assertions or private key material.

## SCIM Lifecycle Sync (Planned Federation Adapter)

SCIM automated provisioning remains a planned enterprise federation feature and is not required for Free Node or base self-hosted releases (database-persisted multi-user directories and audit events are live via `/api/v1/identity/users` and `/api/v1/identity/audit`).

Expected enablement flow:

1. Create a SCIM token through the enterprise admin surface and store it as a secret reference.
2. Configure create, update, deactivate, and group-sync behavior while keeping authorization in internal Mycelis role mappings.
3. Audit all provisioning changes.

## Verification Checklist

Before accepting an auth-mode change:

1. Settings -> People & Access shows the expected edition and identity posture.
2. Auth Providers shows only secret references or redacted values.
3. `uv run inv auth.posture --compose` passes for Compose deployments.
4. Invalid credentials and invalid tokens fail closed.
5. A user cannot access an organization without internal Mycelis membership.
6. Approval authority follows internal role, not external group alone.
7. Access-denied recovery points to Settings, System Status, and owner/admin action.
