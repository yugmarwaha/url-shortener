---
name: record-results
description: Keep the Notion project page current and write every measured number to it right after measuring
---

# Record results

The Notion page "URL Shortener: Project and Results" under Applications (page ID `40a13000-e5f8-817c-93ba-f0a95280eeef`) is the source for resume points. Someone must be able to write them from that page alone, without reading the code.

## Results

- After every load test, benchmark, or measurement, add an entry under "Entries" using the page's template. Do it before anything else.
- Record the commit hash, the scenario, and every number the template asks for. Write "not measured" rather than leaving a field out.
- Never edit or delete an old entry. A rerun is a new entry.
- Only write numbers that a tool printed. Never estimate or round in a way the output doesn't support.
- Never write results to a file in this repo.

## Project overview

- Keep these sections current: Project summary, Stack, Architecture, Milestones, Key design decisions and why, Engineering practices, Problems found and fixed, and Skills shown.
- Update them when a milestone finishes, a design decision is added or changed, the stack changes, or a bug worth telling in an interview is found and fixed.
- Recount the numbers in Project summary (lines of Go, tests, ADRs, commits, glossary terms) with commands, not by estimate.
- Write these sections with the `technical-writing` skill.
