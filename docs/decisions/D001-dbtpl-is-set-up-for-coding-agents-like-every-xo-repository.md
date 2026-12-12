# D001. dbtpl is set up for coding agents like every xo repository

Status: Decided.

The maintainers decided on 2026-12-12 to set dbtpl up for coding agents the
way dbmeta D110 sets up every repository in the `xo` namespace.

- `AGENTS.md` holds the rules for an agent, and opens with the three standing
  rules.
- `CLAUDE.md` holds one line, `@AGENTS.md`, and is a file and not a link.
  `TestClaudeImportsAgents` checks it.
- `CONTRIBUTING.md` holds the commands that install the agent skills.
- `simple-english` and `go-pedantry` are copied into `.agents/skills` and
  `.claude/skills`, and `skills-lock.json` names their source.
  `TestSkillsAreCopies` fails on a link and on two copies that differ.
- The root holds four documents, and everything else is in `docs/`.
  `TestTheRootHoldsFourDocuments` checks it.
- The decisions are one file each in `docs/decisions`, with an index, as
  dbmeta D111 sets out for a project of this size.

No document names a maintainer. A rule says "a maintainer" or "the
maintainers".
