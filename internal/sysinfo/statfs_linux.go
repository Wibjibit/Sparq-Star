//go:build linux

package sysinfo

import (
	"errors"
	"fmt"
	"io/fs"
	"syscall"
)

// statfsMB wraps syscall.Statfs with MB conversion. ok=false (nil error) when
// the target path is missing — happens when a mount was unmounted between the
// mountinfo read and this stat, and we'd rather drop the row than fail the
// whole snapshot.
func statfsMB(path string) (total, used, avail uint64, ok bool, err error) {
	var st syscall.Statfs_t
	if serr := syscall.Statfs(path, &st); serr != nil {
		if errors.Is(serr, fs.ErrNotExist) {
			return 0, 0, 0, false, nil
		}
		return 0, 0, 0, false, fmt.Errorf("sysinfo: statfs %s: %w", path, serr)
	}

	bsize := uint64(st.Bsize)
	totalB := uint64(st.Blocks) * bsize
	availB := uint64(st.Bavail) * bsize
	freeB := uint64(st.Bfree) * bsize
	// "Used" from a user perspective is total minus free — Bavail excludes
	// root-reserved blocks, so it's systematically lower than "total-used"
	// you'd compute from a GUI. We match the classic `df` columns.
	usedB := totalB - freeB

	const mb = 1024 * 1024
	return totalB / mb, usedB / mb, availB / mb, true, nil
}
