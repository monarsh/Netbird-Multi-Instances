//go:build !android && !ios && !freebsd && !js

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/netbirdio/netbird/client/internal/instance"
)

func TestOtherInstances(t *testing.T) {
	entries := []instance.Entry{{Name: "home", Slot: 2}, {Name: "work", Slot: 1}}

	assert.Empty(t, otherInstances(nil, ""), "a host with one instance gets no submenu")
	assert.Equal(t, []string{"home", "work"}, otherInstances(entries, ""))
	assert.Equal(t, []string{"default", "home"}, otherInstances(entries, "work"))
}
