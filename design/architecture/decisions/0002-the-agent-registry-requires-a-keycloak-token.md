---
status: accepted
date: 2026-12-10
elements: [registryApi, identityProvider, agentChat, agentFactory, agentDeployer]
supersedes: null
superseded-by: null
---
# 0002. The agent registry requires a Keycloak token and offers each agent to its groups

## Context

The chat is the company's: it offers every agent of the registry, published by the factory or not. Agent Chat
0.1.0-rc.4 calls the registry with a Keycloak token of the person, and offers an agent only to the members of the
groups in its `la-fabrique.github.io/groups` annotation. On an open registry, anyone on the network could see,
declare or delete an agent.

## Options considered

- **Keep the registry open, filter in the chat**: no change in the registry, but any caller sees, declares and
  deletes every agent.
- **The registry checks a Keycloak token on every call and filters by group**: one rule, wherever the call comes
  from; the factory, the deployer and every script need a token.
- **For the factory and the deployer: the person's token**: the registry would know who publishes, but the
  factory's calls do not always carry a person's token.
- **For the factory and the deployer: a Keycloak client of their own with the publisher role**: works for every
  call; the registry does not know which person published.

## Decision

The registry checks a Keycloak token on every call (issuer `AGENT_REGISTRY_OIDC_ISSUER`, audience
`agent-registry`). It lists an `Agent` or a `Deployment` only to the members of the groups of its
`la-fabrique.github.io/groups` annotation, comma-separated; without the annotation, to everyone. An agent hidden
from a caller answers "not found". Applying and deleting need the realm role `agent-publisher`, which also sees every
agent.

The chat exchanges the person's token for the `agent-registry` scope (standard token exchange). The agent deployer
and the factory each get a token of their own client, which holds `agent-publisher`, by client credentials: the
deployer declares and withdraws the agents, the factory reads the registry and writes the requested company tools.

```
chat ──person's token ─exchange─▶ Keycloak ──registry token (groups: human-resources)──▶ chat
chat ──GET /v0/deployments, Bearer──▶ agent registry ──▶ only the agents for human-resources or everyone
agent deployer ──client credentials──▶ Keycloak ──token with agent-publisher──▶ agent deployer
agent deployer ──apply Agent + Deployment, Bearer──▶ agent registry
```

## Consequences

- Each caller of the registry (factory, deployer, scripts, tests) gets a Keycloak token first.
- Adding an agent to the chat is declaring it in the registry, nothing else.
- The registry does not know which person published an agent: the deployer declares it in its own name.
- The tokens for the `agent-registry` audience carry the `groups` claim.
- The model shows the registry, the chat, the factory and the deployer reaching Keycloak.
