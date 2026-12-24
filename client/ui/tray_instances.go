//go:build !android && !ios && !freebsd && !js

package main

import (
	"os"
	"os/exec"

	log "github.com/sirupsen/logrus"
	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/netbirdio/netbird/client/internal/instance"
)

// otherInstances returns the instances of this host except the one this process
// shows. The default instance is included under its explicit name.
func otherInstances(entries []instance.Entry, current string) []string {
	var names []string
	if current != "" {
		names = append(names, instance.DefaultName)
	}
	for _, e := range entries {
		if e.Name != current {
			names = append(names, e.Name)
		}
	}
	return names
}

// addInstancesMenu adds a submenu that opens the UI of the other instances. Hosts
// with only the default instance do not get it.
func (t *Tray) addInstancesMenu(menu *application.Menu) {
	entries, err := instance.List()
	if err != nil {
		log.Warnf("list instances: %v", err)
	}
	names := otherInstances(entries, instance.Name())
	if len(names) == 0 {
		return
	}
	submenu := menu.AddSubmenu(t.loc.T("tray.menu.instances"))
	for _, name := range names {
		submenu.Add(name).OnClick(func(*application.Context) { openInstance(name) })
	}
	menu.AddSeparator()
}

// openInstance starts the UI of another instance. When it already runs, the
// single-instance lock makes that process show its window instead.
func openInstance(name string) {
	self, err := os.Executable()
	if err != nil {
		log.Errorf("open instance %s: %v", name, err)
		return
	}
	cmd := exec.Command(self, "--"+instance.Flag, name) //nolint:gosec // own executable, validated name
	if err := cmd.Start(); err != nil {
		log.Errorf("open instance %s: %v", name, err)
		return
	}
	go func() {
		if err := cmd.Wait(); err != nil {
			log.Debugf("UI of instance %s ended: %v", name, err)
		}
	}()
}
