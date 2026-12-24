// Package instance identifies which NetBird instance this process belongs to.
//
// Several daemons can run side by side on one host. Each one owns a set of
// host-wide resources: a service, a control socket, a state directory, an
// interface, a routing table, firewall chains and DNS keys. Every name of such a
// resource is derived from the instance, so two instances never share one.
//
// The default instance has no name and keeps every historic resource name, which
// makes a host that uses no named instance behave exactly as before.
//
// The name is resolved while packages initialise, because many of those resource
// names are package-level variables. This package therefore must not import any
// other package of the client.
package instance

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

const (
	// Env selects the instance when the command line does not.
	Env = "NB_INSTANCE"
	// Flag is the command line flag that selects the instance.
	Flag = "instance"
	// DefaultName is the name that explicitly selects the default instance.
	DefaultName = "default"

	// maxNameLen keeps InterfaceName within the 15 characters Linux allows.
	maxNameLen = 12

	// MaxSlot is the highest slot a named instance can hold. The default
	// instance is slot 0.
	MaxSlot = 200

	defaultInterfaceName = "wt0"
	interfacePrefix      = "wt-"

	// guidPrefix is the part the Windows adapter GUIDs of all instances share.
	guidPrefix      = "{f2f29e61-d91f-4d76-8151-"
	defaultGUIDNode = "119b20c4bdeb"
)

// BuildVersion is the version of the multi-instance build. The linker sets it.
var BuildVersion = "development"

var (
	// ErrNotRegistered is returned when a named instance has no slot yet.
	ErrNotRegistered = errors.New("instance does not exist")

	nameRegexp = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

	// reservedNames would produce the service or socket name of another NetBird component.
	reservedNames = map[string]struct{}{
		DefaultName: {}, "ui": {}, "http": {}, "management": {}, "signal": {},
		"relay": {}, "proxy": {}, "mgmt": {}, "upload": {}, "instances": {},
	}

	current, currentErr = resolve(os.Args[1:], os.Getenv(Env))
	currentSlot, _      = lookupSlot(current)
)

func init() {
	if currentErr != nil {
		return
	}
	// Processes started by this one belong to the same instance.
	if current == "" {
		_ = os.Unsetenv(Env)
		return
	}
	_ = os.Setenv(Env, current)
}

// Name returns the instance name, empty for the default instance.
func Name() string { return current }

// Err reports why the requested instance name is unusable. Callers must check it
// before they act: Name falls back to the default instance when it is not nil.
func Err() error { return currentErr }

// IsDefault reports whether this process belongs to the default instance.
func IsDefault() bool { return current == "" }

// Slot returns the number that separates the numeric host resources of this
// instance from those of the others. It is 0 for the default instance and for a
// named instance that is not registered.
func Slot() int { return currentSlot }

// CheckRegistered returns ErrNotRegistered for a named instance without a slot.
// A daemon must not run then, since it would use the default instance's resources.
func CheckRegistered() error {
	if currentErr != nil {
		return currentErr
	}
	if current != "" && currentSlot == 0 {
		return fmt.Errorf("%w: %q, create it with: netbird instance add %s", ErrNotRegistered, current, current)
	}
	return nil
}

// Suffixed appends the instance to a resource name: "netbird" becomes "netbird-work".
func Suffixed(base string) string { return suffixed(base, current) }

// ServiceName returns the system service name of the named instance.
func ServiceName(name string) string {
	if runtime.GOOS == "windows" {
		return suffixed("Netbird", name)
	}
	return suffixed("netbird", name)
}

// Label appends the instance to a text people read: "NetBird" becomes "NetBird (work)".
func Label(base string) string {
	if current == "" {
		return base
	}
	return base + " (" + current + ")"
}

// Command renders a netbird command line that addresses this instance. The
// command must start with "netbird ".
func Command(command string) string {
	rest, ok := strings.CutPrefix(command, "netbird ")
	if current == "" || !ok {
		return command
	}
	return "netbird --" + Flag + " " + current + " " + rest
}

// Args returns the arguments that make a netbird process belong to this
// instance. They must come before the command name.
func Args() []string {
	if current == "" {
		return nil
	}
	return []string{"--" + Flag, current}
}

// InterfaceName returns the default interface name of this instance. def is the
// platform's name for the default instance.
func InterfaceName(def string) string { return interfaceName(current, def, currentSlot) }

// IsInterface reports whether name is the default interface name of any instance.
func IsInterface(name string) bool {
	return name == defaultInterfaceName || strings.HasPrefix(name, interfacePrefix)
}

// AdapterGUID returns the Windows adapter GUID of this instance.
func AdapterGUID() string { return adapterGUID(current) }

// IsAdapterGUID reports whether guid belongs to the adapter of any instance.
func IsAdapterGUID(guid string) bool {
	return strings.HasPrefix(strings.ToLower(guid), guidPrefix)
}

// ValidateName reports whether name can name a new instance.
func ValidateName(name string) error {
	if len(name) > maxNameLen {
		return fmt.Errorf("instance name %q is longer than %d characters", name, maxNameLen)
	}
	if !nameRegexp.MatchString(name) {
		return fmt.Errorf("instance name %q is invalid: use lowercase letters, digits and inner dashes", name)
	}
	if _, reserved := reservedNames[name]; reserved {
		return fmt.Errorf("instance name %q is reserved", name)
	}
	return nil
}

// Normalize validates a name given by the user and maps "default" to "".
func Normalize(name string) (string, error) {
	if name == "" || name == DefaultName {
		return "", nil
	}
	if err := ValidateName(name); err != nil {
		return "", err
	}
	return name, nil
}

func resolve(args []string, env string) (string, error) {
	name, found, err := fromArgs(args)
	if err != nil {
		return "", err
	}
	if !found {
		name = env
	}
	return Normalize(name)
}

// fromArgs reads the instance flag ahead of the regular flag parsing. It stops at
// "--" and at the ssh command, whose remaining arguments are the remote command.
func fromArgs(args []string) (string, bool, error) {
	for i, arg := range args {
		if arg == "--" || arg == "ssh" {
			return "", false, nil
		}
		flag, ok := strings.CutPrefix(arg, "--")
		if !ok {
			// The desktop UI uses the standard flag package, which accepts one dash.
			if flag, ok = strings.CutPrefix(arg, "-"); !ok {
				continue
			}
		}
		if value, ok := strings.CutPrefix(flag, Flag+"="); ok {
			return value, true, nil
		}
		if flag != Flag {
			continue
		}
		if i+1 >= len(args) {
			return "", false, fmt.Errorf("flag needs an argument: --%s", Flag)
		}
		return args[i+1], true, nil
	}
	return "", false, nil
}

func suffixed(base, name string) string {
	if name == "" {
		return base
	}
	return base + "-" + name
}

func interfaceName(name, def string, slot int) string {
	if name == "" {
		return def
	}
	// macOS only accepts utun followed by a number.
	if number, ok := strings.CutPrefix(def, "utun"); ok {
		if n, err := strconv.Atoi(number); err == nil {
			return "utun" + strconv.Itoa(n+slot)
		}
	}
	return interfacePrefix + name
}

func adapterGUID(name string) string {
	if name == "" {
		return guidPrefix + defaultGUIDNode + "}"
	}
	sum := sha256.Sum256([]byte("netbird-instance:" + name))
	return guidPrefix + hex.EncodeToString(sum[:6]) + "}"
}
