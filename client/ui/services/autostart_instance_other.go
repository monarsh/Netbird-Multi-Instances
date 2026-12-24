//go:build !linux && !windows && !android && !ios && !freebsd && !js

package services

func (e autostartEntry) enabled() (bool, error) { return false, errAutostartUnsupported }

func (e autostartEntry) enable() error { return errAutostartUnsupported }

func (e autostartEntry) disable() error { return errAutostartUnsupported }
