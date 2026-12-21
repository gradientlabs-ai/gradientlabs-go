package client

import (
	"context"
	"net/http"
	"net/url"
)

type HandOffTargetDeleteParams struct {
	// ID is the identifier you gave the hand-off target when you created it.
	ID string `json:"id"`
}

// DeleteHandOffTarget deletes a hand-off target. Deleting a target that is
// already deleted succeeds. It fails with a 404 error when no hand-off target
// has the ID, and with a 400 error when the target is still used by a
// procedure or by an agent's hand-off rules.
//
// Note: requires a `Management` API key.
func (c *Client) DeleteHandOffTarget(ctx context.Context, p *HandOffTargetDeleteParams) error {
	path := "hand-off-targets?" + url.Values{"id": {p.ID}}.Encode()
	rsp, err := c.makeRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return err
	}
	defer rsp.Body.Close()

	if err := responseError(rsp); err != nil {
		return err
	}
	return nil
}
