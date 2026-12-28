# Runtime Flow

What happens when the Kubernetes CronJob fires and the job pod runs.

## Startup and config loading

```mermaid
sequenceDiagram
    participant K8s as Kubernetes
    participant Pod as Job Pod
    participant FS as Mounted Files
    participant App as app.Run()

    K8s->>Pod: schedule fires, create Job pod
    Pod->>FS: read /run/config/config.yaml (ConfigMap)
    Pod->>FS: read /run/secrets/todoist/token (Secret)
    Pod->>App: config.Load() + config.LoadToken()
    Note over App: validate config: at least one feature,<br/>each has name + type
    App->>App: build Todoist client (baseURL + bearerTransport)
    App->>App: build feature instances from registry
    Note over App: unknown type or predicate name<br/>-> hard fail, pod exits non-zero
```

## Feature execution (mover)

```mermaid
sequenceDiagram
    participant App as app.Run()
    participant Mover as mover.Feature.Run()
    participant Client as TodoistClient
    participant API as Todoist API

    App->>Mover: Run(ctx)

    Mover->>Client: ListTasks(ctx, sourceProjectID)
    Client->>API: GET /api/v1/tasks?project_id=src&limit=200
    API-->>Client: {results:[...], next_cursor:"abc"}
    Client->>API: GET /api/v1/tasks?project_id=src&limit=200&cursor=abc
    API-->>Client: {results:[...], next_cursor:null}
    Note over Client: bulk fetch all location reminders
    Client->>API: GET /api/v1/location_reminders?limit=200
    API-->>Client: {results:[{item_id:"task-loc",...}], next_cursor:null}
    Note over Client: join: mark tasks whose ID appears<br/>in reminder item_id set as IsLocationTriggered=true
    Client-->>Mover: []todo.Task (with HasDueDate + IsLocationTriggered populated)

    loop for each task
        Mover->>Mover: classify(task, rules) - first match wins
        alt rule matched AND task not already in target
            Mover->>Client: MoveTask(ctx, task.ID, target.ProjectID)
            Client->>API: POST /api/v1/tasks/{id}/move {"project_id":"..."}
            API-->>Client: 200 OK
        else no rule matched OR already in target
            Note over Mover: skip task
        end
    end

    Mover-->>App: errors.Join(per-task errors) or nil
    Note over App: one task failing does not abort others<br/>re-run next schedule retries failures
    App-->>Pod: exit 0 (all features ok) or exit 1 (any error)
    Pod-->>K8s: Job complete / failed
```

## Rule evaluation (classify)

```mermaid
flowchart TD
    task[Task from ListTasks]
    r1{Rule 1\nhas-due-date?}
    r2{Rule 2\nhas-location-reminder?}
    skip[Skip task\nno rule matched]
    already{Already in\ntarget project?}
    move[MoveTask to target]
    done[No move needed]

    task --> r1
    r1 -- "HasDueDate=true" --> already
    r1 -- "HasDueDate=false" --> r2
    r2 -- "IsLocationTriggered=true" --> already
    r2 -- "IsLocationTriggered=false" --> skip
    already -- "yes" --> done
    already -- "no" --> move
```

> Rule order = precedence. A task with BOTH a due date and a location reminder
> goes to whichever target is listed first in the YAML `rules:` list.
> Default config lists `has-due-date` first, so due date wins by default.

## Graceful shutdown

```mermaid
sequenceDiagram
    participant K8s as Kubernetes
    participant OS as OS Signal
    participant Main as main()
    participant Ctx as signal.NotifyContext
    participant Mover as move loop

    K8s->>OS: SIGTERM (activeDeadlineSeconds exceeded<br/>or pod deleted)
    OS->>Ctx: cancel context
    Ctx-->>Mover: ctx.Err() != nil at top of next loop iteration
    Mover->>Mover: append ctx.Err() to errs, break
    Mover-->>Main: return errors.Join(errs...)
    Main->>OS: os.Exit(1)
    Note over K8s: pod terminates within terminationGracePeriodSeconds<br/>no SIGKILL needed
```
