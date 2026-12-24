//go:build !unix && !windows

package instance

import "errors"

func readSlots() (map[string]int, error) { return map[string]int{}, nil }

func updateSlots(func(map[string]int) error) error {
	return errors.New("named instances are not supported on this platform")
}
