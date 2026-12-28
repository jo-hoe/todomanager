# Getting Todoist credentials

todomanager needs a Todoist API token to read tasks and move them between projects.
It also needs the numeric IDs of the projects you want to use as source and targets.

## Step 1 - Get your API token

Go to your Todoist integration settings and copy the token from the **Developer** section:

**[https://app.todoist.com/app/settings/integrations](https://app.todoist.com/app/settings/integrations)**

The token is a long alphanumeric string. Treat it like a password - it grants full
access to your Todoist data.

For the full OAuth flow and scope reference, see the
[Todoist Authorization docs](https://developer.todoist.com/api/v1/#tag/Authorization).

The required OAuth scope for todomanager is **`data:read_write`** (read tasks and
location reminders, move tasks between projects).

## Step 2 - Find your project IDs

Project IDs are not shown in the Todoist UI by default. The easiest ways to find them:

**Via the Todoist web app URL:**
1. Open the project in your browser
2. The URL looks like `https://app.todoist.com/app/project/220474322`
3. The number at the end is the project ID

**Via the API:**
```bash
curl -s https://api.todoist.com/api/v1/projects \
  -H "Authorization: Bearer <your-token>" | jq '.results[] | {id, name}'
```

See the [Projects API reference](https://developer.todoist.com/api/v1/#tag/Projects)
for full details.

## Step 3 - Create the Kubernetes Secret

The token is delivered to the job via a mounted Secret file, never an environment variable.

Create the Secret in your cluster:

```bash
kubectl create secret generic todomanager-token \
  --from-literal=token=<your-api-token>
```

Then reference it in your Helm values:

```yaml
todoist:
  existingSecret: todomanager-token
  existingSecretKey: token   # default, can be omitted
```

For more secure secret management (e.g. GitOps workflows), consider:

- [Sealed Secrets](https://github.com/bitnami-labs/sealed-secrets) - encrypt secrets for safe Git storage
- [External Secrets Operator](https://external-secrets.io/) - sync from Vault, AWS Secrets Manager, etc.
- [1Password Operator](https://developer.1password.com/docs/k8s/k8s-operator/) - sync from 1Password

## Step 4 - Configure the chart

Minimal `values.yaml` to get started:

```yaml
todoist:
  existingSecret: todomanager-token

features:
  - name: triage
    type: mover
    config:
      sourceProjectId: "<your-inbox-project-id>"
      rules:
        - predicate: has-due-date
          targetProjectId: "<your-deferred-project-id>"
        - predicate: has-location-reminder
          targetProjectId: "<your-location-triggers-project-id>"
```

Install:

```bash
helm install todomanager oci://ghcr.io/jo-hoe/charts/todomanager \
  -f values.yaml
```
