package gateway

import (
	"errors"
	"runtime"
)

var ErrNotSupported = errors.New(
	"gateway mode is not implemented for this platform yet",
)

func Start() error {
	if runtime.GOOS != "linux" {
		return ErrNotSupported
	}

	return ErrNotSupported
}
