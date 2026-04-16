package aio_temp

import (
	"fmt"
	"net/http"
	"time"

	"github.com/julienschmidt/httprouter"
)

// Error constants
const (
	BadReq = "BadRequest"
)

// AppLogger and LogCollector interfaces for Req struct
type AppLogger interface{}
type LogCollector interface{}

// Resource type for Req struct
type Resource int

// Req represents a request
type Req struct {
	Cid          string
	Tenant       string
	EntityID     string
	HTTPReq      *http.Request
	AppLogger    AppLogger
	Params       httprouter.Params
	LogCollector LogCollector
	Operand      any
	ReqTime      time.Time
	IsBatch      bool
	Resource     Resource
}

// Resp represents a response
type Resp struct {
	Headers        http.Header `json:"headers"`
	StatusCode     int         `json:"status_code"`
	Payload        any         `json:"payload"`
	Err            error       `json:"err"`
	ExternalLogs   string      `json:"external_logs"`
	ResponseLength int
}

// BadRequest error type
type BadRequest struct {
	msg     string
	errCode string
}

func (br *BadRequest) Error() string {
	return br.msg
}

func (br *BadRequest) GetErrorCode() string {
	return br.errCode
}

func (br *BadRequest) SetErrorCode(errCode string) {
	br.errCode = errCode
}

// ErrBadRequest creates a new BadRequest error
func ErrBadRequest(format string, params ...any) *BadRequest {
	return &BadRequest{msg: fmt.Sprintf(format, params...), errCode: BadReq}
}

// NodeId is type-domain-key triple
type NodeId string

// Edge represents stand-alone edge
type Edge struct {
	Source      NodeId
	Target      NodeId
	EdgePayload *EdgePayload
}

// NeighborMap is a map of neighborId to its payload
type NeighborMap map[NodeId]*EdgePayload

// Node represents a single node in the graph
type Node struct {
	Id           NodeId
	Neighbors    NeighborMap
	ModifiedAt   time.Time
	CreatedAt    time.Time
	Version      string
	CustomerAttr map[string]any `json:"customer_attributes"`
	ProductAttr  map[string]any `json:"product_attributes"`
}

// Params represents additional parameters being passed to the handler.
type Params struct {
	// HTTP query parameters
	Query map[string][]string
}

// Graph is an interface to the underlying persistent graph.
type Graph interface {
	// Get returns the Node corresponding to the given id. The node is loaded from the persistent store if needed.
	// Returns a nil if there is node corresponding to the given id.
	Get(id NodeId) (*Node, error)

	// LoadAll is a convenience function which loads the given set of nodes to a node cache.
	// It does not load those that are already in the cache.
	LoadAll(ids []NodeId) error
	// AddEdge arranges to set up a bidirectional edge between the given nodes. It merely records the fact that
	// such an edge is to be created the future. No I/O is performed until Resolve is called.
	AddEdge(id1, id2 NodeId, edgePayload *EdgePayload)
	// DeleteEdge arranges to remove the edge between the given nodes, if any. It merely records the fact that
	// such an edge is to be removed. No I/O is performed until Resolve is called.
	DeleteEdge(id1, id2 NodeId)

	// Add/Updates the given edge attributes between 2 nodes
	AddEdgeAttributes(id1, id2 NodeId, attributes map[string]any)
	// Deletes the given edge attributes between 2 nodes
	DeleteEdgeAttributes(id1, id2 NodeId, attributes map[string]any)

	// Resolve effects Add/Delete graph operations recorded so far.
	// It loads the nodes that are required but not in cache, updates them as appropriate
	// Get also will return the up-to-date nodes unless Add/Delete graph operations intervene.
	Resolve() error

	// Creates a new empty node in the graph, and adds it to the cache
	NewNode(id NodeId)

	SetModifiedTime(modified time.Time)
}

// Handler is the interface through which graph actions take place
type Handler interface {
	// GetEdges returns the Node for the given id
	GetEdges(r *Req, g Graph, id NodeId, params *Params) (any, error)
	// GetEdge returns the edge between the given nodes, if any
	GetEdge(r *Req, g Graph, id, neighborID NodeId, params *Params) (any, error)
	// SetEdge adds an edge if not already present
	SetEdge(r *Req, g Graph, id, neighborID NodeId, params *Params, attributes map[string]any) (any, error)
	// SetEdges replaces all the Neighbors for the given Node with the given neighbors
	SetEdges(r *Req, g Graph, id NodeId, neighborIDs map[NodeId]*EdgePayload, params *Params) (any, error)
	// DeleteEdge removes a single edge if present
	DeleteEdge(r *Req, g Graph, id, neighborID NodeId, params *Params) (any, error)
	// DeleteEdges removes all edges for the given node
	DeleteEdges(r *Req, g Graph, id NodeId, params *Params) (any, error)
}

type EdgePayload struct {
	CreatedAt          int64          `json:"c"`
	ModifiedAt         int64          `json:"m"`
	Attributes         map[string]any `json:"a"`
	CustomerAttributes map[string]any `json:"ca"`
	ProductAttributes  map[string]any `json:"pa"`
}