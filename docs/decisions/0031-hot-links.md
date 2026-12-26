# 0031. Keep immutable destinations in memory

Accepted. Extends ADR 0008.

Every Redis hit still crosses the network. Keep 32,768 positive results for up to one minute per process. Index by ID modulo the table size and compare the whole ID on every read. An atomic pointer publishes a complete entry. Collisions evict one entry and never change its destination. The URL payload alone can reach 64 MiB per process.

Only successful resolutions populate the table. Never store negative results here. This relies on immutable, never reused IDs. Revisit it before adding edits or deletes. Restart processes if restoring a different database. After Redis recovers, local hits can delay Redis repopulation.
