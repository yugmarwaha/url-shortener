---
name: strategic-design
description: Program strategically, not tactically - invest in decisions that are hard to reverse
---

# Strategic design

- Spend design time on decisions that are hard to reverse: public URLs and short codes, HTTP status codes, the database schema, and module interfaces. Get these right before writing code that depends on them.
- Decide easy-to-reverse things quickly (library choice inside a module, TTL values, internal layout) and move on.
- Hide complexity behind small interfaces. A module should do a lot behind a few functions. Example: `encode(id) -> code` hides the scramble and base62 steps.
- Change the schema only through numbered migration files. Never edit tables by hand.
- Build no speculative features. Strategic means designing so a feature can be added later, not adding it now.
- When the fast option and the better option differ, say so and explain the trade-off before choosing.
