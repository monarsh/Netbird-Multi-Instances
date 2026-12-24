package configs

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/netbirdio/netbird/client/internal/instance"
)

// UILogFile is the file name the desktop UI writes its log to. It is defined
// here so the UI (writer), the daemon's RegisterUILog validation, and the debug
// bundle collector all share one definition.
const UILogFile = "gui-client.log"

var (
	// StateDir holds persistent state (config, profiles, install metadata).
	StateDir string
	// RuntimeDir holds ephemeral artifacts that should not survive reboot,
	// such as Unix sockets for daemon and per-session IPC. Empty on
	// platforms without a conventional /var/run-style location.
	RuntimeDir string
)

func init() {
	switch runtime.GOOS {
	case "windows":
		StateDir = filepath.Join(os.Getenv("PROGRAMDATA"), instance.Suffixed("Netbird"))
	case "darwin", "linux":
		StateDir = instance.Suffixed("/var/lib/netbird")
		RuntimeDir = instance.Suffixed("/var/run/netbird")
	case "freebsd", "openbsd", "netbsd", "dragonfly":
		StateDir = instance.Suffixed("/var/db/netbird")
		RuntimeDir = instance.Suffixed("/var/run/netbird")
	}
	if v := os.Getenv("NB_STATE_DIR"); v != "" {
		StateDir = v
	}
	if v := os.Getenv("NB_RUNTIME_DIR"); v != "" {
		RuntimeDir = v
	}
}
