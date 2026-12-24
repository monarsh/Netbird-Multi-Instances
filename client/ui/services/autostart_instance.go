//go:build !android && !ios && !freebsd && !js

package services

import (
	"errors"
	"fmt"

	"github.com/netbirdio/netbird/client/internal/instance"
)

// errAutostartUnsupported mirrors application.ErrAutostartNotSupported for the
// entries this package writes itself.
var errAutostartUnsupported = errors.New("autostart of named instances is not supported on this platform")

// autostartEntry is the login entry of one named instance. The Wails manager
// finds its entry by executable path, and all instances run the same executable,
// so it would replace the entry of another instance with its own. The entries
// here are found by name and hidden from that search.
type autostartEntry struct {
	name string
	args []string
}

func currentAutostartEntry() autostartEntry {
	return autostartEntry{
		name: instance.Suffixed("netbird"),
		args: []string{"--" + instance.Flag, instance.Name()},
	}
}

func (e autostartEntry) set(enabled bool) error {
	if enabled {
		if err := e.enable(); err != nil {
			return fmt.Errorf("enable autostart: %w", err)
		}
		return nil
	}
	if err := e.disable(); err != nil {
		return fmt.Errorf("disable autostart: %w", err)
	}
	return nil
}
