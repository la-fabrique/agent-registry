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
| `internal/agentauth` | checks `la-fabrique.github.io/auth` and `audience` |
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
- **the roles claim**: the roles of the caller, a list of names. `resource-editor` and `resource-admin` are rights
  in the registry, without them nobody can write; any role may also be named by an agent to say who sees it.

A claim is named as it appears in the token, or by a path separated by dots when it is nested
(`access.roles`); a name with an empty part (`access..roles`) stops the registry at start. A token without the claim
gives no group, or no role: the registry logs the claim names at start, and warns, once per claim, when a valid token
does not carry it. A claim holds a list of names, or a single name as a string, never split; any other shape answers 401.

The development stack sets `AGENT_REGISTRY_OIDC_ROLES_CLAIM=realm_access.roles` (`compose.dev.yml`): its provider
nests the roles.

## Who sees what

Every call carries a valid token for the `agent-registry` audience, otherwise 401. Two things then decide: the
caller's **right**, a role the registry knows, and the **visibility** of each agent, its annotations. *Audience*
always means the `aud` of an OAuth 2.0 token, never who sees an agent.

### Rights

| Caller's role | Agents and their deployments | Other resources (company tools, MCP servers, runtimes…) | Secrets |
|---|---|---|---|
| none of the two | reads those visible to them | reads | no |
| `resource-editor` | reads, applies and deletes all | reads, applies and deletes | no |
| `resource-admin` | reads, applies and deletes all | reads, applies and deletes | reads, applies and deletes |

A change without the right answers 403 (in `/v0/apply`, a `failed` result). `resource-admin` holds the rights of
`resource-editor` even when the identity provider does not nest one role in the other.

### Visibility of an agent

| Annotation of the agent | Without it | With it |
|---|---|---|
| `la-fabrique.github.io/groups` | everyone | only a member of one of these groups |
| `la-fabrique.github.io/roles` | no restriction | only a holder of one of these roles |

When the agent carries both, the caller must pass both. An agent not visible to the caller is left out of the
lists and answers 404, so that its name is not disclosed. These annotations give no right: any role may be named, and
the registry does not need to know it.

### Development accounts (realm `agents`)

| Caller | Group | Role | `welcome` (everyone) | `leave` (`human-resources`) | `leave-v2` (role `beta-tester-example-visibility`) |
|---|---|---|---|---|---|
| `marie` | `human-resources` | none | sees | sees | does not see |
| `paul` | `human-resources` | `beta-tester-example-visibility` | sees | sees | sees |
| `julie` | `sales` | `beta-tester-example-visibility` | sees | does not see | sees |
| `jean` | `it` | `resource-admin` | sees | sees | sees |
| client `agent-deployer` | | `resource-editor` | sees | sees | sees |

`beta-tester-example-visibility` is only an example of a role naming who sees an agent; `resource-editor` and `resource-admin` are the
names the registry reads.

A person signs in with their username as password, through the public client `company-tools-cli` (password grant);
a service, through the client `agent-deployer` (secret `agent-deployer-dev-secret`, client credentials). Both ask for
the scope `agent-registry`, which puts `aud: agent-registry` in the token:

```sh
curl -s localhost:8180/realms/agents/protocol/openid-connect/token -d grant_type=password \
  -d client_id=company-tools-cli -d username=marie -d password=marie -d scope=agent-registry | jq -r .access_token
```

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

Other annotations are stored as they are.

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
| annotation `la-fabrique.github.io/groups` | the teams the tool is for |
| label `la-fabrique.github.io/tool-state` | `requested`, `being-built` or `refused`: a requested tool, without a toolset |
| annotation `la-fabrique.github.io/needed-by` | the agents waiting for a requested tool |

The registry does not filter the company tools by group: every signed-in caller reads them.

## Callers

| Caller | Token | Calls |
|---|---|---|
| [Agent Chat](https://github.com/la-fabrique/agent-chat) | the person's, for the `agent-registry` audience | reads the ready deployments and the agents |
| a service that publishes agents (Agent Factory, an agent deployer) | its own, with `resource-editor` | applies and deletes agents, deployments and company tools |
| the IT | the person's, with `resource-admin` | prepares the company tools |
