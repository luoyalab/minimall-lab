# Deployment

MiniMall keeps local Compose deployment close to a production rollout sequence and provides a Helm chart for Kubernetes application rollouts.

## Image Versioning

The shared Go service image is controlled by environment variables:

```bash
MINIMALL_GO_IMAGE=minimall/go-services
MINIMALL_IMAGE_TAG=0.1.0
MINIMALL_VCS_REF=local
```

Release pipelines should set `MINIMALL_IMAGE_TAG` / Helm `image.tag` to an immutable release tag or Git SHA and `MINIMALL_VCS_REF` to the exact source commit. Avoid `latest` for deployable environments.

## Environment Files

Runtime environment files live under `deployments/env`:

```text
deployments/env/dev.env
deployments/env/staging.env.example
deployments/env/prod.env.example
```

The checked-in files contain non-secret operational defaults only. Real staging and production secrets should be injected by the deployment platform, secret manager, or CI environment.

Compose reads `deployments/env/dev.env` by default. Override it per environment:

```bash
MINIMALL_ENV_FILE=./deployments/env/staging.env.example docker compose config
MINIMALL_ENV_FILE=./deployments/env/prod.env.example docker compose config
```

## Migration Job

`db-migrator` is the authoritative one-shot migration process. Compose waits for it with `service_completed_successfully`; the Helm chart runs it as a pre-install/pre-upgrade Job.

```bash
docker compose run --rm db-migrator
```

Application services do not embed SQL migrations and do not run migrations during service startup. This keeps rollout ordering explicit and prevents every runtime binary from carrying every database DDL path.

## Health And Readiness

All Go services expose:

```text
/healthz
/readyz
/metrics
```

Compose healthchecks call `/readyz`, so dependent services wait for upstreams to be reachable and dependency checks to pass.

The Helm chart maps these endpoints to Kubernetes liveness and readiness probes and applies default CPU/memory requests and limits from `deployments/helm/minimall/values.yaml`.

## Kubernetes Rollout

Render the chart before applying it:

```bash
helm template minimall deployments/helm/minimall \
  --set image.repository=registry.example.com/minimall/go-services \
  --set image.tag="$(git rev-parse --short HEAD)"
```

Install or upgrade staging:

```bash
helm upgrade --install minimall deployments/helm/minimall \
  -f deployments/helm/minimall/values-staging.yaml \
  --set image.repository=registry.example.com/minimall/go-services \
  --set image.tag="$RELEASE_TAG"
```

Production should use `values-prod.yaml` plus platform-managed Secrets for database credentials, gateway credentials, and object-store credentials.

## Read Model Rebuild

When CDC checkpoints are wrong or the query-side tables need a full rebuild, run the dedicated job binary instead of hand-editing read tables:

```bash
docker compose run --rm --no-deps db-migrator
docker compose run --rm db-migrator /app/bin/readmodel-rebuild
```

`readmodel-rebuild` reads `configs/cdc-sync-service.yml`, clears `order_read_model` and `order_item_read_model`, copies command-side order/payment rows, then persists the current MySQL binlog position into `cdc_checkpoint` so `cdc-sync-service` can resume from a known point.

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
