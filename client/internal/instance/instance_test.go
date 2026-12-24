package instance

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolve(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		env     string
		want    string
		wantErr bool
	}{
		{name: "nothing selected", args: []string{"up"}},
		{name: "flag before the command", args: []string{"--instance", "work", "up"}, want: "work"},
		{name: "flag after the command", args: []string{"up", "--instance=work"}, want: "work"},
		{name: "single dash", args: []string{"-instance", "work"}, want: "work"},
		{name: "environment", args: []string{"up"}, env: "work", want: "work"},
		{name: "flag wins over the environment", args: []string{"--instance", "home"}, env: "work", want: "home"},
		{name: "explicit default wins over the environment", args: []string{"--instance", "default"}, env: "work"},
		{name: "remote ssh command is not ours", args: []string{"ssh", "host", "tool", "--instance", "x"}},
		{name: "arguments after the separator are not ours", args: []string{"up", "--", "--instance", "x"}},
		{name: "similar flag", args: []string{"--instances", "x"}},
		{name: "missing value", args: []string{"up", "--instance"}, wantErr: true},
		{name: "path in the name", args: []string{"--instance", "../x"}, wantErr: true},
		{name: "invalid environment", env: "a b", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolve(tt.args, tt.env)
			assert.Equal(t, tt.wantErr, err != nil, "error: %v", err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestValidateName(t *testing.T) {
	for _, name := range []string{"work", "a", "7", "client-a", "abcdefghijkl"} {
		assert.NoError(t, ValidateName(name), name)
	}
	for _, name := range []string{"", "Work", "-a", "a-", "a_b", "a.b", "a/b", "a b", "abcdefghijklm", "ui", "management", "default"} {
		assert.Error(t, ValidateName(name), name)
	}
}

func TestDefaultInstanceKeepsHistoricNames(t *testing.T) {
	require.NoError(t, Err())
	assert.True(t, IsDefault())
	assert.Zero(t, Slot())
	assert.NoError(t, CheckRegistered())
	assert.Equal(t, "netbird", Suffixed("netbird"))
	assert.Equal(t, "NetBird", Label("NetBird"))
	assert.Equal(t, "netbird up", Command("netbird up"))
	assert.Equal(t, "wt0", InterfaceName("wt0"))
	assert.Equal(t, "{f2f29e61-d91f-4d76-8151-119b20c4bdeb}", AdapterGUID())
}

func TestNamesPerInstance(t *testing.T) {
	longest := interfaceName(strings.Repeat("a", maxNameLen), "wt0", 1)
	assert.LessOrEqual(t, len(longest), 15, "Linux limits interface names to 15 characters")
	assert.True(t, IsInterface(longest))
	assert.False(t, IsInterface("wt1"))
	assert.Equal(t, "utun103", interfaceName("work", "utun100", 3))

	a, b := adapterGUID("a"), adapterGUID("b")
	assert.NotEqual(t, a, b)
	assert.Len(t, a, len(adapterGUID("")))
	assert.True(t, IsAdapterGUID(strings.ToUpper(a)))
	assert.False(t, IsAdapterGUID("{00000000-d91f-4d76-8151-119b20c4bdeb}"))
}

func TestFreeSlot(t *testing.T) {
	slot, err := freeSlot(map[string]int{"a": 1, "b": 3})
	require.NoError(t, err)
	assert.Equal(t, 2, slot)

	full := map[string]int{}
	for i := 1; i <= MaxSlot; i++ {
		full[strings.Repeat("x", i)] = i
	}
	_, err = freeSlot(full)
	assert.Error(t, err)
}
