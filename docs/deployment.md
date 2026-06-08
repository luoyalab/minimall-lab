# Deployment

MiniMall keeps local Compose deployment close to a production rollout sequence without introducing Kubernetes or Helm.

## Image Versioning

The shared Go service image is controlled by environment variables:

```bash
MINIMALL_GO_IMAGE=minimall/go-services
MINIMALL_IMAGE_TAG=dev
MINIMALL_VCS_REF=local
```

Release pipelines should set `MINIMALL_IMAGE_TAG` to the release tag or Git SHA and `MINIMALL_VCS_REF` to the exact source commit.

## Environment Files

Runtime environment files live under `deployments/env`:

```text
deployments/env/dev.env
deployments/env/staging.env.example
deployments/env/prod.env.example
```

The checked-in files contain non-secret operational defaults only. Real staging and production secrets should be injected by the deployment platform, secret manager, or CI environment.

## Migration Job

`db-migrator` is a one-shot Compose service that runs all Goose migrations before application services become healthy:

```bash
docker compose run --rm db-migrator
```

Normal `docker compose up` also depends on `db-migrator` through `service_completed_successfully`. Service startup still keeps embedded migrations as a local-development safety net, but release flows should treat `db-migrator` as the authoritative migration step.

## Health And Readiness

All Go services expose:

```text
/healthz
/readyz
/metrics
```

Compose healthchecks call `/readyz`, so dependent services wait for upstreams to be reachable and dependency checks to pass.

## Local Rollout

```bash
cp .env.example .env
go run github.com/magefile/mage proto
docker compose build
docker compose up -d
docker compose ps
```

For a clean environment:

```bash
go run github.com/magefile/mage downVolumes
docker compose up --build -d
```
