---
status: superseded
date: 2026-12-12
elements: [registryApi, identityProvider, it]
supersedes: null
superseded-by: 0010
---
# 0007. A role gives a right on the platform, a group names a team of the company

## Context

The registry knew one right, the realm role `agent-publisher`
([ADR 2](0002-the-agent-registry-requires-a-keycloak-token.md)), and filtered agents by group. Groups also carried
platform rights, such as who sees the factory's assistant: nothing told a platform right from a team. The IT had no
right of its own: it prepared the company tools with the service account that holds `agent-publisher`, which may
change every agent too.

## Options considered

- **Keep platform rights as groups**: no change in the registry, but rights and teams stay mixed, and each new right
  adds a group the company must not touch.
- **Platform rights as realm roles, teams as groups**: one rule, already the one of `agent-publisher`; the registry
  must read a person's roles.

## Decision

A **realm role** says what its holder may do on the platform; the platform sets the list. A **group** says which team
of the company a person belongs to; the company sets the list. A person's role is named `<entity>-<level>` (entity:
agent, resource, platform; level: viewer, editor, admin, each holding the one below); a service holds a role of its
own, such as `agent-publisher`.

In the registry:

- an agent may carry the annotation `la-fabrique.github.io/roles`, comma-separated: the registry then lists the agent
  and its deployment only to a person holding one of these roles, in addition to the rule on groups;
- a `resource-admin` applies and deletes company tools, and nothing else;
- an annotation `groups` or `roles` that names none is refused, rather than read as "everyone" or "no one".

```
Jean  (resource-admin, group it) ──apply CompanyTool leave-balances──▶ registry ──▶ accepted
Jean  ──apply Agent leave──▶ registry ──▶ refused: only an agent publisher changes the agents
Paul  (agent-editor) ──GET /v0/agents──▶ registry ──▶ builder-assistant (roles: agent-editor) listed
Marie (no role)      ──GET /v0/agents/builder-assistant──▶ registry ──▶ 404
```

## Consequences

- The tokens for the `agent-registry` audience must carry the realm roles (`realm_access.roles`).
- The registry no longer needs `agent-publisher` to change a company tool: a person of the IT does it in their own
  name.
- How a person of the IT gets a token outside development is open ([P2](../README.md#open-points)).
- The model shows the IT getting a token with `resource-admin` from Keycloak.
