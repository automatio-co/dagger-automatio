// Give a task to an Automatio AI agent, search the web, read a page or take a screenshot in a Dagger pipeline.
//
// The agent works on Automatio's servers: it can search the web, read pages and
// answer with text, for example a changelog summary, a check of a dependency's
// release notes, or an explanation of a failed test log. The module needs an
// API key from https://automatio.ai/integrations?tab=api-keys. A key for tasks
// has "Agent runs" switched on. An account is free to start.
package automatio

import (
	"context"
	"fmt"
	"strings"
	"time"

	"dagger.io/dagger/core"
)

// Loads the program of a release for the machine it runs on and checks its checksum.
const install = `set -eu
case "$(uname -m)" in
  x86_64) arch=amd64 ;;
  aarch64) arch=arm64 ;;
  *) echo "no build for $(uname -m)" >&2; exit 1 ;;
esac
file="automatio_linux_$arch.tar.gz"
from="https://github.com/automatio-co/cli/releases/download/v$CLI_VERSION"
cd /tmp
wget -q "$from/$file" "$from/checksums.txt"
grep " $file\$" checksums.txt | sha256sum -c -
tar -xzf "$file" -C /usr/local/bin automatio
rm "$file" checksums.txt`

// Tasks for an Automatio agent.
type Automatio struct {
	// +private
	APIKey *core.Secret
	// +private
	Version string
}

// Set the API key once for all functions.
func New(
	// API key from automatio.ai, for example env://AUTOMATIO_API_KEY.
	apiKey *core.Secret,
	// Version of the automatio command, see https://github.com/automatio-co/cli/releases
	// +default="1.1.0"
	version string,
) *Automatio {
	return &Automatio{APIKey: apiKey, Version: version}
}

// Give an agent a task and return its answer. A task usually takes one to ten minutes and uses credits of the account.
// +cache="session"
func (m *Automatio) Run(
	ctx context.Context,
	// What the agent should do, in plain words.
	goal string,
	// A file that belongs to the goal, for example a test log or a diff. Goal and file together hold at most 25,000 characters.
	// +optional
	input *core.File,
	// Minutes to wait for the answer.
	// +default=15
	waitMinutes int,
	// AI model for this task. Without it, the default of the account is used.
	// +optional
	model string,
) (string, error) {
	if strings.TrimSpace(goal) == "" {
		return "", fmt.Errorf("the goal is empty")
	}
	if waitMinutes < 1 {
		return "", fmt.Errorf("wait-minutes must be 1 or more")
	}
	args := []string{"run", "--quiet", "--timeout", fmt.Sprintf("%dm", waitMinutes)}
	if model != "" {
		args = append(args, "--model="+model)
	}
	c := m.Container()
	if input != nil {
		c = c.WithMountedFile("/work/input", input)
		args = append(args, "--file", "/work/input")
	}
	return call(c, append(args, "--", goal)).Stdout(ctx)
}

// Search the web and return titles, addresses and short previews.
// +cache="session"
func (m *Automatio) Search(
	ctx context.Context,
	// The words to search for.
	query string,
) (string, error) {
	return call(m.Container(), []string{"search", "--", query}).Stdout(ctx)
}

// Read a public web page and return its text as Markdown.
// +cache="session"
func (m *Automatio) Read(
	ctx context.Context,
	// Address of the page.
	url string,
) (string, error) {
	return call(m.Container(), []string{"read", "--quiet", "--", url}).Stdout(ctx)
}

// Take a picture (PNG) of a public web page.
// +cache="session"
func (m *Automatio) Screenshot(
	// Address of the page.
	url string,
	// Screen to show the page on: desktop, tablet or mobile.
	// +default="desktop"
	device string,
	// Take the whole page, not only the visible part.
	// +optional
	fullPage bool,
) *core.File {
	args := []string{"screenshot", "--output", "/work/screenshot.png", "--device", device}
	if fullPage {
		args = append(args, "--full-page")
	}
	return call(m.Container(), append(args, "--", url)).File("/work/screenshot.png")
}

// A small Alpine container with the automatio command and the API key, for everything else the command can do.
func (m *Automatio) Container() *core.Container {
	return core.NewContainer().
		From("alpine:3.23").
		WithEnvVariable("CLI_VERSION", m.Version).
		WithExec([]string{"sh", "-c", install}).
		WithWorkdir("/work").
		WithSecretVariable("AUTOMATIO_API_KEY", m.APIKey)
}

// The answer to the same question changes over time, so a call is never taken from the cache of an earlier run.
func call(c *core.Container, args []string) *core.Container {
	return c.
		WithEnvVariable("CALLED_AT", time.Now().UTC().Format(time.RFC3339Nano)).
		WithExec(append([]string{"automatio"}, args...))
}
