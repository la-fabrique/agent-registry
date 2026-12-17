---
status: accepted
date: 2026-12-17
elements: [registryApi, agentChat, agentFactory]
supersedes: 0003
superseded-by: null
---
# 0009. Annotation keys under `la-fabrique.github.io`, the former prefix no longer checked

## Context

[ADR 3](0003-annotation-keys-under-la-fabrique-github-io.md) moved the annotation keys from `ai-build.dev` to
`la-fabrique.github.io` and had the registry refuse any annotation under `ai-build.dev/`, so that an agent still
declared with it would not be called without a token. Agent Chat, Agent Factory and the agent deployers now write only
the new keys: the refusal guards against a declaration no one makes.

## Options considered

1. **Keep refusing `ai-build.dev/`.** + Catches a forgotten manifest. − Code, tests and docs for a case that no longer
   occurs.
2. **Drop the refusal.** + Less to maintain. − An `ai-build.dev/` annotation would be stored as any unknown one.

## Decision

Option 2. The keys stay `la-fabrique.github.io/published-by`, `la-fabrique.github.io/auth` and
`la-fabrique.github.io/audience`. The registry checks them before the agent is stored: `auth` is `oidc` or `static`;
`audience` is required with `oidc` and refused otherwise. An `ai-build.dev/` annotation is no longer checked.

```
deployer ──apply Agent leave, la-fabrique.github.io/auth: oidc──▶ registry ──▶ refused: oidc requires audience
deployer ──apply Agent leave, ai-build.dev/auth: static─────────▶ registry ──▶ stored, annotation not read
```

## Consequences

- Agent Chat's documentation of the `… is no longer read` error goes away with it.
