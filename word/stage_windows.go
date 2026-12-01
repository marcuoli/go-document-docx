//go:build windows

package word

import (
	"errors"
	"syscall"
	"time"
)

func retryWordSharingViolation(action func() error) error {
	const (
		sharingViolation syscall.Errno = 32
		retryInterval                  = 25 * time.Millisecond
		maxWait                        = time.Second
	)
	deadline := time.Now().Add(maxWait)
	for {
		err := action()
		// Word may return from Quit just before releasing its staged file.
		if !errors.Is(err, sharingViolation) || !time.Now().Before(deadline) {
			return err
		}
		time.Sleep(retryInterval)
	}
}
