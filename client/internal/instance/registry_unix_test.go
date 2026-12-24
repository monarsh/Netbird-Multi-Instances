//go:build unix

package instance

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func useTempRegistry(t *testing.T) {
	t.Helper()
	previous := registryPath
	registryPath = filepath.Join(t.TempDir(), "instances.json")
	t.Cleanup(func() { registryPath = previous })
}

func TestRegisterUnregister(t *testing.T) {
	useTempRegistry(t)

	list, err := List()
	require.NoError(t, err)
	assert.Empty(t, list)

	a, err := Register("a")
	require.NoError(t, err)
	b, err := Register("b")
	require.NoError(t, err)
	assert.NotEqual(t, a, b)

	again, err := Register("a")
	require.NoError(t, err)
	assert.Equal(t, a, again, "an existing instance keeps its slot")

	require.NoError(t, Unregister("a"))
	list, err = List()
	require.NoError(t, err)
	assert.Equal(t, []Entry{{Name: "b", Slot: b}}, list)

	c, err := Register("c")
	require.NoError(t, err)
	assert.Equal(t, a, c, "a freed slot is reused")
}

func TestRegisterConcurrently(t *testing.T) {
	useTempRegistry(t)

	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := Register(fmt.Sprintf("i%d", i))
			assert.NoError(t, err)
		}()
	}
	wg.Wait()

	list, err := List()
	require.NoError(t, err)
	require.Len(t, list, 20)
	seen := map[int]string{}
	for _, entry := range list {
		assert.Empty(t, seen[entry.Slot], "slot %d is used twice", entry.Slot)
		seen[entry.Slot] = entry.Name
	}
}

func TestRegistryRejectsBadContent(t *testing.T) {
	useTempRegistry(t)

	require.NoError(t, os.WriteFile(registryPath, []byte(`{"../x": 1, "ok": 2, "big": 9999}`), 0o600))
	list, err := List()
	require.NoError(t, err)
	assert.Equal(t, []Entry{{Name: "ok", Slot: 2}}, list)

	require.NoError(t, os.WriteFile(registryPath, []byte(`broken`), 0o600))
	_, err = Register("a")
	assert.Error(t, err, "a broken registry must not be overwritten")
}
