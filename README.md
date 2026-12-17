# Agent Registry

The catalog that says which AI agents your company has, where they answer and who may see them. Self-hosted,
open-source, behind your own OpenID Connect identity provider.

- **Agents.** Whoever runs an agent declares it once, with the address it answers at. Each person sees only the
  agents meant for their teams and roles.
- **Company tools.** The IT declares the tools an agent may be built with, such as an MCP server.
- **A catalog, not a runtime.** The registry runs no agent: it is
  [agentregistry](https://github.com/agentregistry-dev/agentregistry), extended through its extension points.

Part of [La Fabrique](https://github.com/la-fabrique), with [Agent Chat](https://github.com/la-fabrique/agent-chat)
and [Agent Factory](https://github.com/la-fabrique/agent-factory). In development, not production-ready yet.

## Quick start

```sh
docker run -p 8080:8080 \
  -e AGENT_REGISTRY_DATABASE_URL=postgres://… \
  -e AGENT_REGISTRY_OIDC_ISSUER=https://… \
  -e AGENT_REGISTRY_OIDC_ROLES_CLAIM=roles \
  ghcr.io/la-fabrique/agent-registry/registry-api:main
```

`AGENT_REGISTRY_OIDC_ROLES_CLAIM` names the claim the tokens list the caller's roles in: `roles` by default,
`realm_access.roles` behind Keycloak. With a wrong name nobody holds a role, and nothing can be written.

Website: [la-fabrique.github.io/agent-registry](https://la-fabrique.github.io/agent-registry/). Developer
documentation: [docs/development.md](docs/development.md).

## License

Apache-2.0.
