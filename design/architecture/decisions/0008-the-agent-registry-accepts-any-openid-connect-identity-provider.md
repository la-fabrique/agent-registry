---
status: accepted
date: 2026-12-17
elements: [registryApi, identityProvider]
supersedes: null
superseded-by: null
---
# 0008. The agent registry accepts the tokens of any OpenID Connect identity provider

## Context

The registry checks a token on every call ([ADR 2](0002-the-agent-registry-requires-a-keycloak-token.md)) and reads
the caller's groups and roles in it ([ADR 7](0007-a-role-gives-a-right-a-group-names-a-team.md)). Two things tied it
to Keycloak: the keys were read at `<issuer>/protocol/openid-connect/certs`, and the roles in `realm_access.roles`.
A company whose identity provider is another product got 401 on every call, or tokens that hold no role. Keycloak is
only the provider of the development stack.

This decision replaces two statements, and leaves the rest of both decisions as it is:

- in [ADR 2](0002-the-agent-registry-requires-a-keycloak-token.md), "the registry checks a Keycloak token on every
  call": now a token of any OpenID Connect identity provider;
- in [ADR 7](0007-a-role-gives-a-right-a-group-names-a-team.md), "the tokens for the `agent-registry` audience must
  carry the realm roles (`realm_access.roles`)": now the claim an installation names.

## Options considered

- **Stay with Keycloak only**: nothing to change, but the registry cannot be installed where the identity provider is
  another product.
- **A variable for the address of the keys**: works without discovery, but each installation must find and copy an
  address the provider already publishes.
- **OpenID Connect discovery, and a variable for the name of each claim**: the issuer is enough to find the keys;
  groups and roles have no standard claim, so their names are configuration.
- **Fixed claims `groups` and `roles`**: no variable, but every provider that names them otherwise needs a mapper.
- **Keycloak's claims as defaults**: nothing to set behind Keycloak, but the registry would keep a default tied to
  one product.

## Decision

The registry finds the keys through OpenID Connect discovery: `jwks_uri` of
`<issuer>/.well-known/openid-configuration`, read when the first token arrives, once for all the calls that wait for
it. A failed discovery answers 401, is logged with its reason, and is asked again 5 s later, not on every call. A
token is accepted when it is signed with any asymmetric algorithm (RS, ES, PS, EdDSA): the discovery lists the
algorithms of ID tokens only, and the registry checks access tokens. Two variables name the claims, each a claim name
or a path separated by dots:

| Variable | Default | Read as |
|---|---|---|
| `AGENT_REGISTRY_OIDC_GROUPS_CLAIM` | `groups` | the caller's groups |
| `AGENT_REGISTRY_OIDC_ROLES_CLAIM` | `roles` | the caller's roles |

Each claim is a list of names, or a single name as a string; a claim of another shape answers 401 rather than giving
no name. The defaults are tied to no product: the development stack, behind Keycloak, sets
`AGENT_REGISTRY_OIDC_ROLES_CLAIM=realm_access.roles`. The registry logs the claim names at start and warns, once
per claim, when a valid token does not carry it.

```
registry (issuer https://login.example.com)
Jean ──apply CompanyTool, Bearer──▶ registry ──GET /.well-known/openid-configuration──▶ login.example.com
                                    registry ◀──jwks_uri: https://login.example.com/keys──
                                    registry ──GET /keys──▶ login.example.com
                                    token: "roles": ["resource-admin"] ──▶ accepted
```

## Consequences

- An identity provider must provide: discovery, signed tokens for the registry's audience, and the groups and the
  roles of the caller as lists of names; the role names (`agent-publisher`, `resource-admin`…) stay those of the
  platform.
- An installation behind Keycloak must set `AGENT_REGISTRY_OIDC_ROLES_CLAIM=realm_access.roles`: without it nobody
  holds a role there, and nothing can be written.
- While the identity provider is down, a valid token answers 401 like a wrong one: agentregistry gives no way to
  answer otherwise, and a caller cannot tell an outage from an expired token.
- The model shows an identity provider instead of Keycloak.
