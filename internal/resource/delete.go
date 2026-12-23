package resource

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// Delete removes a resource identified by its internal numeric ID.
func Delete(ctx context.Context, c *freeagent.Client, name, endpoint, id string) error {
	if err := validate.ID(name, id); err != nil {
		return err
	}

	if err := c.APIRequest(ctx, http.MethodDelete, endpoint+"/"+id, nil, nil); err != nil {
		return fmt.Errorf("delete %s: %w", name, err)
	}
	return nil
}
