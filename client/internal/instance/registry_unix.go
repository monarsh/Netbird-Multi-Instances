//go:build unix

package instance

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"golang.org/x/sys/unix"
)

// registryPath lists the named instances. It sits outside the state directories,
// which only root can read, so the CLI and the desktop UI can list instances.
var registryPath = "/etc/netbird-instances.json"

func readSlots() (map[string]int, error) {
	data, err := os.ReadFile(registryPath)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]int{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read instance registry: %w", err)
	}
	return parseSlots(data)
}

func updateSlots(update func(map[string]int) error) (err error) {
	f, err := os.OpenFile(registryPath, os.O_RDWR|os.O_CREATE, 0o644) //nolint:gosec // holds no secret, every user may list instances
	if err != nil {
		return fmt.Errorf("open instance registry: %w", err)
	}
	// Closing the file also releases the lock.
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close instance registry: %w", cerr)
		}
	}()

	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX); err != nil {
		return fmt.Errorf("lock instance registry: %w", err)
	}
	// The umask may have removed the read permission the other users need.
	if err := f.Chmod(0o644); err != nil {
		return fmt.Errorf("set instance registry permissions: %w", err)
	}

	data, err := io.ReadAll(f)
	if err != nil {
		return fmt.Errorf("read instance registry: %w", err)
	}
	slots, err := parseSlots(data)
	if err != nil {
		return err
	}
	if err := update(slots); err != nil {
		return err
	}

	out, err := json.MarshalIndent(slots, "", "    ")
	if err != nil {
		return fmt.Errorf("marshal instance registry: %w", err)
	}
	if _, err := f.WriteAt(out, 0); err != nil {
		return fmt.Errorf("write instance registry: %w", err)
	}
	if err := f.Truncate(int64(len(out))); err != nil {
		return fmt.Errorf("truncate instance registry: %w", err)
	}
	return nil
}

func parseSlots(data []byte) (map[string]int, error) {
	slots := map[string]int{}
	if len(data) == 0 {
		return slots, nil
	}
	if err := json.Unmarshal(data, &slots); err != nil {
		return nil, fmt.Errorf("parse instance registry: %w", err)
	}
	if slots == nil {
		slots = map[string]int{}
	}
	return slots, nil
}
