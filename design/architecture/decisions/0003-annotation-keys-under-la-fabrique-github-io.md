---
status: superseded
date: 2026-12-07
elements: [registryApi, agentChat, agentFactory]
supersedes: null
superseded-by: 0009
---
# 0003. Annotation keys under `la-fabrique.github.io`, checked when an agent is applied

## Context

The factory and Agent Chat mark agents in the agent registry with annotations: `published-by` (the factory published
the agent), `auth` and `audience` (how the chat authenticates to the agent). Their prefix was `ai-build.dev`, a domain
neither project holds. A prefix is a domain its owner controls, so that no one else's annotations collide with it.

An agent declares how the chat authenticates to it: `auth: oidc` with an `audience` (a Keycloak token for that
audience), `auth: static` (a fixed token kept in the vault), or no `auth` (no token). A mistake found only when someone
chats with the agent is found too late.

## Options considered

1. **One prefix per project** (`agent-factory.la-fabrique.github.io`, `agent-chat.la-fabrique.github.io`). + Each key
   names its owner. − Long; a company declaring an agent writes two prefixes.
2. **One prefix for both, `la-fabrique.github.io`.** + Short; held by the GitHub organisation of both projects.
   − Does not say which project reads a key.

## Decision

Option 2. The keys are `la-fabrique.github.io/published-by`, `la-fabrique.github.io/auth` and
`la-fabrique.github.io/audience`.

The registry checks them in an admission hook, before the agent is stored: `auth` is `oidc` or `static`; `audience`
is required with `oidc` and refused otherwise. An annotation under the former `ai-build.dev/` prefix is refused, with
the key to use instead: ignored, it would leave the agent called without a token.

```
deployer ──apply Agent leave, ai-build.dev/auth: static──▶ registry ──▶ refused: use la-fabrique.github.io/auth
deployer ──apply Agent leave, la-fabrique.github.io/auth: oidc──▶ registry ──▶ refused: oidc requires audience
```

## Consequences

- Agent Chat, the factory and the registry change together: the chat reads `auth` and `audience`, the registry checks
  them.
- An agent declared with the former prefix must be declared again under the new one.
