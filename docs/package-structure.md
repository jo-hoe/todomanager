# Package Structure

How the Go packages depend on each other. Arrows point from importer to imported.

```mermaid
graph TD
    main["cmd/todomanager\nmain.go\n(entrypoint)"]
    mockmain["cmd/mockserver\nmain.go\n(E2E stub binary)"]

    app["internal/app\nwires everything together\nregisters feature types"]
    cfg["internal/config\nloads YAML + token file"]
    feat["internal/feature\nFeature interface\nRegistry + Factory"]
    mover["internal/feature/mover\nmover feature type\nConfig + rules engine"]
    pred["internal/feature/predicate\nnamed predicate registry\nhas-due-date\nhas-location-reminder"]
    todo["internal/todo\nTask domain type\nClient interface\nFake (for tests)"]
    todoist["internal/todo/todoist\nTodoist API client\nHTTP + pagination\nlocation-reminder join"]
    transport["internal/todo/todoist\ntransport.go\nbearerTransport\ntoken injection"]
    wire["internal/todoist/wire\nJSON wire DTOs\nshared by client + mock"]
    mock["internal/mockserver\nHTTP handler\nrecords move calls\ntest assertion surface"]

    main --> app
    main --> cfg
    mockmain --> mock

    app --> feat
    app --> mover
    app --> pred
    app --> todoist
    app --> cfg

    mover --> feat
    mover --> pred
    mover --> todo

    todoist --> todo
    todoist --> wire
    todoist --> transport

    mock --> wire

    feat --> todo
    feat --> pred
```

## Key design decisions

**`internal/todo`** is the backend-agnostic seam. The `Client` interface has exactly two methods:
- `ListTasks(ctx, sourceProjectID)` - returns domain `Task` values with derived boolean facts
- `MoveTask(ctx, taskID, targetProjectID)` - moves a task to another project

No feature ever imports a concrete backend package. A future `mstodo` backend would implement `Client` and plug in via `internal/app`.

**`internal/todoist/wire`** is imported by BOTH the real Todoist client and the mock server, so request/response shapes can never drift between them.

**`internal/feature`** defines the extensibility contract. `internal/app` is the only file that imports concrete feature types - adding a new type means adding one `reg["name"] = pkg.Factory` line there.
