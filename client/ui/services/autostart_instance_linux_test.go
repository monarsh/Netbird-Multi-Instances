//go:build linux && !android

package services

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAutostartEntryPerInstance(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	work := autostartEntry{name: "netbird-work", args: []string{"--instance", "work"}}
	home := autostartEntry{name: "netbird-home", args: []string{"--instance", "home"}}

	require.NoError(t, work.disable(), "disabling a missing entry must succeed")
	require.NoError(t, work.set(true))
	require.NoError(t, home.set(true))

	content, err := os.ReadFile(filepath.Join(dir, "autostart", "netbird-work.desktop"))
	require.NoError(t, err)
	assert.Contains(t, string(content), "Exec=env ")
	assert.Contains(t, string(content), `" --instance work`+"\n")

	require.NoError(t, work.set(false))
	enabled, err := work.enabled()
	require.NoError(t, err)
	assert.False(t, enabled)
	enabled, err = home.enabled()
	require.NoError(t, err)
	assert.True(t, enabled, "the entry of another instance must stay")
}
