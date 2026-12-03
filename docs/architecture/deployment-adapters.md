# Deployment Adapter Class Diagrams

Kode Stream has no single `DeploymentMode` interface. Each deployment concern varies behind its own small abstraction.

## Runtime And Storage

`RuntimeConfig` supplies policy to storage configuration. `StorageProvider` is the persistence seam.

```mermaid
classDiagram
  direction LR

  class RuntimeConfig {
    +RuntimeMode Mode
    +string BindAddress
    +map~Capability,bool~ Capabilities
  }
  class RuntimeMode {
    <<enumeration>>
    local
    cloud
  }
  class StorageConfigResolver {
    <<function>>
    +ResolveConfig(runtime, paths, getenv) Config
  }
  class StorageProvider {
    <<interface>>
    +Name() string
    +Repositories() RepositoryBundle
    +SQLStore() *SQLStore
    +Close() error
  }
  class DataDirProvider
  class SQLiteProvider
  class PostgresProvider

  RuntimeConfig --> RuntimeMode : Mode
  StorageConfigResolver --> RuntimeConfig : reads
  StorageConfigResolver --> StorageProvider : selects
  DataDirProvider ..|> StorageProvider
  SQLiteProvider ..|> StorageProvider
  PostgresProvider ..|> StorageProvider
```
