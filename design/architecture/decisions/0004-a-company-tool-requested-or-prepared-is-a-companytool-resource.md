---
status: accepted
date: 2026-12-11
elements: [registryApi, registryDb, it, agentFactory]
supersedes: null
superseded-by: null
---
# 0004. A company tool, requested or prepared, is a `CompanyTool` resource of the agent registry

## Context

A produced agent must use only what the company has validated; declaring it is the company's job, the factory only
reads it. What a creator gives their agent is a company tool:

- any Docker Agent toolset an autonomous agent can use (an API, an OpenAPI description, an MCP server, a command-line
  program);
- prepared by the IT for some teams: Paul, of the HR team, builds with "Leave balances", never with "Payroll data",
  kept for the payroll managers;
- with access (a key, an address) that neither the creator nor the assistant ever handles.

When no company tool serves an agent's need, the factory records a tool request. Anyone moves the request along
(requested, being built, refused, requested again); the tool is built outside the platform and prepared by the IT once
it can be reached.

agentregistry's native `MCPServer` only describes a remote server or a package, and every signed-in user reads all of
them. The registry lets a program built on it add a kind of resource (`RegisterKind`), applied through
`POST /v0/apply`. A resource has no lifecycle field: it exists or is deleted. Its labels are indexed and filter the
list (`?labels=k=v`); its annotations are free-form.

## Options considered

1. **A `CompanyTool` kind added by our package; a request is a `CompanyTool` without a toolset, with a state label.**
   + One registry for agents and company tools, one resource from the request to the prepared tool, under the same
   name. − Go code in our package; a resource not usable yet sits among the company tools, and the catalogue has to
   leave it out.
2. **The native `MCPServer`, as is or stretched with annotations.** − MCP servers only; its validation requires a
   remote or a package, and an empty `spec.source` is not a documented rule.
3. **A kind of its own for the requests.** − Two kinds for one company tool: preparing it deletes a resource and
   creates another.
4. **Company tools or requests kept by the factory.** − A store and a write API to build there; the IT does not see
   requests where it declares its company tools.
5. **A separate registry or a product of the market**, such as an MCP gateway. − A second system to deploy, secure and
   keep in sync; MCP only; its own users and teams next to the identity provider.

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

A requested company tool has no `spec.toolset`, and:

- the label `la-fabrique.github.io/tool-state`: `requested`, `being-built` or `refused`;
- the annotation `la-fabrique.github.io/needed-by`: the names of the agents waiting for it, comma-separated.

The factory writes requests, never a toolset. The IT prepares the company tool by applying the same `CompanyTool` with
its toolset and its groups, without the state label.

```
factory ──apply CompanyTool payroll-data, no toolset, tool-state=requested──▶ agent registry
IT ──apply CompanyTool payroll-data, toolset + groups, no state label──────▶ agent registry
     groups: payroll-managers · toolset: api, ${env.PAYROLL_KEY_RO}
factory ──GET /v0/companytools──▶ agent registry ──▶ keeps those of Paul's teams, without a state label
```

## Consequences

- agentregistry wires its generic routes only for its built-in kinds: our package serves `/v0/companytools` itself.
- Every signed-in caller reads the company tools; the factory keeps those of the creator's teams.
- Applying replaces the whole resource: the factory reads, changes and writes back, so that the description, the
  state and the waiting agents are not lost.
- The catalogue leaves out any `CompanyTool` with a state label, even with a toolset.
- A request names no team: the IT chooses the groups when it prepares the company tool.
- Which agents use a company tool is computed by the factory from the definitions, not read from the registry.
- The refusal of a variable already named by another company tool is not enforced yet
  ([P3](../README.md#open-points)).
- The model shows the IT declaring company tools in the agent registry, and the factory reading them.
