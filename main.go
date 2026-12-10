// Command setup-github-cli installs the GitHub CLI (gh) and, with --configure,
// authenticates it with a Personal Access Token: it exports the token into
// $BASH_ENV for later steps and registers gh as git's credential helper.
//
// Supported platforms: linux and darwin, on amd64 and arm64.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/alecthomas/kong"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"

	"github.com/circleci-functions/setup-github-cli/ghcli"
)

type cli struct {
	Version    string `help:"GitHub CLI version to install (a full X.Y.Z release, e.g. 2.37.0) or 'latest'." default:"latest" example:"2.37.0"`
	MaxRetries int    `name:"max-retries" help:"Number of retries when resolving the latest GitHub CLI release." default:"5"`
	InstallDir string `name:"install-dir" help:"Base directory for GitHub CLI installs." default:"~/.cache/setup-github-cli"`
	BinDir     string `name:"bin-dir" help:"Link gh into this directory instead of discovering one on PATH." hidden:"" default:""`
	BaseURL    string `name:"base-url" help:"Override the GitHub base URL releases are fetched from." hidden:"" default:""`
	Configure  bool   `help:"After installing, authenticate gh with a Personal Access Token and configure it for git." default:"false"`
	Token      string `help:"Name of the environment variable holding the GitHub token. Only used with --configure." default:"GITHUB_TOKEN"`
	Hostname   string `help:"GitHub hostname to authenticate against. Only used with --configure." default:"github.com"`
}

func (c *cli) Run(ctx context.Context, client *sdk.Client) error {
	var token string
	if c.Configure {
		var err error
		if token, err = ghcli.TokenFromEnv(c.Token); err != nil {
			return err
		}
	}

	version, err := ghcli.ResolveVersion(ctx, c.BaseURL, c.Version, c.MaxRetries)
	if err != nil {
		return fmt.Errorf("resolve version: %w", err)
	}
	fmt.Fprintf(os.Stderr, "setup-github-cli: resolved %q → %s\n", c.Version, version)

	ghBin, err := ghcli.EnsureInstalled(ctx, version, ghcli.InstallOptions{
		InstallDir: expandHome(c.InstallDir),
		BinDir:     c.BinDir,
		BaseURL:    c.BaseURL,
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "setup-github-cli: gh installed at %s\n", ghBin)

	if err := setOutputs(ctx, client, version, ghBin); err != nil {
		return err
	}

	if c.Configure {
		return ghcli.Configure(ctx, ghBin, ghcli.ConfigureOptions{
			Hostname: c.Hostname,
			Token:    token,
		})
	}
	return nil
}

// expandHome resolves a leading ~ against the home directory, which kong leaves
// literal.
func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, strings.TrimPrefix(p, "~"))
		}
	}
	return p
}

func main() {
	sdk.Run(run)
}

func run(ctx context.Context, client *sdk.Client) error {
	var flags cli
	kCtx := kong.Parse(&flags,
		kong.Name("setup-github-cli"),
		kong.Description("Install the GitHub CLI (gh), optionally authenticating it with a Personal Access Token. Use this function instead of the circleci/github-cli orb."),
		kong.UsageOnError(),
		functionyaml.Embed(outputs...),
	)
	kCtx.BindTo(ctx, (*context.Context)(nil))
	kCtx.Bind(client)
	return kCtx.Run(ctx)
}
