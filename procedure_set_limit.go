package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type ProcedureLimitParams struct {
	// HasDailyLimit says whether the procedure has a daily limit. Set it with
	// a positive MaxDailyConversations to set a limit. Leave both unset to
	// remove the limit.
	HasDailyLimit bool `json:"has_daily_limit,omitempty"`

	// MaxDailyConversations is the maximum number of conversations per day.
	// A positive limit requires HasDailyLimit.
	MaxDailyConversations int `json:"max_daily_conversations,omitempty"`
}

// SetProcedureLimit updates the daily usage limit of a procedure. With a
// limit, the procedure is applied to at most MaxDailyConversations
// conversations per day. The gated version can keep its own limit.
//
// For a procedure managed on branches, the request fails with a
// failed_precondition error: make the change on a branch in the app instead.
//
// Note: requires a `Management` API key.
func (c *Client) SetProcedureLimit(ctx context.Context, procedureID string, p *ProcedureLimitParams) (*Procedure, error) {
	rsp, err := c.makeRequest(ctx, http.MethodPost, fmt.Sprintf("procedure/%s/limit", procedureID), p)
	if err != nil {
		return nil, err
	}
	defer rsp.Body.Close()

	if err := responseError(rsp); err != nil {
		return nil, err
	}

	var response struct {
		Procedure Procedure `json:"procedure"`
	}
	if err := json.NewDecoder(rsp.Body).Decode(&response); err != nil {
		return nil, err
	}
	return &response.Procedure, nil
}
