//go:build windows

package services

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	log "github.com/sirupsen/logrus"
	"golang.org/x/sys/windows/registry"
)

const autostartRunKey = `Software\Microsoft\Windows\CurrentVersion\Run`

// command contains a "." path element. Windows ignores it, and it hides the
// entry from the search of the Wails manager, which compares the path as text.
func (e autostartEntry) command() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return `"` + filepath.Dir(exe) + `\.\` + filepath.Base(exe) + `" ` + strings.Join(e.args, " "), nil
}

func (e autostartEntry) enabled() (bool, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, autostartRunKey, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer closeRunKey(key)

	_, _, err = key.GetStringValue(e.name)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (e autostartEntry) enable() error {
	command, err := e.command()
	if err != nil {
		return err
	}
	key, _, err := registry.CreateKey(registry.CURRENT_USER, autostartRunKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer closeRunKey(key)
	return key.SetStringValue(e.name, command)
}

func (e autostartEntry) disable() error {
	key, err := registry.OpenKey(registry.CURRENT_USER, autostartRunKey, registry.SET_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer closeRunKey(key)
	if err := key.DeleteValue(e.name); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

func closeRunKey(key registry.Key) {
	if err := key.Close(); err != nil {
		log.Debugf("close autostart registry key: %v", err)
	}
}
