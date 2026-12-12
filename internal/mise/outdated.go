package mise

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Outdated lists the tools whose installed version is not the newest one.
//
// Without inactive mise only looks at tools the current config requests, which
// hides versions the user installed but no config asks for: the dashboard and
// the tool page want those too.
func (c *Client) Outdated(ctx context.Context, inactive, withBump bool) (map[string]OutdatedInfo, error) {
	args := []string{"outdated", "--json"}
	if inactive {
		args = append(args, "--inactive")
	}
	if withBump {
		args = append(args, "--bump")
	}
	res, err := c.Run(ctx, RunOptions{Timeout: 60 * time.Second}, args...)
	if err != nil {
		return nil, err
	}
	return DecodeOutdated([]byte(res.StdoutText()))
}

// DecodeOutdated decodes `mise outdated --json`: a map keyed by tool name,
// with "skill:" entries for skills.
func DecodeOutdated(b []byte) (map[string]OutdatedInfo, error) {
	trimmed := strings.TrimSpace(string(b))
	if trimmed == "" || trimmed == "null" {
		return map[string]OutdatedInfo{}, nil
	}
	var byKey map[string]OutdatedInfo
	if err := json.Unmarshal(b, &byKey); err != nil {
		return nil, fmt.Errorf("unrecognized mise outdated json: %w", err)
	}
	for key, info := range byKey {
		info.Key = key
		byKey[key] = info
	}
	return byKey, nil
}
