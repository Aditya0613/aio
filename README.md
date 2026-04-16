# AIO Temp - Standard Handler Module

This is a separate repository containing the standard handler implementation that was extracted from `aqfer-io`. It provides a self-contained handler that can be used independently.

## Purpose

This repository contains the `std_handler` that was previously part of the `aqfer-io` internal codebase. It has been extracted into a separate module to provide better modularity and reusability.

## Usage

### As a Standalone Module

```go
import "github.com/aqfer/aio_temp"

// Create a new handler instance
handler := aio_temp.NewStdHandler()

// Use the handler with your graph implementation
```

### Integration with aqfer-io

To use this handler in the main `aqfer-io` repository:

1. Add this module as a dependency in `aqfer-io/go.mod`:
   ```
   require github.com/aqfer/aio_temp v1.0.0
   ```

2. Import and use in your code:
   ```go
   import "github.com/aqfer/aio_temp"
   
   // Replace the internal std_handler with this external one
   handler := aio_temp.NewStdHandler()
   ```

3. Ensure your Graph implementation satisfies the `aio_temp.Graph` interface
4. Ensure your request/response types are compatible with `aio_temp.Req` and `aio_temp.Resp`

## API

### Handler Interface

The handler implements the following interface:

```go
type Handler interface {
    GetEdges(r *Req, g Graph, id NodeId, params *Params) (any, error)
    GetEdge(r *Req, g Graph, id, neighborID NodeId, params *Params) (any, error)
    SetEdge(r *Req, g Graph, id, neighborID NodeId, params *Params, attributes map[string]any) (any, error)
    SetEdges(r *Req, g Graph, id NodeId, neighborIDs map[NodeId]*EdgePayload, params *Params) (any, error)
    DeleteEdge(r *Req, g Graph, id, neighborID NodeId, params *Params) (any, error)
    DeleteEdges(r *Req, g Graph, id NodeId, params *Params) (any, error)
}
```

### Key Types

- `NodeId`: String type representing a node identifier
- `Graph`: Interface for graph operations
- `Handler`: Interface for handling graph requests
- `Req`: Request structure
- `Resp`: Response structure
- `EdgePayload`: Structure for edge data
- `Params`: Additional parameters for handlers

## Dependencies

This module only depends on:
- `github.com/julienschmidt/httprouter` for HTTP routing types

## Building

```bash
go build .
```

## Testing

```bash
go test ./...
```

## Migration from aqfer-io

If migrating from using the internal `std_handler` in `aqfer-io`:

1. Replace imports of `github.com/aqfer/aqfer-io/internal/graph` with `github.com/aqfer/aio_temp`
2. Replace `graph.NewStdHandler()` calls with `aio_temp.NewStdHandler()`
3. Update any type references from `graph.*` to `aio_temp.*`
4. Ensure your Graph implementation satisfies the new interface contract