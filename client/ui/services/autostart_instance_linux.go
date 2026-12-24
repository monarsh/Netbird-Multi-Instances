//go:build linux && !android

package services

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/netbirdio/netbird/client/internal/instance"
)

func (e autostartEntry) path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "autostart", e.name+".desktop"), nil
}

func (e autostartEntry) enabled() (bool, error) {
	path, err := e.path()
	if err != nil {
		return false, err
	}
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	return true, nil
}

func (e autostartEntry) enable() error {
	path, err := e.path()
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if strings.ContainsAny(exe, "\"`$\\\n\r%") {
		return fmt.Errorf("executable path %q cannot be used in a desktop entry", exe)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// The leading env hides the entry from the search of the Wails manager.
	entry := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=%s
Exec=env WEBKIT_DISABLE_DMABUF_RENDERER=1 "%s" %s
X-GNOME-Autostart-enabled=true
Hidden=false
NoDisplay=false
Terminal=false
`, instance.Label("NetBird"), exe, strings.Join(e.args, " "))
	return os.WriteFile(path, []byte(entry), 0o644) //nolint:gosec // same mode as the other desktop entries
}

func (e autostartEntry) disable() error {
	path, err := e.path()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
