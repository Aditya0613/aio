package aio_temp

type stdHandler struct{}

// NewStdHandler creates a new instance of the standard handler
// This function can be called from aqfer-io to get the handler implementation
func NewStdHandler() Handler {
	return &stdHandler{}
}

func (sh stdHandler) GetEdges(_ *Req, g Graph, id NodeId, _ *Params) (any, error) {
	var resp *Resp
	n, err := g.Get(id)
	if err != nil {
		return resp, err
	}
	if n == nil {
		return resp, nil
	}
	return &Resp{Payload: n}, nil
}

func (sh stdHandler) GetEdge(_ *Req, g Graph, id, neighborID NodeId, _ *Params) (any, error) {
	var resp *Resp
	n, err := g.Get(id)
	if err != nil {
		return resp, err
	}
	if n != nil {
		if payload, ok := n.Neighbors[neighborID]; ok {
			return &Resp{Payload: &Edge{Source: id, Target: neighborID, EdgePayload: payload}}, nil
		}
	}
	return resp, nil
}

func (sh stdHandler) SetEdge(_ *Req, g Graph, id, neighborID NodeId, _ *Params, attributes map[string]any) (any, error) {
	g.AddEdge(id, neighborID, &EdgePayload{Attributes: attributes})
	return &Resp{}, nil
}

func (sh stdHandler) DeleteEdge(_ *Req, g Graph, id, neighborID NodeId, _ *Params) (any, error) {
	g.DeleteEdge(id, neighborID)
	return &Resp{}, nil
}

func (sh stdHandler) DeleteEdges(_ *Req, g Graph, id NodeId, _ *Params) (any, error) {
	var resp *Resp
	v, err := g.Get(id)
	if err != nil {
		return resp, err
	}

	if v != nil { // Delete existing edges
		for nei := range v.Neighbors {
			g.DeleteEdge(id, nei)
		}
	}
	return resp, nil
}

func (sh stdHandler) SetEdges(_ *Req, g Graph, id NodeId, neighborIDs map[NodeId]*EdgePayload, _ *Params) (any, error) {
	var resp *Resp
	if len(neighborIDs) == 0 {
		return resp, ErrBadRequest("need at least 2 nodes to create an edge")
	}

	v, err := g.Get(id)
	if err != nil {
		return resp, err
	}

	if v != nil { // Delete existing edges
		for nei := range v.Neighbors {
			g.DeleteEdge(id, nei)
		}
	}
	// Add new edges
	for key, payload := range neighborIDs {
		g.AddEdge(id, key, payload)
	}
	return resp, nil
}
