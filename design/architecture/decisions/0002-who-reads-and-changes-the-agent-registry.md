---
status: accepted
date: 2026-12-17
elements: [registryApi, identityProvider, agentChat, agentFactory, agentDeployer, it]
supersedes: null
superseded-by: null
---
# 0002. Who reads and changes the agent registry: a token, rights by role, visibility by group and role

## Context

The chat is the company's: it offers every agent of the registry, whoever declared it. On an open registry, anyone on
the network could see, declare or delete an agent. Callers are people (through the chat, or the IT preparing the
company tools) and services (the factory, the agent deployers).

The company has its own identity provider; it is not always Keycloak. Groups and roles have no standard claim: each
provider names them its own way (`groups`, `realm_access.roles`, a URL…).

A group could also carry a platform right, such as who sees the factory's assistant: nothing then told a right from a
team.

## Options considered

1. **Keep the registry open, filter in the chat.** − Any caller sees, declares and deletes every agent.
2. **The registry checks a token on every call** and filters what each caller sees. + One rule, wherever the call
   comes from. − Every caller, scripts and tests included, needs a token.

For the identity provider:

- **Keycloak only.** − The registry cannot be installed where the provider is another product.
- **OpenID Connect discovery, and a variable for the name of each claim.** + The issuer is enough to find the keys.
- **Fixed claims `groups` and `roles`, or Keycloak's as defaults.** − A mapper for most providers, or a default tied to
  one product.

For the rights:

- **Rights as groups.** − Rights and teams mixed; each new right adds a group the company must not touch.
- **One right per kind** (agents, MCP servers, company tools…). − A role per kind, none needed yet.
- **Two roles: one to change every kind, one more for the secrets.** − The IT may change the agents too.

For the services: **the person's token** lets the registry know who published, but the factory's calls do not always
carry one; **a client of their own** works for every call.

## Decision

Option 2, with discovery and named claims, and two roles.

**Token.** Every call carries a token of the company's identity provider, any that follows OpenID Connect (issuer
`AGENT_REGISTRY_OIDC_ISSUER`, audience `AGENT_REGISTRY_OIDC_AUDIENCE`, `agent-registry` by default). The registry
finds the keys through discovery (`jwks_uri` of `<issuer>/.well-known/openid-configuration`), read when the first
token arrives, once for all the calls that wait for it; a failed discovery answers 401, is logged with its reason and
asked again 5 s later. A token signed with any asymmetric algorithm (RS, ES, PS, EdDSA) is accepted: the discovery
lists the algorithms of ID tokens only. Two variables name the claims, each a name or a path separated by dots:

| Variable | Default | Read as |
|---|---|---|
| `AGENT_REGISTRY_OIDC_GROUPS_CLAIM` | `groups` | the caller's groups |
| `AGENT_REGISTRY_OIDC_ROLES_CLAIM` | `roles` | the caller's roles |

Each claim is a list of names, or a single name as a string; another shape answers 401. The registry logs the claim
names at start and warns, once per claim, when a valid token does not carry it.

**Rights.** A **role** of the identity provider says what its holder may do on the platform; the platform sets the
list. A **group** says which team of the company a person belongs to; the company sets the list. A person's role is
named `<entity>-<level>` (entity: agent, resource, platform; level: viewer, editor, admin, each holding the one
below); a service holds a role of its own, such as `agent-publisher`. In the registry, `resource` names any resource
it stores. The registry reads two rights:

- `resource-editor` applies and deletes every resource and sees every agent;
- `resource-admin` holds the rights of `resource-editor` and reads the secrets. The registry grants them itself: not
  every identity provider nests a role in another.

Anyone else signed in only reads.

**Visibility.** An `Agent`, and its `Deployment`, are listed and read only by those it is visible to: its annotations
`la-fabrique.github.io/groups` (without it, everyone) and `la-fabrique.github.io/roles` (with it, only a holder of one
of them), comma-separated. An annotation that names none is refused rather than read as "everyone" or "no one". A
hidden agent answers "not found". The visibility gives no right.

**Callers.** The chat exchanges the person's token for the `agent-registry` scope (standard token exchange). The
factory and the agent deployer each get a token of their own client, holding `resource-editor` (in the provider, their
`agent-publisher` role may hold it), by client credentials. The IT uses the person's token, with `resource-admin`.

```
chat ──person's token ─exchange─▶ identity provider ──token (groups: human-resources)──▶ chat
chat ──GET /v0/deployments──▶ registry ──▶ only the agents visible to human-resources or to everyone
deployer (resource-editor) ──apply Agent leave + Deployment──▶ registry ──▶ accepted
deployer (resource-editor) ──GET /v0/secrets────────────────▶ registry ──▶ 403
Jean (resource-admin) ──apply CompanyTool──▶ registry ──GET /.well-known/openid-configuration──▶ provider
Marie (no role) ──GET /v0/agents/leave-v2 (roles: beta-tester)──▶ registry ──▶ 404
```

## Consequences

- An identity provider must provide discovery, signed tokens for the registry's audience, and the groups and the
  roles of the caller as lists of names; the role names the registry reads stay `resource-editor` and
  `resource-admin`.
- Behind Keycloak, an installation sets `AGENT_REGISTRY_OIDC_ROLES_CLAIM=realm_access.roles`: without it nobody holds
  a role there, and nothing can be written.
- While the identity provider is down, a valid token answers 401 like a wrong one: agentregistry gives no way to
  answer otherwise.
- The registry does not know which person published an agent: a service declares it in its own name.
- The IT may change the agents and read the secrets. A right per kind is a later decision.
- How a person of the IT gets a token outside development is open ([P2](../README.md#open-points)).
- The model shows the registry, the chat, the factory, the deployer and the IT reaching the identity provider.
