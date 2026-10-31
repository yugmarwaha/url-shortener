---
name: record-results
description: Write every measured number to docs/RESULTS.md right after measuring
---

# Record results

- After every load test, benchmark, or measurement, add an entry to `docs/RESULTS.md` using its template. Do it before anything else.
- Record the commit hash, the scenario, and every number the template asks for. Write "not measured" rather than leaving a field out.
- Never edit or delete an old entry. A rerun is a new entry.
- Only write numbers that a tool printed. Never estimate or round in a way the output doesn't support.
- `docs/RESULTS.md` is tracked in git so the numbers survive deleting the local copy. Commit each new entry on its own.
