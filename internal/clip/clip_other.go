//go:build !linux && !darwin && !windows

package clip

// Read is unsupported on this platform.
func Read() (Content, error) { return Content{}, ErrUnavailable }
