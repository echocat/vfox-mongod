//go:build test_e2e

package test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestE2E_mise_install(t *testing.T) {
	t.Cleanup(func() {
		Exec(t, "mise", "uninstall", "mongod")
		Exec(t, "mise", "plugin", "uninstall", "mongod")
	})

	ShouldExec(t, 0, "mise", "plugin", "link", "--force", "mongod", "..")
	ShouldExec(t, 0, "mise", "cache", "clear")
	ShouldExec(t, 0, "mise", "install", "mongod@latest")
	ShouldMatching(t, 0, `db version v\d+\.\d+\.\d+`, "mise", "exec", "mongod@latest", "--", "mongod", "--version")
}

func givenVfox(t *testing.T) {
	t.Helper()
	root, err := filepath.Abs("..")
	require.NoError(t, err)
	home := t.TempDir()
	vfoxHome := filepath.Join(home, ".version-fox")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("VFOX_HOME", vfoxHome)
	t.Setenv("VFOX_CACHE", filepath.Join(vfoxHome, "cache"))
	t.Setenv("MISE_CACHE_DIR", filepath.Join(home, "mise-cache"))
	t.Setenv("__VFOX_CURTMPPATH", "")
	t.Setenv("__VFOX_SHELL", "bash")
	t.Chdir(t.TempDir())

	pluginDir := filepath.Join(vfoxHome, "plugin")
	require.NoError(t, os.MkdirAll(pluginDir, 0755))
	require.NoError(t, os.Symlink(root, filepath.Join(pluginDir, "mongod")))
}

func TestE2E_vfox_install(t *testing.T) {
	givenVfox(t)
	ShouldExec(t, 0, "vfox", "install", "mongod@8.2.1")
}

func linkMongod(t *testing.T, version string) {
	t.Helper()
	stub := t.TempDir()
	bin := filepath.Join(stub, "bin")
	require.NoError(t, os.Mkdir(bin, 0755))
	name, script := "mongod", "#!/bin/sh\necho "+version+"\n"
	if runtime.GOOS == "windows" {
		name, script = "mongod.cmd", "@echo "+version+"\r\n"
	}
	require.NoError(t, os.WriteFile(filepath.Join(bin, name), []byte(script), 0755))
	ShouldExec(t, 0, "vfox", "link", "mongod@"+version, stub)
}

func TestE2E_vfox_use_linked(t *testing.T) {
	givenVfox(t)
	// Local selection must work even when no MongoDB download target can be resolved.
	t.Setenv("MONGOD_TARGET", "unsupported")
	for _, version := range []string{"8.0.9", "8.0.40", "8.0.41-rc1", "8.1.0-alpha1"} {
		linkMongod(t, version)
	}
	for _, version := range []string{"8", "8.0", "8.0.40"} {
		ShouldMatching(t, 0, `mongod@8\.0\.40`, "vfox", "use", "-p", "mongod@"+version)
	}
	ShouldMatching(t, 0, `mongod@8\.1\.0-alpha1`, "vfox", "use", "-p", "mongod@8.1.0-alpha1")
	output, code := Exec(t, "vfox", "use", "-p", "mongod@8.1")
	require.NotZero(t, code, output)
	require.Contains(t, output, "is not installed")
}
