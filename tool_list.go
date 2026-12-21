package client

import (
	"context"
	"encoding/json"
	"net/http"
)

// ListTools lists your company's webhook, HTTP, async and draft tools,
// followed by the MCP tools it has switched on, from its own MCP servers and
// from MCP servers shared with every company. Interactive tools are omitted.
//
// Note: requires a `Management` API key.
func (c *Client) ListTools(ctx context.Context) ([]*Tool, error) {
	rsp, err := c.makeRequest(ctx, http.MethodGet, "tools", nil)
	if err != nil {
		return nil, err
	}
	defer rsp.Body.Close()

	if err := responseError(rsp); err != nil {
		return nil, err
	}

	var toolList ToolList
	if err := json.NewDecoder(rsp.Body).Decode(&toolList); err != nil {
		return nil, err
	}

	return toolList.Tools, nil
}
