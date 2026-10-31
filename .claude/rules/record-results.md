---
name: record-results
description: Write every measured number to the Notion results page right after measuring
---

# Record results

- Results live in Notion, not in git: the page "URL Shortener: Results" under Applications (page ID `40a13000-e5f8-817c-93ba-f0a95280eeef`).
- After every load test, benchmark, or measurement, add an entry to that page using its template. Do it before anything else.
- Record the commit hash, the scenario, and every number the template asks for. Write "not measured" rather than leaving a field out.
- Never edit or delete an old entry. A rerun is a new entry.
- Only write numbers that a tool printed. Never estimate or round in a way the output doesn't support.
- Never write results to a file in this repo.
