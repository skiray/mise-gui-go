package mise

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// LSQuery narrows what `mise ls` lists.
type LSQuery struct {
	// Tool restricts the listing to one tool; "" lists every tool mise knows.
	Tool string
	// Global lists only the global config's requests.
	Global bool
	// Project lists only the nearest project config's requests. It needs Dir
	// to point inside the project: mise reads the nearest config above Dir.
	Project bool
	// Installed hides requested versions that are not installed.
	Installed bool
	// Dir is the directory mise runs in; "" uses the client's own.
	Dir string
}

func (q LSQuery) args() []string {
	args := []string{"ls"}
	if q.Tool != "" {
		args = append(args, q.Tool)
	}
	if q.Global {
		args = append(args, "--global")
	}
	if q.Project {
		args = append(args, "--project")
	}
	if q.Installed {
		args = append(args, "--installed")
	}
	return append(args, "--json")
}

// LS decodes `mise ls --json`.
//
// Without a tool mise prints an object keyed by tool name; with one it prints
// a bare array. Both are accepted, and the array is filed under the tool name
// that was asked for.
func (c *Client) LS(ctx context.Context, q LSQuery) (map[string][]ToolVersion, error) {
	dir := q.Dir
	if dir == "" {
		dir = c.Dir
	}
	res, err := c.Run(ctx, RunOptions{Timeout: DefaultReadTimeout, Dir: dir}, q.args()...)
	if err != nil {
		return nil, err
	}
	tools, err := DecodeLS([]byte(res.StdoutText()))
	if err != nil {
		return nil, fmt.Errorf("mise ls: %w", err)
	}
	if q.Tool != "" && len(tools) == 1 {
		for _, versions := range tools {
			if len(versions) == 0 {
				continue
			}
			return map[string][]ToolVersion{q.Tool: versions}, nil
		}
	}
	return tools, nil
}

// DecodeLS decodes either shape of `mise ls --json`.
func DecodeLS(b []byte) (map[string][]ToolVersion, error) {
	trimmed := strings.TrimSpace(string(b))
	if trimmed == "" || trimmed == "null" {
		return map[string][]ToolVersion{}, nil
	}
	var byTool map[string][]ToolVersion
	if err := json.Unmarshal(b, &byTool); err == nil {
		if byTool == nil {
			byTool = map[string][]ToolVersion{}
		}
		return byTool, nil
	}
	var versions []ToolVersion
	if err := json.Unmarshal(b, &versions); err == nil {
		if len(versions) == 0 {
			return map[string][]ToolVersion{}, nil
		}
		return map[string][]ToolVersion{"": versions}, nil
	}
	return nil, fmt.Errorf("unrecognized mise ls json: %.120s", trimmed)
}

// ToolNames returns the sorted tool names of a listing.
func ToolNames(tools map[string][]ToolVersion) []string {
	names := make([]string, 0, len(tools))
	for name := range tools {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// ActiveVersion returns the version the tool is set to in this directory, or
// "" when none of its listed versions is active.
func ActiveVersion(versions []ToolVersion) (ToolVersion, bool) {
	for _, v := range versions {
		if v.Active {
			return v, true
		}
	}
	return ToolVersion{}, false
}

// InstalledCount counts the versions that are really on disk.
func InstalledCount(versions []ToolVersion) int {
	n := 0
	for _, v := range versions {
		if v.Installed {
			n++
		}
	}
	return n
}
