//go:build !ios && !android

package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"github.com/netbirdio/netbird/client/internal/instance"
)

var (
	desktopEntryDir = "/usr/share/applications"
	desktopUIPath   = "/usr/bin/netbird-ui"
)

// The entry must match client/ui/build/linux/netbird.desktop,
// apart from the instance.
const desktopEntry = `[Desktop Entry]
Name=NetBird (%[1]s)
Comment=NetBird desktop client, instance %[1]s
Exec=env WEBKIT_DISABLE_DMABUF_RENDERER=1 %[2]s --%[3]s %[1]s
Icon=netbird
Type=Application
Terminal=false
Categories=Utility;
Keywords=netbird;%[1]s;
StartupWMClass=org.wails.netbird-%[1]s
`

func desktopEntryPath(name string) string {
	return filepath.Join(desktopEntryDir, instance.ServiceName(name)+".desktop")
}

// addDesktopEntry adds the named instance to the application menu on hosts that
// have the desktop UI.
func addDesktopEntry(name string) error {
	if runtime.GOOS != "linux" {
		return nil
	}
	if _, err := os.Stat(desktopUIPath); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	entry := fmt.Sprintf(desktopEntry, name, desktopUIPath, instance.Flag)
	return os.WriteFile(desktopEntryPath(name), []byte(entry), 0o644) //nolint:gosec // every user reads the application menu
}

func removeDesktopEntry(name string) error {
	if runtime.GOOS != "linux" {
		return nil
	}
	if err := os.Remove(desktopEntryPath(name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
