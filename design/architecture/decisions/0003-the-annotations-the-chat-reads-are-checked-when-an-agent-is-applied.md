---
status: accepted
date: 2026-12-17
elements: [registryApi, agentChat, agentFactory]
supersedes: null
superseded-by: null
---
# 0003. The annotations the chat reads are under `la-fabrique.github.io`, checked when an agent is applied

## Context

The factory and Agent Chat mark agents in the agent registry with annotations: `published-by` (the factory published
the agent), `auth` and `audience` (how the chat authenticates to the agent), `opening-message` (how the agent greets
the person). A prefix is a domain its owner controls, so that no one else's annotations collide with it.

An agent declares how the chat authenticates to it: `auth: oidc` with an `audience` (a token of the identity provider
for that audience), `auth: static` (a fixed token kept in the vault), or no `auth` (no token).

An agent may want to greet the person before they write, in their language. AG-UI has no welcome message: an agent
only answers a run.

A mistake in an annotation found only when someone chats with the agent is found too late.

## Options considered

For the prefix:

1. **One prefix per project** (`agent-factory.la-fabrique.github.io`, `agent-chat.la-fabrique.github.io`). + Each key
   names its owner. − Long; a company declaring an agent writes two prefixes.
2. **One prefix for both, `la-fabrique.github.io`.** + Short; held by the GitHub organisation of both projects.
   − Does not say which project reads a key.

For the greeting:

1. **A welcome text shown by the chat.** + No run. − Static, not in the person's language, and the agent never knows
   it was said.
2. **A first run started by the chat with a user message the agent declares in the registry.** + Any AG-UI agent gets
   a normal run; the greeting is written by the agent. − The chat keeps a message the person never wrote.

## Decision

Option 2 for both. The keys are `la-fabrique.github.io/published-by`, `la-fabrique.github.io/auth`,
`la-fabrique.github.io/audience` and `la-fabrique.github.io/opening-message`. Agent Chat starts the first run itself,
with the opening message as a user message the person never sees.

The registry checks them in an admission hook, before the agent is stored:

- `auth` is `oidc` or `static`; `audience` is required with `oidc` and refused otherwise;
- `opening-message` is not empty nor blank.

```
deployer ──apply Agent leave, auth: basic──────────▶ registry ──▶ refused: must be oidc or static
deployer ──apply Agent leave, auth: oidc───────────▶ registry ──▶ refused: oidc requires audience
deployer ──apply Agent leave, opening-message: " "──▶ registry ──▶ refused: must not be empty
```

## Consequences

- Agent Chat, the factory and the registry change together: the chat reads `auth`, `audience` and
  `opening-message`, the registry checks them.
- The chat decides whether an agent speaks first from the presence of its opening message, written in any language the
  agent understands.
- Other annotations are stored as they are.
