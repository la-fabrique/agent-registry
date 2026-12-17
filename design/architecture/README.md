# Architecture

Overview, hypotheses, out of scope, accepted risks, open points and glossary of the agent registry.
Model: `workspace.json`, rendered in [workspace.html](workspace.html). Decisions: `decisions/`.
Hypotheses (H), out of scope (X), risks (R) and open points (P) are numbered continuously per category.

## Overview

The agent registry is the company's catalog of agents and company tools. Agent Chat reads the agents offered to each
person; Agent Factory and the agent deployers publish into it; the IT prepares the company tools there. Diagrams:
[context](workspace.html#context), [containers](workspace.html#containers).

### Principles

- agentregistry, embedded in our Go build and extended only through its extension points; a catalog whose `External`
  runtime runs no agent and only publishes the address it is given
  ([ADR 1](decisions/0001-agentregistry-embedded-in-our-go-build.md)).
- Every call carries a token of the company's identity provider, any that follows OpenID Connect
  ([ADR 8](decisions/0008-the-agent-registry-accepts-any-openid-connect-identity-provider.md)); an agent is offered only to its
  groups ([ADR 2](decisions/0002-the-agent-registry-requires-a-keycloak-token.md)) and its roles
  ([ADR 10](decisions/0010-resource-editor-and-resource-admin-are-the-rights-of-the-agent-registry.md)); only `resource-editor` and `resource-admin` change the registry, only `resource-admin` reads its
  secrets.
- The annotations the chat reads are under `la-fabrique.github.io` and checked when an agent is applied
  ([ADR 9](decisions/0009-annotation-keys-under-la-fabrique-github-io-without-the-former-prefix.md),
  [ADR 4](decisions/0004-an-agent-declares-its-opening-message-in-the-registry.md)).
- A company tool is a `CompanyTool` resource our package adds
  ([ADR 5](decisions/0005-a-company-tool-is-a-companytool-resource-of-the-agent-registry.md)); a requested one has no
  toolset ([ADR 6](decisions/0006-a-requested-company-tool-is-a-companytool-without-a-toolset.md)); the IT prepares
  them with `resource-admin` ([ADR 10](decisions/0010-resource-editor-and-resource-admin-are-the-rights-of-the-agent-registry.md)).

Scenarios: [prepare a company tool](workspace.html#prepareACompanyTool),
[request a tool](workspace.html#requestATool), [publish an agent](workspace.html#publishAnAgent).

### Origin of the decisions

The registry was first built inside Agent Factory and Agent Chat. Each decision here carries the part of an earlier
one that concerns the registry; the others stay in their repositories.

| Here | Agent Factory | Agent Chat |
|---|---|---|
| ADR 1 | ADR 6 (the registry is a catalog), ADR 18 (Go where agentregistry imposes it) | ADR 2 |
| ADR 2 | ADR 8 | |
| ADR 3, ADR 9 | ADR 11 | ADR 4 (authentication modes) |
| ADR 4 | | ADR 12 |
| ADR 5 | ADR 3 | |
| ADR 6 | ADR 12 | |
| ADR 7, ADR 10 | ADR 26 | |

## Hypotheses to confirm

None for now. That the registry stores and serves a kind our package adds, with our access rules on it, is checked by
the integration tests (`packages/registry-api/internal/integration`).

## Out of scope

- Running agents: the agent deployers do it, and declare them here.
- Filtering company tools by team: every signed-in caller reads them; the factory keeps those of the creator's teams.

## Accepted risks

None for now.

## Open points

- **P1.** The chat reaches each agent at the address of its deployment, plain http: how does the chat get an https
  address for the agent outside development
  ([ADR 1](decisions/0001-agentregistry-embedded-in-our-go-build.md))?
- **P2.** How a person of the IT gets a token for the agent registry outside development, where the password grant of
  the `company-tools-cli` client is not acceptable
  ([ADR 10](decisions/0010-resource-editor-and-resource-admin-are-the-rights-of-the-agent-registry.md)).
- **P3.** The registry does not refuse yet a `CompanyTool` that names a variable already named by another one
  ([ADR 5](decisions/0005-a-company-tool-is-a-companytool-resource-of-the-agent-registry.md)).

## Glossary

| Term | Meaning |
|---|---|
| Agent registry | Lists the agents and the company tools; runs no agent. |
| Company tool | A tool an agent may use, prepared by the IT for some teams: a `CompanyTool` of the agent registry. |
| Requested company tool | A `CompanyTool` without a toolset, labelled with its state, waiting to be prepared by the IT. |
| External runtime | The registry's runtime that starts nothing and publishes the address a deployment gives. |
| Group | A team of the company, a group of the identity provider: says which agents and company tools concern a person. |
| Role | A right on the platform, a role of the identity provider named `<entity>-<level>`; a service holds a role of its own. An agent may also name roles in its visibility. |
| Visibility | Who sees an agent in the catalog: its annotations `groups` and `roles`. Gives no right. |
| Audience | Only the `aud` of an OAuth 2.0 token: whom the token is meant for, such as `agent-registry`. Never who sees an agent. |
| Resource | Anything the agent registry stores: an agent, a deployment, an MCP server, a company tool… |
