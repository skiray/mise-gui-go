package mise

import (
	"context"
	"strings"
	"time"
)

// Install installs one tool version, streaming its output.
//
// mise downloads and extracts here, so the write timeout applies. The spec is
// "tool@version"; the caller shows the command before running it.
func (c *Client) Install(ctx context.Context, spec string, opts RunOptions) (*Result, error) {
	opts.Timeout = writeTimeout(opts.Timeout)
	return c.Run(ctx, opts, "install", spec)
}

// PreviewInstall runs the same command with --dry-run: mise prints what it
// would do without downloading anything. The UI shows this next to the command
// so "execute" is never a surprise.
func (c *Client) PreviewInstall(ctx context.Context, spec string) (*Result, error) {
	return c.Run(ctx, RunOptions{Timeout: DefaultReadTimeout}, "install", spec, "--dry-run")
}

// UseInProject points one project's config at tool@version. It runs from the
// user's directory and passes the project with --path, so the app's own
// working directory never decides which project is edited.
func (c *Client) UseInProject(ctx context.Context, projectDir, spec string) (*Result, error) {
	return c.Run(ctx, RunOptions{Timeout: 60 * time.Second}, "use", "--path", projectDir, spec)
}

// Upgrade upgrades one tool, or everything when tool is empty. With bump, the
// newest release overall is installed and the version in the config updated.
// With inactive, versions no config asks for are upgraded too, which is what
// the app's "upgradable" count is about.
func (c *Client) Upgrade(ctx context.Context, tool string, bump, inactive bool, opts RunOptions) (*Result, error) {
	args := []string{"upgrade"}
	if tool != "" {
		args = append(args, tool)
	}
	if inactive {
		args = append(args, "--inactive")
	}
	if bump {
		args = append(args, "--bump")
	}
	opts.Timeout = writeTimeout(opts.Timeout)
	return c.Run(ctx, opts, args...)
}

// PreviewUpgrade shows what an upgrade would do.
func (c *Client) PreviewUpgrade(ctx context.Context, tool string, bump, inactive bool) (*Result, error) {
	args := []string{"upgrade"}
	if tool != "" {
		args = append(args, tool)
	}
	if inactive {
		args = append(args, "--inactive")
	}
	if bump {
		args = append(args, "--bump")
	}
	args = append(args, "--dry-run")
	return c.Run(ctx, RunOptions{Timeout: DefaultReadTimeout}, args...)
}

// Prunable lists what Prune would remove, as mise prints it.
func (c *Client) Prunable(ctx context.Context) (*Result, error) {
	return c.Run(ctx, RunOptions{Timeout: DefaultReadTimeout}, "ls", "--prunable")
}

// writeTimeout keeps a write bounded even when the caller forgot to ask.
func writeTimeout(d time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return DefaultWriteTimeout
}

// CommandText is the command as the UI shows it, without the executable path.
func CommandText(args ...string) string {
	return "mise " + strings.Join(args, " ")
}
