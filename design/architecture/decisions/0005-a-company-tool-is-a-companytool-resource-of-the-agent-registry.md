---
status: accepted
date: 2026-12-11
elements: [registryApi, registryDb, it, agentFactory]
supersedes: null
superseded-by: null
---
# 0005. A company tool is a `CompanyTool` resource of the agent registry

## Context

A produced agent must use only what the company has validated; declaring it is the company's job, the factory only
reads it. What a creator gives his agent is a company tool:

- any Docker Agent toolset an autonomous agent can use (an API, an OpenAPI description, an MCP server, a command-line
  program);
- prepared by the IT for some teams: Paul, of the HR team, builds with "Leave balances", never with "Payroll data",
  kept for the payroll managers;
- with access (a key, an address) that neither the creator nor the assistant ever handles.

agentregistry's native `MCPServer` only describes a remote server or a package, and every signed-in user reads all of
them. The registry lets a program built on it add a kind of resource (`RegisterKind`), applied through
`POST /v0/apply`.

## Options considered

1. **A `CompanyTool` kind added to the agent registry by our package.** + One registry for agents and company tools,
   with its versions, its apply API and the group annotation it already filters agents by; the IT declares a company
   tool by applying a file. − Go code in our package; an `Agent` cannot name a `CompanyTool`, so the registry does not
   know by itself which agent uses which company tool.
2. **The native `MCPServer`, as is or stretched with annotations.** + No new kind. − MCP servers only, or a resource
   called MCP server that holds an API or a command-line program; its validation requires a remote or a package.
3. **Company tools kept by the factory.** + The factory already checks definitions. − A store and a write API to
   build there.
4. **A separate registry or a product of the market**, such as an MCP gateway. − A second system to deploy, secure and
   keep in sync; MCP only; its own users and teams next to Keycloak.

## Decision

Option 1. A company tool is a `CompanyTool` of the agent registry, stored in a table of its own
(`fabrique.company_tools`, same shape as the registry's tagged kinds), migrated after agentregistry's tables:

- `metadata.name`: its stable identifier; `spec.title` and `spec.description`: what the creator and the assistant
  read; the description is required, the title too once a toolset is given;
- `spec.toolset`: one Docker Agent toolset, of any type (`type` required), which names each value it needs as
  `${env.NAME}`; the registry keeps it as written;
- the annotation `la-fabrique.github.io/groups`: the teams that may build an agent with it. They do not limit who uses
  the published agent, nor who reads the company tool in the registry.

A variable name belongs to one company tool only; the registry refuses a `CompanyTool` that names a variable of
another one.

```
IT ──apply CompanyTool leave-balances──▶ agent registry ──▶ fabrique.company_tools
     groups: human-resources · toolset: api, ${env.PAYROLL_KEY_RO}
factory ──GET /v0/companytools──▶ agent registry ──▶ keeps those of Paul's teams
```

## Consequences

- agentregistry wires its generic routes only for its built-in kinds: our package serves `/v0/companytools` itself.
- Every signed-in caller reads the company tools; the factory keeps those of the creator's teams.
- Which agents use a company tool is computed by the factory from the definitions, not read from the registry.
- The refusal of a variable already named by another company tool is not enforced yet
  ([P3](../README.md#open-points)).
- The model shows the IT declaring company tools in the agent registry, and the factory reading them.
