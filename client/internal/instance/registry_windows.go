package instance

import (
	"errors"
	"fmt"

	"golang.org/x/sys/windows/registry"
)

// registryKey lists the named instances, one DWORD value with the slot per
// instance. Only administrators can write below HKLM, and every user can read it.
// The installer enumerates the same key.
const registryKey = `SOFTWARE\NetBird\Instances`

func readSlots() (map[string]int, error) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, registryKey, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if errors.Is(err, registry.ErrNotExist) {
		return map[string]int{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open instance registry: %w", err)
	}
	defer k.Close()
	return readValues(k)
}

func readValues(k registry.Key) (map[string]int, error) {
	names, err := k.ReadValueNames(-1)
	if err != nil {
		return nil, fmt.Errorf("list instance registry: %w", err)
	}
	slots := make(map[string]int, len(names))
	for _, name := range names {
		value, _, err := k.GetIntegerValue(name)
		if err != nil || value > MaxSlot {
			continue
		}
		slots[name] = int(value)
	}
	return slots, nil
}

func updateSlots(update func(map[string]int) error) error {
	k, _, err := registry.CreateKey(registry.LOCAL_MACHINE, registryKey, registry.QUERY_VALUE|registry.SET_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return fmt.Errorf("open instance registry: %w", err)
	}
	defer k.Close()

	slots, err := readValues(k)
	if err != nil {
		return err
	}
	before := make(map[string]struct{}, len(slots))
	for name := range slots {
		before[name] = struct{}{}
	}
	if err := update(slots); err != nil {
		return err
	}

	for name, slot := range slots {
		if err := k.SetDWordValue(name, uint32(slot)); err != nil {
			return fmt.Errorf("write instance %s: %w", name, err)
		}
		delete(before, name)
	}
	for name := range before {
		if err := k.DeleteValue(name); err != nil {
			return fmt.Errorf("delete instance %s: %w", name, err)
		}
	}
	return nil
}
