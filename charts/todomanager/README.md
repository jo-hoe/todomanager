# todomanager

![Version: 1.1.0](https://img.shields.io/badge/Version-1.1.0-informational?style=flat-square) ![Type: application](https://img.shields.io/badge/Type-application-informational?style=flat-square) ![AppVersion: 0.1.0](https://img.shields.io/badge/AppVersion-0.1.0-informational?style=flat-square)

A Helm chart for todomanager - a generic, extensible Kubernetes CronJob for managing Todoist and Microsoft To Do tasks

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| activeDeadlineSeconds | int | `300` | Maximum seconds a single Job execution may run before it is terminated. The pod receives SIGTERM, which the app handles gracefully via signal.NotifyContext. |
| affinity | object | `{}` | Affinity rules for the job pod |
| backend | string | `"todoist"` | Selects the active backend. Valid values: todoist, mstodo. Determines which secret block is used and which config is rendered into the ConfigMap. |
| backoffLimit | int | `2` | Number of retries before marking a job as failed (backoffLimit) |
| failedJobsHistoryLimit | int | `1` | Number of failed job pods to retain |
| features | list | `[]` | List of feature instances to run. Each entry requires a name, a type, and a type-specific config block. Examples:   Todoist/mstodo mover:   - name: triage     type: mover     config:       sourceProjectId: "220474322"       rules:         - predicate: has-due-date           targetProjectId: "220474330"         - predicate: has-location-reminder           targetProjectId: "220474331"   Todoist/mstodo emoji:   - name: prettify     type: emoji     config:       sourceProjectId: "220474322"       strategy: insertBefore |
| fullnameOverride | string | `""` | Override the full release name |
| image.pullPolicy | string | `"IfNotPresent"` | Image pull policy |
| image.repository | string | `"ghcr.io/jo-hoe/todomanager"` | Container image repository |
| image.tag | string | `""` | Image tag; defaults to the chart appVersion when empty |
| mstodo.baseUrl | string | `"https://graph.microsoft.com/v1.0"` | Base URL of the Microsoft Graph API. Override for E2E testing. |
| mstodo.secrets.create | bool | `false` | Create a Kubernetes Secret from the base64-encoded credentials JSON. Set to true and provide credentialsBase64 when you want the chart to manage the Secret. Either create=true (with credentialsBase64) OR name must be set, not both. |
| mstodo.secrets.credentialsBase64 | string | `""` | Base64-encoded credentials.json (run: base64 -w0 credentials.json). Only used when create=true. |
| mstodo.secrets.credentialsFilename | string | `"credentials"` | Key name inside the Secret that holds the credentials JSON. |
| mstodo.secrets.mountPath | string | `"/run/secrets/mstodo"` | Mount path for the credentials Secret inside the container. |
| mstodo.secrets.name | string | `""` | Name of an existing Kubernetes Secret containing the mstodo credentials JSON. The Secret must have a key matching credentialsFilename. Used when create=false. |
| mstodo.tenant | string | `"consumers"` | OAuth2 tenant: common, consumers, organizations, or a tenant id. |
| nameOverride | string | `""` | Override the chart name |
| nodeSelector | object | `{}` | Node selector for the job pod |
| podAnnotations | object | `{}` | Annotations to add to the job pod |
| podLabels | object | `{}` | Labels to add to the job pod |
| resources.limits.cpu | string | `"100m"` | CPU limit |
| resources.limits.memory | string | `"64Mi"` | Memory limit |
| resources.requests.cpu | string | `"10m"` | CPU request |
| resources.requests.memory | string | `"32Mi"` | Memory request |
| schedule | string | `"0 3 * * *"` | Cron schedule in standard 5-field cron format |
| serviceAccount.create | bool | `true` | Whether to create a ServiceAccount for the job pod |
| serviceAccount.name | string | `""` | Name of the ServiceAccount to use. Generated from the release name when empty. |
| startingDeadlineSeconds | int | `120` | Maximum seconds the CronJob controller will try to start a job that missed its scheduled time before giving up |
| successfulJobsHistoryLimit | int | `1` | Number of successfully completed job pods to retain |
| timeZone | string | `""` | IANA time zone for the schedule interpretation (e.g. "Europe/Berlin"). Requires Kubernetes >= 1.27. Leave empty to use the cluster default (UTC). |
| todoist.authMode | string | `"token"` | Authentication mode: "token" (default) or "oauth". token: personal API token mounted as a file (todoist.secrets must hold the token). oauth: OAuth2 refresh-token flow; todoist.secrets must hold the credentials JSON   produced by cmd/todoist-auth. Set todoist.credentialsPath if using a custom mount. |
| todoist.baseUrl | string | `"https://api.todoist.com"` | Base URL of the Todoist API. Override to point at the mock server in E2E testing. |
| todoist.credentialsPath | string | `""` | Path to the mounted OAuth2 credentials JSON file (oauth mode only). Defaults to the mount path + credentialsFilename when empty. |
| todoist.secrets.create | bool | `false` | Create a Kubernetes Secret from the base64-encoded value. For token mode: provide tokenBase64 (a base64-encoded API token). For oauth mode: provide credentialsBase64 (base64-encoded credentials.json). Either create=true (with the base64 value) OR name must be set, not both. |
| todoist.secrets.credentialsBase64 | string | `""` | Base64-encoded credentials.json from cmd/todoist-auth (oauth mode). Only used when create=true and authMode=oauth. |
| todoist.secrets.credentialsFilename | string | `"credentials"` | Key name inside the Secret that holds the credentials JSON (oauth mode). |
| todoist.secrets.mountPath | string | `""` | Mount path for the Secret inside the container. token mode default: /run/secrets/todoist oauth mode default: /run/secrets/todoist-oauth |
| todoist.secrets.name | string | `""` | Name of an existing Kubernetes Secret. Used when create=false. |
| todoist.secrets.tokenBase64 | string | `""` | Base64-encoded Todoist API token (token mode, run: echo -n 'your-token' | base64). Only used when create=true and authMode=token. |
| todoist.secrets.tokenFilename | string | `"token"` | Key name inside the Secret that holds the token (token mode). |
| tolerations | list | `[]` | Tolerations for the job pod |
| ttlSecondsAfterFinished | int | `3600` | Seconds after job completion before the Job object is automatically deleted |

----------------------------------------------
Autogenerated from chart metadata using [helm-docs v1.16.1](https://github.com/norwoodj/helm-docs/releases/v1.16.1)
