# 0028. Check the database before rejecting a new link

Accepted. Changes the server's max-ID shortcut from ADR 0025.

A peer can receive a redirect before its next one-second refresh. With `WithReplicas`, a higher ID triggers a fresh maximum query. An ID still above that maximum never enters the cache. This trades an indexed query per random valid-format guess for immediate visibility, even if Redis is down. Keep the peer limiter enabled.

Publish committed creates to Redis and use SET NX for negative entries so a delayed miss cannot overwrite a published URL. A Redis write failure cannot roll back a create. A preexisting negative for an uncommitted sequence gap could survive a failed publication for up to 60 seconds. All replicas need the same primary, Redis database, key and public base URL.
