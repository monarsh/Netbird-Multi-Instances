package instance

import (
	"fmt"
	"slices"
	"strings"
)

// Entry is a named instance that exists on this host.
type Entry struct {
	Name string
	Slot int
}

// List returns the named instances of this host, sorted by name. Entries that
// are not valid are left out, since the names end up in command lines and paths.
func List() ([]Entry, error) {
	slots, err := readSlots()
	if err != nil {
		return nil, err
	}
	return entries(slots), nil
}

// Register gives name a slot and returns it. A name that has one keeps it.
func Register(name string) (int, error) {
	if err := ValidateName(name); err != nil {
		return 0, err
	}
	var slot int
	err := updateSlots(func(slots map[string]int) error {
		if existing := slots[name]; validSlot(existing) {
			slot = existing
			return nil
		}
		free, err := freeSlot(slots)
		if err != nil {
			return err
		}
		slot = free
		slots[name] = free
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("register instance %s: %w", name, err)
	}
	return slot, nil
}

// Unregister forgets name and frees its slot.
func Unregister(name string) error {
	err := updateSlots(func(slots map[string]int) error {
		delete(slots, name)
		return nil
	})
	if err != nil {
		return fmt.Errorf("unregister instance %s: %w", name, err)
	}
	return nil
}

func lookupSlot(name string) (int, error) {
	if name == "" {
		return 0, nil
	}
	slots, err := readSlots()
	if err != nil {
		return 0, err
	}
	if slot := slots[name]; validSlot(slot) {
		return slot, nil
	}
	return 0, nil
}

func entries(slots map[string]int) []Entry {
	var out []Entry
	for name, slot := range slots {
		if ValidateName(name) == nil && validSlot(slot) {
			out = append(out, Entry{Name: name, Slot: slot})
		}
	}
	slices.SortFunc(out, func(a, b Entry) int { return strings.Compare(a.Name, b.Name) })
	return out
}

func freeSlot(slots map[string]int) (int, error) {
	used := make(map[int]struct{}, len(slots))
	for _, slot := range slots {
		used[slot] = struct{}{}
	}
	for slot := 1; slot <= MaxSlot; slot++ {
		if _, taken := used[slot]; !taken {
			return slot, nil
		}
	}
	return 0, fmt.Errorf("all %d instance slots are in use", MaxSlot)
}

func validSlot(slot int) bool { return slot >= 1 && slot <= MaxSlot }

// InterfaceName returns the default interface name of the instance. def is the
// platform's name for the default instance.
func (e Entry) InterfaceName(def string) string { return interfaceName(e.Name, def, e.Slot) }
