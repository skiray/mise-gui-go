package mise

import (
	"context"
	"strings"
	"time"
)

// Version returns mise's own version, as `mise --version` prints it.
func (c *Client) Version(ctx context.Context) (string, error) {
	res, err := c.Run(ctx, RunOptions{Timeout: 5 * time.Second}, "--version")
	if err != nil {
		return "", err
	}
	for _, line := range res.Stdout {
		if v := strings.TrimSpace(line); v != "" {
			return v, nil
		}
	}
	return "", nil
}
