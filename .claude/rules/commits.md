---
name: commits
description: One commit per logical change, with a short imperative message
---

# Commits

- One commit does one thing. If the message needs "and", split it.
- Build a feature in steps, one commit each: schema, then service, then route, then tests.
- Keep refactors, formatting, and dependency bumps in their own commits. Never mix them with a behavior change.
- Each commit leaves the project building and its tests passing.
- Write one line in the imperative, under 60 characters, saying what changed: "Add Redis cache for redirects", "Fix off-by-one in base62 encoder". No body unless the reason is not obvious from the diff.
- Ask the user before you commit.
