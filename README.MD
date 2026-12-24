# IDX Management Backend

This project is build for [IDX](https://github.com/wingfeng/idx) management backend  
it is base on [GoFrame2.0](https://goframe.org/)

It provide managment api for [IDX Management UI](https://github.com/wingfeng/idx-front)

## Features

- OAuth2 client management: client registration, client secrets, CORS origins
- Scope management
- Identity management: users, organization units, roles, groups and their memberships
- All admin APIs are protected by the access token issued by IDX (OpenID Connect)
- Serves the built admin UI (`resource/public`) directly
- Shares the Redis cache with IDX and invalidates the related entries on changes

## Requirements

- Go 1.22+
- PostgreSQL (the same database used by IDX)
- Redis (the same instance used by IDX, when IDX caching is enabled)
- A running IDX instance, used as the token issuer (`jwks` endpoint)

## Quick Start

Start the dependencies with docker:

```shell
docker run -d --name postgres-test -p 5432:5432 \
  -e POSTGRES_USER=root -e POSTGRES_PASSWORD=pass@word1 -e POSTGRES_DB=idx postgres
docker run -d --name redis-test -p 6379:6379 redis
```

Create the configuration file (see [Configuration](#configuration)), then initialize the preset data:

```shell
go run main.go -init
```

It creates the `admin` user and the `adminui` client, and prints the initial password of `admin`.
Run it only once, on an empty database.

Start the server:

```shell
go run main.go
```

| Endpoint              | Description                            |
| --------------------- | -------------------------------------- |
| `http://localhost:8000/ui` | Built-in admin UI                 |
| `http://localhost:8000/swagger` | Swagger UI                  |
| `http://localhost:8000/api.json` | OpenAPI specification      |
| `http://localhost:8000/api/v1` | Admin API (requires `Bearer` token) |

## Configuration

GoFrame lookups the configuration in `manifest/config/config.yaml` (source code mode) or
`config/config.yaml`, both are ignored by git, so each environment keeps its own file.
All keys used by this project:

```yaml
server:
  address: ":8000"
  openapiPath: "/api.json"
  swaggerPath: "/swagger"

logger:
  level: "all"
  stdout: true

# The driver registered in main.go is gf contrib pgsql, so the link needs the pgsql: prefix
database:
  default:
    link: "pgsql:host=localhost user=root password=pass@word1 dbname=idx port=5432 sslmode=disable"
    debug: true

cache:
  # Must be the same as TenantPath of IDX, the cache keys are shared: oauth2:<tenant>:...
  tenant: "idx"
  # Must point to the same Redis database as IDX
  redis_url: "127.0.0.1:6379"
  redis_db: 0

# Built-in admin UI
ui:
  enabled: true
  path: "./resource/public"

# JWKS of IDX, used to verify the access token
jwt:
  jwkurl: "http://localhost:9097/idx/.well-known/jwks"
```

Notes:

- `cache.tenant` and `cache.redis_*` have to match the IDX deployment, otherwise the cache entries
  written by IDX are never invalidated by this service.
- `jwt.jwkurl` must be reachable from the service, all `/api/v1` routes verify the token against it.
- When the configuration file is not found, `cache.tenant` falls back to `idx`.

## API

All routes are grouped under `/api/v1` and protected by the OIDC middleware:

| Group                  | Routes                                          |
| ---------------------- | ----------------------------------------------- |
| `/api/v1/oauth2/client` | client CRUD, secrets, CORS                      |
| `/api/v1/oauth2/scope`  | scope CRUD                                      |
| `/api/v1/system/user`   | user CRUD, reset password                       |
| `/api/v1/system/ou`     | organization unit CRUD, tree                    |
| `/api/v1/system/role`   | role CRUD, role members                         |
| `/api/v1/system/group`  | group CRUD, group members                       |
| `/api/v1/system/common` | common helpers (new id)                         |

The generated specification is available at `/api.json`.

## Cache

The service only invalidates the cache of IDX, it does not read it. The keys are the same as the
ones written by `repocache` of [idx-oauth2](https://github.com/wingfeng/idx-oauth2):

| Data              | Key                                          |
| ----------------- | -------------------------------------------- |
| User by id        | `oauth2:<tenant>:user:id:<id>`               |
| User by name      | `oauth2:<tenant>:user:name:<lower user name>`|
| Password hash     | `oauth2:<tenant>:user:pwd:<lower user name>` |
| Client            | `oauth2:<tenant>:client:<lower client id>`   |

Invalidation happens on user save/delete/reset password, on client save/delete/secret/CORS changes,
and on role or group member changes (the affected users are looked up and cleared).

## Development

```shell
make build      # build binary with gf cli, config in hack/config.yaml
make ctrl       # regenerate controller from api definitions
make dao        # regenerate dao/do/entity from database
make service    # regenerate service interfaces
make image      # build docker image
make deploy _ENV=develop   # deploy with kustomize overlays
```

### Test

```shell
go test ./...
```

Some tests connect to a real PostgreSQL, point `GF_GCFG_PATH` to the config directory first:

```shell
$env:GF_GCFG_PATH = "$PWD/manifest/config"   # PowerShell
go test ./internal/logic/...
```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.