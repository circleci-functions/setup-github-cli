package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"
	"gotest.tools/v3/skip"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk/sdktest"
)

func TestSetOutputs(t *testing.T) {
	root := resolvedTempDir(t)
	ghBin := writeFile(t, filepath.Join(root, "v2.37.0", "bin", "gh"))

	srv := sdktest.NewServer(t)
	err := setOutputs(context.Background(), srv.Client(), "v2.37.0", ghBin)
	assert.NilError(t, err)
	assert.Check(t, cmp.DeepEqual(srv.Outputs(), map[string]any{
		"version": "2.37.0",
		"path":    filepath.Join(root, "v2.37.0"),
	}))
}

func TestInstallRoot(t *testing.T) {
	t.Run("binary in a bin directory", func(t *testing.T) {
		root := resolvedTempDir(t)
		ghBin := writeFile(t, filepath.Join(root, "install", "bin", "gh"))
		assert.Check(t, cmp.Equal(installRoot(ghBin), filepath.Join(root, "install")))
	})

	t.Run("binary without a bin directory", func(t *testing.T) {
		root := resolvedTempDir(t)
		ghBin := writeFile(t, filepath.Join(root, "install", "gh"))
		assert.Check(t, cmp.Equal(installRoot(ghBin), filepath.Join(root, "install")))
	})

	t.Run("symlink to an installed binary", func(t *testing.T) {
		skip.If(t, runtime.GOOS == "windows", "symlinks need privileges on windows")
		root := resolvedTempDir(t)
		ghBin := writeFile(t, filepath.Join(root, "install", "bin", "gh"))
		link := filepath.Join(root, "onpath", "gh")
		assert.NilError(t, os.MkdirAll(filepath.Dir(link), 0o750))
		assert.NilError(t, os.Symlink(ghBin, link))
		assert.Check(t, cmp.Equal(installRoot(link), filepath.Join(root, "install")))
	})
}

func resolvedTempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	assert.NilError(t, err)
	return dir
}

func writeFile(t *testing.T, path string) string {
	t.Helper()
	assert.NilError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	assert.NilError(t, os.WriteFile(path, []byte("gh"), 0o600))
	return path
}

func TestSetOutputsAreDeclared(t *testing.T) {
	srv := sdktest.NewServer(t)
	assert.NilError(t, setOutputs(context.Background(), srv.Client(), "v2.37.0", "/opt/gh/bin/gh"))
	declared := map[string]bool{}
	for _, o := range outputs {
		declared[o.Name] = true
	}
	for name := range srv.Outputs() {
		assert.Check(t, declared[name], "output %q is set but not declared", name)
	}
}

func TestOutputsAreValid(t *testing.T) {
	err := functionyaml.Validate(functionyaml.Descriptor{Name: "setup-github-cli", Outputs: outputs})
	assert.NilError(t, err)
}

func TestSetOutput_OutputsUnavailable(t *testing.T) {
	srv := sdktest.NewServer(t)
	srv.RefuseOutputs()

	err := setOutput(context.Background(), srv.Client(), outputs[0].Name, "value")
	assert.NilError(t, err)
	assert.Check(t, cmp.Len(srv.Outputs(), 0))
}
