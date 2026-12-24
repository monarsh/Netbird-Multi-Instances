//go:build (linux && !android) || freebsd

package dns

import (
	"errors"
	"fmt"
	"os"

	log "github.com/sirupsen/logrus"
	"golang.org/x/sys/unix"
)

// resolvConfLockPath is the same for all instances on purpose.
var resolvConfLockPath = "/var/run/netbird-resolv.conf.lock"

var errResolvConfOwned = errors.New("another NetBird instance manages the file")

// resolvConfOwner makes sure one instance at a time manages /etc/resolv.conf.
// The file names a single resolver, so two instances would keep overwriting each
// other. The kernel drops the lock when the process ends for any reason.
type resolvConfOwner struct {
	lock *os.File
}

func (o *resolvConfOwner) acquire() error {
	if o.lock != nil {
		return nil
	}
	f, err := os.OpenFile(resolvConfLockPath, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return fmt.Errorf("open lock file: %w", err)
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		if cerr := f.Close(); cerr != nil {
			log.Debugf("close resolv.conf lock file: %v", cerr)
		}
		if errors.Is(err, unix.EWOULDBLOCK) {
			return errResolvConfOwned
		}
		return fmt.Errorf("lock: %w", err)
	}
	o.lock = f
	return nil
}

func (o *resolvConfOwner) release() {
	if o.lock == nil {
		return
	}
	if err := o.lock.Close(); err != nil {
		log.Debugf("close resolv.conf lock file: %v", err)
	}
	o.lock = nil
}
