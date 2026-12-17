---
status: accepted
date: 2026-12-02
elements: [registryApi, registryDb]
supersedes: null
superseded-by: null
---
# 0001. agentregistry embedded in our Go build, as a catalog that runs no agent

## Context

AG-UI has no discovery: the chat needs a registry that lists the agents and their address. agentregistry
(Solo.io) declares agents with protocol endpoints, but its AG-UI support is PR #720 (`spec.source.endpoints`),
still open. Its behaviour is extended only in Go, by embedding it as a library (`registry.App`,
`AppOptions`: deployment adapters, admission hooks).

A `Deployment` gives an agent its address. It needs a known runtime type, and its status is written by the
runtime, never by the client. The built-in runtimes deploy agents (kagent on Kubernetes, Microsoft Foundry,
Copilot Studio); the local Docker runtime was removed upstream on purpose (PR #612). The company's agents run
elsewhere: on the runtime of an agent deployer, or wherever their owners run them.

## Options considered

1. **Upstream agentregistry image.** + Nothing to build. − No AG-UI endpoint until PR #720 is merged, no way
   to add a runtime or an admission hook.
2. **Our own registry in TypeScript.** + The default backend language of the platform. − A registry reinvented,
   against the "nothing specific" principle.
3. **agentregistry embedded in our Go build.** + Reuses its API, storage and model, through its extension
   points. − A Go code base of its own, and a fork to follow.
4. **The registry runs the agents, one adapter per runtime.** + One place knows what runs. − Every runtime is Go in
   our fork, and the catalog the chat reads also holds the runtime's credentials.

## Decision

Option 3. Our build embeds agentregistry as a Go library, from the fork `deka/agentregistry` at commit
`c750b8d` (PR #720), pinned with a `replace` in `go.mod`. It is extended only through `types.AppOptions`, never
patched in place.

It adds an `External` runtime that starts nothing: it turns `Deployment.spec.runtimeConfig.host` into
`status.runtime.endpoints` (AGUI → `http://<host>:<port><path>`) and marks the deployment ready.

```
agent deployer ──apply Agent leave + Deployment (host: leave, runtime External)──▶ agent registry
agent registry ──status: Ready, http://leave:8084/ag-ui──▶ registry database
chat ──GET /v0/deployments──▶ agent registry ──▶ leave answers at http://leave:8084/ag-ui
```

## Consequences

- Declaring an agent means applying an `Agent` and a `Deployment`; nothing is deployed. An agent declared there is
  offered, whoever declared it.
- The registry does not know whether an agent is up, and the address is plain http
  ([P1](../README.md#open-points)).
- The project needs a Go toolchain. The `replace` goes away once the changes of the fork are released upstream.
- The registry stores its data in its own PostgreSQL database.
- The model shows the Agent registry container with its Registry database, and no relationship from the
  registry to the agents.
