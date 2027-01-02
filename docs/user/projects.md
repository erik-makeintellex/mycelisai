# Projects, Workspace & Shared Channels
> Navigation: [Project README](../../README.md) | [Docs Home](../README.md) | [User Docs Home](README.md)

Use **Projects** (`/projects`) to organize ongoing initiatives with durable continuity while keeping one universal **Soma** across your entire Mycelis environment.

## TOC

- [How Workspace, Projects, Shared Channels, and Organizations Fit Together](#how-workspace-projects-shared-channels-and-organizations-fit-together)
- [Creating, Switching, and Archiving Projects](#creating-switching-and-archiving-projects)
- [Project Threads and Isolated Continuity](#project-threads-and-isolated-continuity)
- [Subscribing to Shared Channels](#subscribing-to-shared-channels)
- [Intent-Driven Project Formation in Chat](#intent-driven-project-formation-in-chat)

## How Workspace, Projects, Shared Channels, and Organizations Fit Together

Mycelis separates the **room** you work in from the **context** of an initiative and the **structure** of an organization:

| Concept | Role in Mycelis | When to Use It |
| :--- | :--- | :--- |
| **Workspace** (`/dashboard`) | Your single adaptive room with **Soma** (State 1 quiet prompt -> State 2 conversation -> State 3 governed execution). | Always start here. You never need to create separate Workspaces. |
| **Project** (`/projects`) | A durable, isolated working context for one ongoing initiative (purpose, subordinate instructions, threads, memory, artifacts). | Whenever a topic spans multiple sessions or needs its own notes, instructions, and files without mixing into unrelated work. |
| **Shared Channel** (Managed Exchange) | An explicit, governed knowledge bridge that multiple projects can subscribe to. | When two or more projects should share standards, research, or decisions without collapsing isolation or duplicating records. |
| **AI Organization** (`/organizations/[id]`) | An optional operating structure with departments, advisors, teams, response-style defaults, and review/learning automations. | When work grows into recurring multi-team operations or requires organization-level approval policies. |

**Universal Soma rule:** Switching between the global Workspace, a Project, or an AI Organization changes the active working context—not Soma's identity (`Settings -> Profile -> Assistant Name`) and not your security or approval rules.

## Creating, Switching, and Archiving Projects

1. Click **`Projects`** in the left rail (or the **`+`** shortcut beside it) to open `/projects`.
2. Click **`+ New Project`** and provide:
   - **Name** and **Purpose** (what the initiative is trying to accomplish)
   - **Project Instructions** (optional guidance scoped only to this project—always subordinate to system governance, RBAC, and disclosure rules)
   - **Organization** (optional link to an existing authorized AI Organization in your tenant)
3. Click any project in `/projects` or in the left-rail project list to make it active. The **`ActiveProjectBanner`** appears at the top of `/dashboard` showing the active project, thread switcher, and shared-channel subscriptions.
4. Click **`Workspace`** in the left rail at any time to return to the unscoped universal Soma Workspace.
5. **Non-destructive archival:** Archiving a project hides it from the active list while keeping its historical threads, memory, and artifacts intact (toggle **`Show archived`** on `/projects` to inspect archived projects).

## Project Threads and Isolated Continuity

- Each project can hold **multiple independent conversation threads** (`GET/POST /api/v1/projects/{id}/threads`).
- When you send a message inside an active project, Soma validates project authorization server-side and assembles selective context in distinct layers:
  - Current thread history
  - Subordinate `[PROJECT CONTEXT]` and `[PROJECT INSTRUCTIONS]`
  - Project-scoped `[PROJECT KNOWLEDGE]` filtered through PostgreSQL forced RLS
- Switching projects or starting a new thread isolates browser and server chat state so unrelated project context never leaks across boundaries.

## Subscribing to Shared Channels

By default, projects stay isolated so notes in Project A never bleed into Project B. To share knowledge intentionally:

1. Open **Shared Channels** from the project card on `/projects` or from **`ActiveProjectBanner`** on `/dashboard`.
2. Subscribe the project to an authorized Managed Exchange channel in the same tenant (`POST /api/v1/projects/{id}/channels`).
3. Soma pulls provenance-tagged shared knowledge (`[SHARED CHANNEL KNOWLEDGE]`) strictly from the project's active server-side subscriptions—never copying or weakening original access restrictions.
4. Revoking a subscription (`DELETE /api/v1/projects/{id}/channels/{channelId}`) removes that channel from future recall immediately.

## Intent-Driven Project Formation in Chat

You do not have to set up a project upfront before talking to Soma:
- Exploratory questions stay in calm **State 2** conversation without forcing project setup.
- When you explicitly ask Soma to organize an ongoing initiative into a project (for example, *"Create a project for our Home RF Lab with instructions to log receiver coverage gaps"*), Soma returns a governed **CE-1 `create_project` proposal** showing the proposed name, purpose, and instructions.
- Clicking **Approve & Execute** persists the project under forced RLS and immediately adds it to your left-rail project list.
