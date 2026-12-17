---
status: accepted
date: 2026-12-17
elements: [registryApi, identityProvider, it, agentFactory, agentDeployer]
supersedes: 0007
superseded-by: null
---
# 0010. `resource-editor` and `resource-admin` are the rights of the agent registry

## Context

[ADR 7](0007-a-role-gives-a-right-a-group-names-a-team.md) split platform rights (realm roles) from teams (groups).
In the registry it gave two rights: `agent-publisher`, a service role that changed everything and read the secrets,
and `resource-admin`, a person's role that changed the company tools only. The registry thus had one right per kind
for the company tools and none for the other kinds (MCP servers, runtimes…), and a service role, named after agents,
read the secrets no caller needs.

## Options considered

1. **One right per kind** (agents, MCP servers, company tools…). + Fine-grained. − A role per kind, none needed yet.
2. **One right to change every kind, one more for the secrets.** + Two roles, in the `<entity>-<level>` convention.
   − The IT may change the agents too.

## Decision

Option 2. A **role** of the identity provider says what its holder may do on the platform; the platform sets the list. A **group** says
which team of the company a person belongs to; the company sets the list. A person's role is named
`<entity>-<level>` (entity: agent, resource, platform; level: viewer, editor, admin, each holding the one below); a
service holds a role of its own, such as `agent-publisher`. In the registry, `resource` names any resource it stores:
agents, deployments, MCP servers, company tools.

The registry reads two rights:

- `resource-editor` applies and deletes every resource and sees every agent;
- `resource-admin` holds the rights of `resource-editor` and reads the secrets. The registry grants them itself: not
  every identity provider nests a role in another.

Anyone else signed in reads what is meant for them. An agent's audience is its annotations
`la-fabrique.github.io/groups` and `la-fabrique.github.io/roles`, comma-separated: without `groups`, the agent is for
everyone; with `roles`, only a holder of one of them sees it. An annotation that names none is refused.

`agent-publisher` stays the role the services check among themselves; in the identity provider it holds
`resource-editor`.

```
deployer (agent-publisher ⊃ resource-editor) ──apply Agent leave──▶ registry ──▶ accepted
deployer (agent-publisher ⊃ resource-editor) ──GET /v0/secrets────▶ registry ──▶ 403
Jean     (resource-admin)                    ──apply CompanyTool──▶ registry ──▶ accepted
Jean     (resource-admin)                    ──GET /v0/secrets────▶ registry ──▶ 200
Paul     (agent-editor)                      ──GET /v0/agents/builder-assistant (roles: agent-editor)──▶ 200
Marie    (no role)                           ──GET /v0/agents/builder-assistant──▶ 404
```

## Consequences

- The identity provider declares `resource-editor` and nests it in `agent-publisher`; the callers' code is unchanged.
- The IT may change the agents and read the secrets of the registry. A right per kind is a later decision.
- The tokens for the `agent-registry` audience carry the roles in the claim the registry reads.
- How a person of the IT gets a token outside development stays open ([P2](../README.md#open-points)).
