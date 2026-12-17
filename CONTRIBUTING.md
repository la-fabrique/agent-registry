# Contributing

1. Read [docs/development.md](docs/development.md) and the architecture in `design/architecture/`.
2. Before opening a pull request: `npm run check`, then `npm run stack:verify` when the change touches the behaviour of the
   registry.
3. Everything is written in English: code, comments, commits, documentation and `design/`.
4. Commits follow [Conventional Commits](https://www.conventionalcommits.org/).
5. A comment says *why* (a constraint, a non-obvious choice), never what the code already shows.
6. agentregistry is extended only through its extension points (`types.AppOptions`), never patched in place; a change
   it lacks goes to its fork, pinned by the `replace` of `go.mod`.
7. A decision that changes the architecture gets an ADR in `design/architecture/decisions/`.

By contributing, you agree that your contribution is licensed under Apache-2.0.
