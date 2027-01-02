# Sierra Instances Service

[![deploy](https://github.com/SubsurfaceStudios/sierra-instances/actions/workflows/deploy.yml/badge.svg)](https://github.com/SubsurfaceStudios/sierra-instances/actions/workflows/deploy.yml)
[![tests](https://github.com/SubsurfaceStudios/sierra-instances/actions/workflows/test.yml/badge.svg)](https://github.com/SubsurfaceStudios/sierra-instances/actions/workflows/test.yml)

In-development modernized replacement for the `Instances` service of the
[CompensationAPI](https://github.com/SubsurfaceStudios/CompensationAPI),
which handles matchmaking, joining online players, and other related
operations.

## Running the service

### From Source
This assumes you already have a postgres instance running and have the
connection string handy.

```bash
# you can leave this off, it defaults to `postgres` and that's the only
# option as it stands for now
SIERRA_DATABASE_DRIVER="postgres"

# replace this with your db connection string
SIERRA_DATABASE_DSN="postgres://user:password@host:port/database_name"

go run ./internal/api
```

### With *docker run*
I don't recommend doing it this way, you're almost always going to be
better off using `docker-compose` to keep things consistent.

This also assumes you have a postgres instance running. Replace
the value of `SIERRA_DATABASE_DSN` with that string.

```bash
docker run ghcr.io/subsurfacestudios/sierra-instances -e "SIERRA_DATABASE_DSN=postgres://user:password@host:port/database_name"
```
