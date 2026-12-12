package mise

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// RemoteVersions lists the versions of a tool that mise could install.
//
// mise caches the list itself; "force refresh" means clearing that cache with
// `mise cache clear <tool>` rather than inventing a local TTL.
func (c *Client) RemoteVersions(ctx context.Context, tool string, prerelease bool) ([]RemoteVersion, error) {
	args := []string{"ls-remote", tool, "--json"}
	if prerelease {
		args = append(args, "--prerelease")
	}
	res, err := c.Run(ctx, RunOptions{Timeout: 60 * time.Second}, args...)
	if err != nil {
		return nil, err
	}
	return DecodeRemoteVersions([]byte(res.StdoutText()))
}

// DecodeRemoteVersions accepts the object array mise prints, and a bare string
// array as a fallback for backends that report nothing else.
func DecodeRemoteVersions(b []byte) ([]RemoteVersion, error) {
	trimmed := strings.TrimSpace(string(b))
	if trimmed == "" || trimmed == "null" {
		return nil, nil
	}
	var versions []RemoteVersion
	if err := json.Unmarshal(b, &versions); err == nil {
		return versions, nil
	}
	var names []string
	if err := json.Unmarshal(b, &names); err == nil {
		out := make([]RemoteVersion, 0, len(names))
		for _, n := range names {
			out = append(out, RemoteVersion{Version: n})
		}
		return out, nil
	}
	return nil, fmt.Errorf("unrecognized mise ls-remote json: %.120s", trimmed)
}
