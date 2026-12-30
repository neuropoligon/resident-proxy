//go:build !windows

package clientui

import (
	"errors"
	"log"
	"sync"
)

func openWindowsRoute(_ *sync.Mutex, _ *log.Logger, _ bool) (routeBackend, error) {
	return nil, errors.New("Windows route preview requires Windows Sandbox")
}
