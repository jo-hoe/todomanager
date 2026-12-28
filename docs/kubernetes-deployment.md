# Kubernetes Deployment

What Kubernetes resources the Helm chart creates and how they wire together.

## Resource overview

```mermaid
graph TD
    subgraph "Kubernetes cluster"
        subgraph "Helm release: todomanager"
            cm["ConfigMap\ntodomanager-config\n\ntodoist.baseUrl\nfeatures list"]
            sec["Secret\n(existing or chart-managed)\nholds the API token"]
            sa["ServiceAccount\ntodomanager\nautomountServiceAccountToken: false"]
            cj["CronJob\ntodomanager\nschedule: '0 3 * * *'\nconcurrencyPolicy: Forbid"]
            job["Job (created per run)\nbackoffLimit: 2\nttlSecondsAfterFinished: 3600\nactiveDeadlineSeconds: 300"]
            pod["Pod\nrestartPolicy: OnFailure\nrunAsNonRoot: true\nrunAsUser: 65532\nreadOnlyRootFilesystem: true\ndrop: ALL caps"]
        end

        subgraph "Pod volumes"
            vol_cfg["/run/config/config.yaml\n(ConfigMap mount, read-only)"]
            vol_tok["/run/secrets/todoist/token\n(Secret mount, read-only)"]
        end

        subgraph "Container: todomanager"
            img["Image\nghcr.io/jo-hoe/todomanager:tag\ndistroless/static-debian12:nonroot\nno shell, no root"]
        end
    end

    ext["Todoist API\nhttps://api.todoist.com\n(external)"]

    cj -- "creates on schedule" --> job
    job -- "creates" --> pod
    pod -- "uses" --> sa
    pod -- "mounts" --> vol_cfg
    pod -- "mounts" --> vol_tok
    cm -- "provides" --> vol_cfg
    sec -- "provides" --> vol_tok
    pod -- "runs" --> img
    img -- "HTTPS + Bearer token" --> ext
```

## Configuration and secret delivery

```mermaid
flowchart LR
    subgraph "values.yaml / helm install --set"
        v_base["todoist.baseUrl\n(optional override)"]
        v_feat["features[]\nname / type / config"]
        v_sec["todoist.existingSecret\nOR todoist.token"]
    end

    subgraph "ConfigMap (non-sensitive)"
        cm_data["config.yaml\n---\ntodoist:\n  baseUrl: ...\nfeatures:\n  - name: ...\n    type: ...\n    config: ..."]
    end

    subgraph "Secret (sensitive)"
        sec_data["token: &lt;api-token&gt;\n(key name: 'token')"]
    end

    subgraph "Pod filesystem (read-only mounts)"
        f_cfg["/run/config/config.yaml"]
        f_tok["/run/secrets/todoist/token"]
    end

    subgraph "Go process"
        g_cfg["config.Load(CONFIG_PATH)"]
        g_tok["config.LoadToken(TOKEN_PATH)"]
    end

    v_base --> cm_data
    v_feat --> cm_data
    v_sec --> sec_data
    cm_data --> f_cfg
    sec_data --> f_tok
    f_cfg --> g_cfg
    f_tok --> g_tok
```

> The token is never in a URL, never in a log line, never in an environment variable.
> It is read once at startup from a mounted file and injected at the HTTP layer
> via `bearerTransport` only.

## CronJob execution lifecycle

```mermaid
stateDiagram-v2
    [*] --> Scheduled : schedule fires\n(concurrencyPolicy: Forbid\nskips if previous still running)

    Scheduled --> Running : Job created\npod scheduled

    Running --> Succeeded : all features ran\nno errors\nexit 0

    Running --> Failed_attempt : exit non-zero\nor timeout (activeDeadlineSeconds)

    Failed_attempt --> Running : backoffLimit not reached\nrestart pod (restartPolicy: OnFailure)

    Failed_attempt --> Failed : backoffLimit reached\n(default: 2 retries)

    Succeeded --> [*] : pod retained for\nsuccessfulJobsHistoryLimit runs\nthen auto-deleted (ttlSecondsAfterFinished)

    Failed --> [*] : pod retained for\nfailedJobsHistoryLimit runs\nthen auto-deleted
```

## E2E test infrastructure (k3d)

```mermaid
graph TD
    subgraph "k3d local cluster (make e2e)"
        subgraph "Deployment: todoist-mock"
            mock_pod["Mock server pod\ncmd/mockserver binary\nimplements Todoist API v1\nrecords move calls"]
        end
        svc["Service: todoist-mock\nClusterIP :8080"]
        subgraph "CronJob: todomanager (E2E values)"
            e2e_job["Job pod\ntodoist.baseUrl = http://todoist-mock:8080\ntoken = dummy-e2e-token\nsourceProjectId = e2e-source"]
        end
    end

    pf["kubectl port-forward\nlocalhost:8081 -> todoist-mock:8080"]

    test["go test -tags e2e\nGETs /__recorded/moves\nasserts task-due -> e2e-deferred\nasserts task-loc -> e2e-location\nasserts task-plain NOT moved"]

    mock_pod -- "exposed by" --> svc
    e2e_job -- "calls Todoist API at" --> svc
    svc -- "port-forwarded to" --> pf
    pf --> test
```
