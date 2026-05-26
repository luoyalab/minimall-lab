# MiniMall Protocol

This module owns the public gRPC contract for MiniMall services.

```text
proto/<domain>/*.proto
  -> gen/go/pb
```

Service implementations depend on this module through `minimall-protocol/gen/go/pb`. Keep transport contracts here, and keep service internals in the main service module.
