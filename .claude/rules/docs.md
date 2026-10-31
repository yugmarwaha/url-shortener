---
name: docs
description: Keep READMEs, the glossary, and ADRs in step with the code; write them with the technical-writing skill
---

# Docs

- Write every technical doc with the `technical-writing` skill, which applies `unslop`. This covers READMEs, ADRs, the glossary, and commit messages.
- Every folder with code or docs has a `README.md` that lists its files, its API, and its tests. A new session reads these instead of opening the code.
- When a change adds, removes, or renames a file, function, route, config variable, or table, update the `README.md` of that folder in the same commit.
- Update the root `README.md` when the API, config, run steps, layout, or milestone status changes.
- Add each new technical term to `docs/GLOSSARY.md` the first time it appears.
- Record each new design decision as an ADR in `docs/decisions/` and add it to that folder's `README.md`. Never rewrite an accepted ADR. Write a new one that replaces it.
- Before proposing commits, check every README you touched against the code. Each name and number in it must be true at that commit.
