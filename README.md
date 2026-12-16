# volkeep

> Label-driven Docker volume backup daemon, powered by [restic](https://github.com/restic/restic)

[![GitHub: Release](https://img.shields.io/github/v/release/deadnews/volkeep?logo=github&logoColor=white)](https://github.com/deadnews/volkeep/releases/latest)
[![Docker: ghcr](https://img.shields.io/badge/docker-gray.svg?logo=docker&logoColor=white)](https://github.com/deadnews/volkeep/pkgs/container/volkeep)
[![CI: Main](https://img.shields.io/github/actions/workflow/status/deadnews/volkeep/main.yml?branch=main&logo=github&logoColor=white&label=main)](https://github.com/deadnews/volkeep)
[![CI: Coverage](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/deadnews/volkeep/refs/heads/badges/coverage.json)](https://github.com/deadnews/volkeep)

**[Labels](#labels)** • **[Configuration](#configuration)** • **[Multi-host](#multi-host)** • **[Manual trigger](#manual-trigger)** • **[Databases](#databases)** • **[Deploy](#deploy)** • **[Restore](#restore)** • **[Monitoring](#monitoring)**

- Containers opt in via labels. At the scheduled time the daemon backs up
  their named volumes, optionally stopping the container for the duration
  or running a pre-backup command inside it.
- Backups land in a restic repository:
  a local Docker volume, S3, or an rclone remote.

## Labels

| Label                    | Default          | Purpose                                 |
| ------------------------ | ---------------- | --------------------------------------- |
| `volkeep.enable`         | required         | `true` to opt this container in         |
| `volkeep.stop`           | `false`          | Stop the container during backup        |
| `volkeep.exec-pre`       | —                | Pre-backup command run in the container |
| `volkeep.volumes`        | all named mounts | Comma-separated whitelist               |
| `volkeep.retention-days` | daemon default   | Daily snapshots to keep                 |

```yml
name: app

services:
  app:
    image: app
    volumes:
      - data:/data:rw
    labels:
      volkeep.enable: true
      volkeep.stop: true

volumes:
  data:
```

- Bind mounts and anonymous volumes are skipped.
- Snapshots are tagged with the full volume name.
- Stopped containers are backed up too.
  - With `volkeep.exec-pre`, their backup fails.

## Configuration

The daemon runs `restic` in a short-lived worker container named `volkeep-worker`.

| Env                      | Default         | Description                              |
| ------------------------ | --------------- | ---------------------------------------- |
| `VOLKEEP_SCHEDULE`       | required        | Daily fire time `HH:MM` (daemon TZ)      |
| `VOLKEEP_HOST`           | required        | Identifier for `restic snapshots --host` |
| `RESTIC_REPOSITORY`      | required        | Restic URI, or `volume:<name>` (local)   |
| `RESTIC_PASSWORD`        | required        | Restic repo password                     |
| `RESTIC_*`               | —               | Forwarded to workers (tuning)            |
| `AWS_*`                  | —               | Forwarded to workers (S3 backends)       |
| `RCLONE_*`               | —               | Forwarded to workers (rclone backends)   |
| `VOLKEEP_RETENTION_DAYS` | `5`             | Daily snapshots to keep                  |
| `VOLKEEP_MAX_AGE_DAYS`   | `0`             | Remove stale snapshots older than this   |
| `VOLKEEP_CHECK`          | `true`          | Verify repo integrity after each pass    |
| `VOLKEEP_JITTER`         | `0`             | Random pre-fire delay (e.g. `30m`)       |
| `VOLKEEP_RESTIC_IMAGE`   | `restic/restic` | Worker image                             |
| `DOCKER_HOST`            | local socket    | Override to reach a proxied daemon       |

`RESTIC_REPOSITORY` selects the repository:

- **Local** — `volume:<name>` uses a Docker named volume as the repo, backed by
  a bind mount or any driver via `driver_opts`.

- **Remote** — an S3 or rclone backend URI. \
  For `rclone` remotes, point `VOLKEEP_RESTIC_IMAGE` at an image bundling the
  `rclone` binary (e.g. `tofran/restic-rclone`) and configure it with
  `RCLONE_CONFIG_*`.

`VOLKEEP_RESTIC_IMAGE` is pulled once at daemon start.

For a remote repo, workers share a `volkeep-cache` Docker volume holding restic's
cache. The daemon creates it on first run. Deleting it costs one slower pass.

`RESTIC_PASSWORD` is fixed at repo init. Rotating it later locks you out of
existing snapshots. Use `restic key add` instead.

`VOLKEEP_MAX_AGE_DAYS` ages out manual snapshots and those of dropped volumes.
Volumes still opted in are left to retention, even while their backups fail.
`0` disables it.

## Multi-host

By design, each host runs its own daemon and repository.
To share a single S3 bucket:

- Give each host a distinct prefix: `s3:s3.host.com/bucket/<host>`.
- Set `VOLKEEP_JITTER` to spread concurrent fires.

## Manual trigger

Run a backup pass on demand:

```sh
docker kill -s SIGUSR1 volkeep
```

## Databases

A live database can be dumped instead of stopped:

- `volkeep.exec-pre` runs a command inside the container before its volumes
  are backed up. A non-zero exit skips the backup.
- `volkeep.volumes` must whitelist the volume receiving the dump.
- Wrap the command in `/bin/sh -c '...'` for redirection or variable expansion.

## Deploy

`volkeep` needs access to the Docker API. [`compose.dev.yml`](./compose.dev.yml)
wires it through a socket-proxy and shows the full stack.
The snippets below cover only `volkeep`'s own config.

Local:

```yml
name: volkeep

services:
  volkeep:
    image: ghcr.io/deadnews/volkeep
    container_name: volkeep
    environment:
      VOLKEEP_SCHEDULE: 03:00
      VOLKEEP_HOST: ${HOSTNAME:-web-1}
      RESTIC_REPOSITORY: volume:volkeep_backup
      RESTIC_PASSWORD: ${RESTIC_PASSWORD}

volumes:
  backup:
```

Remote:

```yml
name: volkeep

services:
  volkeep:
    image: ghcr.io/deadnews/volkeep
    container_name: volkeep
    environment:
      VOLKEEP_SCHEDULE: 03:00
      VOLKEEP_JITTER: 30m
      VOLKEEP_HOST: ${HOSTNAME:-web-1}
      RESTIC_REPOSITORY: s3:s3.host.com/bucket/${HOSTNAME:-web-1}
      RESTIC_PASSWORD: ${RESTIC_PASSWORD}
      AWS_ACCESS_KEY_ID: ${AWS_ACCESS_KEY_ID}
      AWS_SECRET_ACCESS_KEY: ${AWS_SECRET_ACCESS_KEY}
```

## Restore

Backups are stored in an ordinary `restic` repository.
See the [restic docs](https://restic.readthedocs.io/en/stable/050_restore.html).

- Snapshots store each volume under `/data`.
- `--env-file .env` reuses the compose project's credentials.

### Browse and recover files

```sh
# Remote repository
alias RESTIC='docker run --rm --env-file .env restic/restic -r s3:s3.host.com/bucket/web-1'
# Local repository
alias RESTIC='docker run --rm --env-file .env -v volkeep_backup:/repo restic/restic -r /repo'

RESTIC snapshots
RESTIC ls latest --tag app_data
RESTIC dump latest /data/config.yml --tag app_data > config.yml
```

### Restore a volume in place

```sh
# 1. Stop the containers using the volume, and volkeep if near its schedule
docker stop app volkeep

# 2. Back up the current state under its own tag
docker run --rm --env-file .env -v app_data:/data:ro \
    restic/restic -r s3:s3.host.com/bucket/web-1 \
    backup /data --tag app_data-pre-restore

# 3. Restore; --delete removes files absent from the snapshot
docker run --rm --env-file .env -v app_data:/data \
    restic/restic -r s3:s3.host.com/bucket/web-1 \
    restore latest:/data --tag app_data --target /data --delete

# 4. Start them
docker start app volkeep
```

## Monitoring

A [Grafana dashboard](https://github.com/deadnews/grafana-dashboards/blob/main/dashboards/volkeep.json)
charts passes, backups, and repository size from the daemon's logs.
