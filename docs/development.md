# Development

The agent registry is [agentregistry](https://github.com/agentregistry-dev/agentregistry) embedded as a Go library and
started with the extensions the platform needs: OpenID Connect authentication, visibility by group and role, the
`CompanyTool` kind, the `External` runtime and the checks of the annotations the chat reads. Architecture:
`design/architecture/` ([model](../design/architecture/workspace.html), [decisions](../design/architecture/decisions/)).

## Layout

| Package | Content |
|---|---|
| `packages/registry-api` | the registry (Go module, archetype `go-service`): `cmd/registry-api` and `internal/`, detailed below |
| `packages/iam-keycloak` | development Keycloak image and realm `agents`, standing in for the company's identity provider |
| `packages/landing` | public website (static HTML, published on GitHub Pages by `.github/workflows/landing.yml`) |

In `packages/registry-api`:

| Path | Content |
|---|---|
| `cmd/registry-api/main.go` | starts agentregistry with our extensions (`registry.App`, `types.AppOptions`); `registry-api healthcheck <host:port>` is the container healthcheck (the image has no shell) |
| `internal/access` | OpenID Connect authentication, per-kind authorizers, list filters by group and role, normalisation of the `groups` and `roles` annotations |
| `internal/agentauth` | checks `la-fabrique.github.io/auth` and `audience`; refuses the former `ai-build.dev/` prefix |
| `internal/opening` | checks `la-fabrique.github.io/opening-message` |
| `internal/companytool` | the `CompanyTool` kind, its table `fabrique.company_tools` (migrations embedded) and its routes |
| `internal/external` | the `External` runtime: runs nothing, publishes the address a deployment gives |
| `internal/integration` | integration tests (build tag `integration`) against the running stack |

agentregistry comes from the fork `github.com/deka/agentregistry` (AG-UI endpoints on agents, extension points of
`AppOptions`), pinned to a commit by the `replace` of `go.mod`.

## Commands

| Command | Effect |
|---|---|
| `npm run stack:up` | registry, PostgreSQL and Keycloak, all in memory: registry on http://localhost:12122, Keycloak on http://localhost:8180 (`AGENT_REGISTRY_PORT`, `KEYCLOAK_PORT` move the host ports) |
| `npm run stack:down` | stops and removes the stack |
| `npm run check [-- <package>]` | for each Go package: gofmt, go vet (integration tests included), unit tests, file layout and size |
| `npm run fix` | gofmt on every file |
| `npm test` | unit tests only |
| `npm run stack:verify [-- -run <regexp>]` | starts the stack if needed and runs the integration tests inside its network |
| `npm run ci:check`, `npm run ci:stack` | what the CI jobs `check` and `integration` run: the check, then the integration tests |
| `npm run landing:serve` | previews the public website on http://localhost:8090 |
| `npm run image:build` | builds the image `ghcr.io/la-fabrique/agent-registry/registry-api:dev` |
| `npm run adr:compact [-- --apply]` | ADR compaction (skill `compact-adrs`) |
| `npm run worktree:merge -- <worktree>` | merges a worktree into main (skill `merge-worktree`) |

The integration tests run in a `golang` container of the Compose network (`compose.test.yml`), so that they reach
Keycloak at the address the registry knows. `go test -tags=integration ./internal/integration/...`, in
`packages/registry-api`, also works from the host against `npm run stack:up`: Keycloak issues every token for `http://keycloak:8180`, whatever address it is asked at.

## Configuration

| Variable | Read by | Meaning |
|---|---|---|
| `AGENT_REGISTRY_OIDC_ISSUER` | our package, required | issuer of the OpenID Connect identity provider whose tokens the registry accepts, written exactly as the provider names itself |
| `AGENT_REGISTRY_OIDC_AUDIENCE` | our package | audience a token must carry, `agent-registry` by default |
| `AGENT_REGISTRY_OIDC_GROUPS_CLAIM` | our package | claim that lists the caller's groups, `groups` by default |
| `AGENT_REGISTRY_OIDC_ROLES_CLAIM` | our package | claim that lists the caller's roles, `roles` by default |
| `AGENT_REGISTRY_DATABASE_URL` | agentregistry and our package | PostgreSQL database; agentregistry migrates its tables, then ours (schema `fabrique`) |
| `AGENT_REGISTRY_SERVER_ADDRESS` | agentregistry | listen address, `:8080` in the `registry-api` Compose service |
| other `AGENT_REGISTRY_*` | agentregistry | see its `internal/registry/config` |

### Identity provider

Any OpenID Connect (OAuth 2.0) identity provider works when it provides:

- **discovery**: `<issuer>/.well-known/openid-configuration` gives `jwks_uri`, the address of the signing keys. The
  registry reads it when the first token arrives. While the provider does not answer (5 s at most), or names itself
  otherwise than the issuer (a trailing slash is enough), every call answers 401 and the registry logs the reason; it
  asks again 5 s after a failure;
- **signed tokens** (JWT) whose `iss` is the issuer and whose `aud` holds the audience, not expired, signed with an
  asymmetric algorithm (RS, ES, PS or EdDSA), whatever the discovery lists for ID tokens;
- **the groups claim**: the teams of the caller, a list of names;
- **the roles claim**: what the caller may do, a list of names among those of the platform (`agent-publisher`,
  `resource-admin`…). Without it nobody can write.

A claim is named as it appears in the token, or by a path separated by dots when it is nested
(`access.roles`); a name with an empty part (`access..roles`) stops the registry at start. A token without the claim
gives no group, or no role: the registry logs the claim names at start, and warns, once per claim, when a valid token
does not carry it. A claim holds a list of names, or a single name as a string, never split; any other shape answers 401.

The development stack sets `AGENT_REGISTRY_OIDC_ROLES_CLAIM=realm_access.roles` (`compose.dev.yml`): its provider
nests the roles.

## Who sees what (development realm `agents`)

Each person signs in with their username as password, through the public client `company-tools-cli` (password grant,
scope `agent-registry`); services use the client `agent-publisher` (secret `agent-publisher-dev-secret`, client
credentials, scope `agent-registry`).

```sh
curl -s localhost:8180/realms/agents/protocol/openid-connect/token -d grant_type=password \
  -d client_id=company-tools-cli -d username=marie -d password=marie -d scope=agent-registry | jq -r .access_token
```

| Caller | Group | Role | In the registry |
|---|---|---|---|
| `marie` | `human-resources` | none | reads the agents for everyone or for `human-resources` |
| `paul` | `human-resources` | `agent-editor` | as Marie, plus the agents reserved for `agent-editor` |
| `julie` | `sales` | `agent-editor` | the agents for everyone or `sales`, plus those reserved for `agent-editor` |
| `jean` | `it` | `resource-admin` | the agents for everyone or `it`; applies and deletes the company tools |
| `alice` | `it` | `platform-admin` | as Paul and Jean together (composite role); no right of its own in the registry |
| client `agent-publisher` | | `agent-publisher` | sees, applies and deletes everything, secrets included |

Rules:

- every call carries a valid token of the realm for the `agent-registry` audience, otherwise 401; its `groups` and
  `realm_access.roles` claims (client scope `agent-registry`) only give the caller's groups and roles;
- an `Agent`, and the `Deployment` of an agent, are listed and read only by a member of one of the groups of
  `la-fabrique.github.io/groups` (everyone without it) who, when the agent carries `la-fabrique.github.io/roles`, holds
  one of these roles; a hidden agent answers 404;
- applying and deleting need `agent-publisher` (403 otherwise; in `/v0/apply`, a `failed` result), except the
  `CompanyTool` resources, which `resource-admin` also applies and deletes;
- `Secret` resources are for `agent-publisher` only.

## Resources

The API is agentregistry's: `POST /v0/apply` (one document per call: a body of several documents applies only the
first; the answer is 200 even when the document is refused, see `results[].status`), and per kind `GET /v0/<kinds>`,
`GET|DELETE /v0/<kinds>/<name>/<tag>`. Our package adds the routes of `/v0/companytools`.

