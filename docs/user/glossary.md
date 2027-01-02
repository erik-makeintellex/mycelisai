# Glossary

> Navigation: [Project README](../../README.md) | [Docs Home](../README.md)

## Workspace

The single adaptive room (`/dashboard`) where you interact with Soma across three states (`Intent formation` -> `Collaborative understanding` -> `Governed manifestation`). Switching Projects or AI Organizations changes the active working context inside the Workspace rather than creating a separate Soma.

## Project

A durable, tenant-isolated contextual container (`/projects`) for an ongoing initiative. A project holds its own purpose, subordinate project instructions, multiple conversation threads, scoped project memory, and artifacts—and can optionally subscribe to Shared Channels or associate with an AI Organization. Archiving a project is non-destructive.

## Shared Channel

A governed Managed Exchange channel that one or more Projects explicitly subscribe to (`/projects` -> Shared Channels). Subscribing lets Soma pull provenance-tagged shared knowledge across projects without duplicating records or weakening access controls; revoking a subscription cuts access immediately.

## Organization

An instantiated AI Organization is an optional governed operating structure where you work with Soma, departments, advisors, teams, approval policies, and review/learning automations. One organization can span many Projects.

## Template

A reusable blueprint for organizing teams, assigning roles, setting approval policies, and defining which AI models and tools are available. Selecting a template when you create an organization sets up defaults, but editing a template never changes organizations that were already created from it.

## Team

A named set of agents with a lead who coordinates work. Standing teams load automatically when the system starts and remain available for ongoing work. Mission teams are created temporarily for a specific task and can be archived when the mission is complete.

## Group

A governed work scope that defines how decisions are made and what authority agents have. A group has a work mode (such as "propose only" or "execute with approval"), an approval policy that describes who must review actions, and optionally an expiration date. Groups can include teams and people.

## Deployment

Anything currently defined to run in your organization: a standing team, a mission team, a group, or a planned department. The [Deployments](deployments.md) page (`/deployments`) lists every deployment, shows their state (running, idle, planned, paused, archived, expired, or error), and explains what each one does, who is on it, and what it produced.

## Knowledge

Documents, notes, data, and context that Soma can cite when answering questions or making decisions. Knowledge is stored separately so you can organize private records, customer context, company guidance, reflection notes, and other information by sensitivity and purpose. Formerly called "Deployment Context."
