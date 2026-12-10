package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"
)

// outputs are the values setup-github-cli hands to later steps in the job, read
// with ${{ steps.<id>.outputs.<name> }}.
var outputs = []functionyaml.Output{
	{Name: "version", Type: "string", Description: "The exact gh version that was installed, such as 2.37.0, never latest."},
	{Name: "path", Type: "string", Description: "The install root of gh, the directory that holds its bin directory."},
}

// setOutputs sets the outputs of a successful install, given the resolved
// version tag and the path to the installed gh binary. A run outside a job is
// not an error.
func setOutputs(ctx context.Context, client *sdk.Client, version, ghBin string) error {
	if err := setOutput(ctx, client, "version", strings.TrimPrefix(version, "v")); err != nil {
		return err
	}
	return setOutput(ctx, client, "path", installRoot(ghBin))
}

// installRoot returns the directory that holds the bin directory containing
// ghBin, or the directory holding ghBin when it is not in a bin directory. A
// symlink to the binary is resolved first, so a link on PATH reports the
// install it points at.
func installRoot(ghBin string) string {
	if resolved, err := filepath.EvalSymlinks(ghBin); err == nil {
		ghBin = resolved
	}
	dir := filepath.Dir(ghBin)
	if filepath.Base(dir) == "bin" {
		return filepath.Dir(dir)
	}
	return dir
}

// setOutput sets one output. A run outside a job, or from a run step rather
// than as a function step, has nowhere to publish it and is not an error.
func setOutput(ctx context.Context, client *sdk.Client, name string, value any) error {
	err := client.SetOutput(ctx, name, value)
	if err != nil && !errors.Is(err, sdk.ErrNoServer) && !errors.Is(err, sdk.ErrOutputsUnavailable) {
		return fmt.Errorf("set output %s: %w", name, err)
	}
	return nil
}
