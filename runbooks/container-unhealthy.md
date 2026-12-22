---
name: container-unhealthy
description: A Docker container keeps restarting or fails its health check.
severity: warning
---

## Symptoms

`docker ps` shows the container as `Restarting` or `(unhealthy)`.

## Likely causes

1. The process inside exits on start (bad configuration, missing environment variable, port in use).
2. The health check command is wrong or too strict for the start-up time.
3. A dependency it needs (database, network) is not available.

## Checks

```sh
docker ps --all --format json
docker inspect <container>                 # State, Health.Log, RestartCount, Config.Healthcheck
docker logs --tail 100 <container>
```

## Fixes

| Cause | Fix | Class |
| --- | --- | --- |
| bad configuration | fix the environment or compose file, then `docker compose up -d <service>` | Change, run by you |
| health check too strict | raise its interval, retries or start period in the compose file, then `docker compose up -d <service>` | Change, run by you |
| stuck after a fixed dependency | `docker restart <container>` | Change |

Podtalk v1 cannot run `docker compose`, because the Docker Engine API has no Compose endpoint. For the first two fixes, Podtalk explains the change and shows the command, and you run it yourself.

## Verify

```sh
docker ps --filter name=<container> --format json    # Up, healthy, restart count stable
```