### Agents and their annotations

| Annotation | Checked when the agent is applied |
|---|---|
| `la-fabrique.github.io/groups` | comma-separated groups, blanks removed; naming none is refused |
| `la-fabrique.github.io/roles` | comma-separated roles, blanks removed; naming none is refused |
| `la-fabrique.github.io/auth` | `static` (token kept in the vault by whoever runs the agent) or `oidc` |
| `la-fabrique.github.io/audience` | required with `auth: oidc`, refused otherwise |
| `la-fabrique.github.io/opening-message` | the message the chat sends to open a conversation; empty is refused |
| `ai-build.dev/*` | the former prefix: refused, with the key to use instead |

Other annotations (`published-by`, `person-audience`…) are stored as they are and read by the callers.

### The `External` runtime

The registry runs no agent. A `Runtime` of `spec.type: External` turns a `Deployment`'s
`spec.runtimeConfig.host` and the agent's `spec.source.endpoints` into `status.runtime.endpoints`
(`http://<host>:<port><path>`) and marks it `Ready`. Without a host it is `MissingHost`; without an endpoint that has
a port, `NoEndpoint`.

```yaml
apiVersion: ar.dev/v1alpha1
kind: Runtime
metadata: {name: external}
spec: {type: External}
---
apiVersion: ar.dev/v1alpha1
kind: Deployment
metadata: {name: leave}
spec:
  targetRef: {kind: Agent, name: leave}
  runtimeRef: {kind: Runtime, name: external}
  runtimeConfig: {host: leave}
```

### Company tools

A `CompanyTool` is a tool the IT prepares for some teams (table `fabrique.company_tools`):

| Field | Meaning |
|---|---|
| `spec.description` | required: what the tool does |
| `spec.title` | required when a toolset is given |
| `spec.toolset` | one Docker Agent toolset, kept as written; `type` required |
| annotation `la-fabrique.github.io/groups` | the teams that may build an agent with it, read by the factory |
| label `la-fabrique.github.io/tool-state` | `requested`, `being-built` or `refused`: a requested tool, without a toolset |
| annotation `la-fabrique.github.io/needed-by` | the agents waiting for a requested tool |

The registry does not filter the company tools by group: every signed-in caller reads them, the factory keeps those of
the creator's teams.

## Callers

| Caller | Token | Calls |
|---|---|---|
| [Agent Chat](https://github.com/la-fabrique/agent-chat) | the person's, exchanged for the `agent-registry` scope | reads the ready deployments and the agents |
| [Agent Factory](https://github.com/la-fabrique/agent-factory) (factory-api) | its client, `agent-publisher` | reads the company tools and the published agents, applies the requested tools |
| the agent deployer | its client, `agent-publisher` | applies and deletes the `Agent` and `Deployment` of each published agent |
| the IT | the person's, `resource-admin` | applies and deletes the company tools |
