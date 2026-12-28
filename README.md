# todomanager

[![Test Status](https://github.com/jo-hoe/todomanager/workflows/test/badge.svg)](https://github.com/jo-hoe/todomanager/actions?workflow=test)
[![Lint Status](https://github.com/jo-hoe/todomanager/workflows/lint/badge.svg)](https://github.com/jo-hoe/todomanager/actions?workflow=lint)
[![Go Report Card](https://goreportcard.com/badge/github.com/jo-hoe/todomanager)](https://goreportcard.com/report/github.com/jo-hoe/todomanager)
[![Coverage Status](https://coveralls.io/repos/github/jo-hoe/todomanager/badge.svg?branch=main)](https://coveralls.io/github/jo-hoe/todomanager?branch=main)

A generic, extensible Kubernetes CronJob for managing Todoist tasks.

The job is configured entirely through YAML: which source project to read from, which predicates to test, and which target projects to move matching tasks to. No code changes are needed to add new source/target/rule combinations.

## How it works

The job runs on a schedule and processes a list of **features**. Each feature is a self-contained unit of work. The first built-in feature type is `mover`, which moves tasks from a source project to target projects based on ordered rules.

**Built-in predicates:**

| Predicate | Matches when |
|---|---|
| `has-due-date` | The task has a due date set |
| `has-location-reminder` | The task has a location-based (geo) reminder attached |

Rules are evaluated in order; the first matching rule wins (order = precedence).

## Configuration example

```yaml
todoist:
  baseUrl: "https://api.todoist.com"  # optional override

features:
  - name: triage
    type: mover
    config:
      sourceProjectId: "220474322"  # source project (e.g. Inbox)
      rules:
        - predicate: has-due-date
          targetProjectId: "220474330"  # Deferred
        - predicate: has-location-reminder
          targetProjectId: "220474331"  # Location Triggers
```

The Todoist API token is never stored in this file. It is mounted from a Kubernetes Secret at `/run/secrets/todoist/token`.

## Helm chart

The chart is published as an OCI artifact to GHCR.

Install:
```bash
helm install todomanager oci://ghcr.io/jo-hoe/charts/todomanager \
  --set todoist.existingSecret=<secret-name> \
  --set-json 'features=[{"name":"triage","type":"mover","config":{"sourceProjectId":"<src-id>","rules":[{"predicate":"has-due-date","targetProjectId":"<deferred-id>"},{"predicate":"has-location-reminder","targetProjectId":"<location-id>"}]}}]'
```

The Secret must contain a key `token` with the Todoist API token:
```bash
kubectl create secret generic <secret-name> --from-literal=token=<your-api-token>
```

Trigger a manual run:
```bash
kubectl create job --from=cronjob/todomanager todomanager-manual
```

## Development

### Prerequisites

- Go 1.27+
- Docker
- [k3d](https://k3d.io) and [kubectl](https://kubernetes.io/docs/tasks/tools/) for local cluster testing
- [helm](https://helm.sh)
- [golangci-lint](https://golangci-lint.run)

### Commands

```bash
make test              # unit and integration tests
make lint              # run golangci-lint
make build-docker      # build Docker images locally
make generate-helm-docs  # regenerate charts/todomanager/README.md
make e2e               # full end-to-end test in k3d (no real credentials needed)
make stop-k3d          # tear down the k3d cluster
```

### Running E2E tests

The E2E tests deploy a mock Todoist API server into a local k3d cluster and verify the job
moves tasks correctly without needing real credentials.

```bash
make e2e      # creates cluster, deploys mock + chart, runs job, asserts results
make stop-k3d # clean up
```

### Extending the job

**Add a new predicate** (e.g. `has-label`):
1. Add one entry to `BuiltIns()` in `internal/feature/predicate/predicate.go`.
2. Reference it by name in YAML config.

**Add a new feature type** (e.g. `emoji`):
1. Create a new package `internal/feature/emoji` implementing `feature.Feature` and providing a `Factory` function.
2. Register it in `internal/app/app.go`: `reg["emoji"] = emoji.Factory`.
3. Configure it in the chart values YAML.

No existing code changes are needed for either operation.

## Release

See `.claude/agents/release.md` for the full release process.

Two channels:
- **Image:** push a `v<version>` tag to trigger `image-release.yml`, which builds and pushes to `ghcr.io/jo-hoe/todomanager`.
- **Chart:** bump the chart `version` in `charts/todomanager/Chart.yaml` and merge to `main` to trigger `chart-release.yml`, which publishes the chart to `oci://ghcr.io/jo-hoe/charts/todomanager`.
