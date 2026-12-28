# Feature Extensibility

How to extend todomanager without modifying existing code.

## Current feature type: `mover`

```mermaid
classDiagram
    class Feature {
        <<interface>>
        +Name() string
        +Run(ctx) error
    }

    class Deps {
        +Client todo.Client
        +Predicates predicate.Registry
        +Log slog.Logger
        +InstanceName string
    }

    class Registry {
        +Build(FeatureConfig, Deps) Feature
    }

    class FeatureConfig {
        +Name string
        +Type string
        +Config yaml.Node
    }

    class Factory {
        <<type>>
        func(Deps, yaml.Node) Feature
    }

    class MoverFeature {
        -name string
        -client todo.Client
        -source string
        -rules []rule
        +Name() string
        +Run(ctx) error
    }

    class MoverConfig {
        +SourceProjectID string
        +Rules []RuleConfig
    }

    class RuleConfig {
        +Predicate string
        +TargetProjectID string
    }

    class PredicateRegistry {
        +Lookup(name) Predicate
        +BuiltIns() Registry
    }

    Feature <|.. MoverFeature : implements
    Registry --> Factory : stores
    Registry --> FeatureConfig : uses
    MoverFeature --> Deps : constructed from
    MoverFeature --> MoverConfig : configured by
    MoverConfig --> RuleConfig : contains
    Deps --> PredicateRegistry : provides
```

## Adding a new predicate (e.g. `has-label`)

Only one file changes:

```mermaid
flowchart LR
    subgraph "1 - Add to predicate.BuiltIns()"
        code["internal/feature/predicate/predicate.go\n\nfunc BuiltIns() Registry {\n  return Registry{\n    'has-due-date':  ...,\n    'has-location-reminder': ...,\n    'has-label': func(t todo.Task) bool { return ... },\n  }\n}"]
    end
    subgraph "2 - Extend the domain Task if needed"
        task["internal/todo/task.go\n\ntype Task struct {\n  ...\n  HasLabel bool  // new field\n}"]
    end
    subgraph "3 - Populate in the Todoist client"
        client["internal/todo/todoist/client.go\n\nHasLabel: slices.Contains(wt.Labels, 'my-label')"]
    end
    subgraph "4 - Use in YAML config (no code change)"
        yaml["config.yaml\n\nrules:\n  - predicate: has-label\n    targetProjectId: '123'"]
    end

    code --> task --> client --> yaml
```

No changes to: `mover.go`, `factory.go`, `app.go`, `feature.go`, or any tests outside the predicate package.

## Adding a new feature type (e.g. `emoji`)

```mermaid
flowchart TD
    subgraph step1["1 - Create internal/feature/emoji/"]
        ef["emoji.go\nimplements feature.Feature\n(Name + Run)"]
        ff["factory.go\nfunc Factory(deps, yaml.Node) Feature\ndecodes its own typed Config"]
    end

    subgraph step2["2 - Register in internal/app/app.go"]
        reg["func registry() feature.Registry {\n  return feature.Registry{\n    'mover': mover.Factory,\n    'emoji': emoji.Factory,  // add this line\n  }\n}"]
    end

    subgraph step3["3 - Configure in YAML (no more code)"]
        yml["features:\n  - name: prettify\n    type: emoji\n    config:\n      targetProjectId: '456'\n      prefix: '🎉'"]
    end

    step1 --> step2 --> step3
```

No changes to: `feature.go`, `mover/`, `predicate/`, `config/`, `cmd/`, or any existing tests.

## The feature registry dispatch

```mermaid
flowchart LR
    yaml["YAML config\nfeatures:\n  - name: triage\n    type: mover\n    config: ..."]

    reg["app.registry()\nmap[string]Factory\n'mover' -> mover.Factory"]

    build["reg.Build(fc, deps)\n1. lookup factory by fc.Type\n2. set deps.InstanceName = fc.Name\n3. call factory(deps, fc.Config)"]

    factory["mover.Factory\n1. decode yaml.Node -> MoverConfig\n2. validate sourceProjectID\n3. resolve predicate names\n4. return &MoverFeature{...}"]

    run["feature.Run(ctx)\nexecutes the feature"]

    yaml --> reg --> build --> factory --> run
```
