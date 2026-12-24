//go:build !ios && !android

package cmd

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/netbirdio/netbird/client/internal/instance"
)

func instanceFlagCmd(t *testing.T, args ...string) *cobra.Command {
	t.Helper()
	cmd := &cobra.Command{Use: "test"}
	cmd.Flags().String(instance.Flag, instance.DefaultName, "")
	require.NoError(t, cmd.ParseFlags(args))
	return cmd
}

func TestCheckInstance(t *testing.T) {
	require.True(t, instance.IsDefault(), "the test process belongs to the default instance")

	assert.NoError(t, checkInstance(instanceFlagCmd(t)))
	assert.NoError(t, checkInstance(instanceFlagCmd(t, "--instance", "default")))
	assert.NoError(t, checkInstance(&cobra.Command{Use: "without-flag"}))
	// The process already resolved its resource names, so a flag that only the
	// command parser saw must not run against the default instance.
	assert.Error(t, checkInstance(instanceFlagCmd(t, "--instance", "work")))
	assert.Error(t, checkInstance(instanceFlagCmd(t, "--instance", "Not Valid")))
}

func TestInstanceDataDirs(t *testing.T) {
	t.Setenv("PROGRAMDATA", t.TempDir())

	assert.Empty(t, instanceDataDirs(""), "purging must never touch the default instance")
	for _, dir := range instanceDataDirs("work") {
		assert.Equal(t, instance.ServiceName("work"), filepath.Base(dir))
	}
}

func TestDesktopEntry(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("desktop entries exist on Linux only")
	}
	oldDir, oldUI := desktopEntryDir, desktopUIPath
	t.Cleanup(func() { desktopEntryDir, desktopUIPath = oldDir, oldUI })
	desktopEntryDir = t.TempDir()
	desktopUIPath = filepath.Join(desktopEntryDir, "netbird-ui")
	entry := filepath.Join(desktopEntryDir, "netbird-work.desktop")

	require.NoError(t, addDesktopEntry("work"))
	assert.NoFileExists(t, entry, "a host without the UI gets no entry")

	require.NoError(t, os.WriteFile(desktopUIPath, nil, 0o600))
	require.NoError(t, addDesktopEntry("work"))
	content, err := os.ReadFile(entry)
	require.NoError(t, err)
	assert.Contains(t, string(content), desktopUIPath+" --instance work\n")

	require.NoError(t, removeDesktopEntry("work"))
	assert.NoFileExists(t, entry)
	require.NoError(t, removeDesktopEntry("work"), "removing a missing entry must succeed")
}
