---
status: accepted
date: 2026-12-11
elements: [registryApi, agentFactory, it]
supersedes: null
superseded-by: null
---
# 0006. A requested company tool is a `CompanyTool` without a toolset

## Context

When no company tool serves an agent's need, the factory records a tool request. Anyone moves the request along
(requested, being built, refused, requested again); the tool is built outside the platform and prepared by the IT once
it can be reached.

Company tools are `CompanyTool` resources ([ADR 5](0005-a-company-tool-is-a-companytool-resource-of-the-agent-registry.md)),
a kind our package adds and validates itself. A resource of the registry has no lifecycle field and no publish flag:
it exists or is deleted. Its labels are indexed and filter the list (`?labels=k=v`); its annotations are free-form and
returned, not filtered.

## Options considered

1. **The `CompanyTool` itself, without a toolset, with a state label.** + One resource from the request to the
   prepared company tool, under the same name; our kind requires a description. − A resource that is not usable yet
   sits among the company tools: the catalogue has to leave it out.
2. **A kind of its own for the requests.** + The catalogue only holds usable company tools. − Two kinds for one
   company tool: preparing it deletes a resource and creates another, kept in step by hand.
3. **An `MCPServer` without a URL, with a state label.** + No code in the registry. − Relies on the registry
   accepting an empty `spec.source`, which is not a documented rule.
4. **Requests kept by the factory.** − A second store for what is a tool; the IT does not see requests where it
   declares its company tools.

## Decision

Option 1. A requested company tool is a `CompanyTool` with no `spec.toolset`, and:

- `spec.title` (optional) and `spec.description`: what the company tool must do;
- the label `la-fabrique.github.io/tool-state`: `requested`, `being-built` or `refused`;
- the annotation `la-fabrique.github.io/needed-by`: the names of the agents waiting for it, comma-separated.

The factory writes these resources, never a toolset. The IT prepares the company tool by applying the same
`CompanyTool` with its toolset and its groups, without the state label.

```
factory ──apply CompanyTool payroll-data, no toolset, tool-state=requested──▶ agent registry
factory ──apply (read, change, write)──────────────────────────────────────▶ agent registry
IT ──apply CompanyTool payroll-data, toolset + groups, no state label──────▶ agent registry
```

## Consequences

- Applying replaces the whole resource: the factory reads, changes and writes back, so that the description, the
  state and the waiting agents are not lost.
- The catalogue leaves out any `CompanyTool` with a state label, even with a toolset.
- A request names no team: the IT chooses the groups when it prepares the company tool.
