---
status: accepted
date: 2026-12-08
elements: [registryApi, agentChat]
supersedes: null
superseded-by: null
---
# 0004. An agent declares its opening message in the registry

## Context

An agent may want to greet the person before they write, in their language. AG-UI has no welcome message: an agent
only answers a run. Agent Chat starts such a first run itself, with a user message the agent declares; the person
never sees it.

## Options considered

1. **A welcome text shown by the chat.** + No run. − Static, not in the person's language, and the agent never
   knows it was said.
2. **A first run started by the chat with a user message the agent declares in the registry.** + Any AG-UI agent gets
   a normal run; the greeting is written by the agent. − The chat keeps a message the person never wrote.

## Decision

Option 2. The agent declares its opening message in the annotation `la-fabrique.github.io/opening-message`; the
registry's admission hook refuses an empty or blank one, so that the mistake is found when the agent is declared
rather than when the chat opens a conversation.

## Consequences

- The registry stores the message as any annotation; the chat decides whether an agent speaks first from its
  presence.
- An agent declares its opening message in any language it understands.
