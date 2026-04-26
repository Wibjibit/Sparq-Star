//go:build !linux

package sysinfo

// statfsMB has no usable implementation outside Linux. Sparq only ships on
// Raspberry Pi OS Lite, so this stub exists solely to let `go build` and
// `go test` pass on Windows/macOS developer machines. It reports ok=false so
// callers drop the row rather than emit fake MB counters.
func statfsMB(path string) (total, used, avail uint64, ok bool, err error) {
	_ = path
	return 0, 0, 0, false, nil
}
